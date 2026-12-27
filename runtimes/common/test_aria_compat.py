"""aria_compat 单元测试：校验纯 FFmpeg 音频切片逻辑（规避 torchaudio StreamReader 兼容性）。"""

from __future__ import annotations

import unittest

import numpy as np

import aria_compat


class TestAriaCompat(unittest.TestCase):
    def test_short_audio_padded_single_chunk(self) -> None:
        samples = np.arange(100, dtype=np.float32)
        chunks = list(aria_compat.slice_wav_segments(samples, sample_rate=100, chunk_len=2.0, stride_factor=2, pad_last=True))
        self.assertEqual(len(chunks), 1)
        self.assertEqual(len(chunks[0]), 200)
        np.testing.assert_array_equal(chunks[0][:100], samples)
        np.testing.assert_array_equal(chunks[0][100:], np.zeros(100, dtype=np.float32))

    def test_multi_window_sliding_with_pad_last(self) -> None:
        # chunk=200, stride=100, len=350 -> starts at 0 (0:200), 100 (100:300), 200 (200:350 + 50 zeros)
        samples = np.arange(350, dtype=np.float32)
        chunks = list(aria_compat.slice_wav_segments(samples, sample_rate=100, chunk_len=2.0, stride_factor=2, pad_last=True))
        self.assertEqual(len(chunks), 3)
        self.assertTrue(all(len(c) == 200 for c in chunks))
        np.testing.assert_array_equal(chunks[0], samples[0:200])
        np.testing.assert_array_equal(chunks[1], samples[100:300])
        np.testing.assert_array_equal(chunks[2][:150], samples[200:350])
        np.testing.assert_array_equal(chunks[2][150:], np.zeros(50, dtype=np.float32))


if __name__ == "__main__":
    unittest.main()
