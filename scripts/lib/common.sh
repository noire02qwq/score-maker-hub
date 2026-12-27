#!/usr/bin/env bash
# 公共工具函数：路径解析、.env 加载、缓存隔离（兼容 macOS Bash 3.2 与 Linux Bash 5.x）

SMH_COMMON_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SMH_REPO_ROOT="$(cd "${SMH_COMMON_DIR}/../.." && pwd)"
SMH_TOOLS_DIR="${SMH_TOOLS_DIR:-${HOME}/.local/share/score-maker-hub/tools}"

smh_os() {
  case "$(uname -s)" in
    Darwin*) echo "darwin" ;;
    Linux*) echo "linux" ;;
    MINGW*|MSYS*|CYGWIN*) echo "windows" ;;
    *) echo "unknown" ;;
  esac
}

use_project_caches() {
  local cache_root="${SMH_REPO_ROOT}/.cache"
  mkdir -p \
    "${cache_root}/pnpm-store" \
    "${cache_root}/uv" \
    "${cache_root}/uv/python" \
    "${cache_root}/pip" \
    "${cache_root}/run" \
    "${cache_root}/tmp"
  export PNPM_STORE_DIR="${cache_root}/pnpm-store"
  export PNPM_HOME="${SMH_TOOLS_DIR}/pnpm"
  export UV_CACHE_DIR="${cache_root}/uv"
  export UV_PYTHON_INSTALL_DIR="${cache_root}/uv/python"
  export PIP_CACHE_DIR="${cache_root}/pip"
}

import_project_env() {
  local env_file="${SMH_REPO_ROOT}/.env"
  if [ ! -f "${env_file}" ]; then
    env_file="${SMH_REPO_ROOT}/.env.example"
  fi
  if [ ! -f "${env_file}" ]; then
    return 0
  fi
  while IFS= read -r line || [ -n "${line}" ]; do
    # 去除 CR 与首尾空白
    line="${line%$'\r'}"
    case "${line}" in
      ''|'#'*) continue ;;
    esac
    case "${line}" in
      *=*)
        local key="${line%%=*}"
        local val="${line#*=}"
        # 去除 key 前后空白
        key="$(printf '%s' "${key}" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
        val="$(printf '%s' "${val}" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
        if [ -n "${key}" ] && [ -z "${!key+x}" ]; then
          export "${key}=${val}"
        fi
        ;;
    esac
  done < "${env_file}"
}

get_service_ports() {
  import_project_env
  SMH_PORT_FRONTEND="${FRONTEND_PORT:-947}"
  SMH_PORT_BACKEND="${BACKEND_PORT:-24000}"
  SMH_PORT_MYSQL="${MYSQL_PORT:-24306}"
  SMH_PORT_BAND="${RUNTIME_BAND_PORT:-24201}"
  SMH_PORT_PIANO="${RUNTIME_PIANO_PORT:-24202}"
  SMH_PORT_VITE="${VITE_DEV_PORT:-5175}"
}

get_go_exe() {
  if command -v go >/dev/null 2>&1; then
    command -v go
    return 0
  fi
  local cand
  for cand in /usr/local/go/bin/go /opt/homebrew/bin/go "${HOME}/.local/share/score-maker-hub/tools/go/bin/go"; do
    if [ -x "${cand}" ]; then
      echo "${cand}"
      return 0
    fi
  done
  return 1
}

wait_http_ready() {
  local url="$1"
  local timeout="${2:-40}"
  local elapsed=0
  while [ "${elapsed}" -lt "${timeout}" ]; do
    local code
    code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "${url}" 2>/dev/null || echo "000")"
    case "${code}" in
      2*|3*|4*) return 0 ;;
    esac
    sleep 1
    elapsed=$((elapsed + 1))
  done
  return 1
}
