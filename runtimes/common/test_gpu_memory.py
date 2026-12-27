"""gpu_memory 工具模块单元测试。"""

from __future__ import annotations

import os
import sys
import types
import unittest
from pathlib import Path
from unittest import mock

COMMON_DIR = str(Path(__file__).resolve().parent)
if COMMON_DIR not in sys.path:
    sys.path.insert(0, COMMON_DIR)

import gpu_memory  # noqa: E402


class FakeCuda:
    def __init__(self, available: bool = True, free_mb: int = 8192, total_mb: int = 8192, bf16: bool = True):
        self._available = available
        self._free_b = free_mb * 1024 * 1024
        self._total_b = total_mb * 1024 * 1024
        self._bf16 = bf16
        self.emptied = False
        self.ipc_collected = False

    def is_available(self) -> bool:
        return self._available

    def mem_get_info(self) -> tuple[int, int]:
        return (self._free_b, self._total_b)

    def is_bf16_supported(self) -> bool:
        return self._bf16

    def empty_cache(self) -> None:
        self.emptied = True

    def ipc_collect(self) -> None:
        self.ipc_collected = True


class TestGpuMemory(unittest.TestCase):
    def test_configure_cuda_allocator_sets_default_only(self) -> None:
        with mock.patch.dict(os.environ, {}, clear=False):
            os.environ.pop("PYTORCH_CUDA_ALLOC_CONF", None)
            val = gpu_memory.configure_cuda_allocator()
            self.assertEqual(val, "expandable_segments:True")
            self.assertEqual(os.environ["PYTORCH_CUDA_ALLOC_CONF"], "expandable_segments:True")

        with mock.patch.dict(os.environ, {"PYTORCH_CUDA_ALLOC_CONF": "max_split_size_mb:128"}, clear=False):
            val = gpu_memory.configure_cuda_allocator()
            self.assertEqual(val, "max_split_size_mb:128")

    def test_query_gpu_memory_and_bf16(self) -> None:
        fake = types.SimpleNamespace(cuda=FakeCuda(available=True, free_mb=7200, total_mb=8188, bf16=True))
        self.assertEqual(gpu_memory.query_gpu_memory_mb(fake), (7200, 8188))
        self.assertTrue(gpu_memory.is_bf16_supported(fake))

        cpu_fake = types.SimpleNamespace(cuda=FakeCuda(available=False))
        self.assertEqual(gpu_memory.query_gpu_memory_mb(cpu_fake), (0, 0))
        self.assertFalse(gpu_memory.is_bf16_supported(cpu_fake))

    def test_release_cuda_memory_invokes_cache_cleanup(self) -> None:
        cuda = FakeCuda(available=True)
        fake = types.SimpleNamespace(cuda=cuda)
        gpu_memory.release_cuda_memory(fake)
        self.assertTrue(cuda.emptied)
        self.assertTrue(cuda.ipc_collected)

    def test_is_cuda_oom_and_text(self) -> None:
        self.assertTrue(gpu_memory.is_cuda_oom(RuntimeError("CUDA out of memory. Tried to allocate 36.00 MiB.")))
        self.assertTrue(gpu_memory.is_cuda_oom(RuntimeError("CUDA error: out of memory")))
        self.assertFalse(gpu_memory.is_cuda_oom(ValueError("bad input shape")))
        self.assertTrue(gpu_memory.is_oom_text("torch.OutOfMemoryError: CUDA out of memory"))
        self.assertFalse(gpu_memory.is_oom_text("FileNotFoundError: missing wav"))

    def test_pick_muscriptor_dtype(self) -> None:
        large_bytes = 5_465_642_136
        small_bytes = 411_888_600
        # 8 GB GPU + large model -> bfloat16 (or float16 if no bf16)
        self.assertEqual(gpu_memory.pick_muscriptor_dtype(large_bytes, 7500, bf16_supported=True), "bfloat16")
        self.assertEqual(gpu_memory.pick_muscriptor_dtype(large_bytes, 7500, bf16_supported=False), "float16")
        # 24 GB GPU + small model -> float32
        self.assertEqual(gpu_memory.pick_muscriptor_dtype(small_bytes, 20000, bf16_supported=True), "float32")
        # Very tight GPU + small model -> half precision
        self.assertEqual(gpu_memory.pick_muscriptor_dtype(small_bytes, 800, bf16_supported=True), "bfloat16")
        # CPU / unknown free memory -> float32
        self.assertEqual(gpu_memory.pick_muscriptor_dtype(large_bytes, 0, bf16_supported=True), "float32")

    def test_adapt_segment_seconds(self) -> None:
        self.assertEqual(gpu_memory.adapt_segment_seconds(20.0, 1800), 6.0)
        self.assertEqual(gpu_memory.adapt_segment_seconds(5.0, 1800), 5.0)
        self.assertEqual(gpu_memory.adapt_segment_seconds(20.0, 3500), 10.0)
        self.assertEqual(gpu_memory.adapt_segment_seconds(20.0, 7500), 20.0)
        self.assertEqual(gpu_memory.adapt_segment_seconds(2.0, 7500), 4.0)

    def test_adapt_aria_params(self) -> None:
        self.assertEqual(gpu_memory.adapt_aria_params(4, False, 5500, bf16_supported=True), (1, False))
        self.assertEqual(gpu_memory.adapt_aria_params(4, False, 3800, bf16_supported=True), (1, True))
        self.assertEqual(gpu_memory.adapt_aria_params(4, False, 3800, bf16_supported=False), (1, False))
        self.assertEqual(gpu_memory.adapt_aria_params(2, False, 7600, bf16_supported=True), (2, False))
        self.assertEqual(gpu_memory.adapt_aria_params(0, True, 0, bf16_supported=False), (1, True))


if __name__ == "__main__":
    unittest.main()
