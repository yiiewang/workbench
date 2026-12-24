#!/usr/bin/env python3
"""Stage 10.1B AI Local-Stub 设计与 Harness preflight 单元自检（stdlib unittest）。"""

from __future__ import annotations

import http.client
import json
import os
import tempfile
import threading
import unittest
from pathlib import Path
import ai_stub
import e2e_harness as harness


class PreflightAIConfigTest(unittest.TestCase):
    def _write_config(self, ai_mode: str, stub_port: int | None) -> str:
        fd, path = tempfile.mkstemp(prefix="wb-ai-cfg-", suffix=".yaml")
        os.close(fd)
        raw = harness.render_config(
            "/tmp/run",
            "/tmp/run/data/test.db",
            18080,
            "run-1",
            "n" * 64,
            "setup",
            1,
            2,
            3,
            4,
            ai_mode=ai_mode,
            stub_port=stub_port,
        )[1]
        Path(path).write_bytes(raw)
        os.chmod(path, 0o600)
        self.addCleanup(lambda: Path(path).unlink(missing_ok=True))
        return path

    def test_off_preflight(self) -> None:
        path = self._write_config("off", None)
        info = harness.preflight_ai_config(path, "off", None, 18080)
        self.assertEqual(info["aiMode"], "off")
        self.assertEqual(info["gateways"], 0)

    def test_local_stub_preflight(self) -> None:
        path = self._write_config("local-stub", 19090)
        info = harness.preflight_ai_config(path, "local-stub", 19090, 18080)
        self.assertEqual(info["aiMode"], "local-stub")
        self.assertEqual(info["stubPort"], 19090)

    def test_local_stub_rejects_port_reuse(self) -> None:
        path = self._write_config("local-stub", 18080)
        with self.assertRaises(harness.HarnessError):
            harness.preflight_ai_config(path, "local-stub", 18080, 18080)

    def test_preflight_rejects_external_or_env_config(self) -> None:
        path = self._write_config("local-stub", 19090)
        text = Path(path).read_text(encoding="utf-8")
        Path(path).write_text(text.replace("http://127.0.0.1:19090/v1", "https://api.openai.com/v1"), encoding="utf-8")
        with self.assertRaises(harness.HarnessError):
            harness.preflight_ai_config(path, "local-stub", 19090, 18080)
        Path(path).write_text(text + 'extra: "${AI_API_KEY}"\n', encoding="utf-8")
        with self.assertRaises(harness.HarnessError):
            harness.preflight_ai_config(path, "local-stub", 19090, 18080)


class StubScenarioValidationTest(unittest.TestCase):
    def setUp(self) -> None:
        self.state = ai_stub.StubState("0123456789abcdef0123456789abcdef")

    def test_valid_scenarios(self) -> None:
        self.assertEqual(self.state.set_scenario({"mode": "normal"})["queued"], 1)
        self.assertEqual(self.state.set_scenario({"mode": "error", "status": 500, "count": 2})["queued"], 3)
        self.assertEqual(self.state.set_scenario({"mode": "timeout", "delay_ms": 4500})["queued"], 4)
        self.assertEqual(self.state.set_scenario({"mode": "slow", "delay_ms": 300, "count": 2})["queued"], 6)

    def test_invalid_scenarios_rejected(self) -> None:
        for payload in (
            {"mode": "unknown"},
            {"mode": "normal", "count": 0},
            {"mode": "normal", "count": 101},
            {"mode": "normal", "content": 123},
            {"mode": "error", "status": 302},
            {"mode": "error", "status": 200},
            {"mode": "timeout", "delay_ms": -1},
            {"mode": "timeout", "delay_ms": 30001},
        ):
            with self.subTest(payload=payload):
                with self.assertRaises(ValueError):
                    self.state.set_scenario(payload)

    def test_control_token_configured(self) -> None:
        # 验证控制 token 文件读取后与注入 StubState 的值一致，而非仅检查构造参数字符串长度（DEL-013 F-03）。
        fd, path = tempfile.mkstemp(prefix="wb-stub-token-", suffix=".txt")
        os.close(fd)
        self.addCleanup(lambda: Path(path).unlink(missing_ok=True))
        Path(path).write_text(self.state.control_token + "\n", encoding="utf-8")
        self.assertEqual(ai_stub.read_control_token(path), self.state.control_token)


class StubControlTokenFileTest(unittest.TestCase):
    # 验证控制 token 文件长度与缺失校验：短文件与缺失文件必须显式失败而非静默接受（DEL-013 F-03）。
    def test_control_token_file_too_short_rejected(self) -> None:
        fd, path = tempfile.mkstemp(prefix="wb-stub-token-", suffix=".txt")
        os.close(fd)
        self.addCleanup(lambda: Path(path).unlink(missing_ok=True))
        Path(path).write_text("too-short", encoding="utf-8")
        with self.assertRaises(SystemExit):
            ai_stub.read_control_token(path)

    def test_control_token_file_missing_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            missing = Path(tmp) / "missing-token.txt"
            with self.assertRaises(FileNotFoundError):
                ai_stub.read_control_token(str(missing))


class StubControlPlaneAuthTest(unittest.TestCase):
    # 验证控制面 HTTP 鉴权：缺失/错误 X-Stub-Control 对 state 与 scenario 均返回 403，
    # 正确 token 返回 200；防止控制面鉴权回归（DEL-013 F-03）。
    def setUp(self) -> None:
        self.state = ai_stub.StubState("0123456789abcdef0123456789abcdef")
        self.prev_handler_state = ai_stub.StubHandler.state
        ai_stub.StubHandler.state = self.state
        self.addCleanup(lambda: setattr(ai_stub.StubHandler, "state", self.prev_handler_state))
        self.server = ai_stub.StubHTTPServer(("127.0.0.1", 0), ai_stub.StubHandler)
        self.port = self.server.server_address[1]
        self.thread = threading.Thread(target=self.server.serve_forever, kwargs={"poll_interval": 0.01}, daemon=True)
        self.thread.start()
        self.addCleanup(self._stop_server)

    def _stop_server(self) -> None:
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(timeout=5)

    def _request(self, method: str, path: str, headers: dict[str, str] | None = None, body: str | None = None) -> tuple[int, bytes]:
        conn = http.client.HTTPConnection("127.0.0.1", self.port, timeout=5)
        try:
            conn.request(method, path, body=body, headers=headers or {})
            resp = conn.getresponse()
            return resp.status, resp.read()
        finally:
            conn.close()

    def test_control_plane_rejects_missing_and_wrong_token(self) -> None:
        token = self.state.control_token
        for method, path, body in (
            ("GET", "/__stub/state", None),
            ("POST", "/__stub/scenario", '{"mode":"normal"}'),
        ):
            for headers in ({}, {ai_stub.CONTROL_HEADER: "wrong-token-0123456789abcdef"}):
                with self.subTest(method=method, path=path, headers=headers):
                    status, _data = self._request(method, path, headers=headers, body=body)
                    self.assertEqual(status, 403)

        status, data = self._request("GET", "/__stub/state", headers={ai_stub.CONTROL_HEADER: token})
        self.assertEqual(status, 200)
        self.assertIn("totalRequests", json.loads(data.decode("utf-8")))

        status, data = self._request(
            "POST",
            "/__stub/scenario",
            headers={ai_stub.CONTROL_HEADER: token, "Content-Type": "application/json"},
            body='{"mode":"normal"}',
        )
        self.assertEqual(status, 200)
        self.assertGreaterEqual(json.loads(data.decode("utf-8"))["queued"], 1)


if __name__ == "__main__":
    unittest.main()
