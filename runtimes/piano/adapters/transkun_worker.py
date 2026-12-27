"""Transkun V2 子进程适配器：进程内直调 transkun（规避 pkg_resources 缺失与 PyTorch 2.6+/2.16+ 兼容性）。"""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path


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
    req = json.loads(sys.stdin.read())
    cfg = req.get("config") or {}
    input_path = Path(req["input_path"])
    output_dir = Path(req["output_dir"])
    output_dir.mkdir(parents=True, exist_ok=True)
    out_midi = output_dir / "transcription.mid"

    common_dir = str(Path(__file__).resolve().parents[2] / "common")
    if common_dir not in sys.path:
        sys.path.insert(0, common_dir)
    from torch_compat import ensure_torch_jit_script, ensure_torch_load_compat

    ensure_torch_jit_script()
    ensure_torch_load_compat()

    import moduleconf
    import numpy as np
    import torch
    import transkun
    from soxr import resample as soxr_resample
    from transkun.Data import writeMidi

    device = str(cfg.get("device") or "auto").lower()
    if device == "gpu":
        device = "cuda"
    if device == "auto":
        device = "cuda" if torch.cuda.is_available() else "cpu"

    seg_size = float(cfg.get("segment_size") or 20)
    seg_hop = float(cfg.get("segment_hop_size") or 10)

    emit({"type": "progress", "progress": 15, "stage": f"加载 Transkun V2 ({device})"})
    pretrained_dir = Path(transkun.__file__).parent / "pretrained"
    weight_path = pretrained_dir / "2.0.pt"
    conf_path = pretrained_dir / "2.0.conf"

    conf_mgr = moduleconf.parseFromFile(str(conf_path))
    TransKun = conf_mgr["Model"].module.TransKun
    conf = conf_mgr["Model"].config

    checkpoint = torch.load(str(weight_path), map_location=device, weights_only=False)
    model = TransKun(conf=conf).to(device)
    state_dict = checkpoint.get("best_state_dict") or checkpoint["state_dict"]
    model.load_state_dict(state_dict, strict=False)
    model.eval()

    emit({"type": "progress", "progress": 40, "stage": "解码音频并执行 Transkun 推理"})
    fs, audio = load_stereo_audio(input_path, target_sr=model.fs)
    if fs != model.fs:
        audio = soxr_resample(audio, fs, model.fs)
    if audio.ndim == 1:
        audio = np.stack([audio, audio], axis=-1)
    x = torch.from_numpy(np.asarray(audio, dtype=np.float32)).to(device)

    with torch.no_grad():
        notes = model.transcribe(x, stepInSecond=seg_hop, segmentSizeInSecond=seg_size)

    emit({"type": "progress", "progress": 90, "stage": "写入 MIDI 与报告"})
    out = writeMidi(notes)
    out.write(str(out_midi))
    (output_dir / "report.json").write_text(
        json.dumps(
            {
                "model_id": "transkun",
                "device": device,
                "segment_size": seg_size,
                "segment_hop_size": seg_hop,
                "note_count": len(notes),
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
