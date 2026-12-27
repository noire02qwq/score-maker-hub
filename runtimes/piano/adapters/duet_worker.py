"""DuET 子进程适配器：优先加载本地 /data/models/duet 权重，透传完整制谱配置并内置显存 OOM 回退 CPU。"""

from __future__ import annotations

import json
import os
import sys
from pathlib import Path

COMMON_DIR = str(Path(__file__).resolve().parents[2] / "common")
if COMMON_DIR not in sys.path:
    sys.path.insert(0, COMMON_DIR)

from gpu_memory import configure_cuda_allocator, is_cuda_oom, release_cuda_memory  # noqa: E402


def emit(event: dict) -> None:
    print(json.dumps(event, ensure_ascii=False), flush=True)


def build_engraving_config(cfg: dict) -> dict:
    """将工作台参数映射为 DuET Config 支持的合法字段。"""
    out: dict = {}
    for key in ("auto_keys", "auto_spelling", "auto_runs", "auto_gliss"):
        if key in cfg and cfg[key] is not None:
            out[key] = bool(cfg[key])
    if cfg.get("key_switch") is not None:
        try:
            ks = float(cfg["key_switch"])
            if ks >= 0:
                out["key_switch"] = ks
        except (TypeError, ValueError):
            pass
    return out


def main() -> int:
    configure_cuda_allocator()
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

    requested_device = str(cfg.get("device") or "auto").lower()
    if requested_device == "gpu":
        device = "cuda"
    elif requested_device == "auto":
        device = None
    else:
        device = requested_device

    engraving_cfg = build_engraving_config(cfg)

    emit({"type": "progress", "progress": 10, "stage": "加载 DuET 模型"})
    from torch_compat import ensure_torch_jit_script

    ensure_torch_jit_script()
    import torch
    from duet import DuET

    input_type = str(cfg.get("input_type") or "auto").lower()
    is_midi = input_type == "midi" or (input_type == "auto" and input_path.suffix.lower() in {".mid", ".midi"})

    def on_progress(detail: dict) -> None:
        done = int(detail.get("completed") or 0)
        total = max(1, int(detail.get("total") or 1))
        pct = 20 + int((done / total) * 75)
        emit({"type": "progress", "progress": min(95, pct), "stage": f"DuET 推理窗口 {done}/{total}"})

    while True:
        try:
            model = DuET.from_pretrained(model_id, device=device)
            emit({"type": "progress", "progress": 20, "stage": f"执行 DuET 演奏转乐谱 ({device or 'auto'})"})
            if is_midi:
                model.transcribe(
                    str(input_path),
                    str(output_dir),
                    progress=on_progress,
                    title=input_path.stem,
                    engraving_config=engraving_cfg or None,
                )
            else:
                model.transcribe_audio(
                    str(input_path),
                    str(output_dir),
                    progress=on_progress,
                    engraving_config=engraving_cfg or None,
                )
            break
        except Exception as exc:  # noqa: BLE001
            if not is_cuda_oom(exc) or device == "cpu":
                raise
            release_cuda_memory(torch)
            if requested_device == "auto":
                device = "cpu"
                emit({"type": "progress", "progress": 15, "stage": "GPU 显存不足，自动回退至 CPU 继续推理"})
                continue
            raise

    emit({"type": "progress", "progress": 100, "stage": "DuET 转写完成"})
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
