"""DuET 子进程适配器：优先加载本地 /data/models/duet 权重，输出 MusicXML/MIDI/JSON/CSV。"""

from __future__ import annotations

import json
import os
import sys
from pathlib import Path


def emit(event: dict) -> None:
    print(json.dumps(event, ensure_ascii=False), flush=True)


def main() -> int:
    req = json.loads(sys.stdin.read())
    cfg = req.get("config") or {}
    if req.get("hf_token"):
        os.environ["HF_TOKEN"] = str(req["hf_token"])
    if req.get("hf_endpoint"):
        os.environ["HF_ENDPOINT"] = str(req["hf_endpoint"])

    input_path = Path(req["input_path"])
    output_dir = Path(req["output_dir"])
    models_dir = Path(os.environ.get("MODELS_DIR", "/data/models"))
    local_dir = models_dir / "duet"
    model_id = str(local_dir) if (local_dir / "config.json").is_file() and (local_dir / "model.safetensors").is_file() else "Wayne42/DuET"

    device = str(cfg.get("device") or "auto").lower()
    if device == "gpu":
        device = "cuda"
    if device == "auto":
        device = None

    emit({"type": "progress", "progress": 10, "stage": "加载 DuET 模型"})
    common_dir = str(Path(__file__).resolve().parents[2] / "common")
    if common_dir not in sys.path:
        sys.path.insert(0, common_dir)
    from torch_compat import ensure_torch_jit_script

    ensure_torch_jit_script()
    from duet import DuET

    model = DuET.from_pretrained(model_id, device=device)

    input_type = str(cfg.get("input_type") or "auto").lower()
    is_midi = input_type == "midi" or (input_type == "auto" and input_path.suffix.lower() in {".mid", ".midi"})

    def on_progress(detail: dict) -> None:
        done = int(detail.get("completed") or 0)
        total = max(1, int(detail.get("total") or 1))
        pct = 20 + int((done / total) * 75)
        emit({"type": "progress", "progress": min(95, pct), "stage": f"DuET 推理窗口 {done}/{total}"})

    emit({"type": "progress", "progress": 20, "stage": "执行 DuET 演奏转乐谱"})
    if is_midi:
        model.transcribe(str(input_path), str(output_dir), progress=on_progress)
    else:
        model.transcribe_audio(str(input_path), str(output_dir), progress=on_progress)

    emit({"type": "progress", "progress": 100, "stage": "DuET 转写完成"})
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
