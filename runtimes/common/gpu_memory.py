"""GPU 显存自适应工具：统一 CUDA 分配器配置、显存探测、半精度选型与 OOM 恢复策略。"""

from __future__ import annotations

import gc
import os
from typing import Any


DEFAULT_CUDA_ALLOC_CONF = "expandable_segments:True"


def configure_cuda_allocator() -> str:
    """为 PyTorch CUDA 分配器启用可扩展段以降低显存碎片。"""
    return os.environ.setdefault("PYTORCH_CUDA_ALLOC_CONF", DEFAULT_CUDA_ALLOC_CONF)


def _import_torch(torch_mod: Any = None) -> Any:
    if torch_mod is not None:
        return torch_mod
    try:
        import torch  # type: ignore[import-not-found]

        return torch
    except Exception:  # noqa: BLE001
        return None


def query_gpu_memory_mb(torch_mod: Any = None) -> tuple[int, int]:
    """返回 (free_mb, total_mb)；不可用时返回 (0, 0)。"""
    torch = _import_torch(torch_mod)
    if torch is None:
        return (0, 0)
    try:
        cuda = getattr(torch, "cuda", None)
        if cuda is None or not cuda.is_available():
            return (0, 0)
        free_b, total_b = cuda.mem_get_info()
        return (int(free_b // (1024 * 1024)), int(total_b // (1024 * 1024)))
    except Exception:  # noqa: BLE001
        return (0, 0)


def is_bf16_supported(torch_mod: Any = None) -> bool:
    """安全探测当前 CUDA 设备是否支持 bfloat16。"""
    torch = _import_torch(torch_mod)
    if torch is None:
        return False
    try:
        cuda = getattr(torch, "cuda", None)
        if cuda is None or not cuda.is_available():
            return False
        fn = getattr(cuda, "is_bf16_supported", None)
        return bool(fn()) if callable(fn) else False
    except Exception:  # noqa: BLE001
        return False


def is_cuda_oom(exc: BaseException) -> bool:
    """判断异常是否由 CUDA 显存不足引起。"""
    torch = _import_torch(None)
    if torch is not None:
        oom_cls = getattr(getattr(torch, "cuda", None), "OutOfMemoryError", None)
        if isinstance(oom_cls, type) and isinstance(exc, oom_cls):
            return True
    msg = str(exc).lower()
    return "out of memory" in msg or "cuda error: out of memory" in msg


def is_oom_text(text: str) -> bool:
    """判断子进程日志文本是否包含 CUDA OOM 特征。"""
    low = (text or "").lower()
    return "out of memory" in low or "cuda out of memory" in low


def release_cuda_memory(torch_mod: Any = None) -> None:
    """主动触发 Python GC 并回收 PyTorch CUDA 缓存显存。"""
    gc.collect()
    torch = _import_torch(torch_mod)
    if torch is None:
        return
    try:
        cuda = getattr(torch, "cuda", None)
        if cuda is not None and cuda.is_available():
            empty = getattr(cuda, "empty_cache", None)
            if callable(empty):
                empty()
            ipc = getattr(cuda, "ipc_collect", None)
            if callable(ipc):
                ipc()
    except Exception:  # noqa: BLE001
        pass


def pick_muscriptor_dtype(weight_bytes: int, free_mb: int, bf16_supported: bool) -> str:
    """根据权重体积与可用显存选择 MuScriptor 推理精度。

    大于 1.5 GB 的权重（如 large 5.4 GB）或可用显存不足以容纳 2.2x 权重体积时，
    自动降为半精度（优先 bfloat16，其次 float16），避免 8 GB 显卡加载阶段 OOM。
    """
    if free_mb <= 0:
        return "float32"
    free_bytes = free_mb * 1024 * 1024
    if weight_bytes >= 1_500_000_000 or (weight_bytes > 0 and weight_bytes * 2.2 > free_bytes):
        return "bfloat16" if bf16_supported else "float16"
    return "float32"


def adapt_segment_seconds(requested: float, free_mb: int, min_sec: float = 4.0) -> float:
    """根据可用显存自适应限制音频切片时长。"""
    req = max(min_sec, float(requested))
    if free_mb > 0 and free_mb < 2500:
        return min(req, max(min_sec, 6.0))
    if free_mb > 0 and free_mb < 4500:
        return min(req, max(min_sec, 10.0))
    return req


def adapt_aria_params(
    requested_bs: int,
    q8: bool,
    free_mb: int,
    bf16_supported: bool,
) -> tuple[int, bool]:
    """根据可用显存自适应调整 Aria-AMT 批大小与 Int8 量化开关。"""
    bs = max(1, int(requested_bs))
    use_q8 = bool(q8)
    if free_mb > 0 and free_mb < 6500 and bs > 1:
        bs = 1
    if free_mb > 0 and free_mb < 4500 and bf16_supported:
        use_q8 = True
    return (bs, use_q8)
