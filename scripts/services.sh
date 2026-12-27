#!/usr/bin/env bash
# Score Maker Hub macOS / Linux 统一运维入口（与 scripts/services.ps1 功能对齐，兼容 Bash 3.2+）
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib/common.sh
source "${SCRIPT_DIR}/lib/common.sh"
# shellcheck source=scripts/lib/pnpm.sh
source "${SCRIPT_DIR}/lib/pnpm.sh"
# shellcheck source=scripts/lib/uv.sh
source "${SCRIPT_DIR}/lib/uv.sh"
# shellcheck source=scripts/lib/cuda.sh
source "${SCRIPT_DIR}/lib/cuda.sh"
# shellcheck source=scripts/lib/docker.sh
source "${SCRIPT_DIR}/lib/docker.sh"
# shellcheck source=scripts/lib/weights.sh
source "${SCRIPT_DIR}/lib/weights.sh"

show_help() {
  cat <<'EOF'
Score Maker Hub 统一运维入口（macOS / Linux，默认前端端口: 947）

命令:
  deps                                    安装项目依赖（复用本机 Go/Node，缺失 pnpm/uv 装至用户目录）
  cuda                                    检测本机 nvidia-smi 与 Docker GPU 透传
  build [--gpu | --cpu-only]              构建 5 容器镜像
  up [--mode auto|docker|local] [--gpu] [--cpu-only] [--build] [--mock]
                                          一键启动多容器或本地开发进程
  down                                    停止本项目容器与本地进程（不影响其他项目）
  restart [--mode ...] [--gpu]            先停后起
  status                                  查看服务状态与健康检查
  logs [service] [-f|--follow]            查看容器日志
  weights [status|all|<id>] [--source hf-mirror|hf]
                                          查看或预下载模型权重至 data/models/
  migrate [up|down|status|version] [--mode mysql|sqlite]
                                          执行 pressly/goose v3 数据库迁移
  help                                    显示本帮助
EOF
}

stop_local_proc() {
  local name="$1"
  local pid_file="${SMH_REPO_ROOT}/.cache/run/${name}.pid"
  if [ ! -f "${pid_file}" ]; then
    return 0
  fi
  local pid
  pid="$(head -n 1 "${pid_file}" 2>/dev/null || true)"
  if [ -n "${pid}" ] && kill -0 "${pid}" >/dev/null 2>&1; then
    kill "${pid}" >/dev/null 2>&1 || true
    echo "已停止本地进程 ${name} (PID ${pid})"
  fi
  rm -f "${pid_file}"
}

stop_all() {
  local n
  for n in frontend backend runtime-band runtime-piano; do
    stop_local_proc "${n}"
  done
  if test_docker_engine; then
    invoke_project_compose 0 down
  fi
}

resolve_docker_gpu_mode() {
  local force_gpu="$1"
  local force_cpu="$2"
  if [ "${force_cpu}" -eq 1 ]; then
    echo "已指定 --cpu-only，将构建/启动纯 CPU 运行时镜像。" >&2
    echo "0"
    return 0
  fi
  if [ "${force_gpu}" -eq 1 ]; then
    if ! probe_host_cuda; then
      echo "错误：已指定 --gpu 但本机 CUDA 不可用：${SMH_CUDA_REASON}" >&2
      return 1
    fi
    format_host_cuda >&2
    if ! test_docker_gpu; then
      echo "错误：Docker 无法访问 GPU，请检查 NVIDIA Container Toolkit。" >&2
      return 1
    fi
    echo "1"
    return 0
  fi
  if probe_host_cuda && test_docker_gpu; then
    echo "$(format_host_cuda)（自动启用 Docker GPU/CUDA 构建与透传）" >&2
    echo "1"
    return 0
  fi
  echo "未检测到可用的 Docker GPU 透传，自动使用 CPU 版 PyTorch 构建/启动。" >&2
  echo "0"
}

invoke_deps() {
  use_project_caches
  import_project_env

  local pnpm_cmd
  pnpm_cmd="$(ensure_pnpm)"
  echo "[1/3] 前端依赖: pnpm install -> frontend/node_modules (store: ${PNPM_STORE_DIR})"
  (cd "${SMH_REPO_ROOT}/frontend" && "${pnpm_cmd}" install --store-dir "${PNPM_STORE_DIR}")

  local go_exe
  go_exe="$(get_go_exe)" || {
    echo "错误：未检测到 go，请先安装 Go。" >&2
    return 1
  }
  echo "[2/3] 后端依赖: go mod download"
  (cd "${SMH_REPO_ROOT}/backend" && "${go_exe}" mod download)

  echo "[3/3] 检查 Python uv"
  local uv_cmd
  uv_cmd="$(ensure_uv)"
  echo "uv 已就绪: ${uv_cmd}"
  echo "项目基础依赖已就绪。"
}

invoke_up() {
  local mode="$1"
  local force_gpu="$2"
  local force_cpu="$3"
  local do_build="$4"
  local mock="$5"

  use_project_caches
  import_project_env
  get_service_ports

  local resolved_mode="${mode}"
  if [ "${resolved_mode}" = "auto" ]; then
    if test_docker_engine && [ "${mock}" -eq 0 ]; then
      resolved_mode="docker"
    else
      resolved_mode="local"
    fi
  fi

  if [ "${resolved_mode}" = "docker" ]; then
    if ! test_docker_engine; then
      echo "错误：Docker 引擎未启动，请先启动 Docker 或使用 --mode local --mock" >&2
      return 1
    fi
    local use_gpu
    use_gpu="$(resolve_docker_gpu_mode "${force_gpu}" "${force_cpu}")"
    if [ "${do_build}" -eq 1 ]; then
      invoke_project_compose "${use_gpu}" up -d --build
    else
      invoke_project_compose "${use_gpu}" up -d
    fi
    echo "等待服务就绪..."
    local be_url="http://127.0.0.1:${SMH_PORT_BACKEND}/api/v1/health"
    if wait_http_ready "${be_url}" 60; then
      echo "后端已就绪: ${be_url}"
    else
      echo "警告：后端尚未在 60s 内就绪，请运行 scripts/services.sh logs backend 排查。" >&2
    fi
    echo "前端入口: http://localhost:${SMH_PORT_FRONTEND}"
    return 0
  fi

  local go_exe pnpm_cmd
  go_exe="$(get_go_exe)"
  pnpm_cmd="$(ensure_pnpm)"
  local run_dir="${SMH_REPO_ROOT}/.cache/run"
  mkdir -p "${run_dir}"

  stop_local_proc backend
  stop_local_proc frontend

  if [ "${mock}" -eq 1 ]; then
    export STORAGE_MODE="memory"
  fi
  export HTTP_ADDR="127.0.0.1:${SMH_PORT_BACKEND}"
  export VITE_DEV_PORT="${SMH_PORT_VITE}"
  export VITE_DEV_API="http://127.0.0.1:${SMH_PORT_BACKEND}"

  local be_bin="${run_dir}/smh-backend"
  (cd "${SMH_REPO_ROOT}/backend" && "${go_exe}" build -o "${be_bin}" ./cmd/server)
  nohup "${be_bin}" >"${run_dir}/backend.log" 2>"${run_dir}/backend.err.log" &
  echo $! > "${run_dir}/backend.pid"

  (cd "${SMH_REPO_ROOT}/frontend" && nohup "${pnpm_cmd}" run dev >"${run_dir}/frontend.log" 2>"${run_dir}/frontend.err.log" & echo $! > "${run_dir}/frontend.pid")

  if wait_http_ready "http://127.0.0.1:${SMH_PORT_BACKEND}/api/v1/health" 20; then
    echo "本地后端已就绪: http://127.0.0.1:${SMH_PORT_BACKEND}"
  fi
  echo "本地前端开发服: http://127.0.0.1:${SMH_PORT_VITE}"
}

show_status() {
  import_project_env
  get_service_ports
  if test_docker_engine; then
    invoke_project_compose 0 ps
  else
    echo "Docker 引擎未运行。"
  fi
  local url label code
  for pair in "后端 /health|http://127.0.0.1:${SMH_PORT_BACKEND}/api/v1/health" "前端入口|http://127.0.0.1:${SMH_PORT_FRONTEND}"; do
    label="${pair%%|*}"
    url="${pair#*|}"
    code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "${url}" 2>/dev/null || echo "000")"
    if [ "${code}" != "000" ]; then
      echo "  [OK] ${label}: ${url} (HTTP ${code})"
    else
      echo "  [--] ${label}: ${url} (不可达)"
    fi
  done
}

COMMAND="${1:-help}"
if [ "$#" -gt 0 ]; then
  shift
fi

TARGET=""
MODE="auto"
GPU=0
CPU_ONLY=0
DO_BUILD=0
MOCK=0
FOLLOW=0
SOURCE="hf-mirror"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --mode|-Mode)
      MODE="${2:-auto}"
      shift 2
      ;;
    --gpu|-Gpu)
      GPU=1
      shift
      ;;
    --cpu-only|-CpuOnly)
      CPU_ONLY=1
      shift
      ;;
    --build|-Build)
      DO_BUILD=1
      shift
      ;;
    --mock|-Mock)
      MOCK=1
      shift
      ;;
    -f|--follow|-Follow)
      FOLLOW=1
      shift
      ;;
    --source|-Source)
      SOURCE="${2:-hf-mirror}"
      shift 2
      ;;
    -h|--help)
      show_help
      exit 0
      ;;
    -*)
      echo "未知参数: $1" >&2
      show_help
      exit 2
      ;;
    *)
      if [ -z "${TARGET}" ]; then
        TARGET="$1"
      fi
      shift
      ;;
  esac
done

case "${COMMAND}" in
  help) show_help ;;
  deps) invoke_deps ;;
  cuda)
    probe_host_cuda || true
    format_host_cuda
    if test_docker_engine; then
      echo "Docker 引擎: 运行中"
    else
      echo "Docker 引擎: 未运行（跳过 Docker GPU 探针）"
    fi
    ;;
  build)
    USE_GPU="$(resolve_docker_gpu_mode "${GPU}" "${CPU_ONLY}")"
    invoke_project_compose "${USE_GPU}" build
    ;;
  up) invoke_up "${MODE}" "${GPU}" "${CPU_ONLY}" "${DO_BUILD}" "${MOCK}" ;;
  down) stop_all ;;
  restart)
    stop_all
    invoke_up "${MODE}" "${GPU}" "${CPU_ONLY}" "${DO_BUILD}" "${MOCK}"
    ;;
  status) show_status ;;
  logs)
    if [ "${FOLLOW}" -eq 1 ] && [ -n "${TARGET}" ]; then
      invoke_project_compose 0 logs -f "${TARGET}"
    elif [ "${FOLLOW}" -eq 1 ]; then
      invoke_project_compose 0 logs -f
    elif [ -n "${TARGET}" ]; then
      invoke_project_compose 0 logs "${TARGET}"
    else
      invoke_project_compose 0 logs
    fi
    ;;
  weights)
    if [ -z "${TARGET}" ] || [ "${TARGET}" = "status" ]; then
      show_weights_status
    else
      download_weights "${TARGET}" "${SOURCE}"
    fi
    ;;
  migrate)
    use_project_caches
    import_project_env
    GO_EXE="$(get_go_exe)"
    ACTION="${TARGET:-status}"
    DB_MODE="${STORAGE_MODE:-mysql}"
    if [ "${MODE}" = "mysql" ] || [ "${MODE}" = "sqlite" ]; then
      DB_MODE="${MODE}"
    fi
    (cd "${SMH_REPO_ROOT}/backend" && "${GO_EXE}" run ./cmd/migrate -mode "${DB_MODE}" "${ACTION}")
    ;;
  *)
    echo "未知命令: ${COMMAND}" >&2
    show_help
    exit 2
    ;;
esac
