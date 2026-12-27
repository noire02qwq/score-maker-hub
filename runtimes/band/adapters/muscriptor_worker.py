"""MuScriptor 子进程适配器：流式上报实时音符块与节拍网格，落盘 MIDI/JSON/可选乐谱。"""

from __future__ import annotations

import json
import os
import sys
from pathlib import Path


def emit(event: dict) -> None:
    print(json.dumps(event, ensure_ascii=False), flush=True)


def resolve_weights(size: str, models_dir: Path) -> str:
    local = models_dir / "muscriptor" / size / "model.safetensors"
    if local.is_file() and local.stat().st_size > 1024:
        return str(local)
    return size


def main() -> int:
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
    device = str(cfg.get("device") or "auto").lower()
    if device == "gpu":
        device = "cuda"
    instruments = list(cfg.get("instruments") or [])
    detect_tempo_raw = str(cfg.get("detect_tempo") or "best-effort").lower()
    models_dir = Path(os.environ.get("MODELS_DIR", "/data/models"))
    weights = resolve_weights(size, models_dir)

    emit({"type": "progress", "progress": 10, "stage": f"加载 MuScriptor ({size})"})
    from muscriptor.transcription_model import TranscriptionModel

    model = TranscriptionModel.load_model(weights_path=weights, device=None if device == "auto" else device)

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

    emit({"type": "progress", "progress": 25, "stage": "开始多乐器实时扒谱"})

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
            emit({
                "type": "note_start",
                "index": idx,
                "instrument": n["instrument"],
                "pitch": n["pitch"],
                "start_time": n["start"],
            })
        elif kind == "NoteEndEvent":
            idx = int(ev.start_event_index)
            if idx in live_map:
                live_map[idx]["end"] = float(ev.end_time)
                notes.append(live_map[idx])
            emit({"type": "note_end", "start_event_index": idx, "end_time": float(ev.end_time)})

    emit({"type": "progress", "progress": 94, "stage": "写入 MIDI 与 JSON 产物"})
    midi_bytes = model.events_to_midi_bytes(iter(raw_events), beat_grid=beat_grid)
    (output_dir / "transcription.mid").write_bytes(midi_bytes)
    (output_dir / "notes.json").write_text(json.dumps(notes, ensure_ascii=False, indent=2), encoding="utf-8")
    (output_dir / "report.json").write_text(
        json.dumps({"model_id": "muscriptor", "size": size, "note_count": len(notes)}, ensure_ascii=False, indent=2),
        encoding="utf-8",
    )
    emit({"type": "complete"})
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:  # noqa: BLE001
        emit({"type": "error", "error": str(exc)})
        raise SystemExit(1)
