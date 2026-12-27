"""runtime-band 薄执行器（仅暴露 /internal/*，不含业务路由）。"""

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
sys.path.insert(0, str(Path(__file__).resolve().parent / "adapters"))

import cuda_probe  # noqa: E402
from engrave_pdf import engrave_musicxml_to_pdf, find_musescore  # noqa: E402
from proc_runner import SubprocessManager  # noqa: E402

app = FastAPI(title="score-maker-runtime-band", version="0.2.0")
ROLE = "band"
_mgr = SubprocessManager()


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


def resolve_band_python() -> str:
    venvs_dir = os.environ.get("SMH_VENVS_DIR", "").strip()
    if venvs_dir:
        for cand in (
            Path(venvs_dir) / "band" / "Scripts" / "python.exe",
            Path(venvs_dir) / "band" / "bin" / "python",
        ):
            if cand.is_file():
                return str(cand)
    return sys.executable


@app.get("/internal/capabilities")
def capabilities() -> dict:
    py = resolve_band_python()
    return {
        "role": ROLE,
        "cuda": cuda_probe.probe_cuda(torch_python=py if py != sys.executable else None),
        "venvs": ["muscriptor"],
        "installed_venvs": ["muscriptor"] if py != sys.executable else [],
        "musescore_available": find_musescore() is not None,
    }


@app.post("/internal/execute")
def execute(req: ExecuteRequest):
    if req.model_id != "muscriptor":
        return JSONResponse({"error": f"unsupported model_id for runtime-band: {req.model_id}"}, status_code=400)
    worker = Path(__file__).resolve().parent / "adapters" / "muscriptor_worker.py"
    stream = _mgr.stream_ndjson(req.task_id, [resolve_band_python(), str(worker)], req.model_dump())
    return StreamingResponse(stream, media_type="application/x-ndjson")


@app.post("/internal/cancel/{task_id}")
def cancel(task_id: str) -> dict:
    return {"task_id": task_id, "cancelled": _mgr.cancel(task_id)}


@app.post("/internal/engrave-pdf")
def engrave_pdf(req: EngraveRequest):
    try:
        engrave_musicxml_to_pdf(req.musicxml_path, req.output_pdf_path)
        return {"ok": True, "output_pdf_path": req.output_pdf_path}
    except Exception as exc:  # noqa: BLE001
        return JSONResponse({"error": str(exc)}, status_code=503)


if __name__ == "__main__":
    import uvicorn

    port = int(os.environ.get("RUNTIME_PORT", "8201"))
    uvicorn.run(app, host="0.0.0.0", port=port, log_level="info")
