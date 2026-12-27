"""torch_compat 单元测试：校验 PyTorch 2.16+ 移除 torch.jit.script 时的安全兼容垫片。"""

from __future__ import annotations

import types
import unittest

import torch_compat


class TestTorchCompat(unittest.TestCase):
    def test_patches_missing_jit_script(self) -> None:
        fake_jit = types.SimpleNamespace()
        fake_torch = types.SimpleNamespace(jit=fake_jit)

        patched = torch_compat.ensure_torch_jit_script(fake_torch)
        self.assertTrue(patched)
        self.assertTrue(hasattr(fake_jit, "script"))

        @fake_jit.script
        def add(a: int, b: int) -> int:
            return a + b

        self.assertEqual(add(2, 3), 5)

        @fake_jit.script(example_inputs=[(1, 2)])
        def mul(a: int, b: int) -> int:
            return a * b

        self.assertEqual(mul(3, 4), 12)

    def test_leaves_existing_jit_script_untouched(self) -> None:
        sentinel = lambda fn: fn  # noqa: E731
        fake_jit = types.SimpleNamespace(script=sentinel)
        fake_torch = types.SimpleNamespace(jit=fake_jit)

        patched = torch_compat.ensure_torch_jit_script(fake_torch)
        self.assertFalse(patched)
        self.assertIs(fake_jit.script, sentinel)

    def test_torch_load_compat_defaults_weights_only_false(self) -> None:
        calls: list[dict] = []

        def fake_load(path: str, **kwargs):
            calls.append({"path": path, **kwargs})
            return "ok"

        fake_torch = types.SimpleNamespace(load=fake_load)
        self.assertTrue(torch_compat.ensure_torch_load_compat(fake_torch))
        # Second call is idempotent
        self.assertFalse(torch_compat.ensure_torch_load_compat(fake_torch))

        fake_torch.load("a.pth", map_location="cpu")
        fake_torch.load("b.pth", weights_only=True)
        self.assertEqual(calls[0]["weights_only"], False)
        self.assertEqual(calls[1]["weights_only"], True)


if __name__ == "__main__":
    unittest.main()
