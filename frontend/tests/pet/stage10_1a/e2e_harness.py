#!/usr/bin/env python3
"""Stage 10.1A-2 Phase 1 Harness 核心切片（Mode B / Phase R 只读骨架）。

范围（本切片）：
- 隔离环境基础检查（Linux /proc、最外层 PID namespace、无 hidepid）
- dirfd + O_EXCL/O_NOFOLLOW 创建 runRoot/data/test.db 并记录 dev+ino
- 生成 0600 临时 config（含 server.e2e 身份字段）并计算原始字节 SHA-256
- 启动真实 Go 后端（HOME/XDG 隔离、WB_E2E_RUN_ID/ROLE），等待只读就绪
- 独立验证：/proc socket↔PID 全持有者、进程身份、DB/WAL/SHM/边车锁 fd 精确集合
- 只读探针：/api/__e2e/identity v2、/api/__e2e/routes、/api/__e2e/route-probe
- Phase I 初始化/登录/API；Chrome CDP 真实登录页 UI 登录（真实 token，无 fetch mock）
- 成功清理 runRoot；失败保留现场（尚未实现完整取消状态机与 Vite/AI stub）

除 Chrome CDP 登录路径复用既有第三方 `websockets` 包（缺失时显式抛出 `unsupported_dependency`）外，
仅使用 Python 标准库；不自动安装依赖。
"""

from __future__ import annotations

import argparse
import hashlib
import http.client
import json
import os
import re
import secrets
import shutil
import signal
import socket
import stat
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

PASS = "PASS"
FAIL = "FAIL"
UNSUPPORTED = "UNSUPPORTED"


class HarnessError(RuntimeError):
    def __init__(self, code: str, message: str):
        super().__init__(f"{code}: {message}")
        self.code = code
        self.message = message


_TERMINAL_STATES = {"DESTROYED", "CLEANUP_FAILED"}
ABORT_ERROR_CODES = {
    "aborted",
    "outcome_unknown",
    "identity_unavailable",
    "identity_mismatch",
    "identity_guard_invalid",
    "identity_field_mismatch",
    "identity_nonce_guard_failed",
    "identity_nonce_leak",
    "process_identity_failed",
    "socket_ownership_failed",
    "db_fd_identity_failed",
    "route_probe_failed",
    "route_probe_nonce_leak",
    "vite_config_changed",
    "vite_guard_violation",
    "vite_guard_unavailable",
    "vite_watcher_unreliable",
    "vite_dependency_unresolved",
    "vite_env_leak",
    "vite_identity_failed",
    "vite_child_unexpected",
    "proxy_identity_mismatch",
    "proxy_route_mismatch",
    "chrome_cdp_ownership_failed",
    "chrome_login_ui_failed",
    "local_stub_redaction_failed",
}
_RUN_STATE: "RunState | None" = None


class RunState:
    """统一取消/abort 状态机（RUNNING -> ABORT_REQUESTED -> ABORTED -> CLEANUP -> DESTROYED/CLEANUP_FAILED）。"""

    RUNNING = "RUNNING"
    ABORT_REQUESTED = "ABORT_REQUESTED"
    ABORTED = "ABORTED"
    CLEANUP = "CLEANUP"
    DESTROYED = "DESTROYED"
    CLEANUP_FAILED = "CLEANUP_FAILED"

    def __init__(self) -> None:
        self._lock = threading.Lock()
        self.epoch = 0
        self.state = self.RUNNING
        self.history = [self.RUNNING]
        self.abort_reason: str | None = None
        self.outcome_unknown: list[dict] = []
        self.pending_writes: list[dict] = []
        self.connections: set[http.client.HTTPConnection] = set()
        self.cleanup_started = False
        self.members: list[dict] = []

    def _enter_unlocked(self, new_state: str) -> bool:
        if self.state in _TERMINAL_STATES:
            return False
        if self.state == new_state:
            return True
        allowed = {
            self.RUNNING: {self.ABORT_REQUESTED, self.CLEANUP},
            self.ABORT_REQUESTED: {self.ABORTED, self.CLEANUP},
            self.ABORTED: {self.CLEANUP},
            self.CLEANUP: {self.DESTROYED, self.CLEANUP_FAILED},
        }
        if new_state not in allowed.get(self.state, set()):
            raise HarnessError("invalid_state_transition", f"{self.state} -> {new_state}")
        self.state = new_state
        self.history.append(new_state)
        return True

    def is_aborted(self) -> bool:
        with self._lock:
            return self.state in {self.ABORT_REQUESTED, self.ABORTED, self.CLEANUP, self.CLEANUP_FAILED, self.DESTROYED} or bool(self.outcome_unknown)

    def current_epoch(self) -> int:
        with self._lock:
            return self.epoch

    def begin_write(self, method: str, path: str) -> dict:
        with self._lock:
            if self.state != self.RUNNING:
                raise HarnessError("aborted", f"refuse write {method} {path} in state {self.state}")
            token = {"epoch": self.epoch, "method": method, "path": path, "inflight": True, "outcome": None}
            self.pending_writes.append(token)
            return token

    def ensure_send_allowed(self, token: dict) -> None:
        with self._lock:
            if self.state != self.RUNNING or token["epoch"] != self.epoch:
                token["inflight"] = False
                token["outcome"] = "NOT_SENT"
                raise HarnessError("aborted", f"write cancelled before send: {token['method']} {token['path']}")

    def _mark_unknown_unlocked(self, token: dict, detail: str) -> None:
        token["inflight"] = False
        token["outcome"] = "OUTCOME_UNKNOWN"
        token["detail"] = detail[:200]
        entry = {"method": token["method"], "path": token["path"], "epoch": token["epoch"], "detail": token["detail"]}
        if not any(
            e["method"] == entry["method"] and e["path"] == entry["path"] and e["epoch"] == entry["epoch"]
            for e in self.outcome_unknown
        ):
            self.outcome_unknown.append(entry)

    def finish_write(self, token: dict, status: int) -> None:
        with self._lock:
            token["inflight"] = False
            token["status"] = status
            if token["epoch"] != self.epoch:
                self._mark_unknown_unlocked(token, "epoch changed before response trusted")

    def fail_write(self, token: dict, detail: str) -> None:
        with self._lock:
            self._mark_unknown_unlocked(token, detail)

    def register_connection(self, conn: http.client.HTTPConnection) -> None:
        with self._lock:
            self.connections.add(conn)

    def unregister_connection(self, conn: http.client.HTTPConnection) -> None:
        with self._lock:
            self.connections.discard(conn)

    def interrupt_connections(self) -> None:
        with self._lock:
            conns = list(self.connections)
        for conn in conns:
            try:
                if conn.sock is not None:
                    conn.sock.shutdown(socket.SHUT_RDWR)
            except OSError:
                pass
            try:
                conn.close()
            except Exception:  # noqa: BLE001
                pass

    def abort(self, reason: str) -> None:
        with self._lock:
            if self.state in _TERMINAL_STATES or self.state == self.CLEANUP:
                return
            if self.state == self.RUNNING:
                self._enter_unlocked(self.ABORT_REQUESTED)
            if self.state == self.ABORT_REQUESTED:
                self.epoch += 1
                if self.abort_reason is None:
                    self.abort_reason = reason
                for token in self.pending_writes:
                    if token["inflight"]:
                        self._mark_unknown_unlocked(token, f"abort: {reason}")
                self._enter_unlocked(self.ABORTED)
        self.interrupt_connections()

    def enter_cleanup(self) -> None:
        with self._lock:
            if self.state in _TERMINAL_STATES:
                return
            if self.state == self.ABORT_REQUESTED:
                self._enter_unlocked(self.ABORTED)
            self.cleanup_started = True
            if self.state != self.CLEANUP:
                self._enter_unlocked(self.CLEANUP)

    def finish_cleanup(self, ok: bool) -> None:
        with self._lock:
            if self.state != self.CLEANUP:
                return
            self._enter_unlocked(self.DESTROYED if ok else self.CLEANUP_FAILED)

    def add_member(self, entry: dict) -> None:
        with self._lock:
            self.members.append(entry)

    def snapshot(self) -> dict:
        with self._lock:
            return {
                "state": self.state,
                "epoch": self.epoch,
                "statesVisited": list(self.history),
                "abortReason": self.abort_reason,
                "outcomeUnknown": list(self.outcome_unknown),
                "cleanupStarted": self.cleanup_started,
            }


def write_pids_json(run_root: str, members: list[dict]) -> None:
    path = os.path.join(run_root, "pids.json")
    tmp = path + ".tmp"
    data = json.dumps({"schemaVersion": 1, "members": members}, ensure_ascii=False, indent=2).encode("utf-8")
    fd = os.open(tmp, os.O_CREAT | os.O_WRONLY | os.O_TRUNC | os.O_NOFOLLOW, 0o600)
    try:
        os.fchmod(fd, 0o600)
        os.write(fd, data)
    finally:
        os.close(fd)
    os.replace(tmp, path)


def record_member(
    run_root: str,
    run_id: str,
    role: str,
    pid: int,
    starttime: int,
    port: int | None = None,
    config_path: str | None = None,
) -> dict:
    try:
        exe = os.readlink(f"/proc/{pid}/exe")
    except OSError:
        exe = ""
    try:
        cmd = proc_cmdline(pid)
    except OSError:
        cmd = []
    entry = {
        "role": role,
        "pid": pid,
        "pgid": os.getpgid(pid) if os.path.exists(f"/proc/{pid}") else None,
        "starttime": starttime,
        "uid": os.stat(f"/proc/{pid}").st_uid if os.path.exists(f"/proc/{pid}") else os.getuid(),
        "exe": exe,
        "cmdlineSha256": hashlib.sha256(("\0".join(cmd)).encode("utf-8")).hexdigest(),
        "port": port,
        "configPath": config_path,
        "runId": run_id,
    }
    if _RUN_STATE is not None:
        _RUN_STATE.add_member(entry)
        write_pids_json(run_root, _RUN_STATE.members)
    return entry


def check_result(checks: list[dict], name: str, fn):
    try:
        detail = fn()
        checks.append({"name": name, "status": PASS, "detail": detail})
        return detail
    except HarnessError as e:
        status = UNSUPPORTED if e.code.startswith("unsupported") else FAIL
        checks.append({"name": name, "status": status, "detail": f"{e.code}: {e.message}"})
        raise
    except Exception as e:  # noqa: BLE001
        checks.append({"name": name, "status": FAIL, "detail": f"{type(e).__name__}: {e}"})
        raise HarnessError("unexpected_error", str(e)) from e


def check_environment() -> dict:
    if not sys.platform.startswith("linux"):
        raise HarnessError("unsupported_platform", f"requires linux /proc, got {sys.platform}")
    if not os.path.isdir("/proc"):
        raise HarnessError("unsupported_platform", "/proc not available")
    self_ns = os.stat("/proc/self/ns/pid").st_ino
    pid1_ns = os.stat("/proc/1/ns/pid").st_ino
    if self_ns != pid1_ns and os.getpid() != 1:
        raise HarnessError("unsupported_pid_namespace", "harness is not in outermost PID namespace")
    with open("/proc/mounts", "r", encoding="utf-8") as f:
        for line in f:
            parts = line.split()
            if len(parts) >= 4 and parts[1] == "/proc":
                for opt in parts[3].split(","):
                    if opt.startswith("hidepid=") and opt.split("=", 1)[1] not in ("0", ""):
                        raise HarnessError("unsupported_hidepid", f"/proc mount option {opt}")
    return {"pid_namespace": self_ns, "uid": os.getuid()}


def create_run_root(parent: str | None = None) -> tuple[str, int]:
    base = parent or "/tmp"
    run_root = os.path.join(base, f"wb-e2e-{secrets.token_hex(8)}")
    os.mkdir(run_root, 0o700)
    root_fd = os.open(run_root, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    os.fchmod(root_fd, 0o700)
    return run_root, root_fd


def create_fresh_db(data_dir: str, db_fd_dir: int) -> tuple[str, int, int, int, int]:
    os.mkdir(data_dir, 0o700, dir_fd=db_fd_dir)
    os.fchmod(db_fd_dir, 0o700)
    data_fd = os.open(data_dir, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        db_name = "test.db"
        fd = os.open(
            db_name,
            os.O_CREAT | os.O_EXCL | os.O_RDWR | os.O_NOFOLLOW,
            0o600,
            dir_fd=data_fd,
        )
        try:
            st = os.fstat(fd)
            if st.st_size != 0:
                raise HarnessError("preflight_failed", "fresh db must be zero size")
            if stat.S_IMODE(st.st_mode) != 0o600:
                raise HarnessError("preflight_failed", f"db mode {oct(stat.S_IMODE(st.st_mode))}")
            db_path = os.path.join(data_dir, db_name)
            dst = os.stat(data_dir, dir_fd=db_fd_dir, follow_symlinks=False)
            for suffix in ("-wal", "-shm", "-journal"):
                try:
                    os.stat(db_path + suffix, follow_symlinks=False)
                    raise HarnessError("preflight_failed", f"unexpected preexisting {suffix}")
                except FileNotFoundError:
                    pass
            return db_path, st.st_dev, st.st_ino, dst.st_dev, dst.st_ino
        finally:
            os.close(fd)
    finally:
        os.close(data_fd)


def allocate_loopback_port() -> int:
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    try:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]
    finally:
        s.close()


def render_config(
    run_root: str,
    db_path: str,
    port: int,
    run_id: str,
    nonce: str,
    setup_token: str,
    dev: int,
    ino: int,
    dir_dev: int,
    dir_ino: int,
    ai_mode: str = "off",
    stub_port: int | None = None,
) -> tuple[str, bytes]:
    if ai_mode == "local-stub":
        if not stub_port:
            raise HarnessError("preflight_failed", "local-stub mode requires stub_port")
        ai_block = f'''ai:
  chat:
    default: local-stub
    tools: false
    thinking: false
    memory_extract: false
    gateways:
      - id: local-stub
        name: "Local Stub"
        base_url: "http://127.0.0.1:{stub_port}/v1"
        api_key: "e2e-local-key"
        model: "local-stub-model"
  embedding:
    base_url: ""
    model: ""
  mcp:
    servers: []
  code:
    enabled: false
'''
    elif ai_mode == "off":
        ai_block = '''ai:
  chat:
    default: local-disabled
    tools: false
    thinking: false
    memory_extract: false
    gateways: []
  embedding:
    base_url: ""
    model: ""
  mcp:
    servers: []
  code:
    enabled: false
'''
    else:
        raise HarnessError("preflight_failed", f"unsupported ai_mode: {ai_mode}")
    cfg = f'''site_url: "http://127.0.0.1:{port}"
server:
  host: "127.0.0.1"
  port: {port}
  static_dir: "{run_root}/static"
  allow_symlink: false
  process_data:
    keep_runs: 1
    max_age_days: 1
  e2e:
    enabled: true
    run_id: "{run_id}"
    instance_nonce: "{nonce}"
    init_guard: true
    expected_db_dev: {dev}
    expected_db_ino: {ino}
    expected_db_dir_dev: {dir_dev}
    expected_db_dir_ino: {dir_ino}
database:
  path: "{db_path}"
logging:
  dir: "{run_root}/logs"
  level: info
auth:
  token_expiry_days: 1
  admin_setup_token: "{setup_token}"
schedule:
  enabled: false
notify:
  email:
    enabled: false
{ai_block}routes:
  "/jobs": "__spa__"
  "/inbox": "__spa__"
  "/runs/*": "__spa__"
  "/todo": "__spa__"
  "/audit": "__spa__"
  "/m": "__spa__"
  "/m/files": "__spa__"
  "/m/file": "__spa__"
  "/m/ai": "__spa__"
  "/m/todo": "__spa__"
  "/m/inbox": "__spa__"
  "/m/profile": "__spa__"
  "/shares": "__spa__"
  "/login": "__spa__"
  "/file": "__spa__"
  "/admin": "__spa__"
  "/index": "__listdir__"
  "/todo.html": "Todo Board"
'''
    raw = cfg.encode("utf-8")
    return cfg, raw


def write_config_exclusive(run_root: str, root_fd: int, raw: bytes) -> str:
    cfg_path = os.path.join(run_root, "config.yaml")
    fd = os.open(
        "config.yaml",
        os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW,
        0o600,
        dir_fd=root_fd,
    )
    try:
        os.fchmod(fd, 0o600)
        os.write(fd, raw)
    finally:
        os.close(fd)
    return cfg_path


def preflight_config_fields(path: str, expected: dict) -> dict:
    st = os.lstat(path)
    if not stat.S_ISREG(st.st_mode) or stat.S_IMODE(st.st_mode) != 0o600:
        raise HarnessError("preflight_failed", "config must be regular 0600")
    raw = Path(path).read_bytes()
    text = raw.decode("utf-8")
    for key, want in expected.items():
        if f"{key}: {want}" not in text and f'{key}: "{want}"' not in text:
            raise HarnessError("preflight_failed", f"config field {key} missing/mismatch")
    return {"sha256": hashlib.sha256(raw).hexdigest(), "raw_len": len(raw)}


def preflight_ai_config(path: str, ai_mode: str, stub_port: int | None, backend_port: int) -> dict:
    text = Path(path).read_text(encoding="utf-8")
    forbidden = ("${AI_", "${OPENAI", "${EXA", "${TVLY", "${SMTP", "${EMAIL_PASS", "https://")
    for token in forbidden:
        if token in text:
            raise HarnessError("preflight_failed", f"forbidden config content: {token}")
    if ai_mode == "off":
        if "gateways: []" not in text:
            raise HarnessError("preflight_failed", "off mode must set gateways: []")
        if "local-stub" in text or "e2e-local-key" in text:
            raise HarnessError("preflight_failed", "off mode contains stub gateway")
        return {"aiMode": "off", "gateways": 0}
    if ai_mode != "local-stub":
        raise HarnessError("preflight_failed", f"unsupported ai_mode: {ai_mode}")
    if not stub_port:
        raise HarnessError("preflight_failed", "stub_port missing")
    if stub_port == backend_port:
        raise HarnessError("preflight_failed", "stub_port must differ from backend port")
    required = [
        "default: local-stub",
        'base_url: "http://127.0.0.1:%d/v1"' % stub_port,
        'api_key: "e2e-local-key"',
        "model: \"local-stub-model\"",
        "    servers: []",
        "    enabled: false",
        '    base_url: ""',
    ]
    for token in required:
        if token not in text:
            raise HarnessError("preflight_failed", f"local-stub config missing: {token!r}")
    if text.count("base_url: \"http") != 1:
        raise HarnessError("preflight_failed", "local-stub config must have exactly one http base_url")
    allowed_http = {f"http://127.0.0.1:{stub_port}/v1", f"http://127.0.0.1:{backend_port}"}
    for line in text.splitlines():
        if "http://" in line or "https://" in line:
            ok = any(url in line for url in allowed_http)
            if not ok:
                raise HarnessError("preflight_failed", f"unexpected URL in config: {line.strip()}")
    return {"aiMode": "local-stub", "stubPort": stub_port, "gateway": "local-stub"}


def read_proc_stat_starttime(pid: int) -> int:
    data = Path(f"/proc/{pid}/stat").read_text(encoding="utf-8", errors="replace")
    end = data.rfind(")")
    fields = data[end + 2 :].split()
    # fields[0] = field 3 (state); starttime = field 22 -> index 19
    return int(fields[19])


def proc_cmdline(pid: int) -> list[str]:
    raw = Path(f"/proc/{pid}/cmdline").read_bytes()
    return [p.decode("utf-8", "replace") for p in raw.split(b"\0") if p]


def proc_environ(pid: int) -> dict[str, str]:
    raw = Path(f"/proc/{pid}/environ").read_bytes()
    env = {}
    for item in raw.split(b"\0"):
        if b"=" in item:
            k, v = item.split(b"=", 1)
            env[k.decode("utf-8", "replace")] = v.decode("utf-8", "replace")
    return env


def proc_pid_identity(pid: int, run_root: str, run_id: str, role: str, config_path: str) -> dict:
    try:
        st = os.stat(f"/proc/{pid}")
    except FileNotFoundError as e:
        raise HarnessError("process_identity_failed", f"pid {pid} missing") from e
    if st.st_uid != os.getuid():
        raise HarnessError("process_identity_failed", "uid mismatch")
    starttime = read_proc_stat_starttime(pid)
    cmd = proc_cmdline(pid)
    if config_path not in cmd:
        raise HarnessError("process_identity_failed", "cmdline missing -config path")
    cwd = os.readlink(f"/proc/{pid}/cwd")
    if os.path.realpath(cwd) != os.path.realpath(run_root):
        raise HarnessError("process_identity_failed", f"cwd mismatch: {cwd}")
    env = proc_environ(pid)
    if env.get("WB_E2E_RUN_ID") != run_id or env.get("WB_E2E_ROLE") != role:
        raise HarnessError("process_identity_failed", "WB_E2E_RUN_ID/ROLE mismatch")
    return {
        "pid": pid,
        "starttime": starttime,
        "cmdline": cmd,
        "cwd": cwd,
        "uid": st.st_uid,
    }


def parse_listen_inodes(port: int) -> set[str]:
    inodes: set[str] = set()
    for path, addr_hex in (("/proc/net/tcp", f"0100007F:{port:04X}"), ("/proc/net/tcp6", None)):
        try:
            lines = Path(path).read_text(encoding="utf-8").splitlines()
        except FileNotFoundError:
            continue
        for line in lines[1:]:
            parts = line.split()
            if len(parts) < 10:
                continue
            local, state, inode = parts[1], parts[3], parts[9]
            if state != "0A":  # LISTEN
                continue
            if local == addr_hex:
                inodes.add(inode)
            elif addr_hex is None and local.endswith(f":{port:04X}"):
                inodes.add(inode)
    return inodes


def socket_holders(inode: str) -> set[int]:
    holders: set[int] = set()
    target = f"socket:[{inode}]"
    for entry in os.listdir("/proc"):
        if not entry.isdigit():
            continue
        pid = int(entry)
        fd_dir = f"/proc/{pid}/fd"
        try:
            fds = os.listdir(fd_dir)
        except (FileNotFoundError, ProcessLookupError):
            continue
        except PermissionError:
            continue
        for fd in fds:
            try:
                link = os.readlink(os.path.join(fd_dir, fd))
            except (FileNotFoundError, ProcessLookupError, PermissionError):
                continue
            if link == target:
                holders.add(pid)
    return holders


def verify_socket_ownership(port: int, expected_pid: int) -> dict:
    inodes = parse_listen_inodes(port)
    if len(inodes) != 1:
        raise HarnessError("socket_ownership_ambiguous", f"expected 1 LISTEN inode, got {inodes}")
    inode = next(iter(inodes))
    holders = socket_holders(inode)
    if holders != {expected_pid}:
        raise HarnessError("socket_ownership_shared", f"holders={holders}, want {{{expected_pid}}}")
    return {"inode": inode, "holders": sorted(holders)}


def fd_identity_summary(pid: int) -> list[tuple[str, int, int, int]]:
    out = []
    for fd in os.listdir(f"/proc/{pid}/fd"):
        try:
            link = os.readlink(f"/proc/{pid}/fd/{fd}")
            st = os.stat(link)
        except (FileNotFoundError, ProcessLookupError, PermissionError):
            continue
        out.append((fd, st.st_dev, st.st_ino, stat.S_IFMT(st.st_mode)))
    return out


def verify_db_fd_identity(pid: int, db_path: str, db_dev: int, db_ino: int) -> dict:
    data_dir = os.path.dirname(db_path)
    lock_path = os.path.join(data_dir, "e2e-open.lock")
    expected = {"main": (db_dev, db_ino)}
    for name, suffix in (("wal", "-wal"), ("shm", "-shm")):
        st = os.stat(db_path + suffix)
        if stat.S_IMODE(st.st_mode) != 0o600 or st.st_nlink != 1:
            raise HarnessError("db_wal_identity_mismatch", f"{suffix} mode/nlink invalid")
        expected[name] = (st.st_dev, st.st_ino)
    lock_st = os.stat(lock_path)
    if stat.S_IMODE(lock_st.st_mode) != 0o600 or (lock_st.st_dev, lock_st.st_ino) == (db_dev, db_ino):
        raise HarnessError("db_lock_identity_invalid", "sidecar lock invalid")
    expected["lock"] = (lock_st.st_dev, lock_st.st_ino)

    fds = fd_identity_summary(pid)
    counts = {name: 0 for name in expected}
    for _fd, dev, ino, _mode in fds:
        for name, pair in expected.items():
            if (dev, ino) == pair:
                counts[name] += 1
    if counts["main"] != 1 or counts["wal"] != 1 or counts["shm"] != 1 or counts["lock"] != 1:
        raise HarnessError("db_fd_identity_mismatch", f"fd counts={counts}")
    return {"fd_counts": counts, "lock_ino": lock_st.st_ino}


def _http_do(
    method: str,
    url: str,
    headers: dict | None = None,
    body: bytes | None = None,
    timeout: float = 5.0,
    write: bool = False,
) -> tuple[int, bytes, dict]:
    st = _RUN_STATE
    parsed = urllib.parse.urlparse(url)
    path_qs = parsed.path + (("?" + parsed.query) if parsed.query else "")
    token = None
    if st is not None:
        if write:
            token = st.begin_write(method, parsed.path)
            st.ensure_send_allowed(token)
        elif st.state != RunState.RUNNING:
            raise HarnessError("aborted", f"refuse {method} {parsed.path} in state {st.state}")
    conn = http.client.HTTPConnection(parsed.hostname or "127.0.0.1", parsed.port, timeout=timeout)
    if st is not None:
        st.register_connection(conn)
    try:
        conn.request(method, path_qs, body=body, headers=headers or {})
        resp = conn.getresponse()
        status = resp.status
        data = resp.read()
        resp_headers = dict(resp.getheaders())
    except HarnessError:
        if token is not None and st is not None:
            st.fail_write(token, "aborted_before_response")
        raise
    except Exception as exc:  # noqa: BLE001
        if token is not None and st is not None:
            st.fail_write(token, f"{type(exc).__name__}: {exc}")
            st.abort(f"outcome_unknown: {method} {parsed.path}")
            raise HarnessError("outcome_unknown", f"{method} {parsed.path}: {type(exc).__name__}: {exc}") from exc
        if st is not None and st.is_aborted():
            raise HarnessError("aborted", f"aborted during {method} {parsed.path}: {type(exc).__name__}: {exc}") from exc
        raise HarnessError("http_failed", f"{method} {parsed.path}: {type(exc).__name__}: {exc}") from exc
    finally:
        if st is not None:
            st.unregister_connection(conn)
        try:
            conn.close()
        except Exception:  # noqa: BLE001
            pass
    if token is not None and st is not None:
        st.finish_write(token, status)
    return status, data, resp_headers


def http_get(url: str, nonce: str) -> tuple[int, bytes, dict]:
    headers = {"X-E2E-Nonce": nonce} if nonce else {}
    return _http_do("GET", url, headers=headers)


def verify_identity(port: int, nonce: str, expected: dict, expected_state: str = "OPEN") -> dict:
    base = f"http://127.0.0.1:{port}"
    status, body, _hdr = http_get(base + "/api/__e2e/identity", nonce)
    if status != 200:
        raise HarnessError("identity_unavailable", f"status={status}")
    if nonce.encode() in body:
        raise HarnessError("identity_nonce_leak", "response contains nonce")
    data = json.loads(body)
    required = {
        "identityProtocolVersion",
        "service",
        "runId",
        "pid",
        "listenAddress",
        "configSha256",
        "dbPathHash",
        "startedAt",
        "initGuardProtocolVersion",
        "initGuardEnabled",
        "initEndpointState",
        "initStatePersisted",
    }
    if set(data.keys()) != required:
        raise HarnessError("identity_field_mismatch", f"keys={sorted(data.keys())}")
    if data["identityProtocolVersion"] != 2 or data["service"] != "workbench-e2e-identity":
        raise HarnessError("identity_mismatch", f"protocol/service={data}")
    checks = {
        "runId": expected["run_id"],
        "pid": expected["pid"],
        "listenAddress": expected["listen_address"],
        "configSha256": expected["config_sha256"],
        "dbPathHash": expected["db_path_hash"],
    }
    for k, want in checks.items():
        if data.get(k) != want:
            raise HarnessError("identity_mismatch", f"{k}={data.get(k)!r} want {want!r}")
    if data["initGuardProtocolVersion"] != 1 or data["initGuardEnabled"] is not True:
        raise HarnessError("identity_guard_invalid", str(data))
    if data["initEndpointState"] != expected_state or data["initStatePersisted"] is not True:
        raise HarnessError(
            "identity_guard_invalid",
            f"state={data['initEndpointState']} persisted={data['initStatePersisted']} want state={expected_state}",
        )
    if not re.match(r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}", str(data["startedAt"])):
        raise HarnessError("identity_mismatch", f"startedAt={data['startedAt']}")
    # 错误 nonce 必须拒绝且不回显
    bad_status, bad_body, _ = http_get(base + "/api/__e2e/identity", "wrong-nonce")
    if bad_status not in (403, 404):
        raise HarnessError("identity_nonce_guard_failed", f"wrong nonce status={bad_status}")
    if nonce.encode() in bad_body:
        raise HarnessError("identity_nonce_leak", "wrong nonce response contains nonce")
    return data


def verify_route_probe(port: int, nonce: str) -> dict:
    base = f"http://127.0.0.1:{port}"
    status, body, _ = http_get(base + "/api/__e2e/routes", nonce)
    if status != 200:
        raise HarnessError("route_probe_failed", f"routes status={status}")
    if nonce.encode() in body:
        raise HarnessError("route_probe_nonce_leak", "routes response contains nonce")
    routes = json.loads(body)
    if len(routes.get("routeSetHash", "")) != 64 or not routes.get("routes"):
        raise HarnessError("route_probe_failed", "routes payload invalid")
    probe_url = base + "/api/__e2e/route-probe?" + urllib.parse.urlencode(
        {"method": "GET", "path": "/api/__e2e/identity"}
    )
    status, body, _ = http_get(probe_url, nonce)
    if status != 200:
        raise HarnessError("route_probe_failed", f"probe status={status}")
    if nonce.encode() in body:
        raise HarnessError("route_probe_nonce_leak", "probe response contains nonce")
    probe = json.loads(body)
    if probe.get("matchedPattern") != "/api/__e2e/identity" or not probe.get("routeID"):
        raise HarnessError("route_probe_failed", f"probe={probe}")
    return {"routeSetHash": routes["routeSetHash"], "routeID": probe["routeID"]}


def verify_service_readiness(port: int) -> dict:
    base = f"http://127.0.0.1:{port}"
    status, body, _ = http_get(base + "/", "")
    if status != 200:
        raise HarnessError("service_readiness_failed", f"GET / status={status}")
    if b'id="app"' not in body:
        raise HarnessError("service_readiness_failed", "GET / missing app root")
    status, body, _ = http_get(base + "/api/userinfo", "")
    if status != 401:
        raise HarnessError("service_readiness_failed", f"unauthenticated userinfo status={status}")
    data = json.loads(body)
    if data.get("code") != 40102:
        raise HarnessError("service_readiness_failed", f"unauthenticated userinfo code={data.get('code')}")
    return {"frontendEmbed": True, "unauthCode": data.get("code")}


def http_post_json(url: str, payload: dict, timeout: float = 5.0) -> tuple[int, bytes]:
    body = json.dumps(payload).encode("utf-8")
    status, data, _hdr = _http_do(
        "POST", url, headers={"Content-Type": "application/json"}, body=body, timeout=timeout, write=True
    )
    return status, data


def http_get_auth(url: str, token: str) -> tuple[int, bytes]:
    status, data, _hdr = _http_do("GET", url, headers={"Authorization": f"Bearer {token}"})
    return status, data


def decode_ok(body: bytes, context: str) -> dict:
    env = json.loads(body)
    if env.get("code") != 0:
        raise HarnessError("api_failed", f"{context}: code={env.get('code')} msg={env.get('msg')}")
    return env.get("data")


def pet_think_payload() -> dict:
    return {
        "context": {
            "version": 1,
            "character": {"id": "calico-cat", "label": "三花小猫", "personalityId": "calico-cat"},
            "state": {"behavior": "idle", "mood": "neutral", "emotion": "calm", "idleBucket": 2, "zone": "center"},
            "environment": {"timeOfDay": "morning", "pageVisible": True, "roam": True, "reducedMotion": False},
            "interaction": {"lastEvent": "click", "countBucket": 1},
        },
        "personality": {
            "id": "calico-cat",
            "name": "三花小猫",
            "summary": "安静、好奇、亲近人的 Q 版三花小猫；喜欢安静观察和轻量活动，不频繁打扰用户。",
            "traits": {"curiosity": 0.72, "energy": 0.45, "affection": 0.78, "calmness": 0.65},
        },
    }


def http_post_auth_raw(url: str, token: str, raw: bytes, timeout: float = 10.0) -> tuple[int, bytes, float]:
    t0 = time.monotonic()
    status, data, _hdr = _http_do(
        "POST",
        url,
        headers={"Content-Type": "application/json", "Authorization": f"Bearer {token}"},
        body=raw,
        timeout=timeout,
        write=True,
    )
    return status, data, time.monotonic() - t0


def http_post_auth_json(url: str, token: str, payload: dict, timeout: float = 10.0) -> tuple[int, bytes, float]:
    return http_post_auth_raw(url, token, json.dumps(payload).encode("utf-8"), timeout=timeout)


def verify_ai_off_boundary(port: int, token: str) -> dict:
    base = f"http://127.0.0.1:{port}"
    status, body, _elapsed = http_post_auth_json(base + "/api/pet/think", token, pet_think_payload())
    if status != 503:
        raise HarnessError("ai_off_boundary_failed", f"pet/think status={status} body={body[:200]!r}")
    data = json.loads(body)
    if data.get("code") != 50301:
        raise HarnessError("ai_off_boundary_failed", f"pet/think code={data.get('code')}")
    return {"status": status, "code": data.get("code")}


STUB_CONTROL_HEADER = "X-Stub-Control"


def stub_control_request(stub: dict, method: str, path: str, payload: dict | None = None) -> tuple[int, bytes]:
    control_token = Path(stub["control_token_file"]).read_text(encoding="utf-8").strip()
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    headers = {STUB_CONTROL_HEADER: control_token}
    if data is not None:
        headers["Content-Type"] = "application/json"
    status, body, _hdr = _http_do(
        method, f"http://127.0.0.1:{stub['port']}{path}", headers=headers, body=data, timeout=5.0, write=False
    )
    return status, body


def stub_state(stub: dict) -> dict:
    status, body = stub_control_request(stub, "GET", "/__stub/state")
    if status != 200:
        raise HarnessError("ai_stub_control_failed", f"state status={status}")
    return json.loads(body)


def stub_set_scenario(stub: dict, **scenario) -> dict:
    payload = {"mode": "normal"}
    payload.update(scenario)
    status, body = stub_control_request(stub, "POST", "/__stub/scenario", payload)
    if status != 200:
        raise HarnessError("ai_stub_control_failed", f"scenario status={status} body={body[:200]!r}")
    return json.loads(body)


def start_ai_stub(run_root: str, run_id: str, port: int) -> dict:
    source = Path(__file__).with_name("ai_stub.py")
    if not source.is_file():
        raise HarnessError("ai_stub_missing", f"stub script missing: {source}")
    script_copy = os.path.join(run_root, "ai-stub.py")
    shutil.copyfile(source, script_copy)
    os.chmod(script_copy, 0o600)
    token_path = os.path.join(run_root, "ai-stub.control")
    fd = os.open(token_path, os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW, 0o600)
    try:
        os.fchmod(fd, 0o600)
        os.write(fd, secrets.token_hex(32).encode("utf-8"))
    finally:
        os.close(fd)

    home_dir = os.path.join(run_root, "home-stub")
    for sub in ("", ".config", ".cache", "tmp"):
        path = os.path.join(home_dir, sub) if sub else home_dir
        os.makedirs(path, 0o700, exist_ok=True)
    log_path = os.path.join(run_root, "logs", "ai-stub.log")
    log_file = open(log_path, "wb")
    env = {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "HOME": home_dir,
        "XDG_CONFIG_HOME": os.path.join(home_dir, ".config"),
        "XDG_CACHE_HOME": os.path.join(home_dir, ".cache"),
        "TMPDIR": os.path.join(home_dir, "tmp"),
        "WB_E2E_RUN_ID": run_id,
        "WB_E2E_ROLE": "ai-stub",
        "WB_E2E_AI_MODE": "local-stub",
    }
    proc = subprocess.Popen(
        [
            sys.executable,
            script_copy,
            "--host",
            "127.0.0.1",
            "--port",
            str(port),
            "--control-token-file",
            token_path,
        ],
        cwd=run_root,
        env=env,
        stdout=log_file,
        stderr=subprocess.STDOUT,
        start_new_session=True,
    )
    log_file.close()
    try:
        starttime = read_proc_stat_starttime(proc.pid)
    except FileNotFoundError as exc:
        raise HarnessError("ai_stub_start_failed", "stub exited immediately") from exc
    try:
        deadline = time.monotonic() + 10
        health = None
        while time.monotonic() < deadline:
            if proc.poll() is not None:
                raise HarnessError("ai_stub_start_failed", f"stub exited with {proc.returncode}")
            try:
                status, body, _hdr = http_get(f"http://127.0.0.1:{port}/__stub/healthz", "")
                if status == 200:
                    health = json.loads(body)
                    if health.get("ok") is True and health.get("pid") == proc.pid and health.get("role") == "ai-stub":
                        break
            except Exception:  # noqa: BLE001
                pass
            time.sleep(0.05)
        else:
            raise HarnessError("ai_stub_start_failed", "stub healthz timeout")
        st = os.stat(f"/proc/{proc.pid}")
        if st.st_uid != os.getuid():
            raise HarnessError("ai_stub_identity_failed", "uid mismatch")
        cmd = proc_cmdline(proc.pid)
        if script_copy not in cmd:
            raise HarnessError("ai_stub_identity_failed", f"cmdline missing script: {cmd}")
        cwd = os.readlink(f"/proc/{proc.pid}/cwd")
        if os.path.realpath(cwd) != os.path.realpath(run_root):
            raise HarnessError("ai_stub_identity_failed", f"cwd mismatch: {cwd}")
        envp = proc_environ(proc.pid)
        if envp.get("WB_E2E_RUN_ID") != run_id or envp.get("WB_E2E_ROLE") != "ai-stub":
            raise HarnessError("ai_stub_identity_failed", "runId/role mismatch")
        sock = verify_socket_ownership(port, proc.pid)
    except Exception:
        try:
            cleanup_process_tree(proc.pid, starttime, run_id, "ai-stub")
        except Exception:  # noqa: BLE001
            pass
        try:
            proc.wait(timeout=2)
        except Exception:  # noqa: BLE001
            pass
        raise
    return {
        "pid": proc.pid,
        "proc": proc,
        "starttime": starttime,
        "port": port,
        "script": script_copy,
        "control_token_file": token_path,
        "log": log_path,
        "socket": sock,
    }


def verify_local_stub_flows(port: int, stub: dict, token: str, password: str) -> dict:
    base = f"http://127.0.0.1:{port}"
    payload = pet_think_payload()

    # 有效配置：/api/ai/status 只暴露 local-stub 网关
    status, body = http_get_auth(base + "/api/ai/status", token)
    if status != 200:
        raise HarnessError("ai_status_failed", f"status={status} body={body[:200]!r}")
    ai_status = decode_ok(body, "ai-status")
    gateways = ai_status.get("gateways") or []
    if ai_status.get("enabled") is not True or ai_status.get("default") != "local-stub" or len(gateways) != 1:
        raise HarnessError("ai_status_failed", f"unexpected ai status: {ai_status}")
    if gateways[0].get("id") != "local-stub" or gateways[0].get("model") != "local-stub-model":
        raise HarnessError("ai_status_failed", f"unexpected gateway: {gateways[0]}")
    if "apiKey" in gateways[0] or "api_key" in gateways[0]:
        raise HarnessError("ai_status_failed", "ai status leaked api key field")

    result: dict = {"aiStatus": ai_status}

    # 1. 正常响应
    stub_set_scenario(stub, mode="normal", count=1)
    before = stub_state(stub)["totalRequests"]
    status, body, _ = http_post_auth_json(base + "/api/pet/think", token, payload)
    if status != 200:
        raise HarnessError("local_stub_normal_failed", f"status={status} body={body[:200]!r}")
    intent = decode_ok(body, "pet-think-normal").get("intent") or {}
    if intent.get("action") != "look" or intent.get("reason") != "local stub" or intent.get("priority") != "normal" or intent.get("duration") != 1000 or intent.get("interruptible") is not True:
        raise HarnessError("local_stub_normal_failed", f"unexpected intent: {intent}")
    if stub_state(stub)["totalRequests"] != before + 1:
        raise HarnessError("local_stub_normal_failed", "stub request count mismatch")
    result["normal"] = {"status": status, "intent": intent}

    # 2. 空响应（空流 / 空内容）
    stub_set_scenario(stub, mode="empty-stream", count=1)
    status, body, _ = http_post_auth_json(base + "/api/pet/think", token, payload)
    if status != 502 or json.loads(body).get("code") != 50201:
        raise HarnessError("local_stub_empty_failed", f"empty-stream status={status} body={body[:200]!r}")
    result["emptyStream"] = {"status": status, "code": 50201}

    stub_set_scenario(stub, mode="empty-content", count=1)
    status, body, _ = http_post_auth_json(base + "/api/pet/think", token, payload)
    if status != 502 or json.loads(body).get("code") != 50202:
        raise HarnessError("local_stub_empty_failed", f"empty-content status={status} body={body[:200]!r}")
    result["emptyContent"] = {"status": status, "code": 50202}

    # 3. 错误响应（上游 500，pet 脱敏 502/50201）
    stub_set_scenario(stub, mode="error", status=500, count=1)
    status, body, _ = http_post_auth_json(base + "/api/pet/think", token, payload)
    if status != 502 or json.loads(body).get("code") != 50201:
        raise HarnessError("local_stub_error_failed", f"status={status} body={body[:200]!r}")
    if b"local-stub upstream error" in body or b"e2e-local-key" in body or password.encode() in body:
        raise HarnessError("local_stub_error_failed", "error response leaked upstream/key/password")
    state = stub_state(stub)
    if state["statusCounts"].get("500", 0) < 1:
        raise HarnessError("local_stub_error_failed", "stub did not record 500")
    result["error"] = {"status": status, "code": 50201, "stubStatus500": state["statusCounts"]["500"]}

    # 4. 请求超时（stub 延迟超过后端 4s）
    stub_set_scenario(stub, mode="timeout", delay_ms=4500, count=1)
    status, body, elapsed = http_post_auth_json(base + "/api/pet/think", token, payload, timeout=10.0)
    if status != 504 or json.loads(body).get("code") != 50401:
        raise HarnessError("local_stub_timeout_failed", f"status={status} body={body[:200]!r}")
    if elapsed > 7.0:
        raise HarnessError("local_stub_timeout_failed", f"timeout took too long: {elapsed:.2f}s")
    result["timeout"] = {"status": status, "code": 50401, "elapsedSeconds": round(elapsed, 3)}
    deadline = time.monotonic() + 2
    while time.monotonic() < deadline:
        if stub_state(stub)["activeRequests"] == 0:
            break
        time.sleep(0.05)

    # 5. 非法请求：Go 前置拒绝，不得到达 stub
    state_before_invalid = stub_state(stub)
    status, body, _ = http_post_auth_raw(base + "/api/pet/think", token, b'{"context":', timeout=5)
    if status != 400:
        raise HarnessError("local_stub_invalid_failed", f"invalid request status={status} body={body[:200]!r}")
    state_after_invalid = stub_state(stub)
    if state_after_invalid["totalRequests"] != state_before_invalid["totalRequests"] or state_after_invalid["invalidRequests"] != state_before_invalid["invalidRequests"]:
        raise HarnessError("local_stub_invalid_failed", "invalid request reached stub")
    result["invalid"] = {"status": status, "stubRequestsDelta": 0}

    # 6. 重复请求 + 并发请求（2 个相同 slow 请求同时进行）
    stub_set_scenario(stub, mode="slow", delay_ms=300, count=2)
    before = stub_state(stub)["totalRequests"]
    barrier = threading.Barrier(3)
    results: list[tuple[int, bytes, float]] = []
    lock = threading.Lock()

    def worker() -> None:
        barrier.wait(timeout=5)
        try:
            res = http_post_auth_json(base + "/api/pet/think", token, payload)
        except Exception as exc:  # noqa: BLE001
            res = (599, str(exc).encode(), 0.0)
        with lock:
            results.append(res)

    threads = [threading.Thread(target=worker, daemon=True) for _ in range(2)]
    for th in threads:
        th.start()
    barrier.wait(timeout=5)
    for th in threads:
        th.join(timeout=10)
    if len(results) != 2:
        raise HarnessError("local_stub_concurrent_failed", f"results={len(results)}")
    intents = []
    for st, bd, _el in results:
        if st != 200:
            raise HarnessError("local_stub_concurrent_failed", f"status={st} body={bd[:200]!r}")
        intents.append(decode_ok(bd, "pet-think-concurrent").get("intent"))
    if intents[0] != intents[1]:
        raise HarnessError("local_stub_concurrent_failed", "duplicate responses differ")
    state = stub_state(stub)
    if state["totalRequests"] != before + 2:
        raise HarnessError("local_stub_concurrent_failed", "stub count mismatch")
    if state["maxConcurrent"] < 2:
        raise HarnessError("local_stub_concurrent_failed", f"maxConcurrent={state['maxConcurrent']}")
    result["duplicateConcurrent"] = {"bothStatus": 200, "maxConcurrent": state["maxConcurrent"], "requests": 2}

    # 7. 请求取消（pet 客户端断开 → Go 取消上游 → stub 检测断开）
    stub_set_scenario(stub, mode="cancel-ready", count=1)
    canceled_before = stub_state(stub)["canceledRequests"]
    req_body = json.dumps(payload).encode("utf-8")
    raw_req = (
        f"POST /api/pet/think HTTP/1.1\r\n"
        f"Host: 127.0.0.1:{port}\r\n"
        f"Authorization: Bearer {token}\r\n"
        "Content-Type: application/json\r\n"
        f"Content-Length: {len(req_body)}\r\n"
        "Connection: close\r\n\r\n"
    ).encode("utf-8") + req_body
    sock = socket.create_connection(("127.0.0.1", port), timeout=3)
    try:
        sock.sendall(raw_req)
        time.sleep(0.5)
    finally:
        sock.close()
    deadline = time.monotonic() + 3
    canceled_ok = False
    while time.monotonic() < deadline:
        st = stub_state(stub)
        if st["canceledRequests"] > canceled_before:
            canceled_ok = True
            break
        time.sleep(0.1)
    if not canceled_ok:
        raise HarnessError("local_stub_cancel_failed", "stub did not observe client cancellation")
    time.sleep(0.2)
    st = stub_state(stub)
    if st["activeRequests"] != 0:
        raise HarnessError("local_stub_cancel_failed", f"activeRequests={st['activeRequests']}")
    result["cancel"] = {"stubCanceled": True, "activeAfter": 0}

    # 8. 控制面状态不记录 prompt/context/凭据；stub 日志脱敏
    last = st.get("lastRequest") or {}
    allowed_keys = {"method", "path", "model", "stream", "messageCount", "hasTools", "bodyBytes"}
    if set(last.keys()) - allowed_keys:
        raise HarnessError("local_stub_redaction_failed", f"unexpected lastRequest keys: {sorted(last.keys())}")
    control_token = Path(stub["control_token_file"]).read_text(encoding="utf-8").strip()
    log_text = Path(stub["log"]).read_text(encoding="utf-8", errors="replace")
    for forbidden in (control_token, "Bearer", "Authorization", "e2e-local-key", password):
        if forbidden and forbidden in log_text:
            raise HarnessError("local_stub_redaction_failed", f"stub log leaked sensitive content")
    result["redaction"] = {"lastRequestKeys": sorted(last.keys()), "logClean": True}
    return result


def phase_i_initialize(
    port: int,
    nonce: str,
    expected_identity: dict,
    setup_token: str,
    password: str,
    db_path: str,
    db_dev: int,
    db_ino: int,
    pid: int,
    stub: dict | None = None,
) -> dict:
    base = f"http://127.0.0.1:{port}"
    email = "admin@example.com"
    verify_identity(port, nonce, expected_identity, "OPEN")

    # 错误 setupToken：拒绝且状态保持 OPEN（无 DB 写入）
    status, body = http_post_json(
        base + "/api/set-password",
        {
            "email": email,
            "name": "Admin",
            "orgId": "Acme",
            "newPassword": password,
            "setupToken": "wrong-token",
        },
    )
    if status != 403:
        raise HarnessError("init_guard_failed", f"wrong setup token status={status}")
    if b"token" in body.lower():
        # 响应体不应泄露 token；错误体可能含字段名，故仅确认不是成功 envelope
        env = json.loads(body)
        if env.get("code") == 0:
            raise HarnessError("init_guard_failed", "wrong setup token returned success")
    verify_identity(port, nonce, expected_identity, "OPEN")

    status, body = http_post_json(
        base + "/api/set-password",
        {
            "email": email,
            "name": "Admin",
            "orgId": "Acme",
            "newPassword": password,
            "setupToken": setup_token,
        },
    )
    if status != 200:
        raise HarnessError("init_failed", f"set-password status={status} body={body[:200]!r}")
    data = decode_ok(body, "set-password")
    token = data.get("token", "")
    user = data.get("user") or {}
    if not token or user.get("role") != "admin" or user.get("userName") != "Admin" or user.get("orgName") != "Acme":
        raise HarnessError("init_failed", f"unexpected set-password payload: user={user}")

    identity_closed = verify_identity(port, nonce, expected_identity, "CLOSED")
    db_fd_after = verify_db_fd_identity(pid, db_path, db_dev, db_ino)

    status, body = http_get_auth(base + "/api/userinfo", token)
    if status != 200:
        raise HarnessError("userinfo_failed", f"status={status} body={body[:200]!r}")
    info = decode_ok(body, "userinfo")
    info_user = info.get("user") or {}
    if info_user.get("email") != email or info_user.get("userName") != "Admin" or info_user.get("isPlatformAdmin") is not True:
        raise HarnessError("userinfo_failed", f"user={info_user}")
    orgs = info.get("orgs") or []
    if not any(
        o.get("orgName") == "Acme" and o.get("status") == "active" and o.get("role") in ("owner", "admin")
        for o in orgs
    ):
        raise HarnessError("userinfo_failed", f"orgs={orgs}")

    status, body = http_post_json(base + "/api/login", {"account": email, "password": password})
    if status != 200:
        raise HarnessError("login_failed", f"status={status} body={body[:200]!r}")
    login_data = decode_ok(body, "login")
    login_token = login_data.get("token", "")
    if not login_token:
        raise HarnessError("login_failed", "missing token")

    status, body = http_get_auth(base + "/api/admin/users", login_token)
    if status != 200:
        raise HarnessError("admin_users_failed", f"status={status} body={body[:200]!r}")
    users = decode_ok(body, "admin-users").get("users") or []
    if not any(u.get("email") == email for u in users):
        raise HarnessError("admin_users_failed", f"admin not found in users list: {users[:2]}")

    # CLOSED 后再次初始化被统一门禁拒绝，且 identity 仍为 CLOSED
    status, body = http_post_json(
        base + "/api/set-password",
        {
            "email": "other@example.com",
            "name": "Other",
            "orgId": "Evil",
            "newPassword": password,
            "setupToken": setup_token,
        },
    )
    if status not in (403, 409):
        raise HarnessError("init_guard_failed", f"post-CLOSED init status={status}")
    verify_identity(port, nonce, expected_identity, "CLOSED")
    ai_boundary: dict
    if stub is not None:
        ai_boundary = {"localStub": verify_local_stub_flows(port, stub, login_token, password)}
    else:
        ai_boundary = {"aiOffBoundary": verify_ai_off_boundary(port, login_token)}

    return {
        "initGuard": "OPEN->CLOSED",
        **ai_boundary,
        "identityClosed": identity_closed,
        "dbFdAfterInit": db_fd_after,
        "userinfo": {
            "userId": info_user.get("userId"),
            "email": info_user.get("email"),
            "isPlatformAdmin": info_user.get("isPlatformAdmin"),
            "orgs": orgs,
        },
        "login": {"tokenIssued": True, "role": (login_data.get("user") or {}).get("role")},
        "adminUsersCount": len(users),
        "closedReinitRejected": status,
    }


def wait_for_listen(pid: int, port: int, timeout: float) -> float:
    deadline = time.monotonic() + timeout
    start = time.monotonic()
    while time.monotonic() < deadline:
        if not os.path.exists(f"/proc/{pid}"):
            raise HarnessError("backend_exited", "backend exited before listen")
        if parse_listen_inodes(port):
            return time.monotonic() - start
        time.sleep(0.05)
    raise HarnessError("startup_timeout", f"backend did not listen on 127.0.0.1:{port} within {timeout}s")


def find_chrome_binary() -> str:
    env = os.environ.get("PET_TEST_CHROME")
    if env and os.path.isfile(env):
        return env
    for name in ("google-chrome", "google-chrome-stable", "chromium", "chromium-browser"):
        path = shutil.which(name)
        if path:
            return path
    for candidate in ("/usr/bin/google-chrome", "/usr/bin/chromium", "/usr/bin/chromium-browser"):
        if os.path.isfile(candidate):
            return candidate
    raise HarnessError("unsupported_chrome", "Chrome/Chromium binary not found")


def proc_ppid(pid: int) -> int:
    data = Path(f"/proc/{pid}/stat").read_text(encoding="utf-8", errors="replace")
    end = data.rfind(")")
    fields = data[end + 2 :].split()
    return int(fields[1])


def proc_descendants(root_pid: int) -> set[int]:
    parents: dict[int, list[int]] = {}
    for entry in os.listdir("/proc"):
        if not entry.isdigit():
            continue
        pid = int(entry)
        try:
            ppid = proc_ppid(pid)
        except (FileNotFoundError, ProcessLookupError, IndexError, ValueError):
            continue
        parents.setdefault(ppid, []).append(pid)
    out: set[int] = set()
    stack = [root_pid]
    while stack:
        cur = stack.pop()
        for child in parents.get(cur, []):
            if child not in out:
                out.add(child)
                stack.append(child)
    return out


def start_chrome(run_root: str, run_id: str) -> dict:
    chrome_bin = find_chrome_binary()
    port = allocate_loopback_port()
    profile_dir = os.path.join(run_root, "chrome-profile")
    os.makedirs(profile_dir, 0o700)
    home_dir = os.path.join(run_root, "home-chrome")
    os.makedirs(home_dir, 0o700)
    for sub in (".config", ".cache", "tmp"):
        os.makedirs(os.path.join(home_dir, sub), 0o700)
    log_path = os.path.join(run_root, "logs", "chrome.log")
    log_file = open(log_path, "wb")
    env = {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "HOME": home_dir,
        "XDG_CONFIG_HOME": os.path.join(home_dir, ".config"),
        "XDG_CACHE_HOME": os.path.join(home_dir, ".cache"),
        "TMPDIR": os.path.join(home_dir, "tmp"),
        "WB_E2E_RUN_ID": run_id,
        "WB_E2E_ROLE": "chrome",
    }
    proc = subprocess.Popen(
        [
            chrome_bin,
            "--headless=new",
            "--no-sandbox",
            "--disable-gpu",
            "--disable-dev-shm-usage",
            "--no-first-run",
            "--no-default-browser-check",
            f"--remote-debugging-port={port}",
            f"--user-data-dir={profile_dir}",
            "--window-size=1280,900",
            "about:blank",
        ],
        cwd=run_root,
        env=env,
        stdout=log_file,
        stderr=subprocess.STDOUT,
        start_new_session=True,
    )
    log_file.close()
    try:
        starttime = read_proc_stat_starttime(proc.pid)
    except FileNotFoundError as e:
        raise HarnessError("chrome_start_failed", "chrome exited immediately") from e
    try:
        deadline = time.monotonic() + 15
        while time.monotonic() < deadline:
            if proc.poll() is not None:
                raise HarnessError("chrome_start_failed", f"chrome exited with {proc.returncode}")
            try:
                with urllib.request.urlopen(f"http://127.0.0.1:{port}/json/version", timeout=1) as resp:
                    if resp.status == 200:
                        break
            except Exception:  # noqa: BLE001
                time.sleep(0.05)
        else:
            raise HarnessError("chrome_start_failed", "CDP endpoint not ready")
    except Exception:
        try:
            cleanup_process_tree(
                proc.pid, starttime, run_id, "chrome", exe_fragment="chrom", chrome_profile=profile_dir
            )
        except Exception:  # noqa: BLE001
            pass
        try:
            proc.wait(timeout=2)
        except Exception:  # noqa: BLE001
            pass
        raise
    return {
        "bin": chrome_bin,
        "pid": proc.pid,
        "starttime": starttime,
        "port": port,
        "profile": profile_dir,
        "proc": proc,
        "runId": run_id,
    }


def verify_chrome_cdp_ownership(chrome: dict) -> dict:
    inodes = parse_listen_inodes(chrome["port"])
    if len(inodes) != 1:
        raise HarnessError("chrome_cdp_ownership_failed", f"LISTEN inodes={inodes}")
    inode = next(iter(inodes))
    holders = socket_holders(inode)
    allowed = {chrome["pid"]} | proc_descendants(chrome["pid"])
    outer = holders - allowed
    if not holders or outer:
        raise HarnessError("chrome_cdp_ownership_failed", f"holders={holders} allowed={sorted(allowed)}")
    # 逐持有者验证同 UID 且为 Chrome 进程树成员
    for pid in holders:
        st = os.stat(f"/proc/{pid}")
        if st.st_uid != os.getuid():
            raise HarnessError("chrome_cdp_ownership_failed", f"pid {pid} uid mismatch")
        try:
            exe = os.readlink(f"/proc/{pid}/exe")
        except OSError as e:
            raise HarnessError("chrome_cdp_ownership_failed", f"readlink exe {pid}: {e}") from e
        if "chrome" not in os.path.basename(exe).lower() and "chromium" not in os.path.basename(exe).lower():
            raise HarnessError("chrome_cdp_ownership_failed", f"pid {pid} exe={exe}")
    return {"inode": inode, "holders": sorted(holders), "allowedHolders": sorted(allowed)}


def run_chrome_login_ui(
    backend_port: int,
    chrome: dict,
    username: str,
    password: str,
    base_url: str | None = None,
    expected_origin: str | None = None,
) -> dict:
    try:
        import asyncio

        import websockets
    except ImportError as e:
        raise HarnessError("unsupported_dependency", f"websockets required for CDP: {e}") from e

    cdp_info = verify_chrome_cdp_ownership(chrome)

    async def run() -> dict:
        with urllib.request.urlopen(f"http://127.0.0.1:{chrome['port']}/json", timeout=5) as resp:
            targets = json.loads(resp.read())
        pages = [t for t in targets if t.get("type") == "page"]
        if not pages:
            raise HarnessError("chrome_login_ui_failed", "no page target")
        ws = await websockets.connect(pages[0]["webSocketDebuggerUrl"], max_size=60 * 1024 * 1024)
        seq = 0
        exceptions: list[str] = []
        console_errors: list[str] = []
        requests: list[dict] = []

        async def cmd(method: str, params: dict | None = None) -> dict:
            nonlocal seq
            seq += 1
            mid = seq
            await ws.send(json.dumps({"id": mid, "method": method, "params": params or {}}))
            while True:
                msg = json.loads(await ws.recv())
                if msg.get("method") == "Runtime.exceptionThrown":
                    e = msg["params"].get("exceptionDetails") or {}
                    exceptions.append(str(e.get("exception", {}).get("description") or e.get("text"))[:400])
                if msg.get("method") == "Runtime.consoleAPICalled":
                    t = msg["params"].get("type")
                    if t in ("error",):
                        vals = [str(a.get("value") or a.get("description", "")) for a in msg["params"].get("args", [])]
                        console_errors.append(" ".join(vals)[:400])
                if msg.get("method") == "Network.requestWillBeSent":
                    req = msg["params"].get("request") or {}
                    requests.append({"url": req.get("url"), "method": req.get("method")})
                if msg.get("id") == mid:
                    if "error" in msg:
                        raise HarnessError("chrome_login_ui_failed", f"CDP {method}: {msg['error']}")
                    return msg.get("result", {})

        async def ev(expression: str):
            r = await cmd("Runtime.evaluate", {"expression": expression, "returnByValue": True, "awaitPromise": True})
            if "exceptionDetails" in r:
                raise HarnessError("chrome_login_ui_failed", f"eval error: {str(r['exceptionDetails'])[:400]}")
            return (r.get("result") or {}).get("value")

        try:
            await cmd("Runtime.enable")
            await cmd("Page.enable")
            await cmd("Network.enable")
            base = base_url or f"http://127.0.0.1:{backend_port}"
            origin = expected_origin or f"http://127.0.0.1:{backend_port}"
            await cmd("Page.navigate", {"url": base + "/"})
            deadline = time.monotonic() + 15
            while time.monotonic() < deadline:
                state = await ev(
                    "(()=>{const a=document.querySelector('#account'),p=document.querySelector('#password'),b=document.querySelector('.login-submit');"
                    "return {url:location.href, account:!!a, password:!!p, submit:!!b, login:!!document.querySelector('.login-page')}})()"
                )
                if state and state.get("account") and state.get("password") and state.get("submit"):
                    break
                await asyncio.sleep(0.1)
            else:
                body_html = await ev("document.body ? document.body.innerHTML.slice(0, 500) : ''")
                raise HarnessError(
                    "chrome_login_ui_failed",
                    f"login page not rendered: {state} html={body_html!r} console={console_errors} exc={exceptions} reqs={requests[-5:]}",
                )

            await ev(
                "(()=>{const set=(id,v)=>{const el=document.querySelector(id);"
                "const st=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;"
                "st.call(el,v);el.dispatchEvent(new Event('input',{bubbles:true}));};"
                f"set('#account',{json.dumps(username)});set('#password',{json.dumps(password)});"
                "document.querySelector('.login-submit').click();return true;})()"
            )
            deadline = time.monotonic() + 15
            final_state = None
            while time.monotonic() < deadline:
                final_state = await ev(
                    "(()=>({path:location.pathname, token:localStorage.getItem('workbench_auth_token')||'', "
                    "loginVisible:!!document.querySelector('.login-page'), appVisible:!!document.querySelector('#app') }))()"
                )
                if final_state and final_state.get("token") and not final_state.get("path", "").startswith("/login"):
                    break
                await asyncio.sleep(0.1)
            else:
                raise HarnessError("chrome_login_ui_failed", f"login did not complete: {final_state}")

            token = final_state["token"]
            opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
            req = urllib.request.Request(
                f"http://127.0.0.1:{backend_port}/api/userinfo",
                headers={"Authorization": f"Bearer {token}"},
            )
            with opener.open(req, timeout=5) as resp:
                if resp.status != 200:
                    raise HarnessError("chrome_login_ui_failed", f"userinfo with browser token status={resp.status}")
                payload = json.loads(resp.read())
            if payload.get("code") != 0 or payload.get("data", {}).get("user", {}).get("email") != username:
                raise HarnessError("chrome_login_ui_failed", "browser token userinfo mismatch")
            login_requests = [r for r in requests if r.get("url", "").endswith("/api/login") and r.get("method") == "POST"]
            userinfo_requests = [r for r in requests if "/api/userinfo" in (r.get("url") or "")]
            if not login_requests:
                raise HarnessError("chrome_login_ui_failed", "no real POST /api/login observed")
            if not userinfo_requests:
                raise HarnessError("chrome_login_ui_failed", "no /api/userinfo request after login")
            api_requests = [r for r in requests if "/api/" in (r.get("url") or "")]
            for req_item in api_requests:
                req_url = req_item.get("url") or ""
                if not req_url.startswith(origin + "/"):
                    raise HarnessError("chrome_login_ui_failed", f"API request bypassed expected origin {origin}: {req_url}")
            if exceptions:
                raise HarnessError("chrome_login_ui_failed", f"runtime exceptions: {exceptions}")
            if console_errors:
                raise HarnessError("chrome_login_ui_failed", f"console errors: {console_errors}")
            return {
                "cdp": cdp_info,
                "loginPath": "/login",
                "finalPath": final_state.get("path"),
                "expectedOrigin": origin,
                "originVerified": True,
                "tokenStored": True,
                "network": {
                    "loginPosts": len(login_requests),
                    "userinfoRequests": len(userinfo_requests),
                },
                "consoleErrors": len(console_errors),
                "runtimeExceptions": len(exceptions),
            }
        finally:
            await ws.close()

    return asyncio.run(run())


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def header_value(headers: dict, name: str) -> str | None:
    for k, v in headers.items():
        if k.lower() == name.lower():
            return v
    return None


DYNAMIC_IMPORT_PATTERNS = [
    (re.compile(r"\bimport\s*\("), "dynamic_import"),
    (re.compile(r"\bcreateRequire\s*\("), "create_require"),
    (re.compile(r"\beval\s*\("), "eval"),
    (re.compile(r"\bnew\s+Function\s*\("), "new_function"),
    (re.compile(r"\brequire\s*\(\s*[^'\"\s)]"), "non_literal_require"),
]

STATIC_IMPORT_PATTERNS = [
    re.compile(r"(?:^|\n)\s*import\s+(?:[^'\"]*?\s+from\s+)?['\"]([^'\"]+)['\"]"),
    re.compile(r"(?:^|\n)\s*export\s+[^'\"]*?\s+from\s+['\"]([^'\"]+)['\"]"),
    re.compile(r"\brequire\s*\(\s*['\"]([^'\"]+)['\"]\s*\)"),
]


def scan_static_config_dependencies(config_path: str, kind: str = "config-dependency") -> list[dict]:
    """静态扫描配置及其本地静态依赖，拒绝动态 import/require/eval/Function。"""
    visited: set[str] = set()
    deps: list[dict] = []

    def visit(path: str) -> None:
        real = os.path.realpath(path)
        if real in visited:
            return
        visited.add(real)
        try:
            text = Path(real).read_text(encoding="utf-8")
        except OSError as exc:
            raise HarnessError("vite_dependency_unresolved", f"read {path}: {exc}") from exc
        for pattern, label in DYNAMIC_IMPORT_PATTERNS:
            m = pattern.search(text)
            if m:
                raise HarnessError(
                    "vite_dependency_unresolved",
                    f"unsupported dynamic construct {label} in {real}: {m.group(0)!r}",
                )
        if real == os.path.realpath(config_path):
            deps.append({"path": real, "kind": kind, "exists": True, "sha256": sha256_file(real)})
        for pattern in STATIC_IMPORT_PATTERNS:
            for m in pattern.finditer(text):
                spec = m.group(1)
                if not (spec.startswith(".") or spec.startswith("/")):
                    continue
                base = spec if spec.startswith("/") else os.path.join(os.path.dirname(real), spec)
                candidates = [base]
                if not os.path.splitext(base)[1]:
                    for ext in (".ts", ".mts", ".cts", ".js", ".mjs", ".cjs", ".json"):
                        candidates.append(base + ext)
                    for ext in (".ts", ".mts", ".js", ".mjs"):
                        candidates.append(os.path.join(base, "index" + ext))
                found = next((c for c in candidates if os.path.isfile(c)), None)
                if not found:
                    raise HarnessError("vite_dependency_unresolved", f"local import not found: {spec} from {real}")
                real_dep = os.path.realpath(found)
                if real_dep not in visited:
                    deps.append({"path": real_dep, "kind": kind, "exists": True, "sha256": sha256_file(real_dep)})
                visit(found)

    visit(config_path)
    return deps


def hash_tree(root: str) -> str:
    """与 vite-runtime-guard.mjs hashTree 同算法的递归目录哈希。"""
    h = hashlib.sha256()

    def walk(rel: str) -> None:
        abs_dir = os.path.join(root, rel) if rel else root
        for name in sorted(os.listdir(abs_dir)):
            rel_path = f"{rel}/{name}" if rel else name
            abs_path = os.path.join(root, rel_path)
            st = os.lstat(abs_path)
            if stat.S_ISLNK(st.st_mode):
                target = os.readlink(abs_path)
                h.update(f"L\0{rel_path}\0{target}\n".encode("utf-8"))
            elif stat.S_ISDIR(st.st_mode):
                h.update(f"D\0{rel_path}\n".encode("utf-8"))
                walk(rel_path)
            elif stat.S_ISREG(st.st_mode):
                fh = hashlib.sha256()
                with open(abs_path, "rb") as f:
                    for chunk in iter(lambda: f.read(65536), b""):
                        fh.update(chunk)
                h.update(f"F\0{rel_path}\0{fh.hexdigest()}\n".encode("utf-8"))
            else:
                h.update(f"O\0{rel_path}\0{st.st_mode}\n".encode("utf-8"))

    walk("")
    return h.hexdigest()


def resolve_package_trees(frontend_dir: str) -> list[str]:
    roots: list[str] = []
    for rel in ("node_modules/vite", "node_modules/@vitejs/plugin-vue", "node_modules/vue"):
        path = os.path.join(frontend_dir, rel)
        if not os.path.isdir(path):
            raise HarnessError("vite_dependency_unresolved", f"package tree missing: {path}")
        roots.append(os.path.realpath(path))
    import glob

    esbuild_dirs = sorted(glob.glob(os.path.join(frontend_dir, "node_modules", ".pnpm", "esbuild@*", "node_modules", "esbuild")))
    if len(esbuild_dirs) != 1:
        raise HarnessError("vite_dependency_unresolved", f"expected exactly one esbuild package, got {len(esbuild_dirs)}")
    roots.append(os.path.realpath(esbuild_dirs[0]))
    return roots


def generate_vite_frozen(run_root: str, frontend_dir: str, backend_port: int, vite_port: int) -> dict:
    stage_dir = Path(__file__).resolve().parent
    plugin_src = stage_dir / "vite_e2e_plugin.mjs"
    guard_src = stage_dir / "vite-runtime-guard.mjs"
    loader_src = stage_dir / "vite-guard-loader.mjs"
    if not plugin_src.is_file() or not guard_src.is_file() or not loader_src.is_file():
        raise HarnessError("unsupported_vite_guard", "vite guard/plugin/loader source missing")
    vite_bin = Path(frontend_dir) / "node_modules" / ".bin" / "vite"
    if not vite_bin.is_file():
        raise HarnessError("unsupported_vite", f"vite binary missing: {vite_bin}")
    plugin_vue = Path(frontend_dir) / "node_modules" / "@vitejs" / "plugin-vue" / "dist" / "index.mjs"
    vue_browser = Path(frontend_dir) / "node_modules" / "vue" / "dist" / "vue.esm-bundler.js"
    if not plugin_vue.is_file() or not vue_browser.is_file():
        raise HarnessError("unsupported_vite", "vite/vue plugin assets missing")

    guard_dir = os.path.join(run_root, "guard")
    os.makedirs(guard_dir, 0o700, exist_ok=True)
    plugin_copy = os.path.join(run_root, "vite-e2e-plugin.mjs")
    guard_copy = os.path.join(run_root, "vite-runtime-guard.mjs")
    loader_copy = os.path.join(run_root, "vite-guard-loader.mjs")
    shutil.copyfile(plugin_src, plugin_copy)
    shutil.copyfile(guard_src, guard_copy)
    shutil.copyfile(loader_src, loader_copy)
    os.chmod(plugin_copy, 0o444)
    os.chmod(guard_copy, 0o444)
    os.chmod(loader_copy, 0o444)

    config_deps = scan_static_config_dependencies(os.path.join(frontend_dir, "vite.config.ts"))
    for src_path in (plugin_copy, loader_copy):
        scan_static_config_dependencies(src_path, kind="guard-source")
    package_trees = [
        {"path": root, "sha256": hash_tree(root), "kind": "node-module-tree"}
        for root in resolve_package_trees(frontend_dir)
    ]
    allowed_roots = sorted({frontend_dir, os.path.realpath(frontend_dir), run_root, os.path.realpath(run_root)})
    vite_cache_dir = os.path.join(run_root, "vite-cache")

    frozen_cfg = os.path.join(run_root, "vite.config.frozen.mjs")
    manifest_path = os.path.join(guard_dir, "vite-manifest.json")
    guard_state_file = os.path.join(guard_dir, "vite-guard-state.json")
    guard_log = os.path.join(guard_dir, "violations.log")
    instance_token = secrets.token_hex(16)
    started_at = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    backend_target = f"http://127.0.0.1:{backend_port}"
    proxy_routes = [
        {
            "prefix": "/api",
            "target": backend_target,
            "changeOrigin": True,
            "rewrite": None,
        }
    ]
    cfg_js = f"""import vue from {json.dumps(str(plugin_vue))};
import {{ makeE2EProxyPlugin }} from {json.dumps(plugin_copy)};
const backendTarget = {json.dumps(backend_target)};
const instanceToken = {json.dumps(instance_token)};
const proxyRoutes = {json.dumps(proxy_routes)};
const guardStateFile = {json.dumps(guard_state_file)};
const startedAt = {json.dumps(started_at)};
export default {{
  root: {json.dumps(frontend_dir)},
  envDir: {json.dumps(frontend_dir)},
  cacheDir: {json.dumps(vite_cache_dir)},
  clearScreen: false,
  base: "/",
  plugins: [
    vue(),
    makeE2EProxyPlugin({{ backendTarget, instanceToken, proxyRoutes, guardStateFile, startedAt }}),
  ],
  resolve: {{ alias: {{ vue: {json.dumps(str(vue_browser))} }} }},
  server: {{
    host: "127.0.0.1",
    port: {vite_port},
    strictPort: true,
    proxy: {{
      "/api": {{
        target: backendTarget,
        changeOrigin: true,
        configure(proxy) {{
          proxy.on("proxyRes", (proxyRes) => {{
            proxyRes.headers["x-workbench-e2e-vite-instance"] = instanceToken;
          }});
        }},
      }},
    }},
  }},
}};
"""
    fd = os.open(frozen_cfg, os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW, 0o600)
    try:
        os.write(fd, cfg_js.encode("utf-8"))
    finally:
        os.close(fd)
    os.chmod(frozen_cfg, 0o444)

    files: list[dict] = []

    def add_file(path: str, kind: str) -> None:
        if os.path.exists(path):
            files.append({"path": os.path.realpath(path), "kind": kind, "exists": True, "sha256": sha256_file(path)})
        else:
            files.append({"path": os.path.abspath(path), "kind": kind, "exists": False})

    add_file(os.path.join(frontend_dir, "vite.config.ts"), "canonical-config")
    seen_dep_paths = {os.path.realpath(os.path.join(frontend_dir, "vite.config.ts"))}
    for dep in config_deps:
        if dep["path"] in seen_dep_paths:
            continue
        seen_dep_paths.add(dep["path"])
        files.append(dep)
    add_file(frozen_cfg, "frozen-config")
    add_file(plugin_copy, "guard-plugin")
    add_file(guard_copy, "runtime-guard")
    add_file(loader_copy, "runtime-guard-loader")
    add_file(os.path.join(frontend_dir, "package.json"), "package")
    add_file(os.path.join(frontend_dir, "pnpm-lock.yaml"), "lockfile")
    add_file(os.path.join(frontend_dir, "node_modules", "@vitejs", "plugin-vue", "package.json"), "plugin-vue-package")
    add_file(os.path.join(frontend_dir, "node_modules", "vite", "package.json"), "vite-package")
    for env_name in (".env", ".env.local", ".env.development", ".env.development.local"):
        add_file(os.path.join(frontend_dir, env_name), "env-file")
    files.sort(key=lambda x: x["path"])
    parent_set = {os.path.dirname(f["path"]) for f in files if f["exists"]}
    for tree in package_trees:
        parent_set.add(tree["path"])
        parent_set.add(os.path.dirname(tree["path"]))
    parents = sorted(p for p in parent_set if os.path.isdir(p))
    manifest = {
        "schemaVersion": 2,
        "mode": "development",
        "envDir": frontend_dir,
        "files": files,
        "trees": package_trees,
        "parents": parents,
        "allowedRoots": allowed_roots,
        "guardLoader": loader_copy,
        "instanceToken": instance_token,
        "proxyRoutes": proxy_routes,
        "nodeVersion": subprocess.check_output(["node", "--version"], text=True).strip(),
        "createdAt": started_at,
    }
    manifest_bytes = json.dumps(manifest, sort_keys=True, separators=(",", ":")).encode("utf-8")
    fd = os.open(manifest_path, os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW, 0o600)
    try:
        os.write(fd, manifest_bytes)
    finally:
        os.close(fd)
    config_digest = hashlib.sha256(manifest_bytes).hexdigest()
    return {
        "frozenConfig": frozen_cfg,
        "pluginCopy": plugin_copy,
        "guardCopy": guard_copy,
        "loaderCopy": loader_copy,
        "allowedRoots": allowed_roots,
        "viteCacheDir": vite_cache_dir,
        "guardDir": guard_dir,
        "manifestPath": manifest_path,
        "guardStateFile": guard_state_file,
        "guardLog": guard_log,
        "manifest": manifest,
        "configDigest": config_digest,
        "instanceToken": instance_token,
        "backendTarget": backend_target,
        "proxyRoutes": proxy_routes,
        "startedAt": started_at,
    }


def verify_vite_manifest_unchanged(vite: dict) -> None:
    manifest = vite["manifest"]
    for f in manifest["files"]:
        if f["exists"] is False:
            if os.path.exists(f["path"]):
                raise HarnessError("vite_config_changed", f"absent file appeared: {f['path']}")
            continue
        if not os.path.exists(f["path"]):
            raise HarnessError("vite_config_changed", f"manifest file missing: {f['path']}")
        if sha256_file(f["path"]) != f["sha256"]:
            raise HarnessError("vite_config_changed", f"manifest file hash changed: {f['path']}")
    for t in manifest.get("trees") or []:
        if not os.path.isdir(t["path"]):
            raise HarnessError("vite_config_changed", f"manifest tree missing: {t['path']}")
        if hash_tree(t["path"]) != t["sha256"]:
            raise HarnessError("vite_config_changed", f"manifest tree hash changed: {t['path']}")
    if sha256_file(vite["manifestPath"]) != vite["configDigest"]:
        raise HarnessError("vite_config_changed", "manifest digest changed")


def read_vite_guard_state(vite: dict) -> dict:
    path = vite["guardStateFile"]
    if not os.path.isfile(path):
        raise HarnessError("vite_guard_unavailable", "guard state file missing")
    try:
        state = json.loads(Path(path).read_text(encoding="utf-8"))
    except Exception as exc:  # noqa: BLE001
        raise HarnessError("vite_guard_unavailable", f"guard state invalid: {exc}") from exc
    sentinel = path + ".violation"
    if os.path.exists(sentinel):
        detail = Path(sentinel).read_text(encoding="utf-8", errors="replace")[:300]
        raise HarnessError("vite_guard_violation", f"violation sentinel: {detail}")
    if state.get("guardStatus") != "ok" or state.get("violations"):
        raise HarnessError("vite_guard_violation", f"guardStatus={state.get('guardStatus')} violations={state.get('violations')}")
    now_ms = time.time() * 1000
    for field in ("watcherHeartbeat", "watchdogHeartbeat"):
        if not isinstance(state.get(field), (int, float)):
            raise HarnessError("vite_watcher_unreliable", f"missing {field}")
        age_ms = now_ms - float(state[field])
        if age_ms > 3000 or age_ms < -5000:
            raise HarnessError("vite_watcher_unreliable", f"{field} stale: age_ms={age_ms:.0f}")
    if sorted(state.get("coverage") or []) != sorted(vite["manifest"]["parents"]):
        raise HarnessError("vite_watcher_unreliable", "watcher coverage mismatch")
    if state.get("watcherCoverageComplete") is not True:
        raise HarnessError("vite_watcher_unreliable", "watcher coverage incomplete")
    if not isinstance(state.get("inotifyFds"), int) or state["inotifyFds"] < 1:
        raise HarnessError("vite_watcher_unreliable", f"inotifyFds={state.get('inotifyFds')}")
    if not isinstance(state.get("inotifyWatches"), int) or state["inotifyWatches"] < len(vite["manifest"]["parents"]):
        raise HarnessError("vite_watcher_unreliable", f"inotifyWatches={state.get('inotifyWatches')}")
    if not isinstance(state.get("verifyDurationMs"), (int, float)) or state["verifyDurationMs"] > 1500:
        raise HarnessError("vite_watcher_unreliable", f"verifyDurationMs={state.get('verifyDurationMs')}")
    return state


def start_vite(run_root: str, frontend_dir: str, backend_port: int, vite_port: int, run_id: str) -> dict:
    vite_bin = os.path.join(frontend_dir, "node_modules", ".bin", "vite")
    vite_js = os.path.realpath(os.path.join(frontend_dir, "node_modules", "vite", "bin", "vite.js"))
    node_bin = shutil.which("node")
    if not node_bin or not os.path.isfile(node_bin):
        raise HarnessError("unsupported_vite", "node binary not found")
    if not os.path.isfile(vite_js):
        raise HarnessError("unsupported_vite", f"vite cli entry missing: {vite_js}")
    frozen = generate_vite_frozen(run_root, frontend_dir, backend_port, vite_port)
    home_dir = os.path.join(run_root, "home-vite")
    for sub in ("", ".config", ".cache", "tmp"):
        os.makedirs(os.path.join(home_dir, sub) if sub else home_dir, 0o700, exist_ok=True)
    log_path = os.path.join(run_root, "logs", "vite.log")
    log_file = open(log_path, "wb")
    env = {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "HOME": home_dir,
        "XDG_CONFIG_HOME": os.path.join(home_dir, ".config"),
        "XDG_CACHE_HOME": os.path.join(home_dir, ".cache"),
        "TMPDIR": os.path.join(home_dir, "tmp"),
        "WB_E2E_RUN_ID": run_id,
        "WB_E2E_ROLE": "vite",
        "VITE_API_TARGET": f"http://127.0.0.1:{backend_port}",
        "WB_E2E_VITE_MANIFEST": frozen["manifestPath"],
        "WB_E2E_GUARD_STATE_FILE": frozen["guardStateFile"],
        "WB_E2E_GUARD_LOG": frozen["guardLog"],
        "WB_E2E_GUARD_FILE": frozen["guardCopy"],
        "WB_E2E_GUARD_LOADER": frozen["loaderCopy"],
        "WB_E2E_GUARD_ALLOWED_ROOTS": json.dumps(frozen["allowedRoots"]),
        "WB_E2E_VITE_CONFIG_DIGEST": frozen["configDigest"],
        "NODE_OPTIONS": f"--import={frozen['guardCopy']}",
    }
    proc = subprocess.Popen(
        [
            node_bin,
            vite_js,
            "--config",
            frozen["frozenConfig"],
            "--host",
            "127.0.0.1",
            "--port",
            str(vite_port),
            "--strictPort",
        ],
        cwd=frontend_dir,
        env=env,
        stdout=log_file,
        stderr=subprocess.STDOUT,
        start_new_session=True,
    )
    log_file.close()
    try:
        starttime = read_proc_stat_starttime(proc.pid)
    except FileNotFoundError as exc:
        raise HarnessError("vite_start_failed", "vite exited immediately") from exc
    try:
        deadline = time.monotonic() + 60
        ready = None
        while time.monotonic() < deadline:
            if proc.poll() is not None:
                tail = Path(log_path).read_text(encoding="utf-8", errors="replace")[-500:]
                raise HarnessError("vite_start_failed", f"vite exited with {proc.returncode}: {tail}")
            try:
                status, body, _hdr = http_get(f"http://127.0.0.1:{vite_port}/", "")
                if status == 200 and b'id="app"' in body and b"@vite/client" in body:
                    ready = True
                    break
            except Exception:  # noqa: BLE001
                pass
            time.sleep(0.1)
        if not ready:
            raise HarnessError("vite_start_failed", "vite dev server readiness timeout")
        st = os.stat(f"/proc/{proc.pid}")
        if st.st_uid != os.getuid():
            raise HarnessError("vite_identity_failed", "uid mismatch")
        cmd = proc_cmdline(proc.pid)
        if frozen["frozenConfig"] not in cmd:
            raise HarnessError("vite_identity_failed", f"cmdline missing frozen config: {cmd}")
        cwd = os.readlink(f"/proc/{proc.pid}/cwd")
        if os.path.realpath(cwd) != os.path.realpath(frontend_dir):
            raise HarnessError("vite_identity_failed", f"cwd mismatch: {cwd}")
        envp = proc_environ(proc.pid)
        if (
            envp.get("WB_E2E_RUN_ID") != run_id
            or envp.get("WB_E2E_ROLE") != "vite"
            or envp.get("VITE_API_TARGET") != f"http://127.0.0.1:{backend_port}"
            or frozen["guardCopy"] not in envp.get("NODE_OPTIONS", "")
            or envp.get("WB_E2E_GUARD_LOADER") != frozen["loaderCopy"]
            or envp.get("WB_E2E_GUARD_ALLOWED_ROOTS") != json.dumps(frozen["allowedRoots"])
            or envp.get("WB_E2E_VITE_CONFIG_DIGEST") != frozen["configDigest"]
        ):
            raise HarnessError("vite_identity_failed", "env runId/role/VITE_API_TARGET/guard mismatch")
        allowed_env_exact = {
            "PATH",
            "HOME",
            "XDG_CONFIG_HOME",
            "XDG_CACHE_HOME",
            "TMPDIR",
            "VITE_API_TARGET",
            "NODE_OPTIONS",
        }
        allowed_env_prefixes = ("WB_E2E_",)
        for key in envp:
            if key in allowed_env_exact or key.startswith(allowed_env_prefixes):
                continue
            raise HarnessError("vite_env_leak", f"unexpected env key outside whitelist: {key}")
        sock = verify_socket_ownership(vite_port, proc.pid)
        deadline = time.monotonic() + 10
        guard_state = None
        while time.monotonic() < deadline:
            if os.path.isfile(frozen["guardStateFile"]):
                guard_state = read_vite_guard_state(frozen)
                if guard_state.get("guardStatus") == "ok":
                    break
            time.sleep(0.1)
        if not guard_state:
            raise HarnessError("vite_guard_unavailable", "guard state not ready")
        verify_vite_manifest_unchanged(frozen)
        children = proc_descendants(proc.pid)
        esbuild_children = []
        for child in children:
            try:
                ccmd = proc_cmdline(child)
                cenv = proc_environ(child)
                cexp = os.readlink(f"/proc/{child}/exe")
            except (FileNotFoundError, ProcessLookupError, PermissionError):
                continue
            is_esbuild = (
                "esbuild" in os.path.basename(cexp).lower()
                and any("--service=0.21.5" in a for a in ccmd)
                and "--ping" in ccmd
                and cenv.get("WB_E2E_RUN_ID") == run_id
                and cenv.get("WB_E2E_ROLE") == "vite"
            )
            if not is_esbuild:
                raise HarnessError("vite_child_unexpected", f"unexpected vite child pid={child} cmd={ccmd} exe={cexp}")
            esbuild_children.append(child)
    except Exception:
        try:
            cleanup_process_tree(proc.pid, starttime, run_id, "vite")
        except Exception:  # noqa: BLE001
            pass
        try:
            proc.wait(timeout=2)
        except Exception:  # noqa: BLE001
            pass
        raise
    vite = {
        **frozen,
        "pid": proc.pid,
        "proc": proc,
        "starttime": starttime,
        "runId": run_id,
        "port": vite_port,
        "log": log_path,
        "socket": sock,
        "guardState": guard_state,
        "esbuildChildren": esbuild_children,
    }
    return vite


def verify_vite_proxy_identity(vite: dict, backend_port: int, nonce: str) -> dict:
    base = f"http://127.0.0.1:{vite['port']}"
    direct_base = f"http://127.0.0.1:{backend_port}"
    token = vite["instanceToken"]
    bad_status, _, _ = http_get(base + "/__e2e/vite-identity", "")
    if bad_status != 403:
        raise HarnessError("vite_identity_failed", f"missing nonce status={bad_status}")
    bad_status, _, _ = http_get(base + "/__e2e/vite-identity", "short")
    if bad_status != 403:
        raise HarnessError("vite_identity_failed", f"bad nonce status={bad_status}")
    fake_nonce = "b" * 64
    status, body, hdr = http_get(base + "/__e2e/vite-identity", fake_nonce)
    if status != 200:
        raise HarnessError("vite_identity_failed", f"vite identity status={status}")
    if fake_nonce.encode() in body:
        raise HarnessError("vite_identity_failed", "vite identity echoed nonce")
    vinfo = json.loads(body)
    expected_keys = {"instanceToken", "configDigest", "proxyRoutes", "guardStatus", "watcherHeartbeat", "startedAt"}
    if set(vinfo.keys()) != expected_keys:
        raise HarnessError("vite_identity_failed", f"vite identity keys={sorted(vinfo.keys())}")
    if (
        vinfo.get("instanceToken") != token
        or vinfo.get("configDigest") != vite["configDigest"]
        or vinfo.get("proxyRoutes") != vite["proxyRoutes"]
        or vinfo.get("guardStatus") != "ok"
        or not isinstance(vinfo.get("watcherHeartbeat"), (int, float))
        or time.time() * 1000 - float(vinfo["watcherHeartbeat"]) > 3000
    ):
        raise HarnessError("vite_identity_failed", f"unexpected vite identity: {vinfo}")
    status, direct_body, direct_hdr = http_get(direct_base + "/api/__e2e/identity", nonce)
    if status != 200:
        raise HarnessError("proxy_identity_mismatch", f"direct identity status={status}")
    status, proxy_body, proxy_hdr = http_get(base + "/api/__e2e/identity", nonce)
    if status != 200:
        raise HarnessError("proxy_identity_mismatch", f"proxy identity status={status}")
    if nonce.encode() in proxy_body or nonce.encode() in direct_body:
        raise HarnessError("proxy_identity_mismatch", "identity leaked nonce")
    if json.loads(direct_body) != json.loads(proxy_body):
        raise HarnessError("proxy_identity_mismatch", "proxy identity differs from direct")
    if header_value(proxy_hdr, "X-Workbench-E2E-Vite-Instance") != token:
        raise HarnessError("proxy_identity_mismatch", "missing/wrong proxy instance token header")
    if header_value(direct_hdr, "X-Workbench-E2E-Vite-Instance") is not None:
        raise HarnessError("proxy_identity_mismatch", "direct response unexpectedly has proxy token header")
    status, direct_routes_body, _ = http_get(direct_base + "/api/__e2e/routes", nonce)
    status2, proxy_routes_body, proxy_routes_hdr = http_get(base + "/api/__e2e/routes", nonce)
    if status != 200 or status2 != 200 or json.loads(direct_routes_body) != json.loads(proxy_routes_body):
        raise HarnessError("proxy_route_mismatch", "routes list differs via proxy")
    if header_value(proxy_routes_hdr, "X-Workbench-E2E-Vite-Instance") != token:
        raise HarnessError("proxy_route_mismatch", "routes response missing proxy token header")
    direct_routes = json.loads(direct_routes_body)
    routes_list = direct_routes.get("routes") or []
    if not routes_list:
        raise HarnessError("proxy_route_mismatch", "route list is empty")

    def concrete_path(pattern: str) -> str:
        segs = pattern.strip("/").split("/")
        out = []
        for seg in segs:
            if seg.startswith("{") and seg.endswith("}"):
                inner = seg[1:-1]
                name, _, typ = inner.partition(":")
                if name == "token":
                    out.append("e2e-probe-token")
                elif typ in ("uint64", "int", "int64", "uint", "uint32"):
                    out.append("1")
                else:
                    out.append("e2e-probe")
            else:
                out.append(seg)
        return "/" + "/".join(out)

    probes = {}
    for route in routes_list:
        method = route.get("method")
        pattern = route.get("pathPattern")
        if not method or not pattern:
            raise HarnessError("proxy_route_mismatch", f"route entry invalid: {route}")
        path = concrete_path(pattern)
        q = urllib.parse.urlencode({"method": method, "path": path})
        st, db, dh = http_get(direct_base + "/api/__e2e/route-probe?" + q, nonce)
        st2, pb, ph = http_get(base + "/api/__e2e/route-probe?" + q, nonce)
        if st != 200 or st2 != 200:
            raise HarnessError("proxy_route_mismatch", f"probe {method} {path} status direct={st} proxy={st2}")
        dj, pj = json.loads(db), json.loads(pb)
        if dj != pj:
            raise HarnessError("proxy_route_mismatch", f"probe {method} {path} differs via proxy")
        if pj.get("matchedPattern") != pattern or pj.get("routeID") != route.get("routeID"):
            raise HarnessError("proxy_route_mismatch", f"probe {method} {path} pattern mismatch: {pj}")
        if header_value(ph, "X-Workbench-E2E-Vite-Instance") != token:
            raise HarnessError("proxy_route_mismatch", f"probe {pattern} missing proxy token header")
        if header_value(dh, "X-Workbench-E2E-Vite-Instance") is not None:
            raise HarnessError("proxy_route_mismatch", f"direct probe {pattern} unexpectedly has proxy token header")
        probes[f"{method} {pattern}"] = {
            "path": path,
            "routeID": pj.get("routeID"),
            "matchedPattern": pj.get("matchedPattern"),
            "probeSignature": pj.get("probeSignature"),
        }
    st, ub, uh = http_get(base + "/api/__e2e/no-such-endpoint", nonce)
    if b'id="app"' in ub or "text/html" in (header_value(uh, "Content-Type") or "").lower():
        raise HarnessError("proxy_route_mismatch", "unknown /api fell through to Vite HTML")
    if header_value(uh, "X-Workbench-E2E-Vite-Instance") != token:
        raise HarnessError("proxy_route_mismatch", "unknown /api response missing proxy token header")
    return {
        "viteIdentity": vinfo,
        "identityMatchesDirect": True,
        "routesMatchDirect": True,
        "probes": probes,
        "unknownApiStatus": st,
    }


def _proc_stat_state_fields(pid: int) -> tuple[str, int]:
    data = Path(f"/proc/{pid}/stat").read_text(encoding="utf-8", errors="replace")
    end = data.rfind(")")
    fields = data[end + 2 :].split()
    return fields[0], int(fields[19])


def _proc_alive(pid: int) -> bool:
    try:
        state, _ = _proc_stat_state_fields(pid)
    except (FileNotFoundError, ProcessLookupError, IndexError, ValueError, PermissionError):
        return False
    return state not in ("Z", "X")


def verify_proc_member(
    pid: int,
    expected_starttime: int | None,
    run_id: str | None,
    role: str | None,
    uid: int | None = None,
    exe_fragment: str | None = None,
) -> tuple[bool, str]:
    if uid is None:
        uid = os.getuid()
    try:
        st = os.stat(f"/proc/{pid}")
    except FileNotFoundError:
        return False, "gone"
    except PermissionError as exc:
        return False, f"stat denied: {exc}"
    if st.st_uid != uid:
        return False, f"uid {st.st_uid} != {uid}"
    try:
        state, cur_start = _proc_stat_state_fields(pid)
    except (FileNotFoundError, ProcessLookupError, IndexError, ValueError):
        return False, "gone"
    if state in ("Z", "X"):
        return False, "zombie"
    if expected_starttime is not None and cur_start != expected_starttime:
        return False, f"starttime {cur_start} != {expected_starttime}"
    try:
        env = proc_environ(pid)
    except (FileNotFoundError, ProcessLookupError, PermissionError) as exc:
        return False, f"environ: {exc}"
    if run_id is not None and env.get("WB_E2E_RUN_ID") != run_id:
        return False, "runId mismatch"
    if role is not None and env.get("WB_E2E_ROLE") != role:
        return False, "role mismatch"
    if exe_fragment is not None:
        try:
            exe = os.readlink(f"/proc/{pid}/exe")
        except OSError as exc:
            return False, f"exe: {exc}"
        if exe_fragment not in os.path.basename(exe).lower():
            return False, f"exe {exe}"
    return True, "ok"


def verify_chrome_member(pid: int, expected_starttime: int | None, run_id: str, profile_dir: str) -> tuple[bool, str]:
    """Chrome 子进程会重写 environ（/proc/pid/environ 不可用），改按 exe+cmdline profile+UID/starttime 或 wrapper helper 校验。"""
    try:
        st = os.stat(f"/proc/{pid}")
    except FileNotFoundError:
        return False, "gone"
    except PermissionError as exc:
        return False, f"stat denied: {exc}"
    if st.st_uid != os.getuid():
        return False, f"uid {st.st_uid} != {os.getuid()}"
    try:
        state, cur_start = _proc_stat_state_fields(pid)
    except (FileNotFoundError, ProcessLookupError, IndexError, ValueError):
        return False, "gone"
    if state in ("Z", "X"):
        return False, "zombie"
    if expected_starttime is not None and cur_start != expected_starttime:
        return False, f"starttime {cur_start} != {expected_starttime}"
    try:
        exe = os.readlink(f"/proc/{pid}/exe")
        cmd = proc_cmdline(pid)
    except OSError as exc:
        return False, f"exe/cmd: {exc}"
    base = os.path.basename(exe).lower()
    if "chrom" in base:
        profile_arg = f"--user-data-dir={profile_dir}"
        if any(profile_arg in arg for arg in cmd):
            return True, "ok"
        return False, f"chrome cmdline missing profile: {cmd[:4]}"
    if base == "cat" and cmd == ["cat"]:
        try:
            env = proc_environ(pid)
        except (FileNotFoundError, ProcessLookupError, PermissionError) as exc:
            return False, f"environ: {exc}"
        if env.get("WB_E2E_RUN_ID") == run_id and env.get("WB_E2E_ROLE") == "chrome":
            return True, "ok"
        return False, "chrome helper env mismatch"
    return False, f"exe {exe}"


def _signal_verified(pid: int, sig: int, verifier) -> bool:
    if not _proc_alive(pid):
        return False
    ok, _reason = verifier(pid, None)
    if not ok:
        return False
    if hasattr(os, "pidfd_open") and hasattr(signal, "pidfd_send_signal"):
        fd = os.pidfd_open(pid)
        try:
            ok2, _ = verifier(pid, None)
            if not ok2:
                return False
            signal.pidfd_send_signal(fd, sig)
            return True
        finally:
            os.close(fd)
    try:
        os.kill(pid, sig)
        return True
    except (ProcessLookupError, PermissionError):
        return False


def cleanup_process_tree(
    root_pid: int,
    root_starttime: int,
    run_id: str | None,
    role: str,
    exe_fragment: str | None = None,
    term_timeout: float = 5.0,
    chrome_profile: str | None = None,
) -> dict:
    result: dict = {
        "terminated": True,
        "forcedKill": False,
        "unverified": [],
        "members": [],
        "terminationVerified": True,
    }
    if not _proc_alive(root_pid):
        return result
    if role == "chrome" and chrome_profile:

        def verifier(pid: int, expected_starttime: int | None) -> tuple[bool, str]:
            if pid == root_pid:
                return verify_proc_member(pid, expected_starttime, run_id, role, None, exe_fragment)
            return verify_chrome_member(pid, expected_starttime, run_id or "", chrome_profile)

    else:

        def verifier(pid: int, expected_starttime: int | None) -> tuple[bool, str]:
            return verify_proc_member(pid, expected_starttime, run_id, role, None, exe_fragment)

    ok, reason = verifier(root_pid, root_starttime)
    if not ok:
        if not _proc_alive(root_pid):
            return result
        result["unverified"].append({"pid": root_pid, "reason": reason})
        result["terminated"] = False
        result["terminationVerified"] = False
        return result
    members: dict[int, int] = {root_pid: root_starttime}
    for child in proc_descendants(root_pid):
        if not _proc_alive(child):
            continue
        cok, creason = verifier(child, None)
        if cok:
            try:
                st = _proc_stat_state_fields(child)[1]
                # 重新用 verifier 校验（包含 starttime 约束）
                cok2, _ = verifier(child, st)
                if cok2:
                    members[child] = st
                    continue
            except (FileNotFoundError, ProcessLookupError):
                continue
        if _proc_alive(child):
            result["unverified"].append({"pid": child, "reason": creason})
    ordered = [pid for pid in members if pid != root_pid] + ([root_pid] if root_pid in members else [])

    def verify_member(pid: int, expected_starttime: int | None) -> tuple[bool, str]:
        return verifier(pid, members.get(pid) if expected_starttime is None else expected_starttime)

    for pid in ordered:
        if _proc_alive(pid):
            _signal_verified(pid, signal.SIGTERM, verify_member)
    deadline = time.monotonic() + term_timeout
    while time.monotonic() < deadline:
        if not any(_proc_alive(pid) for pid in members):
            break
        try:
            os.waitpid(root_pid, os.WNOHANG)
        except ChildProcessError:
            pass
        time.sleep(0.05)
    for pid in ordered:
        if not _proc_alive(pid):
            continue
        ok2, _ = verify_member(pid, members[pid])
        if not ok2:
            continue
        if _signal_verified(pid, signal.SIGKILL, verify_member):
            result["forcedKill"] = True
    deadline = time.monotonic() + 2.0
    while time.monotonic() < deadline:
        if not any(_proc_alive(pid) for pid in members):
            break
        time.sleep(0.05)
    try:
        os.waitpid(root_pid, os.WNOHANG)
    except ChildProcessError:
        pass
    for pid, st in members.items():
        alive = _proc_alive(pid)
        result["members"].append({"pid": pid, "starttime": st, "terminated": not alive})
        if alive:
            result["terminated"] = False
    if result["unverified"]:
        result["terminated"] = False
    result["terminationVerified"] = result["terminated"] and not result["unverified"]
    return result


def cleanup_chrome(chrome: dict | None) -> dict | None:
    if not chrome:
        return None
    result = cleanup_process_tree(
        chrome["pid"],
        chrome["starttime"],
        chrome.get("runId"),
        "chrome",
        exe_fragment="chrom",
        chrome_profile=chrome.get("profile"),
    )
    try:
        chrome["proc"].wait(timeout=2)
    except Exception:  # noqa: BLE001
        pass
    result["pageTermination"] = "forced_tree_termination"
    return result


def cleanup_vite(vite: dict | None) -> dict | None:
    if not vite:
        return None
    result = cleanup_process_tree(vite["pid"], vite["starttime"], vite.get("runId"), "vite")
    try:
        vite["proc"].wait(timeout=2)
    except Exception:  # noqa: BLE001
        pass
    return result


def cleanup_process(pid: int, expected_starttime: int, run_id: str | None = None, role: str | None = None) -> dict:
    return cleanup_process_tree(pid, expected_starttime, run_id, role or "")


def find_procs_with_env(run_id: str) -> list[int]:
    found: list[int] = []
    needle = f"WB_E2E_RUN_ID={run_id}".encode()
    for entry in os.listdir("/proc"):
        if not entry.isdigit():
            continue
        pid = int(entry)
        try:
            raw = Path(f"/proc/{pid}/environ").read_bytes()
        except (FileNotFoundError, ProcessLookupError, PermissionError):
            continue
        if needle in raw.split(b"\0"):
            found.append(pid)
    return sorted(found)


def verify_cleanup_residual(
    run_id: str | None,
    backend_port: int | None,
    cdp_port: int | None,
    stub_port: int | None = None,
    vite_port: int | None = None,
) -> dict:
    residual_procs = find_procs_with_env(run_id) if run_id else []
    residual_ports = {}
    for label, port in (("backend", backend_port), ("cdp", cdp_port), ("ai-stub", stub_port), ("vite", vite_port)):
        if port:
            inodes = parse_listen_inodes(port)
            if inodes:
                residual_ports[label] = sorted(inodes)
    clean = not residual_procs and not residual_ports
    return {"clean": clean, "residualProcs": residual_procs, "residualPorts": residual_ports}


def run_harness(
    binary: str,
    timeout: float,
    keep: bool,
    ai_mode: str = "off",
    mode: str = "b",
    fault_inject: str | None = None,
) -> int:
    checks: list[dict] = []
    run_root = None
    proc = None
    proc_identity = None
    spawned_starttime = None
    chrome = None
    stub = None
    vite = None
    run_id = None
    port = None
    stub_port = None
    vite_port = None
    frontend_dir = str(Path(__file__).resolve().parents[3])
    global _RUN_STATE
    state = RunState()
    _RUN_STATE = state
    prev_handlers: dict[int, object] = {}

    def _handle_signal(signum, frame):  # noqa: ANN001
        if state.cleanup_started:
            return
        state.abort(f"signal {signum}")
        raise HarnessError("aborted", f"received signal {signum}")

    for _sig in (signal.SIGINT, signal.SIGTERM):
        try:
            prev_handlers[_sig] = signal.getsignal(_sig)
            signal.signal(_sig, _handle_signal)
        except (ValueError, OSError):
            pass
    summary: dict = {"checks": checks, "aiMode": ai_mode, "mode": mode.upper()}
    exit_code = 1
    try:
        root_fd = -1
        run_root, root_fd = create_run_root()
        try:
            env_info = check_result(checks, "environment", check_environment)
            data_dir = os.path.join(run_root, "data")
            db_path, db_dev, db_ino, dir_dev, dir_ino = check_result(
                checks, "create_fresh_db", lambda: create_fresh_db(data_dir, root_fd)
            )
            nonce = secrets.token_hex(32)
            run_id = secrets.token_hex(12)
            setup_token = secrets.token_hex(32)
            admin_password = secrets.token_urlsafe(18)
            port = allocate_loopback_port()
            if ai_mode == "local-stub":
                stub_port = allocate_loopback_port()
                while stub_port == port:
                    stub_port = allocate_loopback_port()
            if mode == "a":
                vite_port = allocate_loopback_port()
                while vite_port in (port, stub_port):
                    vite_port = allocate_loopback_port()
            _cfg_text, raw = render_config(
                run_root,
                db_path,
                port,
                run_id,
                nonce,
                setup_token,
                db_dev,
                db_ino,
                dir_dev,
                dir_ino,
                ai_mode=ai_mode,
                stub_port=stub_port,
            )
            cfg_path = write_config_exclusive(run_root, root_fd, raw)
            expected_fields = {
                "host": "127.0.0.1",
                "port": port,
                "run_id": run_id,
                "instance_nonce": nonce,
                "init_guard": "true",
                "expected_db_dev": db_dev,
                "expected_db_ino": db_ino,
                "expected_db_dir_dev": dir_dev,
                "expected_db_dir_ino": dir_ino,
                "path": db_path,
            }
            cfg_info = check_result(
                checks,
                "preflight_config",
                lambda: preflight_config_fields(cfg_path, expected_fields),
            )
            ai_cfg_info = check_result(
                checks,
                "preflight_ai_config",
                lambda: preflight_ai_config(cfg_path, ai_mode, stub_port, port),
            )
        finally:
            if root_fd >= 0:
                os.close(root_fd)

        for sub in ("home-backend", "logs", "static", "artifacts"):
            os.makedirs(os.path.join(run_root, sub), 0o700)
        if ai_mode == "local-stub":
            try:
                stub = start_ai_stub(run_root, run_id, stub_port)
            except HarnessError as exc:
                status = "UNSUPPORTED" if exc.code.startswith("unsupported") else "FAIL"
                checks.append({"name": "ai_stub_start", "status": status, "detail": f"{exc.code}: {exc.message}"})
                raise
            checks.append(
                {
                    "name": "ai_stub_start",
                    "status": "PASS",
                    "detail": {"pid": stub["pid"], "port": stub["port"], "role": "ai-stub", "socket": stub["socket"]},
                }
            )
            record_member(run_root, run_id, "ai-stub", stub["pid"], stub["starttime"], port=stub["port"])
            summary["aiStub"] = {
                "pid": stub["pid"],
                "port": stub["port"],
                "role": "ai-stub",
                "socket": stub["socket"],
            }
        stdout_log = open(os.path.join(run_root, "logs", "backend.stdout.log"), "wb")
        env = {
            "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
            "HOME": os.path.join(run_root, "home-backend"),
            "XDG_CONFIG_HOME": os.path.join(run_root, "home-backend", ".config"),
            "XDG_DATA_HOME": os.path.join(run_root, "home-backend", ".local", "share"),
            "XDG_STATE_HOME": os.path.join(run_root, "home-backend", ".local", "state"),
            "XDG_CACHE_HOME": os.path.join(run_root, "home-backend", ".cache"),
            "TMPDIR": os.path.join(run_root, "tmp"),
            "WB_E2E_RUN_ID": run_id,
            "WB_E2E_ROLE": "backend",
        }
        os.makedirs(env["TMPDIR"], 0o700)
        proc = subprocess.Popen(
            [binary, "-config", cfg_path],
            cwd=run_root,
            env=env,
            stdout=stdout_log,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )
        stdout_log.close()
        spawned_starttime = read_proc_stat_starttime(proc.pid)
        record_member(run_root, run_id, "backend", proc.pid, spawned_starttime, port=port, config_path=cfg_path)

        listen_wait = check_result(
            checks, "wait_for_listen", lambda: wait_for_listen(proc.pid, port, timeout)
        )
        proc_identity = check_result(
            checks,
            "process_identity",
            lambda: proc_pid_identity(proc.pid, run_root, run_id, "backend", cfg_path),
        )
        sock_info = check_result(
            checks, "socket_ownership", lambda: verify_socket_ownership(port, proc.pid)
        )
        db_fd_info = check_result(
            checks,
            "db_fd_identity",
            lambda: verify_db_fd_identity(proc.pid, db_path, db_dev, db_ino),
        )
        canonical_db_path = os.path.realpath(db_path)
        db_path_hash = hashlib.sha256((nonce + "\n" + canonical_db_path).encode()).hexdigest()
        expected_identity = {
            "run_id": run_id,
            "pid": proc.pid,
            "listen_address": f"127.0.0.1:{port}",
            "config_sha256": cfg_info["sha256"],
            "db_path_hash": db_path_hash,
        }
        identity = check_result(
            checks, "identity_probe", lambda: verify_identity(port, nonce, expected_identity)
        )
        route_info = check_result(
            checks, "route_probe", lambda: verify_route_probe(port, nonce)
        )
        readiness = check_result(
            checks, "service_readiness", lambda: verify_service_readiness(port)
        )
        if fault_inject == "runtime-abort":
            state.abort("fault injection: runtime-abort")
            checks.append(
                {
                    "name": "fault_inject_runtime_abort",
                    "status": PASS,
                    "detail": state.snapshot(),
                }
            )
            raise HarnessError("aborted", "fault injection: runtime-abort")
        vite_ready = None
        if mode == "a":
            try:
                vite = start_vite(run_root, frontend_dir, port, vite_port, run_id)
            except HarnessError as exc:
                status = "UNSUPPORTED" if exc.code.startswith("unsupported") else "FAIL"
                checks.append({"name": "vite_start", "status": status, "detail": f"{exc.code}: {exc.message}"})
                raise
            checks.append(
                {
                    "name": "vite_start",
                    "status": "PASS",
                    "detail": {
                        "pid": vite["pid"],
                        "port": vite["port"],
                        "role": "vite",
                        "socket": vite["socket"],
                        "esbuildChildren": vite["esbuildChildren"],
                    },
                }
            )
            record_member(run_root, run_id, "vite", vite["pid"], vite["starttime"], port=vite_port)
            summary["vite"] = {
                "pid": vite["pid"],
                "port": vite["port"],
                "role": "vite",
                "socket": vite["socket"],
                "configDigest": vite["configDigest"],
                "frozenConfig": vite["frozenConfig"],
                "manifestFiles": len(vite["manifest"]["files"]),
                "manifestTrees": [{"path": t["path"], "kind": t["kind"]} for t in vite["manifest"]["trees"]],
                "manifestDigest": vite["configDigest"],
                "watcherCoverage": vite["manifest"]["parents"],
                "esbuildChildren": vite["esbuildChildren"],
                "instanceToken": vite["instanceToken"],
            }
            vite_ready = check_result(
                checks,
                "vite_readiness",
                lambda: verify_vite_proxy_identity(vite, port, nonce),
            )
        init_info = check_result(
            checks,
            "phase_i_initialize",
            lambda: phase_i_initialize(
                port,
                nonce,
                expected_identity,
                setup_token,
                admin_password,
                db_path,
                db_dev,
                db_ino,
                proc.pid,
                stub,
            ),
        )
        vite_post_init = None
        if mode == "a":
            def _vite_post_init():
                verify_vite_manifest_unchanged(vite)
                guard_state = read_vite_guard_state(vite)
                return verify_vite_proxy_identity(vite, port, nonce) | {
                    "watcherSeq": guard_state.get("watcherSeq"),
                    "guardStatus": guard_state.get("guardStatus"),
                }
            vite_post_init = check_result(checks, "vite_post_init_guard", _vite_post_init)
        chrome = start_chrome(run_root, run_id)
        record_member(run_root, run_id, "chrome", chrome["pid"], chrome["starttime"], port=chrome["port"])
        browser_base = f"http://127.0.0.1:{vite_port}" if mode == "a" else f"http://127.0.0.1:{port}"
        chrome_ui = check_result(
            checks,
            "chrome_login_ui",
            lambda: run_chrome_login_ui(
                port,
                chrome,
                "admin@example.com",
                admin_password,
                base_url=browser_base,
                expected_origin=browser_base,
            ),
        )
        vite_post_ui = None
        if mode == "a":
            def _vite_post_ui():
                verify_vite_manifest_unchanged(vite)
                guard_state = read_vite_guard_state(vite)
                identity_after = verify_vite_proxy_identity(vite, port, nonce)
                return {
                    "identityMatchesDirect": identity_after["identityMatchesDirect"],
                    "routesMatchDirect": identity_after["routesMatchDirect"],
                    "watcherSeq": guard_state.get("watcherSeq"),
                    "violations": guard_state.get("violations"),
                }
            vite_post_ui = check_result(checks, "vite_post_ui_guard", _vite_post_ui)
        fault_info = None
        if fault_inject == "vite-config":
            if vite is None:
                raise HarnessError("fault_injection_failed", "vite-config fault requires --mode a")
            frozen_path = vite["frozenConfig"]
            os.chmod(frozen_path, 0o644)
            with open(frozen_path, "ab") as f:
                f.write(b"\n// harness fault injection: frozen config tampered\n")
            deadline = time.monotonic() + 6
            detected = False
            guard_tail = None
            while time.monotonic() < deadline:
                if vite["proc"].poll() is not None:
                    detected = True
                try:
                    guard_tail = json.loads(Path(vite["guardStateFile"]).read_text(encoding="utf-8"))
                    if guard_tail.get("guardStatus") == "violation" or guard_tail.get("violations"):
                        detected = True
                except Exception:  # noqa: BLE001
                    pass
                if detected:
                    break
                time.sleep(0.1)
            if not detected:
                raise HarnessError("fault_injection_failed", "frozen config tamper was not detected by guard/watcher")
            state.abort("vite config tamper detected (fault injection)")
            fault_info = {
                "kind": "vite-config",
                "detected": True,
                "viteExited": vite["proc"].poll() is not None,
                "guardStatus": (guard_tail or {}).get("guardStatus"),
                "violations": (guard_tail or {}).get("violations"),
            }
            checks.append({"name": "fault_inject_vite_config", "status": "PASS", "detail": fault_info})
        summary.update(
            {
                "runRoot": run_root,
                "backendPid": proc.pid,
                "listenWaitSeconds": listen_wait,
                "environment": env_info,
                "processIdentity": proc_identity,
                "socket": sock_info,
                "dbFd": db_fd_info,
                "identity": identity,
                "routes": route_info,
                "serviceReadiness": readiness,
                "init": init_info,
                "preflightAiConfig": ai_cfg_info,
                "viteReadiness": vite_ready,
                "vitePostInit": vite_post_init,
                "chromeLoginUi": chrome_ui,
                "vitePostUi": vite_post_ui,
                "faultInjection": fault_info,
                "phase": (
                    "UI_LOGIN_AI_STUB_MODE_A"
                    if mode == "a" and ai_mode == "local-stub"
                    else "UI_LOGIN_MODE_A"
                    if mode == "a"
                    else "UI_LOGIN_AI_STUB"
                    if ai_mode == "local-stub"
                    else "UI_LOGIN_PASSED"
                ),
            }
        )
        exit_code = 0
    except HarnessError as e:
        summary["error"] = f"{e.code}: {e.message}"
        if e.code in ABORT_ERROR_CODES:
            state.abort(f"{e.code}: {e.message}")
    except Exception as e:  # noqa: BLE001
        summary["error"] = f"unexpected: {type(e).__name__}: {e}"
    finally:
        state.enter_cleanup()
        cdp_port = chrome["port"] if chrome else None
        chrome_cleanup_ok = True
        if chrome is not None:
            try:
                summary["chromeCleanup"] = cleanup_chrome(chrome)
            except Exception as e:  # noqa: BLE001
                summary["chromeCleanup"] = {"terminated": False, "error": str(e)}
            chrome_cleanup_ok = bool(summary["chromeCleanup"].get("terminated"))
            chrome = None
        vite_cleanup_ok = True
        if vite is not None:
            try:
                summary["viteCleanup"] = cleanup_vite(vite)
            except Exception as e:  # noqa: BLE001
                summary["viteCleanup"] = {"terminated": False, "error": str(e)}
            vite_cleanup_ok = bool(summary["viteCleanup"].get("terminated"))
            try:
                if vite["proc"].poll() is None and vite_cleanup_ok:
                    vite["proc"].wait(timeout=2)
            except Exception:  # noqa: BLE001
                pass
            vite = None
        stub_cleanup_ok = True
        if stub is not None:
            try:
                summary["aiStubCleanup"] = cleanup_process(stub["pid"], stub["starttime"], run_id, "ai-stub")
            except Exception as e:  # noqa: BLE001
                summary["aiStubCleanup"] = {"terminated": False, "error": str(e)}
            stub_cleanup_ok = bool(summary["aiStubCleanup"].get("terminated"))
            try:
                if stub["proc"].poll() is None and stub_cleanup_ok:
                    stub["proc"].wait(timeout=2)
            except Exception:  # noqa: BLE001
                pass
            stub = None
        if proc is not None:
            verified_starttime = proc_identity["starttime"] if proc_identity is not None else spawned_starttime
            if verified_starttime is not None:
                cleanup = cleanup_process(proc.pid, verified_starttime, run_id, "backend")
            else:
                cleanup = {"terminated": False, "note": "process starttime unavailable; not killing"}
            if proc.poll() is None and cleanup.get("terminated"):
                try:
                    proc.wait(timeout=2)
                except Exception:  # noqa: BLE001
                    pass
            summary["cleanup"] = cleanup
        residual = verify_cleanup_residual(run_id, port, cdp_port, stub_port, vite_port)
        cleanup_ok = residual["clean"] and chrome_cleanup_ok and stub_cleanup_ok and vite_cleanup_ok
        for key in ("cleanup", "chromeCleanup", "viteCleanup", "aiStubCleanup"):
            item = summary.get(key)
            if item is not None and not (
                item.get("terminated", False) and item.get("terminationVerified", item.get("terminated", False))
            ):
                cleanup_ok = False
        if proc is not None and not summary.get("cleanup", {}).get("terminated", False):
            cleanup_ok = False
        state.finish_cleanup(cleanup_ok)
        snap = state.snapshot()
        summary["residual"] = residual
        summary["cleanupStatus"] = "CLEAN" if cleanup_ok else "CLEANUP_FAILED"
        summary["terminationVerified"] = cleanup_ok
        summary["state"] = snap["state"]
        summary["epoch"] = snap["epoch"]
        summary["statesVisited"] = snap["statesVisited"]
        summary["abortReason"] = snap["abortReason"]
        summary["outcomeUnknown"] = snap["outcomeUnknown"]
        if not cleanup_ok and exit_code == 0:
            exit_code = 1
            summary["error"] = "cleanup_failed: residual processes/ports remain"
        summary["success"] = exit_code == 0
        if run_root and os.path.isdir(run_root):
            if summary.get("chromeCleanup") is not None:
                summary["chromeCleanup"].pop("proc", None)
            pids_path = os.path.join(run_root, "pids.json")
            if os.path.isfile(pids_path):
                summary["pidsFile"] = pids_path
            artifacts_dir = os.path.join(run_root, "artifacts")
            try:
                os.makedirs(artifacts_dir, exist_ok=True)
                with open(os.path.join(artifacts_dir, "cleanup.json"), "w", encoding="utf-8") as f:
                    json.dump(
                        {
                            "cleanupStatus": summary["cleanupStatus"],
                            "terminationVerified": cleanup_ok,
                            "state": snap["state"],
                            "statesVisited": snap["statesVisited"],
                            "abortReason": snap["abortReason"],
                            "outcomeUnknown": snap["outcomeUnknown"],
                            "residual": residual,
                            "cleanup": summary.get("cleanup"),
                            "chromeCleanup": summary.get("chromeCleanup"),
                            "aiStubCleanup": summary.get("aiStubCleanup"),
                            "viteCleanup": summary.get("viteCleanup"),
                            "pids": [
                                {
                                    "role": m.get("role"),
                                    "pid": m.get("pid"),
                                    "starttime": m.get("starttime"),
                                    "port": m.get("port"),
                                }
                                for m in state.members
                            ],
                        },
                        f,
                        ensure_ascii=False,
                        indent=2,
                    )
            except OSError:
                pass
            if exit_code == 0 and not keep:
                shutil.rmtree(run_root, ignore_errors=True)
                summary["runRootRemoved"] = True
            else:
                summary["runRootPreserved"] = run_root
        print(json.dumps(summary, ensure_ascii=False, indent=2))
        for sig, handler in prev_handlers.items():
            try:
                signal.signal(sig, handler)
            except (ValueError, OSError):
                pass
        _RUN_STATE = None
    return exit_code


def main() -> int:
    parser = argparse.ArgumentParser(description="Stage 10.1A-2 Phase 1 Harness core (Phase R readonly)")
    parser.add_argument("--binary", default="build/workbench", help="path to workbench binary")
    parser.add_argument("--timeout", type=float, default=30.0, help="backend startup timeout seconds")
    parser.add_argument("--keep", action="store_true", help="keep runRoot even on success")
    parser.add_argument(
        "--ai-mode",
        default=None,
        help="AI mode override (off|local-stub); default reads WB_E2E_AI_MODE or off",
    )
    parser.add_argument(
        "--mode",
        default=os.environ.get("WB_E2E_MODE", "b"),
        choices=("b", "a"),
        help="browser mode: b=Mode B (Go embed same-origin), a=Mode A (Vite dev + /api proxy)",
    )
    parser.add_argument(
        "--fault-inject",
        default=None,
        choices=("vite-config", "runtime-abort"),
        help="optional failure injection (vite-config tampers frozen config to verify guard/watcher; runtime-abort triggers abort state machine before Phase I)",
    )
    args = parser.parse_args()
    ai_mode = args.ai_mode if args.ai_mode is not None else os.environ.get("WB_E2E_AI_MODE", "off")
    if ai_mode not in ("off", "local-stub"):
        print(
            json.dumps(
                {"success": False, "error": f"unsupported ai_mode: {ai_mode!r} (allowed: off, local-stub)"},
                ensure_ascii=False,
            )
        )
        return 1
    binary = os.path.abspath(args.binary)
    if not os.path.isfile(binary):
        print(json.dumps({"success": False, "error": f"binary not found: {binary}"}, ensure_ascii=False))
        return 1
    return run_harness(binary, args.timeout, args.keep, ai_mode, args.mode, args.fault_inject)


if __name__ == "__main__":
    sys.exit(main())
