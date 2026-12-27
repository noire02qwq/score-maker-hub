#!/usr/bin/env bash
# Docker Compose 封装：固定项目名 score-maker-hub，绝不影响其他项目容器

SMH_COMPOSE_PROJECT="score-maker-hub"

test_docker_engine() {
  if ! command -v docker >/dev/null 2>&1; then
    return 1
  fi
  docker info >/dev/null 2>&1
}

invoke_project_compose() {
  local use_gpu="$1"
  shift
  if ! command -v docker >/dev/null 2>&1; then
    echo "错误：未找到 docker 命令，请先安装或启动 Docker。" >&2
    return 1
  fi
  local base="${SMH_REPO_ROOT}/docker-compose.yml"
  local gpu_file="${SMH_REPO_ROOT}/docker-compose.gpu.yml"
  if [ "${use_gpu}" -eq 1 ]; then
    echo ">> docker compose -p ${SMH_COMPOSE_PROJECT} -f ${base} -f ${gpu_file} $*"
    docker compose -p "${SMH_COMPOSE_PROJECT}" -f "${base}" -f "${gpu_file}" "$@"
  else
    echo ">> docker compose -p ${SMH_COMPOSE_PROJECT} -f ${base} $*"
    docker compose -p "${SMH_COMPOSE_PROJECT}" -f "${base}" "$@"
  fi
}
