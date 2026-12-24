import json
import os
import socket
import sys
import tempfile
import threading
import time
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import e2e_harness as h  # noqa: E402


class RunStateMachineTests(unittest.TestCase):
    def setUp(self) -> None:
        self._prev = h._RUN_STATE
        h._RUN_STATE = None

    def tearDown(self) -> None:
        h._RUN_STATE = self._prev

    def test_abort_transitions_and_epoch(self) -> None:
        st = h.RunState()
        token = st.begin_write("POST", "/api/set-password")
        st.ensure_send_allowed(token)
        st.abort("boom")
        snap = st.snapshot()
        self.assertEqual(snap["state"], h.RunState.ABORTED)
        self.assertEqual(snap["statesVisited"], ["RUNNING", "ABORT_REQUESTED", "ABORTED"])
        self.assertEqual(snap["epoch"], 1)
        self.assertEqual(snap["abortReason"], "boom")
        self.assertTrue(any(e["path"] == "/api/set-password" for e in snap["outcomeUnknown"]))
        with self.assertRaises(h.HarnessError) as ctx:
            st.begin_write("POST", "/api/login")
        self.assertEqual(ctx.exception.code, "aborted")
        st.enter_cleanup()
        self.assertEqual(st.snapshot()["state"], h.RunState.CLEANUP)
        st.finish_cleanup(True)
        self.assertEqual(st.snapshot()["state"], h.RunState.DESTROYED)
        # 终态不可逆
        st.enter_cleanup()
        self.assertEqual(st.snapshot()["state"], h.RunState.DESTROYED)

    def test_cleanup_failed_is_terminal(self) -> None:
        st = h.RunState()
        st.enter_cleanup()
        st.finish_cleanup(False)
        snap = st.snapshot()
        self.assertEqual(snap["state"], h.RunState.CLEANUP_FAILED)
        self.assertEqual(snap["statesVisited"], ["RUNNING", "CLEANUP", "CLEANUP_FAILED"])
        with self.assertRaises(h.HarnessError):
            st.begin_write("POST", "/api/admin/users")

    def test_write_rejected_before_send_after_abort(self) -> None:
        st = h.RunState()
        st.abort("identity failed")
        h._RUN_STATE = st
        with self.assertRaises(h.HarnessError) as ctx:
            h.http_post_json("http://127.0.0.1:1/api/set-password", {"x": 1})
        self.assertEqual(ctx.exception.code, "aborted")
        self.assertEqual(st.snapshot()["outcomeUnknown"], [])

    def test_inflight_write_abort_marks_outcome_unknown_and_interrupts(self) -> None:
        server = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        server.bind(("127.0.0.1", 0))
        server.listen(1)
        port = server.getsockname()[1]
        accepted = threading.Event()
        holder: list[socket.socket] = []

        def serve() -> None:
            try:
                conn, _ = server.accept()
                holder.append(conn)
                accepted.set()
                conn.settimeout(5)
                try:
                    while conn.recv(65536):
                        pass
                except OSError:
                    pass
            except OSError:
                pass

        srv_thread = threading.Thread(target=serve, daemon=True)
        srv_thread.start()
        st = h.RunState()
        h._RUN_STATE = st
        result: list[object] = []

        def call() -> None:
            try:
                h.http_post_json(f"http://127.0.0.1:{port}/api/set-password", {"email": "a"}, timeout=5)
                result.append("ok")
            except Exception as exc:  # noqa: BLE001
                result.append(exc)

        worker = threading.Thread(target=call, daemon=True)
        worker.start()
        self.assertTrue(accepted.wait(timeout=3), "server did not receive request")
        started = time.monotonic()
        st.abort("abort in flight")
        worker.join(timeout=3)
        elapsed = time.monotonic() - started
        try:
            self.assertFalse(worker.is_alive(), "blocked write was not interrupted")
            self.assertEqual(len(result), 1)
            exc = result[0]
            self.assertIsInstance(exc, h.HarnessError)
            self.assertEqual(exc.code, "outcome_unknown")
            snap = st.snapshot()
            self.assertEqual(snap["state"], h.RunState.ABORTED)
            self.assertTrue(any(e["path"] == "/api/set-password" for e in snap["outcomeUnknown"]))
            self.assertLess(elapsed, 2.0)
        finally:
            for conn in holder:
                try:
                    conn.close()
                except OSError:
                    pass
            server.close()
            srv_thread.join(timeout=2)


class StaticConfigScanTests(unittest.TestCase):
    def test_canonical_vite_config_scans(self) -> None:
        frontend_dir = str(Path(__file__).resolve().parents[3])
        deps = h.scan_static_config_dependencies(os.path.join(frontend_dir, "vite.config.ts"))
        self.assertTrue(any(d["kind"] == "config-dependency" for d in deps))

    def test_recursive_static_local_imports(self) -> None:
        with tempfile.TemporaryDirectory() as d:
            os.makedirs(os.path.join(d, "sub"))
            cfg = os.path.join(d, "vite.config.mjs")
            dep = os.path.join(d, "sub", "dep.mjs")
            leaf = os.path.join(d, "sub", "leaf.mjs")
            Path(cfg).write_text("import './sub/dep.mjs'\nexport default {}\n", encoding="utf-8")
            Path(dep).write_text("import './leaf.mjs'\nexport const x = 1\n", encoding="utf-8")
            Path(leaf).write_text("export const y = 2\n", encoding="utf-8")
            deps = h.scan_static_config_dependencies(cfg)
            paths = {os.path.realpath(x["path"]) for x in deps}
            self.assertEqual(paths, {os.path.realpath(cfg), os.path.realpath(dep), os.path.realpath(leaf)})

    def test_dynamic_import_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as d:
            cfg = os.path.join(d, "vite.config.mjs")
            Path(cfg).write_text("const name = './x.mjs'\nexport default await import(name)\n", encoding="utf-8")
            with self.assertRaises(h.HarnessError) as ctx:
                h.scan_static_config_dependencies(cfg)
            self.assertEqual(ctx.exception.code, "vite_dependency_unresolved")

    def test_manifest_hash_and_tree_deterministic(self) -> None:
        frontend_dir = str(Path(__file__).resolve().parents[3])
        roots = h.resolve_package_trees(frontend_dir)
        self.assertEqual(len(roots), 4)
        first = h.hash_tree(roots[0])
        self.assertEqual(first, h.hash_tree(roots[0]))
        self.assertEqual(len(first), 64)


if __name__ == "__main__":
    unittest.main()
