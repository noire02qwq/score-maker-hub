"""Aria-AMT 子进程适配器（Seq2Seq 鲁棒钢琴转录，刚需 CUDA，含 FFmpeg 解码补丁与进程组清理）。"""

from __future__ import annotations

import json
import os
import shutil
import signal
import subprocess
import sys
from pathlib import Path


def emit(event: dict) -> None:
    print(json.dumps(event, ensure_ascii=False), flush=True)


def _read_tail(path: Path, limit: int = 600) -> str:
    if not path.is_file():
        return ""
    try:
        return path.read_text(encoding="utf-8", errors="replace")[-limit:].strip()
    except OSError:
        return ""


def _kill_process_group(pid: int) -> None:
    if os.name == "nt":
        return
    try:
        os.killpg(pid, signal.SIGTERM)
    except ProcessLookupError:
        return
    except Exception:  # noqa: BLE001
        pass
    try:
        os.killpg(pid, signal.SIGKILL)
    except Exception:  # noqa: BLE001
        pass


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
        "-load_path",
        str(input_path),
        "-save_dir",
        str(output_dir),
        "-bs",
        bs,
    ]
    if cfg.get("compile"):
        cmd.append("-compile")
    if cfg.get("q8"):
        cmd.append("-q8")

    common_dir = str(Path(__file__).resolve().parents[2] / "common")
    env = os.environ.copy()
    existing_pp = env.get("PYTHONPATH", "")
    env["PYTHONPATH"] = f"{common_dir}{os.pathsep}{existing_pp}" if existing_pp else common_dir
    env["SMH_PATCH_ARIA_AUDIO"] = "1"

    aria_log = output_dir / "aria.log"
    transcribe_log = output_dir / "transcribe.log"

    emit({"type": "progress", "progress": 20, "stage": f"启动 Aria-AMT ({variant})"})
    with aria_log.open("w", encoding="utf-8") as log_fp:
        proc = subprocess.Popen(
            cmd,
            stdout=log_fp,
            stderr=subprocess.STDOUT,
            cwd=str(output_dir),
            env=env,
            start_new_session=True,
        )
        try:
            rc = proc.wait()
        finally:
            _kill_process_group(proc.pid)

    midis = sorted(output_dir.glob("*.mid"))
    if rc != 0 or not midis:
        detail = _read_tail(transcribe_log) or _read_tail(aria_log) or f"exit code {rc}"
        raise RuntimeError(f"Aria-AMT 未生成 MIDI 产物 (exit {rc}): {detail}")

    canonical = output_dir / "transcription.mid"
    if not canonical.is_file() and midis:
        shutil.copy2(midis[0], canonical)

    (output_dir / "report.json").write_text(
        json.dumps(
            {
                "model_id": "aria_amt",
                "variant": variant,
                "batch_size": int(bs),
                "midi_files": [p.name for p in midis],
            },
            ensure_ascii=False,
            indent=2,
        ),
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
