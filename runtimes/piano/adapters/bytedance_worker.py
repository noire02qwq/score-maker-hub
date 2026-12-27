"""ByteDance Piano Transcription 子进程适配器（隔离于 numpy<2.0 venv，内置显存自适应与 OOM 降段/回退）。"""

from __future__ import annotations

import json
import os
import subprocess
import sys
from pathlib import Path

COMMON_DIR = str(Path(__file__).resolve().parents[2] / "common")
if COMMON_DIR not in sys.path:
    sys.path.insert(0, COMMON_DIR)

from gpu_memory import (  # noqa: E402
    adapt_segment_seconds,
    configure_cuda_allocator,
    is_cuda_oom,
    query_gpu_memory_mb,
    release_cuda_memory,
)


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
    configure_cuda_allocator()
    req = json.loads(sys.stdin.read())
    cfg = req.get("config") or {}
    input_path = Path(req["input_path"])
    output_dir = Path(req["output_dir"])
    output_dir.mkdir(parents=True, exist_ok=True)
    out_midi = output_dir / "transcription.mid"

    models_dir = Path(os.environ.get("MODELS_DIR", "/data/models"))
    local_ckpt = models_dir / "bytedance-piano" / "note_F1=0.9677_pedal_F1=0.9186.pth"
    ckpt = str(local_ckpt) if local_ckpt.is_file() else None

    from torch_compat import ensure_torch_jit_script, ensure_torch_load_compat

    ensure_torch_jit_script()
    ensure_torch_load_compat()

    import torch

    requested_device = str(cfg.get("device") or "auto").lower()
    if requested_device == "gpu":
        device = "cuda"
    elif requested_device == "auto":
        device = "cuda" if torch.cuda.is_available() else "cpu"
    else:
        device = "cpu"

    emit({"type": "progress", "progress": 15, "stage": "加载音频并重采样至 16kHz"})
    from piano_transcription_inference import PianoTranscription, sample_rate

    audio = load_mono_audio(input_path, sr=sample_rate)
    seg_seconds = float(cfg.get("segment_seconds") or 10)
    if device == "cuda":
        free_mb, _ = query_gpu_memory_mb(torch)
        seg_seconds = adapt_segment_seconds(seg_seconds, free_mb, min_sec=4.0)

    while True:
        seg_samples = int(round(seg_seconds)) * sample_rate
        emit({"type": "progress", "progress": 35, "stage": f"初始化 ByteDance 模型 ({device} · {int(round(seg_seconds))}s 分段)"})
        try:
            transcriptor = PianoTranscription(
                model_type="Note_pedal",
                checkpoint_path=ckpt,
                segment_samples=seg_samples,
                device=device,
            )
            transcriptor.onset_threshold = float(cfg.get("onset_threshold", 0.3))
            transcriptor.offset_threshold = float(cfg.get("offset_threshold", 0.3))
            transcriptor.offset_threshod = transcriptor.offset_threshold
            transcriptor.frame_threshold = float(cfg.get("frame_threshold", 0.1))
            transcriptor.pedal_offset_threshold = float(cfg.get("pedal_offset_threshold", 0.2))

            emit({"type": "progress", "progress": 55, "stage": "执行钢琴音符与踏板推理"})
            result = transcriptor.transcribe(audio, str(out_midi))
            break
        except Exception as exc:  # noqa: BLE001
            if not is_cuda_oom(exc) or device == "cpu":
                raise
            release_cuda_memory(torch)
            if seg_seconds > 5.0:
                seg_seconds = max(4.0, seg_seconds / 2.0)
                emit({"type": "progress", "progress": 35, "stage": f"显存紧张，缩短分段至 {int(round(seg_seconds))}s 重试"})
                continue
            if requested_device == "auto":
                device = "cpu"
                emit({"type": "progress", "progress": 35, "stage": "GPU 显存不足，自动回退至 CPU 继续推理"})
                continue
            raise

    notes = result.get("est_note_events", []) if isinstance(result, dict) else []
    pedals = result.get("est_pedal_events", []) if isinstance(result, dict) else []
    (output_dir / "notes.json").write_text(json.dumps(notes, ensure_ascii=False, default=float, indent=2), encoding="utf-8")
    (output_dir / "pedals.json").write_text(json.dumps(pedals, ensure_ascii=False, default=float, indent=2), encoding="utf-8")
    emit({"type": "progress", "progress": 92, "stage": "生成 MusicXML 乐谱产物"})
    from midi_to_musicxml import convert_midi_to_musicxml

    xml_meta = convert_midi_to_musicxml(
        out_midi,
        output_dir / "score.musicxml",
        title=input_path.stem,
        mode="piano",
        pedals_path=output_dir / "pedals.json",
    )
    (output_dir / "report.json").write_text(
        json.dumps(
            {
                "model_id": "bytedance",
                "device": device,
                "segment_seconds": int(round(seg_seconds)),
                "note_count": len(notes),
                "pedal_count": len(pedals),
                "musicxml_file": "score.musicxml",
                "musicxml_source": "grafted_duet_engraver",
                "musicxml_measures": xml_meta["measures"],
                "musicxml_pedals": xml_meta["pedals"],
            },
            ensure_ascii=False,
            indent=2,
        ),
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
