"""ByteDance Piano Transcription 子进程适配器（隔离于 numpy<2.0 venv）。"""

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
    input_path = Path(req["input_path"])
    output_dir = Path(req["output_dir"])
    output_dir.mkdir(parents=True, exist_ok=True)
    out_midi = output_dir / "transcription.mid"

    models_dir = Path(os.environ.get("MODELS_DIR", "/data/models"))
    local_ckpt = models_dir / "bytedance-piano" / "note_F1=0.9677_pedal_F1=0.9186.pth"
    ckpt = str(local_ckpt) if local_ckpt.is_file() else None

    device = str(cfg.get("device") or "auto").lower()
    if device == "gpu":
        device = "cuda"
    if device == "auto":
        import torch

        device = "cuda" if torch.cuda.is_available() else "cpu"

    emit({"type": "progress", "progress": 15, "stage": "加载音频并重采样至 16kHz"})
    from piano_transcription_inference import PianoTranscription, load_audio, sample_rate

    audio, _ = load_audio(str(input_path), sr=sample_rate, mono=True)
    seg_samples = int(cfg.get("segment_seconds") or 10) * sample_rate

    emit({"type": "progress", "progress": 35, "stage": f"初始化 ByteDance 模型 ({device})"})
    transcriptor = PianoTranscription(
        model_type="Note_pedal",
        checkpoint_path=ckpt,
        segment_samples=seg_samples,
        device=device,
    )
    transcriptor.onset_threshold = float(cfg.get("onset_threshold", 0.3))
    transcriptor.offset_threshold = float(cfg.get("offset_threshold", 0.3))
    transcriptor.frame_threshold = float(cfg.get("frame_threshold", 0.1))
    transcriptor.pedal_offset_threshold = float(cfg.get("pedal_offset_threshold", 0.2))

    emit({"type": "progress", "progress": 55, "stage": "执行钢琴音符与踏板推理"})
    result = transcriptor.transcribe(audio, str(out_midi))
    notes = result.get("est_note_events", []) if isinstance(result, dict) else []
    (output_dir / "notes.json").write_text(json.dumps(notes, ensure_ascii=False, default=float, indent=2), encoding="utf-8")
    (output_dir / "report.json").write_text(
        json.dumps({"model_id": "bytedance", "device": device, "note_count": len(notes)}, ensure_ascii=False, indent=2),
        encoding="utf-8",
    )
    emit({"type": "progress", "progress": 100, "stage": "ByteDance 转写完成"})
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
