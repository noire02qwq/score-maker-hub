#!/usr/bin/env bash
# Build Wails v2 desktop bundle + smh-setup provisioner + bundled tools (macOS / Linux, Bash 3.2+)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"
# shellcheck source=scripts/lib/pnpm.sh
source "${SCRIPT_DIR}/../lib/pnpm.sh"

VERSION="0.2.0"
SKIP_FRONTEND=0
SKIP_BUNDLE_TOOLS=0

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
    --skip-bundle-tools|-SkipBundleTools)
      SKIP_BUNDLE_TOOLS=1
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
TOOLS_DIR="${DIST_ROOT}/tools"
mkdir -p "${BIN_DIR}"

fetch_cached() {
  url="$1"
  dest="$2"
  label="$3"
  if [ -s "${dest}" ]; then
    echo "  复用缓存: ${label} (${dest})"
    return 0
  fi
  mkdir -p "$(dirname "${dest}")"
  echo "  下载 ${label} ..."
  curl -fSL "${url}" -o "${dest}.download"
  mv "${dest}.download" "${dest}"
}

if [ "${SKIP_FRONTEND}" -eq 0 ]; then
  PNPM_CMD="$(ensure_pnpm)"
  echo "[1/5] 构建前端静态资源..."
  if [ ! -d "${SMH_REPO_ROOT}/frontend/node_modules" ]; then
    (cd "${SMH_REPO_ROOT}/frontend" && "${PNPM_CMD}" install --frozen-lockfile --store-dir "${PNPM_STORE_DIR}")
  fi
  (cd "${SMH_REPO_ROOT}/frontend" && NODE_OPTIONS="--max-old-space-size=4096" "${PNPM_CMD}" run build)
fi

echo "[2/5] 同步 frontend/dist -> desktop/frontend_dist..."
EMBED_DIR="${SMH_REPO_ROOT}/desktop/frontend_dist"
rm -rf "${EMBED_DIR}"
cp -R "${SMH_REPO_ROOT}/frontend/dist" "${EMBED_DIR}"

echo "[3/5] 构建 Wails 桌面主程序..."
BUILD_TAGS="desktop,production"
if [ "${OS_NAME}" = "linux" ] && command -v pkg-config >/dev/null 2>&1 && pkg-config --exists webkit2gtk-4.1; then
  BUILD_TAGS="desktop,production,webkit2_41"
fi
if [ "${OS_NAME}" = "darwin" ]; then
  (cd "${SMH_REPO_ROOT}/desktop" && CGO_LDFLAGS="${CGO_LDFLAGS:-} -framework UniformTypeIdentifiers" "${GO_EXE}" build -tags "${BUILD_TAGS}" -ldflags "-s -w" -o "${BIN_DIR}/ScoreMakerHub" .)
else
  (cd "${SMH_REPO_ROOT}/desktop" && "${GO_EXE}" build -tags "${BUILD_TAGS}" -ldflags "-s -w" -o "${BIN_DIR}/ScoreMakerHub" .)
fi

echo "[4/5] 构建共享引导器 smh-setup 并拷贝 runtimes/..."
(cd "${SMH_REPO_ROOT}/installer/bootstrapper" && "${GO_EXE}" build -ldflags "-s -w" -o "${BIN_DIR}/smh-setup" .)

rm -rf "${DIST_ROOT}/runtimes"
cp -R "${SMH_REPO_ROOT}/runtimes" "${DIST_ROOT}/runtimes"
find "${DIST_ROOT}/runtimes" -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true

if [ "${SKIP_BUNDLE_TOOLS}" -eq 0 ]; then
  echo "[5/5] 打包内置工具 (uv + ffmpeg)..."
  CACHE_DIR="${SMH_REPO_ROOT}/.cache/package-tools/${OS_NAME}-${ARCH_NAME}"
  rm -rf "${TOOLS_DIR}"
  mkdir -p "${TOOLS_DIR}/uv" "${TOOLS_DIR}/ffmpeg" "${CACHE_DIR}"

  UV_VER="0.14.0"
  UV_TRIPLE=""
  if [ "${OS_NAME}" = "linux" ] && [ "${ARCH_NAME}" = "amd64" ]; then
    UV_TRIPLE="x86_64-unknown-linux-gnu"
  elif [ "${OS_NAME}" = "linux" ] && [ "${ARCH_NAME}" = "arm64" ]; then
    UV_TRIPLE="aarch64-unknown-linux-gnu"
  elif [ "${OS_NAME}" = "darwin" ] && [ "${ARCH_NAME}" = "arm64" ]; then
    UV_TRIPLE="aarch64-apple-darwin"
  elif [ "${OS_NAME}" = "darwin" ] && [ "${ARCH_NAME}" = "amd64" ]; then
    UV_TRIPLE="x86_64-apple-darwin"
  fi

  if [ -n "${UV_TRIPLE}" ]; then
    UV_TAR="${CACHE_DIR}/uv-${UV_VER}-${UV_TRIPLE}.tar.gz"
    fetch_cached "https://github.com/astral-sh/uv/releases/download/${UV_VER}/uv-${UV_TRIPLE}.tar.gz" "${UV_TAR}" "uv ${UV_VER} (${UV_TRIPLE})"
    UV_EXT="${CACHE_DIR}/uv-extract"
    rm -rf "${UV_EXT}"
    mkdir -p "${UV_EXT}"
    tar -xzf "${UV_TAR}" -C "${UV_EXT}"
    UV_BIN="$(find "${UV_EXT}" -type f -name "uv" | head -n 1)"
    if [ -z "${UV_BIN}" ]; then
      echo "错误：未在 ${UV_TAR} 中找到 uv 二进制" >&2
      exit 1
    fi
    cp "${UV_BIN}" "${TOOLS_DIR}/uv/uv"
    chmod +x "${TOOLS_DIR}/uv/uv"
    rm -rf "${UV_EXT}"
  fi

  if [ "${OS_NAME}" = "linux" ] && [ "${ARCH_NAME}" = "amd64" ]; then
    FF_TAR="${CACHE_DIR}/ffmpeg-master-latest-linux64-lgpl.tar.xz"
    fetch_cached "https://github.com/FFmpeg-Builds/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-linux64-lgpl.tar.xz" "${FF_TAR}" "FFmpeg LGPL (linux64)"
    FF_EXT="${CACHE_DIR}/ffmpeg-extract"
    rm -rf "${FF_EXT}"
    mkdir -p "${FF_EXT}"
    tar -xJf "${FF_TAR}" -C "${FF_EXT}"
    FF_BIN="$(find "${FF_EXT}" -type f -path "*/bin/ffmpeg" | head -n 1)"
    if [ -z "${FF_BIN}" ]; then
      echo "错误：未在 ${FF_TAR} 中找到 ffmpeg 二进制" >&2
      exit 1
    fi
    cp "${FF_BIN}" "${TOOLS_DIR}/ffmpeg/ffmpeg"
    chmod +x "${TOOLS_DIR}/ffmpeg/ffmpeg"
    FP_BIN="$(find "${FF_EXT}" -type f -path "*/bin/ffprobe" | head -n 1 || true)"
    if [ -n "${FP_BIN}" ]; then
      cp "${FP_BIN}" "${TOOLS_DIR}/ffmpeg/ffprobe"
      chmod +x "${TOOLS_DIR}/ffmpeg/ffprobe"
    fi
    rm -rf "${FF_EXT}"
  elif [ "${OS_NAME}" = "darwin" ]; then
    if [ -x "${CACHE_DIR}/ffmpeg" ]; then
      cp "${CACHE_DIR}/ffmpeg" "${TOOLS_DIR}/ffmpeg/ffmpeg"
      chmod +x "${TOOLS_DIR}/ffmpeg/ffmpeg"
    elif command -v ffmpeg >/dev/null 2>&1; then
      cp "$(command -v ffmpeg)" "${TOOLS_DIR}/ffmpeg/ffmpeg"
      chmod +x "${TOOLS_DIR}/ffmpeg/ffmpeg"
    else
      echo "提示：未检测到本机 macOS ffmpeg，${TOOLS_DIR}/ffmpeg 未内置（可通过 Homebrew 安装或放入 ${CACHE_DIR}/ffmpeg）" >&2
    fi
  fi
fi

echo "桌面构建完成: ${DIST_ROOT} (v${VERSION})"
