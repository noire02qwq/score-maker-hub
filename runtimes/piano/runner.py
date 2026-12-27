"""runtime-piano 薄执行器（按 model_id 调度隔离 uv venv 子进程，零业务路由）。"""

from __future__ import annotations

import os
import sys
from pathlib import Path
from typing import Any

from fastapi import FastAPI
from fastapi.responses import JSONResponse, StreamingResponse
from pydantic import BaseModel

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "common"))

import cuda_probe  # noqa: E402
from proc_runner import SubprocessManager  # noqa: E402

app = FastAPI(title="score-maker-runtime-piano", version="0.2.0")
ROLE = "piano"
_mgr = SubprocessManager()

MODEL_VENV_MAP = {
    "duet": "duet-transkun",
    "transkun": "duet-transkun",
    "bytedance": "bytedance",
    "aria_amt": "aria",
}

MODEL_WORKER_MAP = {
    "duet": "duet_worker.py",
    "transkun": "transkun_worker.py",
    "bytedance": "bytedance_worker.py",
    "aria_amt": "aria_worker.py",
}


def resolve_venv_python(venv_name: str) -> str:
    candidates: list[Path] = []
    venvs_dir = os.environ.get("SMH_VENVS_DIR", "").strip()
    if venvs_dir:
        base = Path(venvs_dir) / venv_name
        candidates.extend([
            base / "Scripts" / "python.exe",
            base / "bin" / "python",
        ])
    candidates.extend([
        Path(f"/opt/venvs/{venv_name}/bin/python"),
        Path(__file__).resolve().parent / "envs" / venv_name / ".venv" / "Scripts" / "python.exe",
        Path(__file__).resolve().parent / "envs" / venv_name / ".venv" / "bin" / "python",
    ])
    for cand in candidates:
        if cand.is_file():
            return str(cand)
    return sys.executable


class ExecuteRequest(BaseModel):
    task_id: str
    model_id: str
    input_path: str
    output_dir: str
    config: dict[str, Any] = {}
    hf_token: str | None = None
    hf_endpoint: str | None = None


@app.get("/internal/health")
def health() -> dict:
    return {"status": "ok", "role": ROLE}


@app.get("/internal/capabilities")
def capabilities() -> dict:
    all_venvs = sorted(set(MODEL_VENV_MAP.values()))
    installed = [v for v in all_venvs if resolve_venv_python(v) != sys.executable]
    probe_py = resolve_venv_python("duet-transkun")
    return {
        "role": ROLE,
        "cuda": cuda_probe.probe_cuda(torch_python=probe_py if probe_py != sys.executable else None),
        "venvs": all_venvs,
        "installed_venvs": installed,
    }


@app.post("/internal/execute")
def execute(req: ExecuteRequest):
    venv = MODEL_VENV_MAP.get(req.model_id)
    worker_name = MODEL_WORKER_MAP.get(req.model_id)
    if not venv or not worker_name:
        return JSONResponse({"error": f"unsupported model_id: {req.model_id}"}, status_code=400)
    worker = Path(__file__).resolve().parent / "adapters" / worker_name
    py = resolve_venv_python(venv)
    stream = _mgr.stream_ndjson(req.task_id, [py, str(worker)], req.model_dump())
    return StreamingResponse(stream, media_type="application/x-ndjson")


@app.post("/internal/cancel/{task_id}")
def cancel(task_id: str) -> dict:
    return {"task_id": task_id, "cancelled": _mgr.cancel(task_id)}


if __name__ == "__main__":
    import uvicorn

    port = int(os.environ.get("RUNTIME_PORT", "8202"))
    uvicorn.run(app, host="0.0.0.0", port=port, log_level="info")
