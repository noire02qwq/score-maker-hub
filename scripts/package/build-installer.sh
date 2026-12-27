#!/usr/bin/env bash
# Build native macOS (.pkg) or Linux (.deb / .rpm via nfpm) installer (system default paths)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scripts/lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

VERSION="0.2.0"
SKIP_DESKTOP=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version|-Version)
      VERSION="${2:-0.2.0}"
      shift 2
      ;;
    --skip-desktop-build|-SkipDesktopBuild)
      SKIP_DESKTOP=1
      shift
      ;;
    *)
      echo "未知参数: $1" >&2
      exit 2
      ;;
  esac
done

OS_NAME="$(smh_os)"
ARCH_NAME="$(uname -m)"
case "${ARCH_NAME}" in
  x86_64) ARCH_NAME="amd64" ;;
  arm64|aarch64) ARCH_NAME="arm64" ;;
esac

if [ "${SKIP_DESKTOP}" -eq 0 ]; then
  "${SCRIPT_DIR}/build-desktop.sh" --version "${VERSION}"
fi

DIST_ROOT="${SMH_REPO_ROOT}/dist/desktop/${OS_NAME}-${ARCH_NAME}"
OUT_DIR="${SMH_REPO_ROOT}/dist/installer"
RELEASE_DIR="${SMH_REPO_ROOT}/releases/v${VERSION}"
mkdir -p "${OUT_DIR}" "${RELEASE_DIR}"

if [ "${OS_NAME}" = "darwin" ]; then
  APP_STAGE="${OUT_DIR}/ScoreMakerHub.app"
  rm -rf "${APP_STAGE}"
  mkdir -p "${APP_STAGE}/Contents/MacOS" "${APP_STAGE}/Contents/Resources"
  cp "${DIST_ROOT}/bin/ScoreMakerHub" "${APP_STAGE}/Contents/MacOS/ScoreMakerHub"
  cp "${DIST_ROOT}/bin/smh-setup" "${APP_STAGE}/Contents/MacOS/smh-setup"
  chmod +x "${APP_STAGE}/Contents/MacOS/ScoreMakerHub" "${APP_STAGE}/Contents/MacOS/smh-setup"
  chmod +x "${SMH_REPO_ROOT}/installer/macos/scripts/postinstall"
  cp -R "${DIST_ROOT}/runtimes" "${APP_STAGE}/Contents/Resources/runtimes"
  cp "${SMH_REPO_ROOT}/installer/macos/Info.plist" "${APP_STAGE}/Contents/Info.plist"

  COMP_PKG="${OUT_DIR}/ScoreMakerHub-component.pkg"
  OUT_PKG="${OUT_DIR}/ScoreMakerHub-${VERSION}-macos-${ARCH_NAME}.pkg"
  pkgbuild --root "${APP_STAGE}" --install-location "/Applications/ScoreMakerHub.app" \
    --identifier "com.scoremakerhub.desktop" --version "${VERSION}" \
    --scripts "${SMH_REPO_ROOT}/installer/macos/scripts" "${COMP_PKG}"
  productbuild --distribution "${SMH_REPO_ROOT}/installer/macos/distribution.xml" \
    --resources "${SMH_REPO_ROOT}" --package-path "${OUT_DIR}" "${OUT_PKG}"
  rm -f "${COMP_PKG}"
  cp -f "${OUT_PKG}" "${RELEASE_DIR}/"
  echo "macOS 安装包已生成: ${OUT_PKG} (并已同步至 ${RELEASE_DIR}/)"
  exit 0
fi

if [ "${OS_NAME}" = "linux" ]; then
  if ! command -v nfpm >/dev/null 2>&1; then
    echo "错误：未找到 nfpm，请先安装 nfpm（https://nfpm.goreleaser.com/install/）。" >&2
    exit 1
  fi
  export APP_VERSION="${VERSION}"
  export NFPM_ARCH="${ARCH_NAME}"
  export LINUX_DIST_ROOT="${DIST_ROOT}"
  DEB_FILE="${OUT_DIR}/score-maker-hub_${VERSION}_${ARCH_NAME}.deb"
  RPM_FILE="${OUT_DIR}/score-maker-hub-${VERSION}.${ARCH_NAME}.rpm"
  RENDERED_NFPM="${OUT_DIR}/nfpm.${ARCH_NAME}.yaml"
  sed -e "s|\${APP_VERSION}|${VERSION}|g" \
      -e "s|\${NFPM_ARCH}|${ARCH_NAME}|g" \
      -e "s|\${LINUX_DIST_ROOT}|${DIST_ROOT}|g" \
      "${SMH_REPO_ROOT}/installer/linux/nfpm.yaml" > "${RENDERED_NFPM}"
  (cd "${SMH_REPO_ROOT}" && nfpm pkg -f "${RENDERED_NFPM}" -p deb -t "${DEB_FILE}")
  (cd "${SMH_REPO_ROOT}" && nfpm pkg -f "${RENDERED_NFPM}" -p rpm -t "${RPM_FILE}")
  rm -f "${RENDERED_NFPM}"
  cp -f "${DEB_FILE}" "${RPM_FILE}" "${RELEASE_DIR}/"
  echo "Linux 安装包已生成: ${DEB_FILE} 与 ${RPM_FILE} (并已同步至 ${RELEASE_DIR}/)"
  exit 0
fi

echo "当前系统 (${OS_NAME}) 请使用 scripts/package/build-installer.ps1 构建 Windows NSIS 安装器。" >&2
exit 1
