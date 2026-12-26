"""runtime-band 薄执行器（仅暴露 /internal/*，不含业务路由）。"""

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

app = FastAPI(title="score-maker-runtime-band", version="0.1.0")
ROLE = "band"


class ExecuteRequest(BaseModel):
    task_id: str
    model_id: str
    input_path: str
    output_dir: str
    config: dict[str, Any] = {}
    hf_token: str | None = None
    hf_endpoint: str | None = None


class EngraveRequest(BaseModel):
    musicxml_path: str
    output_pdf_path: str


@app.get("/internal/health")
def health() -> dict:
    return {"status": "ok", "role": ROLE}


@app.get("/internal/capabilities")
def capabilities() -> dict:
    return {
        "role": ROLE,
        "cuda": cuda_probe.probe_cuda(),
        "venvs": ["muscriptor"],
    }


@app.post("/internal/execute")
def execute(req: ExecuteRequest):
    return JSONResponse(
        {
            "error": "M0 scaffold stub: runtime-band execute adapter will be implemented in M3",
            "task_id": req.task_id,
            "model_id": req.model_id,
        },
        status_code=501,
    )


@app.post("/internal/cancel/{task_id}")
def cancel(task_id: str) -> dict:
    return {"task_id": task_id, "cancelled": False, "detail": "no active subprocess"}


@app.post("/internal/engrave-pdf")
def engrave_pdf(req: EngraveRequest):
    return JSONResponse(
        {
            "error": "M0 scaffold stub: MuseScore 4 CLI engraving will be wired in M3",
            "musicxml_path": req.musicxml_path,
        },
        status_code=501,
    )


if __name__ == "__main__":
    import uvicorn

    port = int(os.environ.get("RUNTIME_PORT", "8201"))
    uvicorn.run(app, host="0.0.0.0", port=port, log_level="info")
