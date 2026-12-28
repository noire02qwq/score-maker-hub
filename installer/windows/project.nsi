; Score Maker Hub Windows NSIS Installer (supports custom install directory)
Unicode true

!ifndef APP_VERSION
  !define APP_VERSION "0.2.0"
!endif
!ifndef DIST_ROOT
  !define DIST_ROOT "..\..\dist\desktop\windows-amd64"
!endif
!ifndef OUT_FILE
  !define OUT_FILE "..\..\dist\installer\ScoreMakerHub-Setup-${APP_VERSION}-windows-amd64.exe"
!endif

!define APP_NAME "Score Maker Hub"
!define APP_EXE "bin\ScoreMakerHub.exe"
!define SETUP_EXE "bin\smh-setup.exe"
!define WEBVIEW2_CLIENT_KEY "EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
!define UNINSTALL_REG_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\ScoreMakerHub"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "${OUT_FILE}"
InstallDir "$LOCALAPPDATA\ScoreMakerHub"
InstallDirRegKey HKCU "Software\ScoreMakerHub" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!define MUI_ABORTWARNING
!define MUI_ICON "icon.ico"
!define MUI_UNICON "icon.ico"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\..\LICENSE"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "English"

Section "核心程序与内置工具 (必需)" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  File /r "${DIST_ROOT}\*"

  WriteRegStr HKCU "Software\ScoreMakerHub" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE},0"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteUninstaller "$INSTDIR\uninstall.exe"

  ; Ensure WebView2 Runtime is installed if missing on clean Windows machines
  ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\${WEBVIEW2_CLIENT_KEY}" "pv"
  StrCmp $0 "" 0 webview2_ready
  ReadRegStr $0 HKLM "SOFTWARE\Microsoft\${WEBVIEW2_CLIENT_KEY}" "pv"
  StrCmp $0 "" 0 webview2_ready
  ReadRegStr $0 HKCU "Software\Microsoft\${WEBVIEW2_CLIENT_KEY}" "pv"
  StrCmp $0 "" 0 webview2_ready
  IfFileExists "$INSTDIR\tools\webview2\MicrosoftEdgeWebview2Setup.exe" 0 webview2_ready
    ExecWait '"$INSTDIR\tools\webview2\MicrosoftEdgeWebview2Setup.exe" /silent /install'
  webview2_ready:

  ; Generate desktop config & prepare directory layout (never installs CUDA)
  ExecWait '"$INSTDIR\${SETUP_EXE}" install --install-dir "$INSTDIR" --skip-venvs'

  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk" "$INSTDIR\uninstall.exe"
  CreateShortCut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
SectionEnd

Section /o "安装时初始化 5 个 Python 推理环境 (需联网下载 PyTorch)" SecPythonEnvs
  ExecWait '"$INSTDIR\${SETUP_EXE}" install --install-dir "$INSTDIR" --mirror cn'
SectionEnd

Section "Uninstall"
  Delete "$DESKTOP\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"

  RMDir /r "$INSTDIR\bin"
  RMDir /r "$INSTDIR\runtimes"
  RMDir /r "$INSTDIR\tools"
  Delete "$INSTDIR\uninstall.exe"

  MessageBox MB_YESNO|MB_ICONQUESTION "是否同时删除用户数据与模型权重目录 ($INSTDIR\data)?$\nRemove user data and model weights directory?" IDYES remove_data IDNO keep_data
  remove_data:
    RMDir /r "$INSTDIR\data"
    RMDir /r "$INSTDIR\runtime-env"
    Delete "$INSTDIR\config.yaml"
    RMDir "$INSTDIR"
  keep_data:

  DeleteRegKey HKCU "${UNINSTALL_REG_KEY}"
  DeleteRegKey HKCU "Software\ScoreMakerHub"
SectionEnd
