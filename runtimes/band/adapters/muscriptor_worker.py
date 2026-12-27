"""MuScriptor 子进程适配器：流式上报实时音符块与节拍网格，内置显存自适应低峰值加载与 OOM 降档恢复。"""

from __future__ import annotations

import gc
import json
import os
import sys
from pathlib import Path

COMMON_DIR = str(Path(__file__).resolve().parents[2] / "common")
if COMMON_DIR not in sys.path:
    sys.path.insert(0, COMMON_DIR)

from gpu_memory import (  # noqa: E402
    configure_cuda_allocator,
    is_bf16_supported,
    is_cuda_oom,
    pick_muscriptor_dtype,
    query_gpu_memory_mb,
    release_cuda_memory,
)


def emit(event: dict) -> None:
    print(json.dumps(event, ensure_ascii=False), flush=True)


def resolve_weights(size: str, models_dir: Path) -> str:
    local = models_dir / "muscriptor" / size / "model.safetensors"
    if local.is_file() and local.stat().st_size > 1024:
        return str(local)
    return size


def load_muscriptor_adaptive(
    weights: str,
    requested_device: str,
    force_dtype: str | None = None,
    size_label: str = "",
):
    """低峰值显存加载 MuScriptor：CUDA 模式下先在 CPU 构建并加载权重，转换精度后再迁入显存。

    返回 (model, actual_device_str, actual_dtype_str)。
    """
    configure_cuda_allocator()
    import torch
    from muscriptor.transcription_model import TranscriptionModel

    release_cuda_memory(torch)

    req = (requested_device or "auto").lower()
    if req == "gpu":
        req = "cuda"
    use_cuda = req in ("auto", "cuda") and torch.cuda.is_available()
    target_device = torch.device("cuda" if use_cuda else "cpu")

    if not use_cuda:
        label = size_label or weights
        emit({"type": "progress", "progress": 10, "stage": f"加载 MuScriptor ({label} · cpu · float32)"})
        model = TranscriptionModel.load_model(weights_path=weights, device=target_device)
        return model, "cpu", "float32"

    from muscriptor.transcription_model import (
        MT3Tokenizer,
        TorchAutocast,
        _build_model,
        _remap_single_codebook_keys,
        _resolve_config,
        _resolve_source,
        download_if_necessary,
    )
    from safetensors.torch import load_file

    source = _resolve_source(weights)
    weights_path = download_if_necessary(source)
    model_cfg = _resolve_config(source, weights_path)
    weight_bytes = Path(weights_path).stat().st_size if Path(weights_path).is_file() else 0
    free_mb, _ = query_gpu_memory_mb(torch)
    bf16_ok = is_bf16_supported(torch)
    dtype_name = force_dtype or pick_muscriptor_dtype(weight_bytes, free_mb, bf16_ok)
    target_dtype = getattr(torch, dtype_name)

    label = size_label or Path(weights_path).parent.name
    free_gb = free_mb / 1024 if free_mb > 0 else 0.0
    emit(
        {
            "type": "progress",
            "progress": 10,
            "stage": f"加载 MuScriptor ({label} · cuda · {dtype_name} · 可用显存 {free_gb:.1f} GB)",
        }
    )

    # 关键：在 CPU 构建与加载 safetensors，避免 1.3B FP32 模型与 state_dict 同时驻留显存导致 8 GB 显卡 OOM。
    lm_model = _build_model(torch.device("cpu"), model_cfg)
    lm_model.eval()
    state_dict = load_file(str(weights_path), device="cpu")
    state_dict = _remap_single_codebook_keys(state_dict)
    lm_model.load_state_dict(state_dict, assign=True)
    del state_dict
    gc.collect()

    if target_dtype != torch.float32:
        lm_model.to(target_dtype)
        # 条件编码器（梅尔谱等）保持 fp32，防止安静段落数值下溢。
        lm_model.condition_provider.float()

    autocast_dtype = target_dtype if target_dtype != torch.float32 else torch.float16
    lm_model.autocast = TorchAutocast(enabled=True, device_type="cuda", dtype=autocast_dtype)
    lm_model.to(target_device)
    for mod in lm_model.modules():
        if hasattr(mod, "device"):
            mod.device = target_device

    tokenizer = MT3Tokenizer(
        instrument_vocabulary="MT3_FULL_PLUS",
        max_shift_steps=1001,
    )
    release_cuda_memory(torch)
    return TranscriptionModel(model=lm_model, tokenizer=tokenizer, device=target_device), "cuda", dtype_name


def _run_once(
    weights: str,
    size: str,
    requested_device: str,
    force_dtype: str | None,
    input_path: Path,
    output_dir: Path,
    instruments: list[str],
    detect_tempo_raw: str,
    cfg: dict,
) -> tuple[str, str, int, str, list[str]]:
    import torch

    model, actual_device, actual_dtype = load_muscriptor_adaptive(
        weights=weights,
        requested_device=requested_device,
        force_dtype=force_dtype,
        size_label=size,
    )

    beat_grid = None
    if detect_tempo_raw != "false":
        emit({"type": "progress", "progress": 18, "stage": "检测节拍与速度网格"})
        mode = True if detect_tempo_raw == "true" else "best-effort"
        try:
            beat_grid = model.detect_beat_grid_for(str(input_path), mode=mode)
        except Exception:  # noqa: BLE001
            if mode is True:
                raise
            beat_grid = None
        if beat_grid is not None:
            grid_payload = {
                "bpm": float(getattr(beat_grid, "bpm", 0) or 0),
                "beats_per_bar": int(getattr(beat_grid, "beats_per_bar", 4) or 4),
            }
            (output_dir / "beat_grid.json").write_text(
                json.dumps(grid_payload, ensure_ascii=False, indent=2),
                encoding="utf-8",
            )
            emit({"type": "beat_grid", "bpm": grid_payload["bpm"], "beats_per_bar": grid_payload["beats_per_bar"]})
        release_cuda_memory(torch)

    emit({"type": "progress", "progress": 25, "stage": f"开始多乐器实时扒谱 ({actual_device} · {actual_dtype})"})

    raw_events: list = []
    notes: list[dict] = []
    live_map: dict[int, dict] = {}
    for ev in model.transcribe(str(input_path), instruments=instruments or None):
        raw_events.append(ev)
        kind = ev.__class__.__name__
        if kind == "ProgressEvent":
            total = max(1, int(getattr(ev, "total", 1)))
            done = int(getattr(ev, "completed", 0))
            pct = 25 + int((done / total) * 65)
            emit({"type": "progress", "progress": min(92, pct), "stage": f"推理进度 {done}/{total}"})
        elif kind == "NoteStartEvent":
            idx = int(ev.index)
            n = {
                "index": idx,
                "instrument": str(ev.instrument),
                "pitch": int(ev.pitch),
                "start": float(ev.start_time),
                "end": float(ev.start_time),
            }
            live_map[idx] = n
            emit(
                {
                    "type": "note_start",
                    "index": idx,
                    "instrument": n["instrument"],
                    "pitch": n["pitch"],
                    "start_time": n["start"],
                }
            )
        elif kind == "NoteEndEvent":
            idx = int(ev.start_event_index)
            if idx in live_map:
                live_map[idx]["end"] = float(ev.end_time)
                notes.append(live_map[idx])
            emit({"type": "note_end", "start_event_index": idx, "end_time": float(ev.end_time)})

    emit({"type": "progress", "progress": 94, "stage": "写入 MIDI 与 JSON 产物"})
    from muscriptor.utils.midi import ExportOptions

    onsets = [float(n["start"]) for n in notes]
    if beat_grid is not None and hasattr(beat_grid, "with_onset_delay"):
        try:
            beat_grid = beat_grid.with_onset_delay(onsets)
        except Exception:  # noqa: BLE001
            pass

    listen_midi = model.events_to_midi_bytes(
        iter(raw_events),
        beat_grid=beat_grid,
        export=ExportOptions(quantize=False),
    )
    (output_dir / "transcription.mid").write_bytes(listen_midi)

    quantized_midi = model.events_to_midi_bytes(
        iter(raw_events),
        beat_grid=beat_grid,
        export=ExportOptions(quantize=True),
    )
    (output_dir / "score.mid").write_bytes(quantized_midi)
    (output_dir / "notes.json").write_text(json.dumps(notes, ensure_ascii=False, indent=2), encoding="utf-8")

    # 乐谱生成：优先调用官方 muscriptor --format sheets（MuseScore 4 CLI），不可用时平滑回退至嫁接的 DuET 非推理制谱器。
    emit({"type": "progress", "progress": 96, "stage": "生成 MusicXML 与乐谱产物"})
    musicxml_source = ""
    pdf_files: list[str] = []
    grid_meta = None
    if beat_grid is not None:
        grid_meta = {
            "bpm": float(getattr(beat_grid, "bpm", 0) or 0),
            "beats_per_bar": int(getattr(beat_grid, "beats_per_bar", 4) or 4),
        }

    if bool(cfg.get("render_pdf", True)):
        try:
            from muscriptor.utils.sheets import sheets_are_available, write_sheets

            if sheets_are_available():
                quantized_flag = bool(
                    beat_grid is not None and getattr(beat_grid, "beat_subdivision", None) is not None
                )
                written = write_sheets(quantized_midi, output_dir, quantized=quantized_flag)
                pdf_files = [p.name for p in written if p.suffix.lower() == ".pdf"]
                if (output_dir / "score.musicxml").is_file():
                    musicxml_source = "muscriptor_sheets_musescore"
        except Exception as exc:  # noqa: BLE001
            emit({"type": "progress", "progress": 97, "stage": f"MuseScore 渲染不可用，改用内置 MusicXML 制谱 ({exc})"})

    if not (output_dir / "score.musicxml").is_file():
        from midi_to_musicxml import convert_midi_to_musicxml

        convert_midi_to_musicxml(
            output_dir / "score.mid",
            output_dir / "score.musicxml",
            title=input_path.stem,
            mode="band",
            beat_grid=grid_meta,
        )
        musicxml_source = "grafted_duet_engraver"

    return actual_device, actual_dtype, len(notes), musicxml_source, pdf_files


def main() -> int:
    configure_cuda_allocator()
    req = json.loads(sys.stdin.read())
    cfg = req.get("config") or {}
    if req.get("hf_token"):
        os.environ["HF_TOKEN"] = str(req["hf_token"])
    if req.get("hf_endpoint"):
        os.environ["HF_ENDPOINT"] = str(req["hf_endpoint"])

    input_path = Path(req["input_path"])
    output_dir = Path(req["output_dir"])
    output_dir.mkdir(parents=True, exist_ok=True)

    size = str(cfg.get("model_size") or "small").lower()
    requested_device = str(cfg.get("device") or "auto").lower()
    if requested_device == "gpu":
        requested_device_norm = "gpu"
        attempt_device = "cuda"
    else:
        requested_device_norm = requested_device
        attempt_device = requested_device

    instruments = list(cfg.get("instruments") or [])
    detect_tempo_raw = str(cfg.get("detect_tempo") or "best-effort").lower()
    models_dir = Path(os.environ.get("MODELS_DIR", "/data/models"))
    weights = resolve_weights(size, models_dir)

    import torch

    tried_half = False
    force_dtype: str | None = None
    while True:
        try:
            actual_device, actual_dtype, note_count, musicxml_source, pdf_files = _run_once(
                weights=weights,
                size=size,
                requested_device=attempt_device,
                force_dtype=force_dtype,
                input_path=input_path,
                output_dir=output_dir,
                instruments=instruments,
                detect_tempo_raw=detect_tempo_raw,
                cfg=cfg,
            )
            break
        except Exception as exc:  # noqa: BLE001
            if not is_cuda_oom(exc) or attempt_device == "cpu":
                raise
            free_mb, _ = query_gpu_memory_mb(torch)
            release_cuda_memory(torch)
            if not tried_half:
                tried_half = True
                half_dtype = "bfloat16" if is_bf16_supported(torch) else "float16"
                if force_dtype != half_dtype:
                    force_dtype = half_dtype
                    emit(
                        {
                            "type": "progress",
                            "progress": 10,
                            "stage": f"显存紧张，切换为 {half_dtype} 半精度重试",
                        }
                    )
                    continue
            if requested_device_norm == "auto":
                attempt_device = "cpu"
                force_dtype = "float32"
                emit(
                    {
                        "type": "progress",
                        "progress": 10,
                        "stage": "GPU 显存不足，自动回退至 CPU 继续推理",
                    }
                )
                continue
            raise RuntimeError(
                f"GPU 显存不足（可用 {free_mb / 1024:.1f} GB），建议切换为「自动」设备或选择 Medium/Small 规格"
            ) from exc

    (output_dir / "report.json").write_text(
        json.dumps(
            {
                "model_id": "muscriptor",
                "size": size,
                "device": actual_device,
                "dtype": actual_dtype,
                "note_count": note_count,
                "musicxml_file": "score.musicxml",
                "musicxml_source": musicxml_source,
                "pdf_files": pdf_files,
            },
            ensure_ascii=False,
            indent=2,
        ),
        encoding="utf-8",
    )
    emit({"type": "progress", "progress": 100, "stage": "MuScriptor 转写完成"})
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
