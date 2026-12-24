import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import e2e_harness as h  # noqa: E402


class ViteGuardContractTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.node = shutil.which("node")
        if not cls.node:
            raise unittest.SkipTest("node not available")
        cls.run_root = tempfile.mkdtemp(prefix="guard-contract-")
        os.chmod(cls.run_root, 0o700)
        cls.frontend_dir = str(Path(__file__).resolve().parents[3])
        cls.frozen = h.generate_vite_frozen(cls.run_root, cls.frontend_dir, 18080, 18081)
        for sub in ("home/.config", "home/.cache", "tmp"):
            os.makedirs(os.path.join(cls.run_root, sub), 0o700, exist_ok=True)
        cls.allowed_file = os.path.join(cls.run_root, "allowed.txt")
        Path(cls.allowed_file).write_text("hello", encoding="utf-8")
        cls.env = {
            "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
            "HOME": os.path.join(cls.run_root, "home"),
            "XDG_CONFIG_HOME": os.path.join(cls.run_root, "home", ".config"),
            "XDG_CACHE_HOME": os.path.join(cls.run_root, "home", ".cache"),
            "TMPDIR": os.path.join(cls.run_root, "tmp"),
            "WB_E2E_RUN_ID": "guard-contract-run",
            "WB_E2E_ROLE": "vite",
            "VITE_API_TARGET": "http://127.0.0.1:18080",
            "WB_E2E_VITE_MANIFEST": cls.frozen["manifestPath"],
            "WB_E2E_GUARD_STATE_FILE": cls.frozen["guardStateFile"],
            "WB_E2E_GUARD_LOG": cls.frozen["guardLog"],
            "WB_E2E_GUARD_FILE": cls.frozen["guardCopy"],
            "WB_E2E_GUARD_LOADER": cls.frozen["loaderCopy"],
            "WB_E2E_GUARD_ALLOWED_ROOTS": json.dumps(cls.frozen["allowedRoots"]),
            "WB_E2E_VITE_CONFIG_DIGEST": cls.frozen["configDigest"],
            "NODE_OPTIONS": f"--import={cls.frozen['guardCopy']}",
        }

    @classmethod
    def tearDownClass(cls) -> None:
        shutil.rmtree(cls.run_root, ignore_errors=True)

    def _reset_guard_files(self) -> None:
        for path in (
            self.frozen["guardStateFile"],
            self.frozen["guardStateFile"] + ".violation",
            self.frozen["guardStateFile"] + ".tmp",
            self.frozen["guardLog"],
        ):
            if os.path.exists(path):
                os.remove(path)

    def _run_node(self, code: str) -> subprocess.CompletedProcess:
        return subprocess.run(
            [self.node, "-e", code],
            cwd=self.frontend_dir,
            env=self.env,
            capture_output=True,
            text=True,
            timeout=20,
        )

    def _sentinel(self) -> dict:
        path = self.frozen["guardStateFile"] + ".violation"
        self.assertTrue(os.path.isfile(path), "violation sentinel missing")
        return json.loads(Path(path).read_text(encoding="utf-8"))

    def test_allowed_read_inside_root(self) -> None:
        self._reset_guard_files()
        r = self._run_node(
            f"const fs=require('fs'); console.log(fs.readFileSync({json.dumps(self.allowed_file)},'utf8')); process.exit(0);"
        )
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(r.stdout.strip(), "hello")

    def test_spawn_blocked(self) -> None:
        self._reset_guard_files()
        r = self._run_node("require('child_process').spawn('echo',['x']); process.exit(0);")
        self.assertEqual(r.returncode, 1)
        self.assertIn("spawn_blocked", r.stderr)
        self.assertEqual(self._sentinel()["kind"], "spawn_blocked")

    def test_fs_read_outside_root_blocked(self) -> None:
        self._reset_guard_files()
        r = self._run_node("require('fs').readFileSync('/etc/passwd'); process.exit(0);")
        self.assertEqual(r.returncode, 1)
        self.assertIn("fs_blocked", r.stderr)
        self.assertEqual(self._sentinel()["kind"], "fs_blocked")

    def test_outbound_http_blocked(self) -> None:
        self._reset_guard_files()
        r = self._run_node("require('http').get('http://example.com/'); process.exit(0);")
        self.assertEqual(r.returncode, 1)
        self.assertIn("outbound_http_blocked", r.stderr)
        self.assertEqual(self._sentinel()["kind"], "outbound_http_blocked")

    def test_dynamic_import_outside_roots_blocked(self) -> None:
        self._reset_guard_files()
        evil = os.path.join(tempfile.gettempdir(), f"evil-guard-{os.getpid()}.mjs")
        Path(evil).write_text("export const x = 1;\n", encoding="utf-8")
        try:
            code = (
                f"import({json.dumps(Path(evil).as_uri())}).then(()=>process.exit(0))"
                ".catch(e=>{console.error(e.message);process.exit(3);});"
            )
            r = self._run_node(code)
            self.assertNotEqual(r.returncode, 0)
            self.assertEqual(self._sentinel()["kind"], "import_blocked")
        finally:
            if os.path.exists(evil):
                os.remove(evil)

    def test_frozen_config_tamper_detected(self) -> None:
        run_root = tempfile.mkdtemp(prefix="guard-tamper-")
        os.chmod(run_root, 0o700)
        try:
            frozen = h.generate_vite_frozen(run_root, self.frontend_dir, 18080, 18081)
            for sub in ("home/.config", "home/.cache", "tmp"):
                os.makedirs(os.path.join(run_root, sub), 0o700, exist_ok=True)
            env = dict(self.env)
            env.update(
                {
                    "HOME": os.path.join(run_root, "home"),
                    "XDG_CONFIG_HOME": os.path.join(run_root, "home", ".config"),
                    "XDG_CACHE_HOME": os.path.join(run_root, "home", ".cache"),
                    "TMPDIR": os.path.join(run_root, "tmp"),
                    "WB_E2E_VITE_MANIFEST": frozen["manifestPath"],
                    "WB_E2E_GUARD_STATE_FILE": frozen["guardStateFile"],
                    "WB_E2E_GUARD_LOG": frozen["guardLog"],
                    "WB_E2E_GUARD_FILE": frozen["guardCopy"],
                    "WB_E2E_GUARD_LOADER": frozen["loaderCopy"],
                    "WB_E2E_GUARD_ALLOWED_ROOTS": json.dumps(frozen["allowedRoots"]),
                    "WB_E2E_VITE_CONFIG_DIGEST": frozen["configDigest"],
                    "NODE_OPTIONS": f"--import={frozen['guardCopy']}",
                }
            )
            frozen_cfg = frozen["frozenConfig"]
            os.chmod(frozen_cfg, 0o600)
            with open(frozen_cfg, "ab") as f:
                f.write(b"\n// tamper\n")
            r = subprocess.run(
                [self.node, "-e", "process.exit(0);"],
                cwd=self.frontend_dir,
                env=env,
                capture_output=True,
                text=True,
                timeout=20,
            )
            self.assertEqual(r.returncode, 1)
            self.assertIn("config_changed", r.stderr)
        finally:
            shutil.rmtree(run_root, ignore_errors=True)


if __name__ == "__main__":
    unittest.main()
