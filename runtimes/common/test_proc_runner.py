import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from proc_runner import SubprocessManager  # noqa: E402


class TestSubprocessManager(unittest.TestCase):
    def test_stream_ndjson_lines(self) -> None:
        mgr = SubprocessManager()
        code = (
            "import json, sys; "
            "req = json.loads(sys.stdin.read()); "
            "print(json.dumps({'type':'progress','progress':50,'stage':req['name']}), flush=True); "
            "print(json.dumps({'type':'complete'}), flush=True)"
        )
        lines = list(mgr.stream_ndjson("t1", [sys.executable, "-c", code], {"name": "ok"}))
        self.assertEqual(len(lines), 2)
        first = json.loads(lines[0])
        self.assertEqual(first["type"], "progress")
        self.assertEqual(first["stage"], "ok")
        self.assertEqual(json.loads(lines[1])["type"], "complete")

    def test_cancel_nonexistent_returns_false(self) -> None:
        mgr = SubprocessManager()
        self.assertFalse(mgr.cancel("does-not-exist"))


if __name__ == "__main__":
    unittest.main()
