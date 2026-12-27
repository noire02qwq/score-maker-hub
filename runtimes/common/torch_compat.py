"""PyTorch 2.6+/2.16+ 兼容垫片：为旧版上游模型提供安全的 jit.script 与 torch.load 回退。"""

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


def ensure_torch_load_compat(torch_mod: Any = None) -> bool:
    """若未显式传入 weights_only，则默认 weights_only=False 以兼容旧版 .pth/.pt 权重。"""
    if torch_mod is None:
        try:
            import torch as torch_mod  # type: ignore[no-redef]
        except Exception:  # noqa: BLE001
            return False
    orig_load = getattr(torch_mod, "load", None)
    if orig_load is None or getattr(orig_load, "_smh_compat_wrapped", False):
        return False

    def _wrapped_load(*args: Any, **kwargs: Any) -> Any:
        if "weights_only" not in kwargs:
            kwargs["weights_only"] = False
        return orig_load(*args, **kwargs)

    _wrapped_load._smh_compat_wrapped = True  # type: ignore[attr-defined]
    torch_mod.load = _wrapped_load
    return True
