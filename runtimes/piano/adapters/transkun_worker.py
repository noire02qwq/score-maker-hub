"""Transkun V2 子进程适配器：调用 transkun CLI 生成演奏 MIDI 与 report.json。"""

from __future__ import annotations

import json
import os
import subprocess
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

    device = str(cfg.get("device") or "auto").lower()
    if device == "gpu":
        device = "cuda"
    if device == "auto":
        try:
            import torch

            device = "cuda" if torch.cuda.is_available() else "cpu"
        except Exception:  # noqa: BLE001
            device = "cpu"

    seg_size = str(cfg.get("segment_size") or 20)
    seg_hop = str(cfg.get("segment_hop_size") or 10)

    common_dir = str(Path(__file__).resolve().parents[2] / "common")
    if common_dir not in sys.path:
        sys.path.insert(0, common_dir)
    from torch_compat import ensure_torch_jit_script

    ensure_torch_jit_script()
    env = os.environ.copy()
    existing_pp = env.get("PYTHONPATH", "")
    env["PYTHONPATH"] = f"{common_dir}{os.pathsep}{existing_pp}" if existing_pp else common_dir

    emit({"type": "progress", "progress": 20, "stage": f"启动 Transkun V2 ({device})"})
    cmd = [
        sys.executable,
        "-m",
        "transkun.transcribe",
        str(input_path),
        str(out_midi),
        "--device",
        device,
        "--segmentSize",
        seg_size,
        "--segmentHopSize",
        seg_hop,
    ]
    res = subprocess.run(cmd, capture_output=True, text=True, env=env, check=False)
    if res.returncode != 0:
        raise RuntimeError(f"Transkun failed: {(res.stderr or res.stdout)[-400:]}")

    (output_dir / "report.json").write_text(
        json.dumps({"model_id": "transkun", "device": device, "segment_size": seg_size, "segment_hop_size": seg_hop}, ensure_ascii=False, indent=2),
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
