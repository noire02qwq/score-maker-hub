"""Aria-AMT 子进程适配器（Seq2Seq 鲁棒钢琴转录，含显存自适应批大小/Int8、FFmpeg 补丁与进程组清理）。"""

from __future__ import annotations

import json
import os
import shutil
import signal
import subprocess
import sys
from pathlib import Path

COMMON_DIR = str(Path(__file__).resolve().parents[2] / "common")
if COMMON_DIR not in sys.path:
    sys.path.insert(0, COMMON_DIR)

from gpu_memory import (  # noqa: E402
    adapt_aria_params,
    configure_cuda_allocator,
    is_bf16_supported,
    is_oom_text,
    query_gpu_memory_mb,
)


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


def _run_aria_once(
    aria_bin: str,
    variant: str,
    ckpt: Path,
    input_path: Path,
    output_dir: Path,
    bs: int,
    compile_flag: bool,
    q8_flag: bool,
    env: dict[str, str],
    aria_log: Path,
) -> int:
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
        str(bs),
    ]
    if compile_flag:
        cmd.append("-compile")
    if q8_flag:
        cmd.append("-q8")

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
            return proc.wait()
        finally:
            _kill_process_group(proc.pid)


def main() -> int:
    configure_cuda_allocator()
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
    req_bs = int(cfg.get("batch_size") or 1)
    req_q8 = bool(cfg.get("q8"))
    compile_flag = bool(cfg.get("compile"))

    free_mb, _ = query_gpu_memory_mb()
    bf16_ok = is_bf16_supported()
    bs, q8_flag = adapt_aria_params(req_bs, req_q8, free_mb, bf16_ok)

    sibling = Path(sys.executable).parent / ("aria-amt.exe" if os.name == "nt" else "aria-amt")
    aria_bin = str(sibling) if sibling.is_file() else (shutil.which("aria-amt") or "aria-amt")

    env = os.environ.copy()
    existing_pp = env.get("PYTHONPATH", "")
    env["PYTHONPATH"] = f"{COMMON_DIR}{os.pathsep}{existing_pp}" if existing_pp else COMMON_DIR
    env["SMH_PATCH_ARIA_AUDIO"] = "1"
    env.setdefault("PYTORCH_CUDA_ALLOC_CONF", "expandable_segments:True")

    aria_log = output_dir / "aria.log"
    transcribe_log = output_dir / "transcribe.log"

    adjusted = ""
    if bs != req_bs or q8_flag != req_q8:
        adjusted = f" · 显存自适应 bs={bs}" + (", q8=on" if q8_flag else "")
    emit({"type": "progress", "progress": 20, "stage": f"启动 Aria-AMT ({variant}{adjusted})"})

    rc = _run_aria_once(aria_bin, variant, ckpt, input_path, output_dir, bs, compile_flag, q8_flag, env, aria_log)
    midis = sorted(output_dir.glob("*.mid"))
    if (rc != 0 or not midis) and is_oom_text(_read_tail(transcribe_log) + "\n" + _read_tail(aria_log)):
        retry_bs = 1
        retry_q8 = True if bf16_ok and not q8_flag else q8_flag
        if retry_bs != bs or retry_q8 != q8_flag:
            bs, q8_flag = retry_bs, retry_q8
            emit({"type": "progress", "progress": 25, "stage": f"显存紧张，降档重试 (bs={bs}{', q8' if q8_flag else ''})"})
            rc = _run_aria_once(
                aria_bin, variant, ckpt, input_path, output_dir, bs, compile_flag, q8_flag, env, aria_log
            )
            midis = sorted(output_dir.glob("*.mid"))

    if rc != 0 or not midis:
        detail = _read_tail(transcribe_log) or _read_tail(aria_log) or f"exit code {rc}"
        raise RuntimeError(f"Aria-AMT 未生成 MIDI 产物 (exit {rc}): {detail}")

    canonical = output_dir / "transcription.mid"
    if not canonical.is_file() and midis:
        shutil.copy2(midis[0], canonical)

    emit({"type": "progress", "progress": 92, "stage": "生成 JSON 与 MusicXML 乐谱产物"})
    from midi_to_musicxml import convert_midi_to_musicxml, extract_midi_notes

    parsed = extract_midi_notes(canonical)
    parsed_notes = parsed["notes"]
    parsed_pedals = parsed.get("pedals") or []
    (output_dir / "notes.json").write_text(json.dumps(parsed_notes, ensure_ascii=False, indent=2), encoding="utf-8")
    if parsed_pedals:
        (output_dir / "pedals.json").write_text(json.dumps(parsed_pedals, ensure_ascii=False, indent=2), encoding="utf-8")
    xml_meta = convert_midi_to_musicxml(
        canonical,
        output_dir / "score.musicxml",
        title=input_path.stem,
        mode="piano",
        pedals=parsed_pedals or None,
    )

    (output_dir / "report.json").write_text(
        json.dumps(
            {
                "model_id": "aria_amt",
                "variant": variant,
                "batch_size": bs,
                "q8": q8_flag,
                "note_count": len(parsed_notes),
                "pedal_count": len(parsed_pedals),
                "midi_files": [p.name for p in midis],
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
    emit({"type": "progress", "progress": 100, "stage": "Aria-AMT 转写完成"})
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
