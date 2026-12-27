#!/usr/bin/env bash
# pnpm 定位与安装（缺失时安装至用户目录 ${SMH_TOOLS_DIR}/pnpm，无需 root）

get_pnpm_cmd() {
  if command -v pnpm >/dev/null 2>&1; then
    command -v pnpm
    return 0
  fi
  local cand
  for cand in "${SMH_TOOLS_DIR}/pnpm/bin/pnpm" "${SMH_TOOLS_DIR}/pnpm/pnpm"; do
    if [ -x "${cand}" ]; then
      echo "${cand}"
      return 0
    fi
  done
  return 1
}

ensure_pnpm() {
  local pnpm_cmd
  if pnpm_cmd="$(get_pnpm_cmd)"; then
    echo "${pnpm_cmd}"
    return 0
  fi
  if ! command -v npm >/dev/null 2>&1; then
    echo "错误：未检测到 npm，请先安装 Node.js。" >&2
    return 1
  fi
  local target_dir="${SMH_TOOLS_DIR}/pnpm"
  local registry="${PNPM_REGISTRY:-https://registry.npmmirror.com}"
  local bootstrap_cache="${SMH_REPO_ROOT}/.cache/pnpm-bootstrap"
  mkdir -p "${target_dir}" "${bootstrap_cache}"
  echo "未检测到 pnpm，正在安装 pnpm@10.34.10 至 ${target_dir}..." >&2
  NPM_CONFIG_PREFIX="${target_dir}" NPM_CONFIG_CACHE="${bootstrap_cache}" \
    npm install -g pnpm@10.34.10 --registry="${registry}" --no-audit --no-fund >&2
  rm -rf "${bootstrap_cache}"
  if pnpm_cmd="$(get_pnpm_cmd)"; then
    echo "pnpm 已就绪: ${pnpm_cmd}" >&2
    echo "${pnpm_cmd}"
    return 0
  fi
  echo "错误：pnpm 安装完成但未找到可执行文件。" >&2
  return 1
}
