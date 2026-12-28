#!/usr/bin/env bash
# Build Linux .deb and .rpm installers locally via Ubuntu 24.04 Docker builder (Bash 3.2+)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

VERSION="0.2.0"
REBUILD_IMAGE=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version|-Version)
      VERSION="${2:-0.2.0}"
      shift 2
      ;;
    --rebuild-image|-RebuildImage)
      REBUILD_IMAGE=1
      shift
      ;;
    *)
      echo "未知参数: $1" >&2
      exit 2
      ;;
  esac
done

IMAGE_TAG="score-maker-hub-linux-pkg-builder:24.04"
DOCKERFILE="${SMH_REPO_ROOT}/installer/linux/Dockerfile.build"

if [ "${REBUILD_IMAGE}" -eq 1 ] || ! docker image inspect "${IMAGE_TAG}" >/dev/null 2>&1; then
  echo "[1/2] 构建 Linux 打包镜像: ${IMAGE_TAG} ..."
  docker build -t "${IMAGE_TAG}" -f "${DOCKERFILE}" "${SMH_REPO_ROOT}"
fi

GO_CACHE_DIR="${SMH_REPO_ROOT}/.cache/linux-pkg-go"
mkdir -p "${GO_CACHE_DIR}"

echo "[2/2] 在 Docker 容器内打包 .deb / .rpm (v${VERSION})..."
docker run --rm \
  -v "${SMH_REPO_ROOT}:/workspace" \
  -v "${GO_CACHE_DIR}:/root/go" \
  -w /workspace \
  "${IMAGE_TAG}" \
  bash -c "chmod +x scripts/package/*.sh scripts/lib/*.sh && ./scripts/package/build-installer.sh --version ${VERSION} --skip-frontend-build"

echo "Linux 本地打包完成，请查看 releases/v${VERSION}/"
