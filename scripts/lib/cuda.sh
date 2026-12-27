#!/usr/bin/env bash
# 本机 nvidia-smi 与 Docker GPU 透传探测（macOS 或无 GPU Linux 自动优雅回退 CPU）

SMH_CUDA_AVAILABLE=0
SMH_CUDA_NAME=""
SMH_CUDA_MEM=""
SMH_CUDA_DRIVER=""
SMH_CUDA_REASON=""

probe_host_cuda() {
  SMH_CUDA_AVAILABLE=0
  SMH_CUDA_NAME=""
  SMH_CUDA_MEM=""
  SMH_CUDA_DRIVER=""
  SMH_CUDA_REASON=""

  if ! command -v nvidia-smi >/dev/null 2>&1; then
    if [ "$(smh_os)" = "darwin" ]; then
      SMH_CUDA_REASON="macOS 不支持 NVIDIA CUDA（本地推理使用 Apple Silicon MPS 或 CPU）"
    else
      SMH_CUDA_REASON="未找到 nvidia-smi，本机可能未安装 NVIDIA 驱动"
    fi
    return 1
  fi

  local out
  if ! out="$(nvidia-smi --query-gpu=name,memory.total,driver_version --format=csv,noheader 2>/dev/null | head -n 1)"; then
    SMH_CUDA_REASON="nvidia-smi 执行失败"
    return 1
  fi
  if [ -z "${out}" ]; then
    SMH_CUDA_REASON="nvidia-smi 未返回 GPU 信息"
    return 1
  fi

  SMH_CUDA_AVAILABLE=1
  SMH_CUDA_NAME="$(printf '%s' "${out}" | awk -F',' '{gsub(/^ +| +$/,"",$1); print $1}')"
  SMH_CUDA_MEM="$(printf '%s' "${out}" | awk -F',' '{gsub(/[^0-9]/,"",$2); print $2}')"
  SMH_CUDA_DRIVER="$(printf '%s' "${out}" | awk -F',' '{gsub(/^ +| +$/,"",$3); print $3}')"
  return 0
}

format_host_cuda() {
  if [ "${SMH_CUDA_AVAILABLE}" -eq 1 ]; then
    echo "本机 GPU: ${SMH_CUDA_NAME} (${SMH_CUDA_MEM:-0} MiB, Driver ${SMH_CUDA_DRIVER})"
  else
    echo "本机 GPU 不可用: ${SMH_CUDA_REASON}"
  fi
}

test_docker_gpu() {
  if ! command -v docker >/dev/null 2>&1; then
    return 1
  fi
  docker run --rm --gpus all nvidia/cuda:12.4.1-base-ubuntu22.04 nvidia-smi >/dev/null 2>&1
}
