"""SMH_VENVS_DIR resolution tests for standalone desktop runtimes."""

from __future__ import annotations

import importlib.util
import os
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def _load_runner(rel_path: str, module_name: str):
    path = ROOT / rel_path
    spec = importlib.util.spec_from_file_location(module_name, path)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    # Stub fastapi/uvicorn/pydantic if not installed in host Python
    for stub_name in ("fastapi", "fastapi.responses", "pydantic"):
        if stub_name not in sys.modules:
            sys.modules[stub_name] = type(sys)(stub_name)
    fastapi_mod = sys.modules["fastapi"]
    if not hasattr(fastapi_mod, "FastAPI"):
        class _DummyApp:
            def __init__(self, *args, **kwargs):
                pass
            def get(self, *args, **kwargs):
                return lambda fn: fn
            def post(self, *args, **kwargs):
                return lambda fn: fn
        fastapi_mod.FastAPI = _DummyApp  # type: ignore[attr-defined]
    resp_mod = sys.modules["fastapi.responses"]
    if not hasattr(resp_mod, "JSONResponse"):
        resp_mod.JSONResponse = dict  # type: ignore[attr-defined]
        resp_mod.StreamingResponse = object  # type: ignore[attr-defined]
    pyd_mod = sys.modules["pydantic"]
    if not hasattr(pyd_mod, "BaseModel"):
        pyd_mod.BaseModel = object  # type: ignore[attr-defined]

    spec.loader.exec_module(mod)
    return mod


class TestDesktopVenvResolve(unittest.TestCase):
    def test_piano_resolve_prefers_smh_venvs_dir(self):
        mod = _load_runner("piano/runner.py", "piano_runner_test")
        with tempfile.TemporaryDirectory() as tmp:
            win_py = Path(tmp) / "duet-transkun" / "Scripts" / "python.exe"
            unix_py = Path(tmp) / "bytedance" / "bin" / "python"
            win_py.parent.mkdir(parents=True, exist_ok=True)
            unix_py.parent.mkdir(parents=True, exist_ok=True)
            win_py.write_text("", encoding="utf-8")
            unix_py.write_text("", encoding="utf-8")

            prev = os.environ.get("SMH_VENVS_DIR")
            os.environ["SMH_VENVS_DIR"] = tmp
            try:
                self.assertEqual(mod.resolve_venv_python("duet-transkun"), str(win_py))
                self.assertEqual(mod.resolve_venv_python("bytedance"), str(unix_py))
                self.assertEqual(mod.resolve_venv_python("nonexistent-venv"), sys.executable)
            finally:
                if prev is None:
                    os.environ.pop("SMH_VENVS_DIR", None)
                else:
                    os.environ["SMH_VENVS_DIR"] = prev

    def test_band_resolve_prefers_smh_venvs_dir(self):
        mod = _load_runner("band/runner.py", "band_runner_test")
        with tempfile.TemporaryDirectory() as tmp:
            band_py = Path(tmp) / "band" / "bin" / "python"
            band_py.parent.mkdir(parents=True, exist_ok=True)
            band_py.write_text("", encoding="utf-8")

            prev = os.environ.get("SMH_VENVS_DIR")
            os.environ["SMH_VENVS_DIR"] = tmp
            try:
                self.assertEqual(mod.resolve_band_python(), str(band_py))
            finally:
                if prev is None:
                    os.environ.pop("SMH_VENVS_DIR", None)
                else:
                    os.environ["SMH_VENVS_DIR"] = prev


if __name__ == "__main__":
    unittest.main()
