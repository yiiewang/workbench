#!/usr/bin/env python3
"""Stage 10.1B AI Local-Stub（仅测试使用，仅 loopback）。

只实现 OpenAI 兼容 /v1/chat/completions 的本地桩：
- 支持 stream=true 的 SSE 与 stream=false 的 JSON 响应；
- 场景队列（normal / empty-stream / empty-content / error / timeout / slow / cancel-ready）；
- 控制面 /__stub/*（Harness 本地控制，token 保护，不记录请求正文/Authorization/token）；
- 不访问外网、不读取 .env、不包含生产依赖。
"""

from __future__ import annotations

import argparse
import hmac
import json
import os
import signal
import sys
import threading
import time
from collections import deque
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any

DEFAULT_INTENT = json.dumps(
    {
        "action": "look",
        "reason": "local stub",
        "priority": "normal",
        "duration": 1000,
        "interruptible": True,
    },
    ensure_ascii=False,
    separators=(",", ":"),
)

ALLOWED_SCENARIOS = {
    "normal",
    "empty-stream",
    "empty-content",
    "error",
    "timeout",
    "slow",
    "cancel-ready",
}
CONTROL_HEADER = "X-Stub-Control"
MAX_BODY_BYTES = 1 << 20


def log_line(message: str) -> None:
    # 只输出脱敏运行元数据；绝不打印请求正文/头/凭据。
    ts = time.strftime("%Y-%m-%dT%H:%M:%S", time.gmtime())
    print(f"{ts}Z {message}", flush=True)


def read_control_token(path: str) -> str:
    token = Path(path).read_text(encoding="utf-8").strip()
    if len(token) < 16:
        raise SystemExit("control token file too short")
    return token


class StubState:
    def __init__(self, control_token: str) -> None:
        self.control_token = control_token
        self.lock = threading.Lock()
        self.queue: deque[dict[str, Any]] = deque()
        self.total_requests = 0
        self.invalid_requests = 0
        self.active_requests = 0
        self.max_concurrent = 0
        self.canceled_requests = 0
        self.status_counts: dict[str, int] = {}
        self.scenario_counts: dict[str, int] = {}
        self.last_request: dict[str, Any] | None = None
        self.stop_event = threading.Event()

    def set_scenario(self, payload: dict[str, Any]) -> dict[str, Any]:
        if not isinstance(payload, dict):
            raise ValueError("scenario payload must be object")
        mode = payload.get("mode", "normal")
        if mode not in ALLOWED_SCENARIOS:
            raise ValueError(f"unsupported scenario mode: {mode!r}")
        count = payload.get("count", 1)
        if not isinstance(count, int) or isinstance(count, bool) or count < 1 or count > 100:
            raise ValueError("count must be integer 1..100")
        scenario: dict[str, Any] = {"mode": mode}
        content = payload.get("content")
        if content is not None:
            if not isinstance(content, str) or len(content) > 4096:
                raise ValueError("content must be string <= 4096")
            scenario["content"] = content
        if mode == "error":
            status = payload.get("status", 500)
            if not isinstance(status, int) or isinstance(status, bool) or status < 400 or status > 599:
                raise ValueError("error status must be 400..599")
            scenario["status"] = status
        if mode in ("timeout", "slow"):
            default_delay = 5000 if mode == "timeout" else 300
            delay_ms = payload.get("delay_ms", default_delay)
            if not isinstance(delay_ms, int) or isinstance(delay_ms, bool) or delay_ms < 0 or delay_ms > 30000:
                raise ValueError("delay_ms must be integer 0..30000")
            scenario["delay_ms"] = delay_ms
        with self.lock:
            for _ in range(count):
                self.queue.append(dict(scenario))
            queued = len(self.queue)
        return {"queued": queued, "scenario": scenario}

    def next_scenario(self) -> dict[str, Any]:
        with self.lock:
            if self.queue:
                return self.queue.popleft()
        return {"mode": "normal"}

    def begin_request(self, meta: dict[str, Any]) -> dict[str, Any]:
        scenario = self.next_scenario()
        mode = scenario["mode"]
        with self.lock:
            self.total_requests += 1
            self.active_requests += 1
            if self.active_requests > self.max_concurrent:
                self.max_concurrent = self.active_requests
            self.scenario_counts[mode] = self.scenario_counts.get(mode, 0) + 1
            self.last_request = meta
        return scenario

    def end_request(self, status: int) -> None:
        with self.lock:
            self.active_requests = max(0, self.active_requests - 1)
            key = str(status)
            self.status_counts[key] = self.status_counts.get(key, 0) + 1

    def mark_canceled(self) -> None:
        with self.lock:
            self.canceled_requests += 1

    def snapshot(self) -> dict[str, Any]:
        with self.lock:
            return {
                "totalRequests": self.total_requests,
                "invalidRequests": self.invalid_requests,
                "activeRequests": self.active_requests,
                "maxConcurrent": self.max_concurrent,
                "canceledRequests": self.canceled_requests,
                "statusCounts": dict(self.status_counts),
                "scenarioCounts": dict(self.scenario_counts),
                "queuedScenarios": len(self.queue),
                "lastRequest": dict(self.last_request) if self.last_request else None,
            }


class ClientGone(Exception):
    pass


class StubHTTPServer(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True
    request_queue_size = 64


class StubHandler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    state: StubState = None  # type: ignore[assignment]

    def log_message(self, format: str, *args: Any) -> None:  # noqa: A003
        return

    def _send_json(self, status: int, obj: Any) -> None:
        body = json.dumps(obj, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Connection", "close")
        self.close_connection = True
        self.end_headers()
        try:
            self.wfile.write(body)
            self.wfile.flush()
        except OSError:
            pass

    def _send_text(self, status: int, text: str) -> None:
        body = text.encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "text/plain; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Connection", "close")
        self.close_connection = True
        self.end_headers()
        try:
            self.wfile.write(body)
            self.wfile.flush()
        except OSError:
            pass

    def _check_control(self) -> bool:
        supplied = self.headers.get(CONTROL_HEADER, "")
        if not hmac.compare_digest(supplied, self.state.control_token):
            self._send_json(403, {"error": "forbidden"})
            return False
        return True

    def _read_body(self) -> bytes | None:
        try:
            length = int(self.headers.get("Content-Length", "0"))
        except ValueError:
            return None
        if length < 0 or length > MAX_BODY_BYTES:
            return None
        data = self.rfile.read(length) if length else b""
        if len(data) != length:
            return None
        return data

    def do_GET(self) -> None:  # noqa: N802
        if self.path == "/__stub/healthz":
            self._send_json(200, {"ok": True, "pid": os.getpid(), "role": "ai-stub"})
            return
        if self.path == "/__stub/state":
            if not self._check_control():
                return
            self._send_json(200, self.state.snapshot())
            return
        self._send_json(404, {"error": "not found"})

    def do_POST(self) -> None:  # noqa: N802
        if self.path == "/__stub/scenario":
            if not self._check_control():
                return
            raw = self._read_body()
            if raw is None:
                self._send_json(400, {"error": "invalid body"})
                return
            try:
                payload = json.loads(raw.decode("utf-8"))
                result = self.state.set_scenario(payload)
            except (UnicodeDecodeError, json.JSONDecodeError, ValueError) as exc:
                self._send_json(400, {"error": f"invalid scenario: {exc}"})
                return
            self._send_json(200, result)
            return
        if self.path == "/v1/chat/completions":
            self._handle_chat()
            return
        self._send_json(404, {"error": "not found"})

    def _invalid_upstream(self, reason: str) -> None:
        with self.state.lock:
            self.state.invalid_requests += 1
        self._send_json(400, {"error": {"message": "local-stub invalid request", "type": "stub_error", "code": "local_stub_invalid"}})

    def _handle_chat(self) -> None:
        ctype = (self.headers.get("Content-Type") or "").split(";")[0].strip().lower()
        if ctype != "application/json":
            self._invalid_upstream("content-type")
            return
        raw = self._read_body()
        if raw is None:
            self._invalid_upstream("body")
            return
        try:
            body = json.loads(raw.decode("utf-8"))
        except (UnicodeDecodeError, json.JSONDecodeError):
            self._invalid_upstream("json")
            return
        if not isinstance(body, dict):
            self._invalid_upstream("body-type")
            return
        model = body.get("model")
        messages = body.get("messages")
        stream = body.get("stream", False)
        if not isinstance(model, str) or not model.strip():
            self._invalid_upstream("model")
            return
        if not isinstance(messages, list) or not messages:
            self._invalid_upstream("messages")
            return
        for message in messages:
            if not isinstance(message, dict) or not isinstance(message.get("role"), str):
                self._invalid_upstream("message-role")
                return
            if message["role"] in ("system", "user", "assistant") and not isinstance(message.get("content"), str):
                self._invalid_upstream("message-content")
                return
        if not isinstance(stream, bool):
            self._invalid_upstream("stream")
            return

        meta = {
            "method": "POST",
            "path": "/v1/chat/completions",
            "model": model,
            "stream": stream,
            "messageCount": len(messages),
            "hasTools": bool(body.get("tools")),
            "bodyBytes": len(raw),
        }
        scenario = self.state.begin_request(meta)
        mode = scenario["mode"]
        content = scenario.get("content", DEFAULT_INTENT)
        status = 200
        try:
            if mode == "error":
                status = int(scenario.get("status", 500))
                # 固定安全错误体；不得回显请求/密钥/内部细节
                self._send_text(status, "local-stub upstream error")
                return
            if mode == "timeout":
                delay = float(scenario.get("delay_ms", 5000)) / 1000.0
                self.state.stop_event.wait(delay)
                if self.state.stop_event.is_set():
                    status = 503
                    self._send_text(503, "local-stub stopping")
                    return
                if stream:
                    self._stream_normal(content)
                else:
                    self._send_nonstream(content)
                return
            if mode == "slow":
                delay = float(scenario.get("delay_ms", 300)) / 1000.0
                self.state.stop_event.wait(delay)
                if self.state.stop_event.is_set():
                    status = 503
                    self._send_text(503, "local-stub stopping")
                    return
            if stream:
                if mode == "empty-stream":
                    self._start_sse()
                    try:
                        self.wfile.write(b"data: [DONE]\n\n")
                        self.wfile.flush()
                    except OSError as exc:
                        raise ClientGone() from exc
                elif mode == "empty-content":
                    self._start_sse()
                    self._send_sse({"choices": [{"delta": {}, "finish_reason": "stop"}]})
                    self.wfile.write(b"data: [DONE]\n\n")
                    self.wfile.flush()
                elif mode == "cancel-ready":
                    self._start_sse()
                    self.wfile.write(b": ready\n\n")
                    self.wfile.flush()
                    deadline = time.monotonic() + 10.0
                    while time.monotonic() < deadline and not self.state.stop_event.is_set():
                        time.sleep(0.1)
                        try:
                            self.wfile.write(b": keepalive\n\n")
                            self.wfile.flush()
                        except OSError as exc:
                            raise ClientGone() from exc
                else:
                    self._stream_normal(content)
            else:
                if mode in ("empty-stream", "empty-content"):
                    content = ""
                self._send_nonstream(content)
        except ClientGone:
            self.state.mark_canceled()
            status = 499
        except (BrokenPipeError, ConnectionResetError, OSError):
            self.state.mark_canceled()
            status = 499
        finally:
            self.state.end_request(status)

    def _start_sse(self) -> None:
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Cache-Control", "no-cache")
        self.send_header("Connection", "close")
        self.close_connection = True
        self.end_headers()

    def _send_sse(self, obj: dict[str, Any]) -> None:
        line = "data: " + json.dumps(obj, ensure_ascii=False, separators=(",", ":")) + "\n\n"
        try:
            self.wfile.write(line.encode("utf-8"))
            self.wfile.flush()
        except OSError as exc:
            raise ClientGone() from exc

    def _stream_normal(self, content: str) -> None:
        self._start_sse()
        self._send_sse({"choices": [{"delta": {"content": content}, "finish_reason": None}]})
        self._send_sse({"choices": [{"delta": {}, "finish_reason": "stop"}]})
        self._send_sse(
            {
                "choices": [],
                "usage": {"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8},
            }
        )
        try:
            self.wfile.write(b"data: [DONE]\n\n")
            self.wfile.flush()
        except OSError as exc:
            raise ClientGone() from exc

    def _send_nonstream(self, content: str) -> None:
        self._send_json(
            200,
            {
                "choices": [{"message": {"role": "assistant", "content": content}, "finish_reason": "stop"}],
                "usage": {"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8},
            },
        )


def main() -> int:
    parser = argparse.ArgumentParser(description="Stage 10.1B AI Local-Stub")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, required=True)
    parser.add_argument("--control-token-file", required=True)
    args = parser.parse_args()

    if args.host not in ("127.0.0.1", "::1"):
        print(f"refusing non-loopback host: {args.host}", file=sys.stderr)
        return 2
    if args.port <= 0 or args.port > 65535:
        print("invalid port", file=sys.stderr)
        return 2
    token = read_control_token(args.control_token_file)
    state = StubState(token)
    StubHandler.state = state
    server = StubHTTPServer((args.host, args.port), StubHandler)
    server.state = state

    def shutdown_handler(signum: int, _frame: Any) -> None:
        state.stop_event.set()
        threading.Thread(target=server.shutdown, daemon=True).start()

    signal.signal(signal.SIGTERM, shutdown_handler)
    signal.signal(signal.SIGINT, shutdown_handler)
    log_line(f"listening host={args.host} port={args.port} pid={os.getpid()} role={os.environ.get('WB_E2E_ROLE', '')}")
    try:
        server.serve_forever(poll_interval=0.1)
    finally:
        server.server_close()
        log_line("stopped")
    return 0


if __name__ == "__main__":
    sys.exit(main())
