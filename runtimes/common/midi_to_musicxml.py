"""纯 Python 非模型推理 MIDI → MusicXML 4.0 转换器（嫁接自 DuET readable 可读制谱算法）。

复用 DuET 的核心非推理制谱逻辑（DIV=24、duple_split、type_of、beam、Speller、key_alters 与小节内临时变音记号跟踪），
仅依赖 Python 标准库与 mido，可在无 MuseScore / 无 GPU / 任意隔离 venv 下稳定生成可供 OSMD 与 MuseScore 4 阅读的 MusicXML。
"""

from __future__ import annotations

from bisect import bisect_left
from collections import defaultdict
from fractions import Fraction as F
import json
import math
from pathlib import Path
from typing import Any
from xml.sax.saxutils import escape

DIV = 24
STEPS = "CDEFGAB"
STEP_PC = {"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}
ACC_NAME = {-2: "flat-flat", -1: "flat", 0: "natural", 1: "sharp", 2: "double-sharp"}
TYPES = {
    F(4): "whole",
    F(2): "half",
    F(1): "quarter",
    F(1, 2): "eighth",
    F(1, 4): "16th",
    F(1, 8): "32nd",
    F(1, 16): "64th",
}
VALUES = (F(4), F(3), F(2), F(3, 2), F(1), F(3, 4), F(1, 2), F(3, 8), F(1, 4), F(1, 8))

# Krumhansl-Schmuckler 大/小调音级轮廓，用于无调号 MIDI 的调号估计
_KS_MAJOR = [6.35, 2.23, 3.48, 2.33, 4.38, 4.09, 2.52, 5.19, 2.39, 3.66, 2.29, 2.88]
_KS_MINOR = [6.33, 2.68, 3.52, 5.38, 2.60, 3.53, 2.54, 4.75, 3.98, 2.69, 3.34, 3.17]
_MAJOR_FIFTHS = {0: 0, 7: 1, 2: 2, 9: 3, 4: 4, 11: 5, 6: 6, 1: -5, 8: -4, 3: -3, 10: -2, 5: -1}
_MINOR_FIFTHS = {9: 0, 4: 1, 11: 2, 6: 3, 1: 4, 8: 5, 3: 6, 10: -5, 5: -4, 0: -3, 7: -2, 2: -1}

# 常用 General MIDI 乐器名称（用于多乐器乐谱分谱命名）
_GM_NAMES = {
    0: "Acoustic Grand Piano",
    4: "Electric Piano",
    24: "Acoustic Guitar",
    25: "Steel Guitar",
    27: "Clean Electric Guitar",
    29: "Overdriven Guitar",
    30: "Distortion Guitar",
    32: "Acoustic Bass",
    33: "Electric Bass",
    34: "Picked Bass",
    40: "Violin",
    42: "Cello",
    48: "Strings",
    56: "Trumpet",
    65: "Alto Sax",
    66: "Tenor Sax",
    73: "Flute",
}


def key_alters(fifths: int) -> dict[str, int]:
    """根据五度圈调号返回每个音名对应的默认升降号。"""
    order_sharp, order_flat = "FCGDAEB", "BEADGCF"
    alt = {s: 0 for s in STEPS}
    if fifths > 0:
        for s in order_sharp[:fifths]:
            alt[s] = 1
    elif fifths < 0:
        for s in order_flat[:-fifths]:
            alt[s] = -1
    return alt


def spelling_table(fifths: int) -> dict[int, tuple[str, int]]:
    fifths = max(-7, min(7, int(fifths)))
    ka = key_alters(fifths)
    table: dict[int, tuple[str, int]] = {}
    for s in STEPS:
        table[(STEP_PC[s] + ka[s]) % 12] = (s, ka[s])
    for pc in range(12):
        if pc in table:
            continue
        nat = [s for s in STEPS if STEP_PC[s] == pc]
        if nat:
            table[pc] = (nat[0], 0)
        elif fifths >= 0:
            s = [s for s in STEPS if STEP_PC[s] == (pc - 1) % 12][0]
            table[pc] = (s, 1)
        else:
            s = [s for s in STEPS if STEP_PC[s] == (pc + 1) % 12][0]
            table[pc] = (s, -1)
    return table


class Speller:
    """嫁接自 DuET：调性感知的音高拼写器。"""

    def __init__(self, fifths: int) -> None:
        self.fifths = max(-7, min(7, int(fifths)))
        self.table = spelling_table(self.fifths)
        self.key_alt = key_alters(self.fifths)

    def spell(self, pitch: int) -> tuple[str, int, int]:
        step, alt = self.table[int(pitch) % 12]
        octave = (int(pitch) - alt) // 12 - 1
        return step, alt, octave


def estimate_key_fifths(pitches: list[int]) -> int:
    """基于 Krumhansl-Schmuckler 相关系数估计调号五度圈值 (-7..7)。"""
    if not pitches:
        return 0
    hist = [0.0] * 12
    for p in pitches:
        hist[int(p) % 12] += 1.0
    total = sum(hist)
    if total <= 0:
        return 0

    def _corr(profile: list[float], shift: int) -> float:
        rot = [hist[(i + shift) % 12] for i in range(12)]
        mx = sum(rot) / 12.0
        my = sum(profile) / 12.0
        num = sum((a - mx) * (b - my) for a, b in zip(rot, profile))
        den = math.sqrt(sum((a - mx) ** 2 for a in rot) * sum((b - my) ** 2 for b in profile))
        return num / den if den > 1e-12 else 0.0

    best_score = -2.0
    best_fifths = 0
    for root in range(12):
        s_maj = _corr(_KS_MAJOR, root)
        if s_maj > best_score:
            best_score = s_maj
            best_fifths = _MAJOR_FIFTHS[root]
        s_min = _corr(_KS_MINOR, root)
        if s_min > best_score:
            best_score = s_min
            best_fifths = _MINOR_FIFTHS[root]
    return best_fifths


def duple_split(p: F, length: F, bar_beats: int) -> list[tuple[F, F]]:
    """嫁接自 DuET：将 [p, p+length) 切分为符合拍线可读性的音符/休止符时值。"""
    out: list[tuple[F, F]] = []
    cur = p
    rem = length
    while rem > 0:
        ok: F | None = None
        for v in VALUES:
            if v > rem or v > bar_beats:
                continue
            end = cur + v
            if cur.denominator == 1:
                ip = int(cur)
                if ip == 0:
                    good = True
                elif bar_beats == 4 and ip == 2:
                    good = v <= 2
                elif bar_beats == 4 and ip == 1:
                    good = v <= 1 or v == 2
                else:
                    good = v <= min(2, bar_beats - ip) and (v.denominator == 1 or v <= 1)
            else:
                good = end <= int(cur) + 1 or (
                    cur - int(cur) == F(1, 2) and v == 1 and int(cur) % 2 == 0 and int(cur) + 2 <= bar_beats
                )
            if good:
                ok = v
                break
        if ok is None:
            ok = min(rem, F(1, 8))
        out.append((cur, ok))
        cur += ok
        rem -= ok
    return out


def type_of(v: F) -> tuple[str, int]:
    if v in TYPES:
        return TYPES[v], 0
    if (v * F(2, 3)) in TYPES:
        return TYPES[v * F(2, 3)], 1
    if (v * F(4, 7)) in TYPES:
        return TYPES[v * F(4, 7)], 2
    for base in sorted(TYPES.keys(), reverse=True):
        if base <= v:
            return TYPES[base], 0
    return "16th", 0


def beam(pieces: list[dict[str, Any]], bar_beats: int) -> None:
    """嫁接自 DuET：为八分/十六分/三十二分音符自动计算符杠（beam）。"""
    for pc in pieces:
        pc["beam"] = {}
    span = 2 if bar_beats % 2 == 0 else 1
    groups: list[list[dict[str, Any]]] = []
    cur: list[dict[str, Any]] = []
    for pc in pieces:
        beamable = pc["ev"] is not None and type_of(pc["d"])[0] in ("eighth", "16th", "32nd", "64th")
        if beamable and cur and int(cur[-1]["s"] / span) == int(pc["s"] / span):
            cur.append(pc)
        else:
            if len(cur) > 1:
                groups.append(cur)
            cur = [pc] if beamable else []
    if len(cur) > 1:
        groups.append(cur)

    refined: list[list[dict[str, Any]]] = []
    for g in groups:
        if any(type_of(p["d"])[0] != "eighth" for p in g):
            sub: dict[int, list[dict[str, Any]]] = defaultdict(list)
            for p in g:
                sub[int(p["s"])].append(p)
            refined.extend(v for v in sub.values() if len(v) > 1)
        else:
            refined.append(g)

    for g in refined:
        for i, p in enumerate(g):
            p["beam"][1] = "begin" if i == 0 else ("end" if i == len(g) - 1 else "continue")
        for lvl, names in ((2, ("16th", "32nd", "64th")), (3, ("32nd", "64th")), (4, ("64th",))):
            flags = [type_of(p["d"])[0] in names for p in g]
            i = 0
            while i < len(g):
                if not flags[i]:
                    i += 1
                    continue
                j = i
                while j + 1 < len(g) and flags[j + 1]:
                    j += 1
                if j > i:
                    for k in range(i, j + 1):
                        g[k]["beam"][lvl] = "begin" if k == i else ("end" if k == j else "continue")
                else:
                    g[i]["beam"][lvl] = "forward hook" if i == 0 else "backward hook"
                i = j + 1


def _instrument_label(name: str, program: int, is_drum: bool) -> str:
    if is_drum:
        return "Drums"
    cleaned = (name or "").strip()
    if cleaned and not cleaned.lower().startswith("track "):
        return cleaned
    return _GM_NAMES.get(program, f"Program {program}")


def _detect_part_clef(name: str, program: int, is_drum: bool, pitches: list[int]) -> str:
    low = (name or "").lower()
    if is_drum or "drum" in low:
        return "percussion"
    if "piano" in low or "keyboard" in low or program in range(0, 8):
        return "grand"
    if "bass" in low or program in range(32, 40):
        return "bass"
    if pitches and (sum(pitches) / len(pitches)) < 54:
        return "bass"
    return "treble"


def extract_midi_notes(midi_path: Path | str) -> dict[str, Any]:
    """解析 MIDI 文件并输出标准化的速度、拍号、分轨与音符事件列表（兼容 notes.json）。"""
    import mido

    mid = mido.MidiFile(str(midi_path))
    tpb = max(1, int(mid.ticks_per_beat or 480))

    # 收集全曲 tempo 与拍号事件（按绝对 tick 排序）
    tempo_events: list[tuple[int, int]] = [(0, 500000)]  # 默认 120 BPM
    beats_per_bar = 4
    beat_type = 4
    ts_found = False

    for tr in mid.tracks:
        tick = 0
        for msg in tr:
            tick += msg.time
            if msg.type == "set_tempo":
                tempo_events.append((tick, int(msg.tempo)))
            elif msg.type == "time_signature" and not ts_found:
                beats_per_bar = max(1, int(msg.numerator))
                beat_type = max(1, int(msg.denominator))
                ts_found = True

    tempo_events.sort(key=lambda x: x[0])
    # 合并同 tick 重复 tempo，保留最后一个
    merged_tempos: list[tuple[int, int]] = []
    for t, val in tempo_events:
        if merged_tempos and merged_tempos[-1][0] == t:
            merged_tempos[-1] = (t, val)
        else:
            merged_tempos.append((t, val))

    # 预计算每段 tempo 的累计秒数
    tempo_anchors: list[tuple[int, float, int]] = []  # (tick, sec_at_tick, us_per_beat)
    acc_sec = 0.0
    prev_tick = 0
    prev_tempo = merged_tempos[0][1]
    for t, val in merged_tempos:
        if t > prev_tick:
            acc_sec += ((t - prev_tick) / tpb) * (prev_tempo / 1_000_000.0)
            prev_tick = t
        prev_tempo = val
        tempo_anchors.append((t, acc_sec, val))

    def tick_to_sec(target_tick: int) -> float:
        base_tick, base_sec, us = tempo_anchors[0]
        for at_tick, at_sec, at_us in tempo_anchors:
            if at_tick <= target_tick:
                base_tick, base_sec, us = at_tick, at_sec, at_us
            else:
                break
        return base_sec + ((target_tick - base_tick) / tpb) * (us / 1_000_000.0)

    def sec_to_beat(target_sec: float) -> float:
        if target_sec <= 0:
            return 0.0
        base_tick, base_sec, us = tempo_anchors[0]
        for at_tick, at_sec, at_us in tempo_anchors:
            if at_sec <= target_sec:
                base_tick, base_sec, us = at_tick, at_sec, at_us
            else:
                break
        beat_sec = max(1e-6, us / 1_000_000.0)
        return (base_tick / tpb) + (target_sec - base_sec) / beat_sec

    bpm = round(60_000_000.0 / max(1, merged_tempos[0][1]), 2)
    notes: list[dict[str, Any]] = []
    pedals: list[dict[str, Any]] = []
    tracks_meta: list[dict[str, Any]] = []
    idx = 0
    max_note_tick = 0

    for ti, tr in enumerate(mid.tracks):
        tick = 0
        tr_name = ""
        ch_program: dict[int, int] = {}
        active: dict[tuple[int, int], list[tuple[int, int]]] = defaultdict(list)
        open_pedal_tick: dict[int, int] = {}
        tr_note_count = 0

        for msg in tr:
            tick += msg.time
            if msg.type == "track_name" and not tr_name:
                tr_name = msg.name.strip()
            elif msg.type == "program_change":
                ch_program[int(msg.channel)] = int(msg.program)
            elif msg.type == "control_change" and int(msg.control) == 64:
                ch = int(msg.channel)
                if int(msg.value) >= 64:
                    if ch not in open_pedal_tick:
                        open_pedal_tick[ch] = tick
                else:
                    if ch in open_pedal_tick:
                        st = open_pedal_tick.pop(ch)
                        if tick > st:
                            pedals.append(
                                {
                                    "onset_time": round(tick_to_sec(st), 4),
                                    "offset_time": round(tick_to_sec(tick), 4),
                                    "start_beat": st / tpb,
                                    "end_beat": tick / tpb,
                                }
                            )
            elif msg.type == "note_on" and int(msg.velocity) > 0:
                key = (int(msg.channel), int(msg.note))
                active[key].append((tick, int(msg.velocity)))
            elif msg.type == "note_off" or (msg.type == "note_on" and int(msg.velocity) == 0):
                key = (int(msg.channel), int(msg.note))
                if not active[key]:
                    continue
                start_tick, vel = active[key].pop(0)
                end_tick = max(start_tick + 1, tick)
                if end_tick > max_note_tick:
                    max_note_tick = end_tick
                ch, pitch = key
                is_drum = ch == 9
                prog = ch_program.get(ch, 0)
                notes.append(
                    {
                        "index": idx,
                        "track": ti,
                        "instrument": _instrument_label(tr_name, prog, is_drum),
                        "program": prog,
                        "channel": ch,
                        "is_drum": is_drum,
                        "pitch": pitch,
                        "velocity": vel,
                        "start": round(tick_to_sec(start_tick), 4),
                        "end": round(tick_to_sec(end_tick), 4),
                        "start_beat": start_tick / tpb,
                        "end_beat": end_tick / tpb,
                    }
                )
                idx += 1
                tr_note_count += 1

        # 关闭音轨末尾尚未抬起的踏板事件
        for ch, st in open_pedal_tick.items():
            end_t = max(st + 1, tick, max_note_tick)
            pedals.append(
                {
                    "onset_time": round(tick_to_sec(st), 4),
                    "offset_time": round(tick_to_sec(end_t), 4),
                    "start_beat": st / tpb,
                    "end_beat": end_t / tpb,
                }
            )

        if tr_note_count > 0:
            tracks_meta.append({"index": ti, "name": tr_name or f"Track {ti + 1}", "note_count": tr_note_count})

    notes.sort(key=lambda n: (n["start_beat"], n["instrument"], n["pitch"]))
    pedals.sort(key=lambda p: (p["start_beat"], p["end_beat"]))
    for i, n in enumerate(notes):
        n["index"] = i

    return {
        "bpm": bpm,
        "beats_per_bar": beats_per_bar,
        "beat_type": beat_type,
        "tracks": tracks_meta,
        "notes": notes,
        "pedals": pedals,
        "tempo_anchors": tempo_anchors,
        "tpb": tpb,
        "_sec_to_beat": sec_to_beat,
    }


def _load_pedal_spans(
    pedals: list[dict[str, Any]] | None,
    pedals_path: Path | str | None,
    midi_path: Path | str,
    parsed: dict[str, Any],
    bpm: float,
    max_beats: float,
    grid: int = 4,
) -> list[tuple[F, F]]:
    """按优先级加载延音踏板区间（beats 量化至 1/grid 拍）：显式参数 > pedals_path > 同目录 pedals.json > MIDI CC64。"""
    raw_items: list[dict[str, Any]] | None = None
    if pedals is not None:
        raw_items = list(pedals)
    else:
        cand_path: Path | None = None
        if pedals_path is not None:
            p = Path(pedals_path)
            if p.is_file():
                cand_path = p
        else:
            sibling = Path(midi_path).parent / "pedals.json"
            if sibling.is_file():
                cand_path = sibling
        if cand_path is not None:
            try:
                loaded = json.loads(cand_path.read_text(encoding="utf-8"))
                if isinstance(loaded, list):
                    raw_items = loaded
            except Exception:  # noqa: BLE001
                raw_items = None
    if raw_items is None:
        raw_items = list(parsed.get("pedals") or [])

    if not raw_items:
        return []

    sec_to_beat = parsed.get("_sec_to_beat")

    def to_beat_sec(val: float) -> float:
        if callable(sec_to_beat):
            return float(sec_to_beat(val))
        return val * (max(1.0, bpm) / 60.0)

    spans: list[tuple[F, F]] = []
    cap = F(max(1, int(math.ceil(max_beats * grid))), grid)
    step = F(1, grid)

    for item in raw_items:
        if not isinstance(item, dict):
            continue
        sb: float | None = None
        eb: float | None = None
        if item.get("start_beat") is not None and item.get("end_beat") is not None:
            try:
                sb = float(item["start_beat"])
                eb = float(item["end_beat"])
            except (TypeError, ValueError):
                continue
        else:
            raw_on = item.get("onset_time", item.get("start_time", item.get("start")))
            raw_off = item.get("offset_time", item.get("end_time", item.get("end")))
            if raw_on is None or raw_off is None:
                continue
            try:
                on_s = float(raw_on)
                off_s = float(raw_off)
            except (TypeError, ValueError):
                continue
            if off_s <= on_s or off_s <= 0:
                continue
            sb = to_beat_sec(max(0.0, on_s))
            eb = to_beat_sec(off_s)

        if sb is None or eb is None or eb <= sb:
            continue
        q_on = max(F(0), min(cap - step, F(round(sb * grid), grid)))
        q_off = max(q_on + step, min(cap, F(round(eb * grid), grid)))
        if q_off > q_on:
            spans.append((q_on, q_off))

    if not spans:
        return []

    spans.sort(key=lambda x: (x[0], x[1]))
    # 合并重叠区间，但保留恰好首尾相接的踩踏切换点以便输出 type="change"
    merged: list[tuple[F, F]] = [spans[0]]
    for s, e in spans[1:]:
        ps, pe = merged[-1]
        if s < pe:
            merged[-1] = (ps, max(pe, e))
        else:
            merged.append((s, e))
    return merged


def _align_pedals_to_slots(
    spans: list[tuple[F, F]],
    slots: list[tuple[int, F, F]],
) -> dict[int, list[tuple[F, str]]]:
    """将踏板区间对齐到真实音符/休止符游标，保证每个游标最多 1 条踏板指令且绝不在小节末尾悬空 start/change。

    slots 最后一个元素为全曲终止小节线游标，仅允许放置 closing stop。
    """
    if not spans or len(slots) < 2:
        return {}

    beats = [s[2] for s in slots]
    max_start_idx = len(slots) - 2
    max_end_idx = len(slots) - 1

    def nearest_slot(target: F, hi_idx: int) -> int:
        pos = bisect_left(beats, target)
        if pos <= 0:
            return 0
        if pos >= hi_idx:
            return hi_idx
        prev_diff = target - beats[pos - 1]
        next_diff = beats[pos] - target
        return pos - 1 if prev_diff <= next_diff else pos

    snapped: list[tuple[int, int]] = []
    for s, e in spans:
        i_s = nearest_slot(s, max_start_idx)
        i_e = nearest_slot(e, max_end_idx)
        if i_e > i_s:
            snapped.append((i_s, i_e))

    if not snapped:
        return {}

    snapped.sort(key=lambda x: (x[0], x[1]))
    # 合并重叠区间，保留首尾恰好相接的区间以便输出单条 change
    merged: list[tuple[int, int]] = [snapped[0]]
    for i_s, i_e in snapped[1:]:
        p_s, p_e = merged[-1]
        if i_s < p_e:
            merged[-1] = (p_s, max(p_e, i_e))
        else:
            merged.append((i_s, i_e))

    by_bar: dict[int, list[tuple[F, str]]] = defaultdict(list)
    for i, (i_s, i_e) in enumerate(merged):
        prev_end = merged[i - 1][1] if i > 0 else None
        kind_start = "change" if (prev_end is not None and i_s == prev_end) else "start"
        m_num, local_beat, _ = slots[i_s]
        by_bar[m_num].append((local_beat, kind_start))

        next_start = merged[i + 1][0] if i + 1 < len(merged) else None
        if next_start is None or i_e != next_start:
            em_num, elocal_beat, _ = slots[i_e]
            by_bar[em_num].append((elocal_beat, "stop"))

    for m_num in by_bar:
        by_bar[m_num].sort(key=lambda x: x[0])
    return by_bar


def _render_pedal_direction_xml(kind: str, staff_num: int) -> list[str]:
    sound_val = "no" if kind == "stop" else "yes"
    sign_val = "yes" if kind == "start" else "no"
    lines = [
        '      <direction placement="below">',
        "        <direction-type>",
        f'          <pedal type="{kind}" line="yes" sign="{sign_val}"/>',
        "        </direction-type>",
    ]
    if staff_num > 0:
        lines.append(f"        <staff>{staff_num}</staff>")
    lines.append(f'        <sound damper-pedal="{sound_val}"/>')
    lines.append("      </direction>")
    return lines


def _quantize_events(raw_notes: list[dict[str, Any]], grid: int = 4) -> list[dict[str, Any]]:
    """将音符起止拍量化到 1/grid 拍网格，并按同拍同声部聚合为和弦事件。"""
    if not raw_notes:
        return []
    step = F(1, grid)
    grouped: dict[tuple[F, F], set[int]] = defaultdict(set)
    for n in raw_notes:
        on_q = max(F(0), F(round(float(n["start_beat"]) * grid), grid))
        off_q = F(round(float(n["end_beat"]) * grid), grid)
        if off_q <= on_q:
            off_q = on_q + step
        grouped[(on_q, off_q)].add(int(n["pitch"]))

    # 合并相同起拍但不同时值的重叠音符时，按 (on, off) 各自保留，再按时值裁剪单音避免同拍撞车
    events = [
        {"on": on, "end": off, "notes": sorted(pitches)}
        for (on, off), pitches in sorted(grouped.items(), key=lambda item: (item[0][0], item[0][1]))
    ]
    # 防止同一时刻出现超过两个不同结束点的复音碎片：同一 on 取全部音高并用中位偏长时值（最多裁剪到下一个同音）
    by_on: dict[F, list[dict[str, Any]]] = defaultdict(list)
    for ev in events:
        by_on[ev["on"]].append(ev)

    collapsed: list[dict[str, Any]] = []
    for on in sorted(by_on.keys()):
        bucket = by_on[on]
        all_pitches = sorted({p for ev in bucket for p in ev["notes"]})
        end = max(ev["end"] for ev in bucket)
        collapsed.append({"on": on, "end": end, "notes": all_pitches})

    # 避免相邻和弦事件相互覆盖导致单声部时间线倒退
    for i in range(len(collapsed) - 1):
        nxt_on = collapsed[i + 1]["on"]
        if collapsed[i]["end"] > nxt_on:
            collapsed[i]["end"] = max(collapsed[i]["on"] + F(1, 8), nxt_on)
    return collapsed


def _layout_measure_pieces(events: list[dict[str, Any]], lo: F, hi: F, bar_beats: int) -> list[dict[str, Any]]:
    """将单个小节内的和弦事件切片为完整覆盖 [0, bar_beats) 的音符/休止符序列。"""
    bar_items: list[dict[str, Any]] = []
    for ev in events:
        if ev["end"] <= lo or ev["on"] >= hi:
            continue
        s = max(ev["on"], lo) - lo
        e = min(ev["end"], hi) - lo
        if e > s:
            bar_items.append({"s": s, "e": e, "ev": ev, "tie_in": ev["on"] < lo, "tie_out": ev["end"] > hi})
    bar_items.sort(key=lambda x: x["s"])

    pieces: list[dict[str, Any]] = []
    cursor = F(0)
    bar_len = F(bar_beats)
    for item in bar_items:
        s = item["s"]
        e = min(item["e"], bar_len)
        if s > cursor:
            for rs, rd in duple_split(cursor, s - cursor, bar_beats):
                pieces.append({"s": rs, "d": rd, "ev": None, "tie_in": False, "tie_out": False, "beam": {}})
        if e <= s:
            continue
        if s < cursor:
            s = cursor
        if e <= s:
            continue
        splits = duple_split(s, e - s, bar_beats)
        for i, (ps, pd) in enumerate(splits):
            pieces.append(
                {
                    "s": ps,
                    "d": pd,
                    "ev": item["ev"],
                    "tie_in": item["tie_in"] or i > 0,
                    "tie_out": item["tie_out"] or i < len(splits) - 1,
                    "beam": {},
                }
            )
        cursor = e

    if cursor < bar_len:
        for rs, rd in duple_split(cursor, bar_len - cursor, bar_beats):
            pieces.append({"s": rs, "d": rd, "ev": None, "tie_in": False, "tie_out": False, "beam": {}})

    beam(pieces, bar_beats)
    return pieces


def _render_staff_measure_xml(
    pieces: list[dict[str, Any]],
    staff_num: int,
    voice_num: int,
    sp: Speller,
    is_percussion: bool,
    pedal_events: list[tuple[F, str]] | None = None,
) -> list[str]:
    """渲染单谱表一个小节内的 MusicXML <note> 与可选踏板 <direction> 元素。"""
    lines: list[str] = []
    acc_state: dict[tuple[str, int], int] = {}
    p_evs = list(pedal_events or [])
    p_idx = 0

    for pc in pieces:
        while p_idx < len(p_evs) and p_evs[p_idx][0] <= pc["s"]:
            lines.extend(_render_pedal_direction_xml(p_evs[p_idx][1], staff_num))
            p_idx += 1

        dur = max(1, int(pc["d"] * DIV))
        ntype, dots = type_of(pc["d"])
        ev = pc["ev"]
        if ev is None:
            lines.append("      <note>")
            lines.append("        <rest/>")
            lines.append(f"        <duration>{dur}</duration>")
            lines.append(f"        <voice>{voice_num}</voice>")
            lines.append(f"        <type>{ntype}</type>")
            for _ in range(dots):
                lines.append("        <dot/>")
            if staff_num > 0:
                lines.append(f"        <staff>{staff_num}</staff>")
            lines.append("      </note>")
            continue

        tie_in = bool(pc["tie_in"])
        tie_out = bool(pc["tie_out"])
        for j, pitch in enumerate(ev["notes"]):
            lines.append("      <note>")
            if j > 0:
                lines.append("        <chord/>")
            if is_percussion:
                lines.append("        <unpitched>")
                lines.append("          <display-step>C</display-step>")
                lines.append("          <display-octave>5</display-octave>")
                lines.append("        </unpitched>")
            else:
                step, alt, octv = sp.spell(pitch)
                lines.append("        <pitch>")
                lines.append(f"          <step>{step}</step>")
                if alt != 0:
                    lines.append(f"          <alter>{alt}</alter>")
                lines.append(f"          <octave>{octv}</octave>")
                lines.append("        </pitch>")
            lines.append(f"        <duration>{dur}</duration>")
            if tie_in:
                lines.append('        <tie type="stop"/>')
            if tie_out:
                lines.append('        <tie type="start"/>')
            lines.append(f"        <voice>{voice_num}</voice>")
            lines.append(f"        <type>{ntype}</type>")
            for _ in range(dots):
                lines.append("        <dot/>")
            if not is_percussion and not tie_in:
                step, alt, octv = sp.spell(pitch)
                prev_alt = acc_state.get((step, octv), sp.key_alt.get(step, 0))
                if alt != prev_alt:
                    lines.append(f"        <accidental>{ACC_NAME[alt]}</accidental>")
                    acc_state[(step, octv)] = alt
            if staff_num > 0:
                lines.append(f"        <staff>{staff_num}</staff>")
            if j == 0:
                for lvl in sorted(pc["beam"].keys()):
                    lines.append(f'        <beam number="{lvl}">{pc["beam"][lvl]}</beam>')
            if tie_in or tie_out:
                lines.append("        <notations>")
                if tie_in:
                    lines.append('          <tied type="stop"/>')
                if tie_out:
                    lines.append('          <tied type="start"/>')
                lines.append("        </notations>")
            lines.append("      </note>")

    while p_idx < len(p_evs):
        lines.extend(_render_pedal_direction_xml(p_evs[p_idx][1], staff_num))
        p_idx += 1
    return lines


def _split_piano_hands(notes: list[dict[str, Any]]) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """简单的钢琴左右手分谱：以中央 C (MIDI 60) 为界，保持同一时刻音高均衡。"""
    rh: list[dict[str, Any]] = []
    lh: list[dict[str, Any]] = []
    for n in notes:
        if int(n["pitch"]) >= 60:
            rh.append(n)
        else:
            lh.append(n)
    return rh, lh


def convert_midi_to_musicxml(
    midi_path: Path | str,
    out_xml_path: Path | str,
    *,
    title: str = "Score",
    mode: str = "piano",
    beat_grid: dict[str, Any] | None = None,
    pedals: list[dict[str, Any]] | None = None,
    pedals_path: Path | str | None = None,
) -> dict[str, Any]:
    """将 MIDI 文件转换为完整可读的 MusicXML 4.0 文档并返回统计信息（自动写入踏板记号）。"""
    parsed = extract_midi_notes(midi_path)
    bpm = float((beat_grid or {}).get("bpm") or parsed["bpm"] or 120.0)
    if bpm <= 0:
        bpm = 120.0
    beats_per_bar = int((beat_grid or {}).get("beats_per_bar") or parsed["beats_per_bar"] or 4)
    beat_type = int(parsed["beat_type"] or 4)
    beats_per_bar = max(1, min(12, beats_per_bar))

    notes: list[dict[str, Any]] = parsed["notes"]
    pitched = [int(n["pitch"]) for n in notes if not n.get("is_drum")]
    fifths = estimate_key_fifths(pitched)
    sp = Speller(fifths)

    # 构建分谱列表
    parts: list[dict[str, Any]] = []
    if mode == "band" and notes:
        by_inst: dict[tuple[str, bool, int], list[dict[str, Any]]] = defaultdict(list)
        for n in notes:
            key = (str(n["instrument"]), bool(n["is_drum"]), int(n["program"]))
            by_inst[key].append(n)
        for i, ((inst_name, is_drum, prog), group) in enumerate(sorted(by_inst.items()), start=1):
            clef = _detect_part_clef(inst_name, prog, is_drum, [int(x["pitch"]) for x in group])
            parts.append(
                {
                    "id": f"P{i}",
                    "name": inst_name,
                    "clef": clef,
                    "is_drum": is_drum,
                    "notes": group,
                }
            )
    else:
        parts.append({"id": "P1", "name": "Piano", "clef": "grand", "is_drum": False, "notes": notes})

    max_beat = max((float(n["end_beat"]) for n in notes), default=0.0)
    num_measures = max(1, int(math.ceil(max_beat / beats_per_bar))) if max_beat > 0 else 1
    pedal_spans = _load_pedal_spans(
        pedals=pedals,
        pedals_path=pedals_path,
        midi_path=midi_path,
        parsed=parsed,
        bpm=bpm,
        max_beats=float(num_measures * beats_per_bar),
    )
    rendered_pedal_count = 0

    out: list[str] = [
        '<?xml version="1.0" encoding="UTF-8"?>',
        '<!DOCTYPE score-partwise PUBLIC "-//Recordare//DTD MusicXML 4.0 Partwise//EN" '
        '"http://www.musicxml.org/dtds/partwise.dtd">',
        '<score-partwise version="4.0">',
        "  <work>",
        f"    <work-title>{escape(str(title or 'Score'))}</work-title>",
        "  </work>",
        "  <identification>",
        "    <encoding>",
        "      <software>Score Maker Hub (grafted DuET non-ML engraver)</software>",
        "    </encoding>",
        "  </identification>",
        "  <part-list>",
    ]
    for pt in parts:
        out.append(f'    <score-part id="{pt["id"]}">')
        out.append(f'      <part-name>{escape(pt["name"])}</part-name>')
        out.append("    </score-part>")
    out.append("  </part-list>")

    bar_div = beats_per_bar * DIV
    for pt in parts:
        out.append(f'  <part id="{pt["id"]}">')
        clef_kind = pt["clef"]
        is_grand = clef_kind == "grand"
        if is_grand:
            rh_raw, lh_raw = _split_piano_hands(pt["notes"])
            rh_evs = _quantize_events(rh_raw)
            lh_evs = _quantize_events(lh_raw)
            single_evs = []
            measure_rh = {
                m: _layout_measure_pieces(rh_evs, F((m - 1) * beats_per_bar), F(m * beats_per_bar), beats_per_bar)
                for m in range(1, num_measures + 1)
            }
            measure_lh = {
                m: _layout_measure_pieces(lh_evs, F((m - 1) * beats_per_bar), F(m * beats_per_bar), beats_per_bar)
                for m in range(1, num_measures + 1)
            }
            measure_single = {}
            pedal_target = measure_lh if pt["id"] == "P1" else None
        else:
            rh_evs, lh_evs = [], []
            single_evs = _quantize_events(pt["notes"])
            measure_rh = {}
            measure_lh = {}
            measure_single = {
                m: _layout_measure_pieces(single_evs, F((m - 1) * beats_per_bar), F(m * beats_per_bar), beats_per_bar)
                for m in range(1, num_measures + 1)
            }
            pedal_target = measure_single if (not pt["is_drum"] and mode == "piano" and pt["id"] == "P1") else None

        part_pedal_by_bar: dict[int, list[tuple[F, str]]] = {}
        if pedal_target is not None and pedal_spans:
            slots: list[tuple[int, F, F]] = []
            for m in range(1, num_measures + 1):
                base_beat = F((m - 1) * beats_per_bar)
                for pc in pedal_target[m]:
                    slots.append((m, pc["s"], base_beat + pc["s"]))
            slots.append((num_measures, F(beats_per_bar), F(num_measures * beats_per_bar)))
            part_pedal_by_bar = _align_pedals_to_slots(pedal_spans, slots)
            rendered_pedal_count = sum(
                1 for evs in part_pedal_by_bar.values() for _, k in evs if k in ("start", "change")
            )

        for m in range(1, num_measures + 1):
            out.append(f'    <measure number="{m}">')
            if m == 1:
                out.append("      <attributes>")
                out.append(f"        <divisions>{DIV}</divisions>")
                out.append("        <key>")
                out.append(f"          <fifths>{0 if pt['is_drum'] else fifths}</fifths>")
                out.append("        </key>")
                out.append("        <time>")
                out.append(f"          <beats>{beats_per_bar}</beats>")
                out.append(f"          <beat-type>{beat_type}</beat-type>")
                out.append("        </time>")
                if is_grand:
                    out.append("        <staves>2</staves>")
                    out.append('        <clef number="1"><sign>G</sign><line>2</line></clef>')
                    out.append('        <clef number="2"><sign>F</sign><line>4</line></clef>')
                elif clef_kind == "bass":
                    out.append("        <clef><sign>F</sign><line>4</line></clef>")
                elif clef_kind == "percussion":
                    out.append("        <clef><sign>percussion</sign><line>2</line></clef>")
                else:
                    out.append("        <clef><sign>G</sign><line>2</line></clef>")
                out.append("      </attributes>")
                out.append('      <direction placement="above">')
                out.append("        <direction-type>")
                out.append("          <metronome>")
                out.append("            <beat-unit>quarter</beat-unit>")
                out.append(f"            <per-minute>{int(round(bpm))}</per-minute>")
                out.append("          </metronome>")
                out.append("        </direction-type>")
                out.append(f'        <sound tempo="{bpm:.2f}"/>')
                out.append("      </direction>")

            if is_grand:
                out.extend(_render_staff_measure_xml(measure_rh[m], 1, 1, sp, False))
                out.append(f"      <backup><duration>{bar_div}</duration></backup>")
                out.extend(
                    _render_staff_measure_xml(
                        measure_lh[m],
                        2,
                        2,
                        sp,
                        False,
                        pedal_events=part_pedal_by_bar.get(m),
                    )
                )
            else:
                out.extend(
                    _render_staff_measure_xml(
                        measure_single[m],
                        0,
                        1,
                        sp,
                        bool(pt["is_drum"]),
                        pedal_events=part_pedal_by_bar.get(m),
                    )
                )

            if m == num_measures:
                out.append('      <barline location="right"><bar-style>light-heavy</bar-style></barline>')
            out.append("    </measure>")
        out.append("  </part>")

    out.append("</score-partwise>\n")

    dst = Path(out_xml_path)
    dst.parent.mkdir(parents=True, exist_ok=True)
    dst.write_text("\n".join(out), encoding="utf-8")

    return {
        "measures": num_measures,
        "parts": len(parts),
        "notes": len(notes),
        "pedals": rendered_pedal_count,
        "fifths": fifths,
        "bpm": bpm,
        "beats_per_bar": beats_per_bar,
    }
