#!/usr/bin/env python3
"""Living Pet legacy test suite runner (Stage 9.2A).

统一使用仓库内测试文件，启动本地 Vite 与无头 Chrome，按阶段执行迁移后的
7.1 / 7.2 / 7.3 / 8.2 / 8.2-R1 核心与 UI 测试，并汇总 PASS/FAIL/UNKNOWN/NOT RUN。

不安装任何依赖；缺少 Python websockets、Node、Vite 或 Chrome 时返回非零并报告 UNKNOWN。
"""

from __future__ import annotations

import argparse
import json
import os
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Optional

PASS = "PASS"
FAIL = "FAIL"
UNKNOWN = "UNKNOWN"
NOT_RUN = "NOT RUN"


@dataclass(frozen=True)
class TestCase:
    test_id: str
    label: str
    phase: str
    kind: str  # core | ui
    script_rel: str
    result_filename: str
    expected_total: int


TESTS: tuple[TestCase, ...] = (
    TestCase("7.1:core", "Stage 7.1 Runtime core", "stage7_1", "core",
             "legacy/stage7_1/run_pet7_runtime_test.py", "pet7_runtime_result.json", 50),
    TestCase("7.1:ui", "Stage 7.1 Runtime UI", "stage7_1", "ui",
             "legacy/stage7_1/test_pet7_runtime_ui.py", "pet7_runtime_ui_result.json", 14),
    TestCase("7.2:core", "Stage 7.2 core", "stage7_2", "core",
             "legacy/stage7_2/run_pet7_2_core_test.py", "pet7_2_core_result.json", 83),
    TestCase("7.2:ui", "Stage 7.2 UI", "stage7_2", "ui",
             "legacy/stage7_2/test_pet7_2_ui.py", "pet7_2_ui_result.json", 29),
    TestCase("7.3:core", "Stage 7.3 core", "stage7_3", "core",
             "legacy/stage7_3/run_pet7_3_core_test.py", "pet7_3_core_result.json", 91),
    TestCase("7.3:ui", "Stage 7.3 UI", "stage7_3", "ui",
             "legacy/stage7_3/test_pet7_3_ui.py", "pet7_3_ui_result.json", 20),
    TestCase("8.2:core", "Stage 8.2 core", "stage8_2", "core",
             "legacy/stage8_2/run_pet8_2_core_test.py", "pet8_2_core_result.json", 58),
    TestCase("8.2:ui", "Stage 8.2 UI", "stage8_2", "ui",
             "legacy/stage8_2/test_pet8_2_ui.py", "pet8_2_ui_result.json", 18),
    TestCase("8.2R1:core", "Stage 8.2-R1 core", "stage8_2_r1", "core",
             "legacy/stage8_2_r1/run_pet8_2_r1_core_test.py", "pet8_2_r1_core_result.json", 84),
    TestCase("8.2R1:ui", "Stage 8.2-R1 UI", "stage8_2_r1", "ui",
             "legacy/stage8_2_r1/test_pet8_2_r1_ui.py", "pet8_2_r1_ui_result.json", 23),
    TestCase("9.2:core", "Stage 9.2B T2 core", "stage9_2", "core",
             "stage9_2/run_stage9_2_core_test.py", "stage9_2_core_result.json", 35),
    TestCase("9.2:ui", "Stage 9.2B T2 UI", "stage9_2", "ui",
             "stage9_2/test_stage9_2_ui.py", "stage9_2_ui_result.json", 24),
    TestCase("9.2R4:core", "Stage 9.2B-R4 B-lite core", "stage9_2_r4", "core",
             "stage9_2_r4/run_stage9_2_r4_core_test.py", "stage9_2_r4_core_result.json", 27),
    TestCase("9.2R4:ui", "Stage 9.2B-R4 B-lite UI", "stage9_2_r4", "ui",
             "stage9_2_r4/test_stage9_2_r4_ui.py", "stage9_2_r4_ui_result.json", 19),
    TestCase("9.2R5:s1", "Stage 9.2B-R5 S1 Observer settle paths", "stage9_2_r5", "core",
             "stage9_2_r5/run_stage9_2_r5_s1_core_test.py", "stage9_2_r5_s1_core_result.json", 14),
    TestCase("9.2R5:s2", "Stage 9.2B-R5 S2 never-resolving promise dispose", "stage9_2_r5", "core",
             "stage9_2_r5/run_stage9_2_r5_s2_core_test.py", "stage9_2_r5_s2_core_result.json", 6),
    TestCase("9.2R5:s4", "Stage 9.2B-R5 S4 no recursive schedule", "stage9_2_r5", "ui",
             "stage9_2_r5/test_stage9_2_r5_s4_ui.py", "stage9_2_r5_s4_ui_result.json", 8),
    TestCase("9.2R5:s5", "Stage 9.2B-R5 S5 late old request isolation", "stage9_2_r5", "ui",
             "stage9_2_r5/test_stage9_2_r5_s5_ui.py", "stage9_2_r5_s5_ui_result.json", 9),
    TestCase("10.2:ui", "Stage 10.2 feature flag controls UI", "stage10_2", "ui",
             "stage10_2/test_stage10_2_controls_ui.py", "stage10_2_controls_ui_result.json", 12),
    TestCase("10.3:core", "Stage 10.3 natural behavior core", "stage10_3", "core",
             "stage10_3/test_stage10_3_natural_behavior_core.py", "stage10_3_natural_behavior_core_result.json", 15),
    TestCase("10.4:core", "Stage 10.4 business reminders core", "stage10_4", "core",
             "stage10_4/test_stage10_4_business_reminders_core.py", "stage10_4_business_reminders_core_result.json", 11),
    TestCase("10.5:core", "Stage 10.5 AI governance core", "stage10_5", "core",
             "stage10_5/test_stage10_5_ai_governance_core.py", "stage10_5_ai_governance_core_result.json", 8),
    TestCase("10.6:core", "Stage 10.6 visual interaction core", "stage10_6", "core",
             "stage10_6/test_stage10_6_visual_interaction_core.py", "stage10_6_visual_interaction_core_result.json", 9),
)


@dataclass
class TestOutcome:
    test: TestCase
    status: str
    detail: str
    total: int = 0
    passed: int = 0
    failed: int = 0


def default_repo_root() -> Path:
    # frontend/tests/pet/run_pet_tests.py -> repo root
    return Path(__file__).resolve().parents[3]


def find_executable(explicit: Optional[str]) -> Optional[str]:
    candidates: list[str] = []
    if explicit:
        candidates.append(explicit)
    env_chrome = os.environ.get("PET_TEST_CHROME")
    if env_chrome:
        candidates.append(env_chrome)
    for name in ("google-chrome", "google-chrome-stable", "chromium", "chromium-browser"):
        found = shutil.which(name)
        if found:
            candidates.append(found)
    candidates.extend(["/usr/bin/google-chrome", "/usr/bin/chromium", "/usr/bin/chromium-browser"])
    for candidate in candidates:
        resolved = shutil.which(candidate) if os.sep not in candidate else candidate
        if resolved and Path(resolved).is_file() and os.access(resolved, os.X_OK):
            return str(Path(resolved).resolve())
    return None


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


def tail_file(path: Path, max_lines: int = 20) -> str:
    try:
        lines = path.read_text(encoding="utf-8", errors="replace").splitlines()
        return "\n".join(lines[-max_lines:])
    except OSError:
        return ""


def wait_http(url: str, proc: subprocess.Popen[Any], timeout: float = 30.0) -> None:
    deadline = time.time() + timeout
    last_error: Optional[Exception] = None
    while time.time() < deadline:
        if proc.poll() is not None:
            raise RuntimeError(f"process exited early with code {proc.returncode}")
        try:
            with urllib.request.urlopen(url, timeout=1.5) as resp:
                if 200 <= getattr(resp, "status", 200) < 500:
                    return
        except (urllib.error.URLError, OSError, TimeoutError) as exc:
            last_error = exc
            time.sleep(0.15)
    raise RuntimeError(f"timeout waiting for {url}: {last_error}")


def wait_cdp(port: int, proc: subprocess.Popen[Any], timeout: float = 15.0) -> None:
    deadline = time.time() + timeout
    url = f"http://127.0.0.1:{port}/json"
    last_error: Optional[Exception] = None
    while time.time() < deadline:
        if proc.poll() is not None:
            raise RuntimeError(f"chrome exited early with code {proc.returncode}")
        try:
            with urllib.request.urlopen(url, timeout=1.5) as resp:
                pages = json.loads(resp.read().decode("utf-8"))
                if any(isinstance(page, dict) and page.get("type") == "page" for page in pages):
                    return
        except (urllib.error.URLError, OSError, ValueError, TimeoutError) as exc:
            last_error = exc
            time.sleep(0.15)
    raise RuntimeError(f"timeout waiting for Chrome CDP on port {port}: {last_error}")


def stop_process(proc: Optional[subprocess.Popen[Any]], log_file: Any = None) -> None:
    if proc is None:
        return
    try:
        if proc.poll() is None:
            try:
                os.killpg(os.getpgid(proc.pid), signal.SIGTERM)
            except ProcessLookupError:
                pass
            try:
                proc.wait(timeout=4)
            except subprocess.TimeoutExpired:
                try:
                    os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
                except ProcessLookupError:
                    pass
                try:
                    proc.wait(timeout=2)
                except subprocess.TimeoutExpired:
                    pass
    finally:
        if log_file is not None:
            try:
                log_file.close()
            except OSError:
                pass


def preflight(repo_root: Path, chrome_arg: Optional[str]) -> tuple[list[str], Optional[str], Optional[Path]]:
    problems: list[str] = []
    try:
        import websockets  # noqa: F401
    except Exception as exc:  # pragma: no cover - environment dependent
        problems.append(f"Python 模块 websockets 不可用: {exc}")
    if not shutil.which("node"):
        problems.append("未找到 node（Vite 需要 Node）")
    vite_bin = repo_root / "frontend" / "node_modules" / ".bin" / "vite"
    if not vite_bin.is_file():
        problems.append(f"未找到仓库内 Vite: {vite_bin}")
        vite_bin = None
    chrome = find_executable(chrome_arg)
    if not chrome:
        problems.append("未找到 Chrome/Chromium（可用 PET_TEST_CHROME 指定可执行文件）")
    return problems, chrome, vite_bin


def check_result_payload(test: TestCase, data: Any) -> tuple[bool, str, int, int, int]:
    if not isinstance(data, dict):
        return False, "result JSON 不是对象", 0, 0, 0
    total = data.get("total")
    if isinstance(total, bool) or not isinstance(total, int) or total <= 0:
        return False, f"result.total 非法: {total!r}", 0, 0, 0
    if total != test.expected_total:
        return False, f"断言总数不符: expected {test.expected_total}, got {total}", total, 0, 0
    checks = data.get("checks")
    if not isinstance(checks, list) or len(checks) != total:
        return False, f"checks 数量与 total 不符: total={total}, checks={len(checks) if isinstance(checks, list) else 'N/A'}", total, 0, 0
    passed = sum(1 for c in checks if isinstance(c, dict) and c.get("ok") is True)
    failed_checks = total - passed
    if data.get("ok") is not True:
        return False, "result.ok 不为 true", total, passed, failed_checks
    failed_field = data.get("failed")
    if isinstance(failed_field, list):
        if failed_field:
            return False, f"failed={failed_field!r}", total, passed, failed_checks
    elif isinstance(failed_field, bool) or not isinstance(failed_field, (int, float)):
        return False, f"failed 字段非法: {failed_field!r}", total, passed, failed_checks
    elif failed_field != 0:
        return False, f"failed={failed_field!r}", total, passed, failed_checks
    if test.kind == "ui":
        if data.get("console_errors"):
            return False, "存在 console errors", total, passed, failed_checks
        if data.get("exceptions"):
            return False, "存在未处理 JS exceptions", total, passed, failed_checks
    if failed_checks != 0:
        return False, f"有 {failed_checks} 项断言失败", total, passed, failed_checks
    return True, "all assertions passed", total, passed, 0


def evaluate_test_output(
    test: TestCase,
    exit_code: int,
    result_path: Path,
) -> tuple[str, str, int, int, int]:
    """Return (status, detail, total, passed, failed) from script exit + result file."""
    data: Any = None
    parse_error: Optional[str] = None
    if result_path.is_file():
        try:
            data = json.loads(result_path.read_text(encoding="utf-8"))
        except Exception as exc:
            parse_error = f"result JSON 解析失败: {exc}"
    else:
        parse_error = "未生成 result JSON"
    if exit_code != 0:
        detail = f"runner 退出码 {exit_code}"
        if parse_error:
            detail += f"；{parse_error}"
        return FAIL, detail, 0, 0, 0
    if parse_error:
        return FAIL, parse_error, 0, 0, 0
    ok, reason, total, passed, failed = check_result_payload(test, data)
    return (PASS if ok else FAIL), reason, total, passed, failed


def start_vite(vite_bin: Path, frontend_dir: Path, port: int, log_path: Path) -> tuple[subprocess.Popen[Any], Any]:
    log_file = open(log_path, "w", encoding="utf-8")
    proc = subprocess.Popen(
        [str(vite_bin), "--host", "127.0.0.1", "--port", str(port), "--strictPort"],
        cwd=str(frontend_dir),
        stdout=log_file,
        stderr=subprocess.STDOUT,
        start_new_session=True,
        text=True,
    )
    try:
        wait_http(f"http://127.0.0.1:{port}/", proc, timeout=30.0)
    except Exception:
        stop_process(proc, log_file)
        raise
    return proc, log_file


def start_chrome(chrome_bin: str, port: int, profile_dir: Path, log_path: Path) -> tuple[subprocess.Popen[Any], Any]:
    profile_dir.mkdir(parents=True, exist_ok=True)
    log_file = open(log_path, "w", encoding="utf-8")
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
        stdout=log_file,
        stderr=subprocess.STDOUT,
        start_new_session=True,
        text=True,
    )
    try:
        wait_cdp(port, proc, timeout=15.0)
    except Exception:
        stop_process(proc, log_file)
        raise
    return proc, log_file


def run_one_test(
    test: TestCase,
    repo_root: Path,
    pet_dir: Path,
    result_dir: Path,
    base_url: str,
    chrome_bin: str,
    run_dir: Path,
    timeout: float,
) -> TestOutcome:
    script = pet_dir / test.script_rel
    result_path = result_dir / test.result_filename
    if result_path.exists():
        try:
            result_path.unlink()
        except OSError:
            pass
    profile_dir = run_dir / f"profile-{test.test_id.replace(':', '_')}"
    chrome_log = run_dir / f"chrome-{test.test_id.replace(':', '_')}.log"
    chrome_proc: Optional[subprocess.Popen[Any]] = None
    chrome_log_file: Any = None
    try:
        chrome_port = free_port()
        chrome_proc, chrome_log_file = start_chrome(chrome_bin, chrome_port, profile_dir, chrome_log)
    except Exception as exc:
        return TestOutcome(test, UNKNOWN, f"Chrome 启动失败（测试未执行）: {exc}")

    try:
        env = os.environ.copy()
        env["PET_TEST_RESULT_DIR"] = str(result_dir)
        cmd = [sys.executable, "-u", str(script), str(chrome_port), base_url]
        try:
            completed = subprocess.run(
                cmd,
                cwd=str(repo_root),
                env=env,
                capture_output=True,
                text=True,
                timeout=timeout,
            )
            status, detail, total, passed, failed = evaluate_test_output(
                test, completed.returncode, result_path
            )
            if status != PASS:
                out_tail = "\n".join((completed.stdout or "").splitlines()[-20:])
                err_tail = "\n".join((completed.stderr or "").splitlines()[-20:])
                extra = "\n".join(x for x in (out_tail, err_tail) if x).strip()
                if extra:
                    detail = f"{detail}\n{extra}"
            return TestOutcome(test, status, detail, total, passed, failed)
        except subprocess.TimeoutExpired as exc:
            return TestOutcome(test, FAIL, f"测试超时（{timeout:.0f}s）")
        except Exception as exc:
            return TestOutcome(test, FAIL, f"测试执行异常: {exc}")
    finally:
        stop_process(chrome_proc, chrome_log_file)
        shutil.rmtree(profile_dir, ignore_errors=True)


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Run migrated Living Pet legacy tests (Stage 9.2A)")
    parser.add_argument("--repo-root", default=None, help="仓库根目录（默认自动推导）")
    parser.add_argument("--chrome", default=None, help="Chrome/Chromium 可执行文件路径（或设置 PET_TEST_CHROME）")
    parser.add_argument("--only", action="append", default=None,
                        help="只运行指定 test id（可重复/逗号分隔）；其余标记 NOT RUN")
    parser.add_argument("--list", action="store_true", help="列出测试与预期断言数后退出")
    parser.add_argument("--timeout", type=float,
                        default=float(os.environ.get("PET_TEST_TIMEOUT", "180")),
                        help="单个测试超时秒数（默认 180 或 PET_TEST_TIMEOUT）")
    return parser.parse_args(argv)


def main(argv: Optional[list[str]] = None) -> int:
    args = parse_args(sys.argv[1:] if argv is None else argv)
    repo_root = Path(args.repo_root).resolve() if args.repo_root else default_repo_root()
    pet_dir = repo_root / "frontend" / "tests" / "pet"
    if not pet_dir.is_dir():
        print(f"ERROR: 测试目录不存在: {pet_dir}", file=sys.stderr)
        return 2

    if args.list:
        print("Living Pet legacy tests (Stage 9.2A):")
        for test in TESTS:
            print(f"  {test.test_id:10s} expected={test.expected_total:3d}  {test.label}  [{test.script_rel}]")
        print(f"Total tests: {len(TESTS)}, expected assertions: {sum(t.expected_total for t in TESTS)}")
        return 0

    selected_ids: Optional[set[str]] = None
    if args.only:
        selected_ids = set()
        for item in args.only:
            selected_ids.update(x.strip() for x in item.split(",") if x.strip())
        known = {t.test_id for t in TESTS}
        unknown_ids = sorted(selected_ids - known)
        if unknown_ids:
            print(f"ERROR: 未知 test id: {', '.join(unknown_ids)}", file=sys.stderr)
            return 2

    problems, chrome_bin, vite_bin = preflight(repo_root, args.chrome)
    print("Living Pet legacy tests (Stage 9.2A)")
    print(f"Repo root: {repo_root}")
    print(f"Python: {sys.version.split()[0]} | Node: {shutil.which('node') or 'MISSING'} | "
          f"Chrome: {chrome_bin or 'MISSING'} | Vite: {vite_bin or 'MISSING'}")
    print(f"Tests: {len(TESTS)} | expected assertions: {sum(t.expected_total for t in TESTS)}")
    if problems:
        for test in TESTS:
            print(f"[{UNKNOWN}] {test.test_id} {test.label} — 环境缺失，测试未执行")
        for problem in problems:
            print(f"  - {problem}")
        print(f"Summary: PASS=0 FAIL=0 UNKNOWN={len(TESTS)} NOT_RUN=0 | assertions=0/{sum(t.expected_total for t in TESTS)}")
        print("提示：本 runner 不安装任何依赖；请按 README 准备环境后重试。", file=sys.stderr)
        return 2

    assert chrome_bin is not None and vite_bin is not None
    outcomes: list[TestOutcome] = []
    with tempfile.TemporaryDirectory(prefix="pet-tests-") as tmp:
        run_dir = Path(tmp)
        result_dir = run_dir / "results"
        result_dir.mkdir(parents=True, exist_ok=True)
        vite_port = free_port()
        base_url = f"http://127.0.0.1:{vite_port}"
        vite_log = run_dir / "vite.log"
        vite_proc: Optional[subprocess.Popen[Any]] = None
        vite_log_file: Any = None
        try:
            vite_proc, vite_log_file = start_vite(vite_bin, repo_root / "frontend", vite_port, vite_log)
        except Exception as exc:
            print(f"Vite 启动失败: {exc}")
            log_tail = tail_file(vite_log)
            if log_tail:
                print(log_tail)
            for test in TESTS:
                print(f"[{UNKNOWN}] {test.test_id} {test.label} — Vite 未就绪，测试未执行")
            print(f"Summary: PASS=0 FAIL=0 UNKNOWN={len(TESTS)} NOT_RUN=0 | assertions=0/{sum(t.expected_total for t in TESTS)}")
            return 2

        try:
            for test in TESTS:
                if selected_ids is not None and test.test_id not in selected_ids:
                    outcome = TestOutcome(test, NOT_RUN, "未通过 --only 选中")
                else:
                    outcome = run_one_test(
                        test, repo_root, pet_dir, result_dir, base_url,
                        chrome_bin, run_dir, args.timeout,
                    )
                outcomes.append(outcome)
                if outcome.status == PASS:
                    print(f"[{PASS}] {test.test_id:10s} {test.label} — {outcome.passed}/{outcome.total} assertions")
                else:
                    print(f"[{outcome.status}] {test.test_id:10s} {test.label} — {outcome.detail}")
        finally:
            stop_process(vite_proc, vite_log_file)

    pass_count = sum(1 for o in outcomes if o.status == PASS)
    fail_count = sum(1 for o in outcomes if o.status == FAIL)
    unknown_count = sum(1 for o in outcomes if o.status == UNKNOWN)
    not_run_count = sum(1 for o in outcomes if o.status == NOT_RUN)
    selected = [o for o in outcomes if o.status != NOT_RUN]
    expected_selected = sum(o.test.expected_total for o in selected)
    passed_assertions = sum(o.passed if o.status == PASS else 0 for o in selected)
    print(
        f"Summary: PASS={pass_count} FAIL={fail_count} UNKNOWN={unknown_count} NOT_RUN={not_run_count} "
        f"| assertions={passed_assertions}/{expected_selected}"
    )
    if fail_count or unknown_count:
        return 1
    if selected_ids is not None and not selected:
        print("ERROR: --only 未选中任何测试", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        print("Interrupted", file=sys.stderr)
        sys.exit(130)
