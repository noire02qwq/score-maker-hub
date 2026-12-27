"""运行时 Python 启动自动加载：安全注入 PyTorch 2.16+ 兼容垫片。"""

from __future__ import annotations

try:
    from torch_compat import ensure_torch_jit_script

    ensure_torch_jit_script()
except Exception:  # noqa: BLE001
    pass
