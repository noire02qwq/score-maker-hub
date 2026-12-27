"""本机 CUDA 与当前 Python 环境 PyTorch 的联合探测。

复用自 muscriptor-gui 的双侧校验思路：
1. nvidia-smi 能看到本机驱动与 GPU；
2. 当前解释器内 torch.cuda.is_available() 为真。
"""

from __future__ import annotations

import json
import re
import shutil
import subprocess

_CUDA_VERSION = re.compile(r"CUDA(?:\s+UMD)?\s+Version:\s*([0-9.]+)")


def probe_host() -> dict:
    exe = shutil.which("nvidia-smi")
    if not exe:
        return {
            "available": False,
            "name": None,
            "driver": None,
            "cuda": None,
            "memory_mib": None,
            "reason": "未找到 nvidia-smi，本机没有可用的 NVIDIA 驱动",
        }
    try:
        query = subprocess.run(
            [exe, "--query-gpu=name,driver_version,memory.total", "--format=csv,noheader"],
            capture_output=True,
            text=True,
            timeout=15,
            check=False,
        )
        header = subprocess.run(
            [exe],
            capture_output=True,
            text=True,
            timeout=15,
            check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as exc:
        return {
            "available": False,
            "name": None,
            "driver": None,
            "cuda": None,
            "memory_mib": None,
            "reason": f"nvidia-smi 执行失败: {exc}",
        }
    if query.returncode != 0:
        return {
            "available": False,
            "name": None,
            "driver": None,
            "cuda": None,
            "memory_mib": None,
            "reason": f"nvidia-smi 返回错误码 {query.returncode}",
        }
    lines = (query.stdout or "").strip().splitlines()
    if not lines:
        return {
            "available": False,
            "name": None,
            "driver": None,
            "cuda": None,
            "memory_mib": None,
            "reason": "nvidia-smi 未返回 GPU",
        }
    parts = [p.strip() for p in lines[0].split(",")]
    mem_match = re.search(r"(\d+)", parts[2] if len(parts) > 2 else "")
    blob = (header.stdout or "") + (header.stderr or "")
    cuda_match = _CUDA_VERSION.search(blob)
    return {
        "available": True,
        "name": parts[0] or None,
        "driver": parts[1] if len(parts) > 1 else None,
        "cuda": cuda_match.group(1) if cuda_match else None,
        "memory_mib": int(mem_match.group(1)) if mem_match else None,
        "reason": "",
    }


def probe_torch() -> dict:
    try:
        import torch
    except Exception as exc:  # noqa: BLE001
        return {
            "available": False,
            "version": None,
            "build": None,
            "name": None,
            "reason": f"当前环境未安装 PyTorch: {exc}",
        }
    build = getattr(torch, "__version__", None)
    cuda_ver = getattr(getattr(torch, "version", None), "cuda", None)
    if not cuda_ver:
        return {
            "available": False,
            "version": None,
            "build": build,
            "name": None,
            "reason": f"当前 PyTorch 为 CPU 构建（{build}）",
        }
    try:
        ok = bool(torch.cuda.is_available())
    except Exception as exc:  # noqa: BLE001
        return {
            "available": False,
            "version": cuda_ver,
            "build": build,
            "name": None,
            "reason": f"CUDA 初始化失败: {exc}",
        }
    if not ok:
        return {
            "available": False,
            "version": cuda_ver,
            "build": build,
            "name": None,
            "reason": f"PyTorch 带 CUDA {cuda_ver}，但 torch.cuda.is_available() 为 false",
        }
    name = None
    try:
        name = torch.cuda.get_device_name(0)
    except Exception:  # noqa: BLE001
        pass
    return {
        "available": True,
        "version": cuda_ver,
        "build": build,
        "name": name,
        "reason": "",
    }


_TORCH_PROBE_CODE = """
import json
try:
    import torch
except Exception as exc:
    print(json.dumps({"available": False, "version": None, "build": None, "name": None, "reason": f"当前环境未安装 PyTorch: {exc}"}, ensure_ascii=False))
    raise SystemExit(0)
build = getattr(torch, "__version__", None)
cuda_ver = getattr(getattr(torch, "version", None), "cuda", None)
if not cuda_ver:
    print(json.dumps({"available": False, "version": None, "build": build, "name": None, "reason": f"当前 PyTorch 为 CPU 构建（{build}）"}, ensure_ascii=False))
    raise SystemExit(0)
try:
    ok = bool(torch.cuda.is_available())
except Exception as exc:
    print(json.dumps({"available": False, "version": cuda_ver, "build": build, "name": None, "reason": f"CUDA 初始化失败: {exc}"}, ensure_ascii=False))
    raise SystemExit(0)
if not ok:
    print(json.dumps({"available": False, "version": cuda_ver, "build": build, "name": None, "reason": f"PyTorch 带 CUDA {cuda_ver}，但 torch.cuda.is_available() 为 false"}, ensure_ascii=False))
    raise SystemExit(0)
name = None
try:
    name = torch.cuda.get_device_name(0)
except Exception:
    pass
print(json.dumps({"available": True, "version": cuda_ver, "build": build, "name": name, "reason": ""}, ensure_ascii=False))
"""


def probe_torch_in_python(python_exe: str) -> dict:
    try:
        res = subprocess.run(
            [python_exe, "-c", _TORCH_PROBE_CODE],
            capture_output=True,
            text=True,
            timeout=20,
            check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as exc:
        return {
            "available": False,
            "version": None,
            "build": None,
            "name": None,
            "reason": f"无法执行运行时 Python 探测 ({python_exe}): {exc}",
        }
    line = (res.stdout or "").strip().splitlines()
    if line:
        try:
            data = json.loads(line[-1])
            if isinstance(data, dict) and "available" in data:
                return data
        except json.JSONDecodeError:
            pass
    err = (res.stderr or res.stdout or "").strip()[-300:]
    return {
        "available": False,
        "version": None,
        "build": None,
        "name": None,
        "reason": f"PyTorch CUDA 探测失败 (exit {res.returncode}): {err}",
    }


def probe_cuda(torch_python: str | None = None) -> dict:
    host = probe_host()
    torch_info = probe_torch_in_python(torch_python) if torch_python else probe_torch()
    host_ok = bool(host.get("available"))
    torch_ok = bool(torch_info.get("available"))
    reason = ""
    if not host_ok:
        reason = host.get("reason") or "本机 CUDA 不可用"
    elif not torch_ok:
        reason = torch_info.get("reason") or "当前运行时不能使用 CUDA"
    return {
        "available": host_ok and torch_ok,
        "reason": reason,
        "host": host,
        "torch": torch_info,
    }
