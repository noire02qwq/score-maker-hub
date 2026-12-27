"""Transkun V2 子进程适配器：进程内直调 transkun（内置显存自适应分段、半精度与 OOM 回退）。"""

from __future__ import annotations

import json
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


def load_stereo_audio(path: Path, target_sr: int):
    import numpy as np

    try:
        from transkun.transcribe import readAudio

        sr, y = readAudio(str(path), normalize=True)
        return sr, np.asarray(y, dtype=np.float32)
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
            "2",
            "-ar",
            str(target_sr),
            "-",
        ]
        res = subprocess.run(cmd, capture_output=True, check=False)
        if res.returncode != 0:
            raise RuntimeError(f"ffmpeg 解码音频失败: {res.stderr.decode(errors='replace')[-300:]}")
        arr = np.frombuffer(res.stdout, dtype=np.float32).reshape(-1, 2).copy()
        return target_sr, arr


def main() -> int:
    configure_cuda_allocator()
    req = json.loads(sys.stdin.read())
    cfg = req.get("config") or {}
    input_path = Path(req["input_path"])
    output_dir = Path(req["output_dir"])
    output_dir.mkdir(parents=True, exist_ok=True)
    out_midi = output_dir / "transcription.mid"

    from torch_compat import ensure_torch_jit_script, ensure_torch_load_compat

    ensure_torch_jit_script()
    ensure_torch_load_compat()

    import moduleconf
    import numpy as np
    import torch
    import transkun
    from soxr import resample as soxr_resample
    from transkun.Data import writeMidi

    requested_device = str(cfg.get("device") or "auto").lower()
    if requested_device == "gpu":
        device = "cuda"
    elif requested_device == "auto":
        device = "cuda" if torch.cuda.is_available() else "cpu"
    else:
        device = "cpu"

    seg_size = float(cfg.get("segment_size") or 20)
    seg_hop = float(cfg.get("segment_hop_size") or 10)
    if device == "cuda":
        free_mb, _ = query_gpu_memory_mb(torch)
        seg_size = adapt_segment_seconds(seg_size, free_mb, min_sec=6.0)
        seg_hop = min(seg_hop, max(2.0, seg_size / 2.0))

    emit({"type": "progress", "progress": 15, "stage": f"加载 Transkun V2 ({device})"})
    pretrained_dir = Path(transkun.__file__).parent / "pretrained"
    weight_path = pretrained_dir / "2.0.pt"
    conf_path = pretrained_dir / "2.0.conf"

    conf_mgr = moduleconf.parseFromFile(str(conf_path))
    TransKun = conf_mgr["Model"].module.TransKun
    conf = conf_mgr["Model"].config

    checkpoint = torch.load(str(weight_path), map_location="cpu", weights_only=False)
    state_dict = checkpoint.get("best_state_dict") or checkpoint["state_dict"]

    use_amp = False
    audio_raw: tuple[int, np.ndarray] | None = None
    while True:
        try:
            model = TransKun(conf=conf).to(device)
            model.load_state_dict(state_dict, strict=False)
            model.eval()

            if audio_raw is None:
                emit({"type": "progress", "progress": 40, "stage": "解码音频并执行 Transkun 推理"})
                audio_raw = load_stereo_audio(input_path, target_sr=model.fs)
            fs, audio = audio_raw
            if fs != model.fs:
                audio = soxr_resample(audio, fs, model.fs)
            if audio.ndim == 1:
                audio = np.stack([audio, audio], axis=-1)
            x = torch.from_numpy(np.asarray(audio, dtype=np.float32)).to(device)

            with torch.inference_mode():
                if device == "cuda" and use_amp:
                    with torch.amp.autocast("cuda", dtype=torch.float16):
                        notes = model.transcribe(x, stepInSecond=seg_hop, segmentSizeInSecond=seg_size)
                else:
                    notes = model.transcribe(x, stepInSecond=seg_hop, segmentSizeInSecond=seg_size)
            break
        except Exception as exc:  # noqa: BLE001
            if not is_cuda_oom(exc) or device == "cpu":
                raise
            release_cuda_memory(torch)
            if not use_amp or seg_size > 8.0:
                use_amp = True
                seg_size = min(seg_size, 8.0)
                seg_hop = min(seg_hop, 4.0)
                emit({"type": "progress", "progress": 40, "stage": "显存紧张，缩短窗口至 8s 并启用 FP16 重试"})
                continue
            if requested_device == "auto":
                device = "cpu"
                use_amp = False
                emit({"type": "progress", "progress": 40, "stage": "GPU 显存不足，自动回退至 CPU 继续推理"})
                continue
            raise

    emit({"type": "progress", "progress": 90, "stage": "写入 MIDI、JSON 与 MusicXML 产物"})
    out = writeMidi(notes)
    out.write(str(out_midi))
    from midi_to_musicxml import convert_midi_to_musicxml, extract_midi_notes

    parsed = extract_midi_notes(out_midi)
    parsed_notes = parsed["notes"]
    parsed_pedals = parsed.get("pedals") or []
    (output_dir / "notes.json").write_text(json.dumps(parsed_notes, ensure_ascii=False, indent=2), encoding="utf-8")
    if parsed_pedals:
        (output_dir / "pedals.json").write_text(json.dumps(parsed_pedals, ensure_ascii=False, indent=2), encoding="utf-8")
    xml_meta = convert_midi_to_musicxml(
        out_midi,
        output_dir / "score.musicxml",
        title=input_path.stem,
        mode="piano",
        pedals=parsed_pedals or None,
    )
    (output_dir / "report.json").write_text(
        json.dumps(
            {
                "model_id": "transkun",
                "device": device,
                "amp_fp16": use_amp,
                "segment_size": seg_size,
                "segment_hop_size": seg_hop,
                "note_count": len(notes),
                "pedal_count": len(parsed_pedals),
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
    emit({"type": "progress", "progress": 100, "stage": "Transkun 转写完成"})
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
