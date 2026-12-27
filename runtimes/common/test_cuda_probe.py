"""cuda_probe 单元测试：校验指定 Python 解释器探测与联合结果合并。"""

from __future__ import annotations

import sys
import unittest
from unittest.mock import patch

import cuda_probe


class TestCudaProbe(unittest.TestCase):
    def test_probe_torch_in_python_returns_structured_dict(self) -> None:
        res = cuda_probe.probe_torch_in_python(sys.executable)
        self.assertIsInstance(res, dict)
        for key in ("available", "version", "build", "name", "reason"):
            self.assertIn(key, res)
        self.assertIsInstance(res["available"], bool)

    def test_probe_torch_in_python_handles_missing_exe(self) -> None:
        res = cuda_probe.probe_torch_in_python("/nonexistent/python-bin")
        self.assertFalse(res["available"])
        self.assertTrue(res["reason"])

    def test_probe_cuda_uses_torch_python_override(self) -> None:
        fake_host = {"available": True, "name": "FakeGPU", "driver": "550", "cuda": "12.6", "memory_mib": 8192, "reason": ""}
        fake_torch = {"available": True, "version": "12.6", "build": "2.6.0+cu126", "name": "FakeGPU", "reason": ""}
        with patch.object(cuda_probe, "probe_host", return_value=fake_host), patch.object(
            cuda_probe, "probe_torch_in_python", return_value=fake_torch
        ) as mock_fn:
            res = cuda_probe.probe_cuda(torch_python="/opt/venvs/duet-transkun/bin/python")
            mock_fn.assert_called_once_with("/opt/venvs/duet-transkun/bin/python")
            self.assertTrue(res["available"])
            self.assertEqual(res["reason"], "")
            self.assertEqual(res["torch"], fake_torch)


if __name__ == "__main__":
    unittest.main()
