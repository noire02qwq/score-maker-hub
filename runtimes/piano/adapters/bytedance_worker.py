"""ByteDance Piano Transcription 子进程适配器（隔离于 numpy<2.0 venv）。"""

from __future__ import annotations

import json
import os
import subprocess
import sys
from pathlib import Path


def emit(event: dict) -> None:
    print(json.dumps(event, ensure_ascii=False), flush=True)


def load_mono_audio(path: Path, sr: int):
    """加载单声道 float32 音频；规避 piano_transcription_inference 对旧 librosa.core.audio 的依赖。"""
    import numpy as np

    try:
        import librosa

        audio, _ = librosa.load(str(path), sr=sr, mono=True)
        return np.asarray(audio, dtype=np.float32)
    except Exception:  # noqa: BLE001
        cmd = [
            "ffmpeg",
            "-v",
            "error",
            "-i",
            str(path),
            "-f",
            "f32le",
            "-acodec",
            "pcm_f32le",
            "-ac",
            "1",
            "-ar",
            str(sr),
            "-",
        ]
        res = subprocess.run(cmd, capture_output=True, check=False)
        if res.returncode != 0:
            raise RuntimeError(f"ffmpeg 解码音频失败: {res.stderr.decode(errors='replace')[-300:]}")
        return np.frombuffer(res.stdout, dtype=np.float32).copy()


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

    common_dir = str(Path(__file__).resolve().parents[2] / "common")
    if common_dir not in sys.path:
        sys.path.insert(0, common_dir)
    from torch_compat import ensure_torch_jit_script, ensure_torch_load_compat

    ensure_torch_jit_script()
    ensure_torch_load_compat()

    device = str(cfg.get("device") or "auto").lower()
    if device == "gpu":
        device = "cuda"
    if device == "auto":
        import torch

        device = "cuda" if torch.cuda.is_available() else "cpu"

    emit({"type": "progress", "progress": 15, "stage": "加载音频并重采样至 16kHz"})
    from piano_transcription_inference import PianoTranscription, sample_rate

    audio = load_mono_audio(input_path, sr=sample_rate)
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
