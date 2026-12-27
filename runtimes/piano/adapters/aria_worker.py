"""Aria-AMT 子进程适配器（Seq2Seq 鲁棒钢琴转录，刚需 CUDA）。"""

from __future__ import annotations

import json
import os
import shutil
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

    models_dir = Path(os.environ.get("MODELS_DIR", "/data/models"))
    ckpt = models_dir / "aria-amt" / "piano-medium-double-1.0.safetensors"
    if not ckpt.is_file():
        raise FileNotFoundError(f"未找到 Aria-AMT 权重文件: {ckpt}")

    variant = str(cfg.get("variant") or "medium-double")
    bs = str(int(cfg.get("batch_size") or 1))
    sibling = Path(sys.executable).parent / ("aria-amt.exe" if os.name == "nt" else "aria-amt")
    aria_bin = str(sibling) if sibling.is_file() else (shutil.which("aria-amt") or "aria-amt")
    cmd = [
        aria_bin,
        "transcribe",
        variant,
        str(ckpt),
        "--load_path",
        str(input_path),
        "--save_dir",
        str(output_dir),
        "--bs",
        bs,
    ]
    if cfg.get("compile"):
        cmd.append("--compile")
    if cfg.get("q8"):
        cmd.append("--q8")

    emit({"type": "progress", "progress": 20, "stage": f"启动 Aria-AMT ({variant})"})
    res = subprocess.run(cmd, capture_output=True, text=True, check=False)
    if res.returncode != 0:
        raise RuntimeError(f"Aria-AMT failed: {(res.stderr or res.stdout)[-400:]}")

    (output_dir / "report.json").write_text(
        json.dumps({"model_id": "aria_amt", "variant": variant, "batch_size": int(bs)}, ensure_ascii=False, indent=2),
        encoding="utf-8",
    )
    emit({"type": "progress", "progress": 100, "stage": "Aria-AMT 转写完成"})
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
