"""midi_to_musicxml 单元测试。"""

from __future__ import annotations

import sys
import tempfile
import unittest
import xml.etree.ElementTree as ET
from pathlib import Path

COMMON_DIR = str(Path(__file__).resolve().parent)
if COMMON_DIR not in sys.path:
    sys.path.insert(0, COMMON_DIR)

import midi_to_musicxml as mx  # noqa: E402


class TestMidiToMusicXml(unittest.TestCase):
    def _has_mido(self) -> bool:
        try:
            import mido  # noqa: F401

            return True
        except ImportError:
            return False

    def test_estimate_key_and_speller(self) -> None:
        # C major scale pitch classes
        c_major = [60, 62, 64, 65, 67, 69, 71, 72] * 3
        self.assertEqual(mx.estimate_key_fifths(c_major), 0)
        # G major scale has 1 sharp (F#)
        g_major = [67, 69, 71, 72, 74, 76, 78, 79] * 3
        self.assertEqual(mx.estimate_key_fifths(g_major), 1)
        sp = mx.Speller(1)
        self.assertEqual(sp.spell(66), ("F", 1, 4))

    def test_duple_split_and_type_of(self) -> None:
        from fractions import Fraction as F

        parts = mx.duple_split(F(0), F(5, 2), 4)
        self.assertEqual(sum(d for _, d in parts), F(5, 2))
        self.assertEqual(mx.type_of(F(3, 2)), ("quarter", 1))
        self.assertEqual(mx.type_of(F(1, 2)), ("eighth", 0))

    def test_convert_piano_midi_with_cross_bar_tie_and_chords(self) -> None:
        if not self._has_mido():
            self.skipTest("mido not installed in host python")
        import mido

        with tempfile.TemporaryDirectory() as tmp:
            mid_path = Path(tmp) / "piano.mid"
            xml_path = Path(tmp) / "score.musicxml"

            mid = mido.MidiFile(ticks_per_beat=480)
            tr = mido.MidiTrack()
            mid.tracks.append(tr)
            tr.append(mido.MetaMessage("set_tempo", tempo=500000, time=0))
            tr.append(mido.MetaMessage("time_signature", numerator=4, denominator=4, time=0))
            # C major chord + bass note crossing bar 1 -> bar 2
            tr.append(mido.Message("note_on", note=48, velocity=80, time=0))
            tr.append(mido.Message("note_on", note=60, velocity=85, time=0))
            tr.append(mido.Message("note_on", note=64, velocity=85, time=0))
            tr.append(mido.Message("note_off", note=60, velocity=0, time=480 * 2))
            tr.append(mido.Message("note_off", note=64, velocity=0, time=0))
            # Cross-bar sustained note on E4 (beat 3..5)
            tr.append(mido.Message("note_on", note=67, velocity=90, time=480))
            tr.append(mido.Message("note_off", note=48, velocity=0, time=480))
            tr.append(mido.Message("note_off", note=67, velocity=0, time=480))
            mid.save(str(mid_path))

            parsed = mx.extract_midi_notes(mid_path)
            self.assertEqual(len(parsed["notes"]), 4)
            self.assertEqual(parsed["beats_per_bar"], 4)

            meta = mx.convert_midi_to_musicxml(mid_path, xml_path, title="Test & <Piano>", mode="piano")
            self.assertTrue(xml_path.is_file())
            self.assertGreaterEqual(meta["measures"], 2)

            raw = xml_path.read_text(encoding="utf-8")
            root = ET.fromstring(raw)
            self.assertEqual(root.attrib.get("version"), "4.0")
            self.assertIn("<staves>2</staves>", raw)
            self.assertIn('<tie type="start"/>', raw)
            self.assertIn('<tie type="stop"/>', raw)
            self.assertIn("Test &amp; &lt;Piano&gt;", raw)

    def test_convert_band_midi_with_drums(self) -> None:
        if not self._has_mido():
            self.skipTest("mido not installed in host python")
        import mido

        with tempfile.TemporaryDirectory() as tmp:
            mid_path = Path(tmp) / "band.mid"
            xml_path = Path(tmp) / "score.musicxml"

            mid = mido.MidiFile(ticks_per_beat=480)
            tr_p = mido.MidiTrack()
            tr_p.append(mido.MetaMessage("track_name", name="Piano", time=0))
            tr_p.append(mido.Message("program_change", channel=0, program=0, time=0))
            tr_p.append(mido.Message("note_on", channel=0, note=60, velocity=80, time=0))
            tr_p.append(mido.Message("note_off", channel=0, note=60, velocity=0, time=480))
            mid.tracks.append(tr_p)

            tr_b = mido.MidiTrack()
            tr_b.append(mido.MetaMessage("track_name", name="Electric Bass", time=0))
            tr_b.append(mido.Message("program_change", channel=1, program=33, time=0))
            tr_b.append(mido.Message("note_on", channel=1, note=40, velocity=85, time=0))
            tr_b.append(mido.Message("note_off", channel=1, note=40, velocity=0, time=960))
            mid.tracks.append(tr_b)

            tr_d = mido.MidiTrack()
            tr_d.append(mido.MetaMessage("track_name", name="Drums", time=0))
            tr_d.append(mido.Message("note_on", channel=9, note=36, velocity=100, time=0))
            tr_d.append(mido.Message("note_off", channel=9, note=36, velocity=0, time=240))
            mid.tracks.append(tr_d)

            mid.save(str(mid_path))

            meta = mx.convert_midi_to_musicxml(mid_path, xml_path, title="Band Demo", mode="band")
            self.assertEqual(meta["parts"], 3)
            raw = xml_path.read_text(encoding="utf-8")
            root = ET.fromstring(raw)
            self.assertEqual(len(root.findall(".//score-part")), 3)
            self.assertIn("<sign>percussion</sign>", raw)
            self.assertIn("<unpitched>", raw)

    def test_convert_empty_midi(self) -> None:
        if not self._has_mido():
            self.skipTest("mido not installed in host python")
        import mido

        with tempfile.TemporaryDirectory() as tmp:
            mid_path = Path(tmp) / "empty.mid"
            xml_path = Path(tmp) / "score.musicxml"
            mid = mido.MidiFile(ticks_per_beat=480)
            mid.tracks.append(mido.MidiTrack())
            mid.save(str(mid_path))

            meta = mx.convert_midi_to_musicxml(mid_path, xml_path, title="Empty", mode="piano")
            self.assertEqual(meta["measures"], 1)
            raw = xml_path.read_text(encoding="utf-8")
            ET.fromstring(raw)
            self.assertIn("<rest/>", raw)

    def test_convert_piano_midi_with_pedals_json_and_change(self) -> None:
        if not self._has_mido():
            self.skipTest("mido not installed in host python")
        import json
        import mido

        with tempfile.TemporaryDirectory() as tmp:
            mid_path = Path(tmp) / "transcription.mid"
            pedals_path = Path(tmp) / "pedals.json"
            xml_path = Path(tmp) / "score.musicxml"

            mid = mido.MidiFile(ticks_per_beat=480)
            tr = mido.MidiTrack()
            mid.tracks.append(tr)
            tr.append(mido.MetaMessage("set_tempo", tempo=500000, time=0))  # 120 BPM = 0.5s/beat
            tr.append(mido.MetaMessage("time_signature", numerator=4, denominator=4, time=0))
            tr.append(mido.Message("note_on", note=48, velocity=80, time=0))
            tr.append(mido.Message("note_off", note=48, velocity=0, time=480 * 4))
            tr.append(mido.Message("note_on", note=55, velocity=80, time=0))
            tr.append(mido.Message("note_off", note=55, velocity=0, time=480 * 4))
            mid.save(str(mid_path))

            # Adjacent pedal spans: 0.0-2.0s (beats 0..4), 2.0-3.5s (beats 4..7)
            pedals_path.write_text(
                json.dumps(
                    [
                        {"onset_time": 0.0, "offset_time": 2.0},
                        {"onset_time": 2.0, "offset_time": 3.5},
                    ]
                ),
                encoding="utf-8",
            )

            meta = mx.convert_midi_to_musicxml(
                mid_path, xml_path, title="Pedal Demo", mode="piano", pedals_path=pedals_path
            )
            self.assertEqual(meta["pedals"], 2)
            raw = xml_path.read_text(encoding="utf-8")
            ET.fromstring(raw)
            self.assertIn('<pedal type="start" line="yes" sign="yes"/>', raw)
            self.assertIn('<pedal type="change" line="yes" sign="no"/>', raw)
            self.assertIn('<pedal type="stop" line="yes" sign="no"/>', raw)
            self.assertIn('<sound damper-pedal="yes"/>', raw)
            self.assertIn('<sound damper-pedal="no"/>', raw)
            self.assertIn("<staff>2</staff>", raw)

    def test_convert_piano_midi_auto_discovers_sibling_pedals_json(self) -> None:
        if not self._has_mido():
            self.skipTest("mido not installed in host python")
        import json
        import mido

        with tempfile.TemporaryDirectory() as tmp:
            mid_path = Path(tmp) / "transcription.mid"
            pedals_path = Path(tmp) / "pedals.json"
            xml_path = Path(tmp) / "score.musicxml"

            mid = mido.MidiFile(ticks_per_beat=480)
            tr = mido.MidiTrack()
            mid.tracks.append(tr)
            tr.append(mido.MetaMessage("set_tempo", tempo=500000, time=0))
            tr.append(mido.Message("note_on", note=60, velocity=80, time=0))
            tr.append(mido.Message("note_off", note=60, velocity=0, time=480 * 4))
            mid.save(str(mid_path))

            pedals_path.write_text(json.dumps([{"onset_time": 0.5, "offset_time": 1.5}]), encoding="utf-8")
            meta = mx.convert_midi_to_musicxml(mid_path, xml_path, title="Auto Pedal", mode="piano")
            self.assertEqual(meta["pedals"], 1)
            raw = xml_path.read_text(encoding="utf-8")
            ET.fromstring(raw)
            self.assertIn('<pedal type="start"', raw)
            self.assertIn('<pedal type="stop"', raw)

    def test_convert_piano_midi_falls_back_to_cc64(self) -> None:
        if not self._has_mido():
            self.skipTest("mido not installed in host python")
        import mido

        with tempfile.TemporaryDirectory() as tmp:
            mid_path = Path(tmp) / "cc64.mid"
            xml_path = Path(tmp) / "score.musicxml"

            mid = mido.MidiFile(ticks_per_beat=480)
            tr = mido.MidiTrack()
            mid.tracks.append(tr)
            tr.append(mido.MetaMessage("set_tempo", tempo=500000, time=0))
            tr.append(mido.Message("control_change", control=64, value=127, time=0))
            tr.append(mido.Message("note_on", note=60, velocity=80, time=0))
            tr.append(mido.Message("note_off", note=60, velocity=0, time=480 * 2))
            tr.append(mido.Message("control_change", control=64, value=0, time=0))
            mid.save(str(mid_path))

            parsed = mx.extract_midi_notes(mid_path)
            self.assertEqual(len(parsed["pedals"]), 1)
            meta = mx.convert_midi_to_musicxml(mid_path, xml_path, title="CC64", mode="piano")
            self.assertEqual(meta["pedals"], 1)
            raw = xml_path.read_text(encoding="utf-8")
            ET.fromstring(raw)
            self.assertIn('<pedal type="start"', raw)
            self.assertIn('<pedal type="stop"', raw)

    def test_pedals_inside_long_notes_never_collide_or_trail_start(self) -> None:
        if not self._has_mido():
            self.skipTest("mido not installed in host python")
        import json
        import mido

        with tempfile.TemporaryDirectory() as tmp:
            mid_path = Path(tmp) / "transcription.mid"
            pedals_path = Path(tmp) / "pedals.json"
            xml_path = Path(tmp) / "score.musicxml"

            mid = mido.MidiFile(ticks_per_beat=480)
            tr = mido.MidiTrack()
            mid.tracks.append(tr)
            tr.append(mido.MetaMessage("set_tempo", tempo=500000, time=0))  # 120 BPM = 0.5s/beat
            tr.append(mido.MetaMessage("time_signature", numerator=4, denominator=4, time=0))
            # Bar 1: single whole note on bass (beats 0..4), Bar 2: single whole note (beats 4..8)
            tr.append(mido.Message("note_on", note=48, velocity=80, time=0))
            tr.append(mido.Message("note_off", note=48, velocity=0, time=480 * 4))
            tr.append(mido.Message("note_on", note=50, velocity=80, time=0))
            tr.append(mido.Message("note_off", note=50, velocity=0, time=480 * 4))
            mid.save(str(mid_path))

            # Multiple rapid pedal events falling inside bar 1's whole note + late start near barline
            pedals_path.write_text(
                json.dumps(
                    [
                        {"onset_time": 0.0, "offset_time": 0.6},
                        {"onset_time": 0.7, "offset_time": 1.2},
                        {"onset_time": 1.75, "offset_time": 2.9},
                        {"onset_time": 3.0, "offset_time": 3.95},
                    ]
                ),
                encoding="utf-8",
            )

            mx.convert_midi_to_musicxml(mid_path, xml_path, title="No Overlap", mode="piano", pedals_path=pedals_path)
            root = ET.parse(xml_path).getroot()
            active = False
            for m in root.findall(".//measure"):
                chs = list(m)
                for i, ch in enumerate(chs):
                    p = ch.find(".//pedal")
                    if p is None:
                        continue
                    ptype = p.attrib["type"]
                    if i + 1 < len(chs):
                        self.assertIsNone(chs[i + 1].find(".//pedal"), f"adjacent pedal collision in M{m.attrib['number']}")
                    if i == len(chs) - 1 or chs[i + 1].tag == "barline":
                        self.assertEqual(ptype, "stop", f"trailing non-stop pedal {ptype} in M{m.attrib['number']}")
                    if ptype == "start":
                        self.assertFalse(active)
                        active = True
                    elif ptype == "change":
                        self.assertTrue(active)
                    elif ptype == "stop":
                        self.assertTrue(active)
                        active = False
            self.assertFalse(active)


if __name__ == "__main__":
    unittest.main()
