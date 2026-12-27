"""Aria-AMT FFmpeg 兼容补丁：绕过 torchaudio StreamReader 对 FFmpeg 4/5/6 C 扩展的依赖。"""

from __future__ import annotations

import os
import subprocess
from collections.abc import Iterator
from typing import Any

import numpy as np


def decode_audio_ffmpeg(
    audio_path: str,
    sample_rate: int,
    segment: tuple[float, float] | None = None,
) -> np.ndarray:
    cmd = ["ffmpeg", "-v", "error"]
    if segment is not None:
        start_s, end_s = segment
        cmd += ["-ss", str(start_s), "-to", str(end_s)]
    cmd += [
        "-i",
        audio_path,
        "-f",
        "f32le",
        "-acodec",
        "pcm_f32le",
        "-ac",
        "1",
        "-ar",
        str(sample_rate),
        "-",
    ]
    res = subprocess.run(cmd, capture_output=True, check=False)
    if res.returncode != 0:
        err = res.stderr.decode(errors="replace")[-300:]
        raise RuntimeError(f"ffmpeg 解码音频失败 ({audio_path}): {err}")
    return np.frombuffer(res.stdout, dtype=np.float32).copy()


def slice_wav_segments(
    samples: np.ndarray,
    sample_rate: int,
    chunk_len: float,
    stride_factor: int,
    pad_last: bool = False,
) -> Iterator[np.ndarray]:
    chunk_samples = int(round(sample_rate * chunk_len))
    stride_samples = max(1, int(chunk_samples // stride_factor))
    total = len(samples)

    if total <= chunk_samples:
        if pad_last and total < chunk_samples:
            padded = np.zeros(chunk_samples, dtype=np.float32)
            padded[:total] = samples
            yield padded
        else:
            yield samples.astype(np.float32, copy=False)
        return

    pos = 0
    while pos < total:
        end = pos + chunk_samples
        if end <= total:
            yield samples[pos:end].astype(np.float32, copy=False)
        else:
            chunk = samples[pos:total]
            if pad_last:
                padded = np.zeros(chunk_samples, dtype=np.float32)
                padded[: len(chunk)] = chunk
                yield padded
            else:
                yield chunk.astype(np.float32, copy=False)
            break
        pos += stride_samples


def ffmpeg_get_wav_segments(
    audio_path: str,
    stride_factor: int | None = None,
    pad_last: bool = False,
    segment: tuple[float, float] | None = None,
):
    import torch
    from amt.data import load_config

    if not os.path.isfile(audio_path):
        raise FileNotFoundError(f"Audio file not found: {audio_path}")

    config = load_config()
    sample_rate = int(config["audio"]["sample_rate"])
    chunk_len = float(config["audio"]["chunk_len"])
    if not stride_factor:
        stride_factor = int(config["data"]["stride_factor"])

    samples = decode_audio_ffmpeg(audio_path, sample_rate=sample_rate, segment=segment)
    for arr in slice_wav_segments(
        samples,
        sample_rate=sample_rate,
        chunk_len=chunk_len,
        stride_factor=stride_factor,
        pad_last=pad_last,
    ):
        yield torch.from_numpy(arr.copy())


def patch_aria_audio() -> bool:
    try:
        import amt.data as amt_data
        import amt.inference.transcribe as amt_transcribe
    except Exception:  # noqa: BLE001
        return False
    amt_data.get_wav_segments = ffmpeg_get_wav_segments
    amt_transcribe.get_wav_segments = ffmpeg_get_wav_segments
    return True


def is_enabled() -> bool:
    return os.environ.get("SMH_PATCH_ARIA_AUDIO") == "1"


def maybe_patch_aria_audio() -> Any:
    if is_enabled():
        return patch_aria_audio()
    return False
