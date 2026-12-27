#!/usr/bin/env bash
# Build Wails v2 desktop bundle + smh-setup provisioner (macOS / Linux, Bash 3.2+)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"
# shellcheck source=scripts/lib/pnpm.sh
source "${SCRIPT_DIR}/../lib/pnpm.sh"

VERSION="0.2.0"
SKIP_FRONTEND=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version|-Version)
      VERSION="${2:-0.2.0}"
      shift 2
      ;;
    --skip-frontend-build|-SkipFrontendBuild)
      SKIP_FRONTEND=1
      shift
      ;;
    *)
      echo "未知参数: $1" >&2
      exit 2
      ;;
  esac
done

use_project_caches
GO_EXE="$(get_go_exe)" || { echo "错误：未检测到 go" >&2; exit 1; }
OS_NAME="$(smh_os)"
ARCH_NAME="$(uname -m)"
case "${ARCH_NAME}" in
  x86_64) ARCH_NAME="amd64" ;;
  arm64|aarch64) ARCH_NAME="arm64" ;;
esac

DIST_ROOT="${SMH_REPO_ROOT}/dist/desktop/${OS_NAME}-${ARCH_NAME}"
BIN_DIR="${DIST_ROOT}/bin"
mkdir -p "${BIN_DIR}"

if [ "${SKIP_FRONTEND}" -eq 0 ]; then
  PNPM_CMD="$(ensure_pnpm)"
  echo "[1/4] 构建前端静态资源..."
  if [ ! -d "${SMH_REPO_ROOT}/frontend/node_modules" ]; then
    (cd "${SMH_REPO_ROOT}/frontend" && "${PNPM_CMD}" install --frozen-lockfile --store-dir "${PNPM_STORE_DIR}")
  fi
  (cd "${SMH_REPO_ROOT}/frontend" && NODE_OPTIONS="--max-old-space-size=4096" "${PNPM_CMD}" run build)
fi

echo "[2/4] 同步 frontend/dist -> desktop/frontend_dist..."
EMBED_DIR="${SMH_REPO_ROOT}/desktop/frontend_dist"
rm -rf "${EMBED_DIR}"
cp -R "${SMH_REPO_ROOT}/frontend/dist" "${EMBED_DIR}"

echo "[3/4] 构建 Wails 桌面主程序..."
BUILD_TAGS="desktop,production"
if [ "${OS_NAME}" = "linux" ] && command -v pkg-config >/dev/null 2>&1 && pkg-config --exists webkit2gtk-4.1; then
  BUILD_TAGS="desktop,production,webkit2_41"
fi
if [ "${OS_NAME}" = "darwin" ]; then
  (cd "${SMH_REPO_ROOT}/desktop" && CGO_LDFLAGS="${CGO_LDFLAGS:-} -framework UniformTypeIdentifiers" "${GO_EXE}" build -tags "${BUILD_TAGS}" -ldflags "-s -w" -o "${BIN_DIR}/ScoreMakerHub" .)
else
  (cd "${SMH_REPO_ROOT}/desktop" && "${GO_EXE}" build -tags "${BUILD_TAGS}" -ldflags "-s -w" -o "${BIN_DIR}/ScoreMakerHub" .)
fi

echo "[4/4] 构建共享引导器 smh-setup 并拷贝 runtimes/..."
(cd "${SMH_REPO_ROOT}/installer/bootstrapper" && "${GO_EXE}" build -ldflags "-s -w" -o "${BIN_DIR}/smh-setup" .)

rm -rf "${DIST_ROOT}/runtimes"
cp -R "${SMH_REPO_ROOT}/runtimes" "${DIST_ROOT}/runtimes"
find "${DIST_ROOT}/runtimes" -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true

echo "桌面构建完成: ${DIST_ROOT} (v${VERSION})"
