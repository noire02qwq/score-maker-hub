#!/usr/bin/env bash
# uv 定位与安装（缺失时安装至用户目录 ${SMH_TOOLS_DIR}/uv，无需 root）

get_uv_exe() {
  if command -v uv >/dev/null 2>&1; then
    command -v uv
    return 0
  fi
  local cand
  for cand in "${SMH_TOOLS_DIR}/uv/uv" "${HOME}/.local/bin/uv" "${HOME}/.cargo/bin/uv"; do
    if [ -x "${cand}" ]; then
      echo "${cand}"
      return 0
    fi
  done
  return 1
}

ensure_uv() {
  local uv_cmd
  if uv_cmd="$(get_uv_exe)"; then
    echo "${uv_cmd}"
    return 0
  fi
  local target_dir="${SMH_TOOLS_DIR}/uv"
  mkdir -p "${target_dir}"
  echo "未检测到 uv，正在安装至 ${target_dir}..." >&2
  curl -LsSf https://astral.sh/uv/install.sh | UV_INSTALL_DIR="${target_dir}" UV_NO_MODIFY_PATH=1 sh >&2
  if uv_cmd="$(get_uv_exe)"; then
    echo "uv 已就绪: ${uv_cmd}" >&2
    echo "${uv_cmd}"
    return 0
  fi
  echo "错误：uv 安装完成但未找到可执行文件。" >&2
  return 1
}
