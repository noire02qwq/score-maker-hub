"""PyTorch 2.16+ 兼容垫片：为仍使用 @torch.jit.script 的上游模型提供安全回退。"""

from __future__ import annotations

from typing import Any


def _identity_script(obj: Any = None, *args: Any, **kwargs: Any) -> Any:
    if obj is None:
        return lambda fn: fn
    return obj


def ensure_torch_jit_script(torch_mod: Any = None) -> bool:
    """若当前 PyTorch 移除 torch.jit.script，则注入透传装饰器并返回 True。"""
    if torch_mod is None:
        try:
            import torch as torch_mod  # type: ignore[no-redef]
        except Exception:  # noqa: BLE001
            return False
    jit_mod = getattr(torch_mod, "jit", None)
    if jit_mod is None or hasattr(jit_mod, "script"):
        return False
    jit_mod.script = _identity_script
    return True
