"""runtime-piano 薄执行器（按 model_id 调度隔离 uv venv 子进程，零业务路由）。"""

from __future__ import annotations

import os
import sys
from pathlib import Path
from typing import Any

from fastapi import FastAPI
from fastapi.responses import JSONResponse
from pydantic import BaseModel

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "common"))
import cuda_probe  # noqa: E402

app = FastAPI(title="score-maker-runtime-piano", version="0.1.0")
ROLE = "piano"

MODEL_VENV_MAP = {
    "duet": "duet-transkun",
    "transkun": "duet-transkun",
    "bytedance": "bytedance",
    "aria_amt": "aria",
}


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
    return {
        "role": ROLE,
        "cuda": cuda_probe.probe_cuda(),
        "venvs": sorted(set(MODEL_VENV_MAP.values())),
    }


@app.post("/internal/execute")
def execute(req: ExecuteRequest):
    venv = MODEL_VENV_MAP.get(req.model_id)
    if not venv:
        return JSONResponse({"error": f"unsupported model_id: {req.model_id}"}, status_code=400)
    return JSONResponse(
        {
            "error": "M0 scaffold stub: runtime-piano subprocess adapter will be implemented in M3",
            "task_id": req.task_id,
            "model_id": req.model_id,
            "target_venv": venv,
        },
        status_code=501,
    )


@app.post("/internal/cancel/{task_id}")
def cancel(task_id: str) -> dict:
    return {"task_id": task_id, "cancelled": False, "detail": "no active subprocess"}


if __name__ == "__main__":
    import uvicorn

    port = int(os.environ.get("RUNTIME_PORT", "8202"))
    uvicorn.run(app, host="0.0.0.0", port=port, log_level="info")
