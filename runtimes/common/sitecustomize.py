"""运行时 Python 启动自动加载：安全注入 PyTorch 2.16+ 与 Aria-AMT FFmpeg 兼容垫片。"""

from __future__ import annotations

import os

try:
    from torch_compat import ensure_torch_jit_script

    ensure_torch_jit_script()
except Exception:  # noqa: BLE001
    pass

if os.environ.get("SMH_PATCH_ARIA_AUDIO") == "1":
    try:
        from aria_compat import patch_aria_audio

        patch_aria_audio()
    except Exception:  # noqa: BLE001
        pass
