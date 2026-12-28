; Score Maker Hub Windows NSIS Installer (custom app dir + custom Python/deps dir + User PATH)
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

Var PYTHON_ENV_DIR
Var LAST_DEFAULT_PYTHON_DIR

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

!define MUI_PAGE_HEADER_TEXT "选择 Python 与推理依赖安装目录"
!define MUI_PAGE_HEADER_SUBTEXT "可点击「浏览」自定义 Python 3.11/3.12、隔离虚拟环境与缓存目录，并自动加入用户 PATH（不写入 C 盘缓存）。"
!define MUI_DIRECTORYPAGE_TEXT_TOP "安装程序将把 Python 3.11/3.12、5 个模型隔离 venv 与 uv 缓存安装到以下文件夹，并自动将 Python / uv / ffmpeg 添加到当前用户 PATH。点击「浏览」可选择任意磁盘目录。"
!define MUI_DIRECTORYPAGE_TEXT_DESTINATION "Python 与推理依赖目标文件夹"
!define MUI_DIRECTORYPAGE_VARIABLE $PYTHON_ENV_DIR
!define MUI_PAGE_CUSTOMFUNCTION_PRE PrePythonDirPage
!insertmacro MUI_PAGE_DIRECTORY

!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "English"

Function PrePythonDirPage
  StrCmp $PYTHON_ENV_DIR "" set_default
  StrCmp $PYTHON_ENV_DIR $LAST_DEFAULT_PYTHON_DIR set_default done
  set_default:
    StrCpy $PYTHON_ENV_DIR "$INSTDIR\runtime-env"
    StrCpy $LAST_DEFAULT_PYTHON_DIR "$INSTDIR\runtime-env"
  done:
FunctionEnd

Section "核心程序与内置工具 (必需)" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  File /r "${DIST_ROOT}\*"

  StrCmp $PYTHON_ENV_DIR "" 0 have_py_dir
    StrCpy $PYTHON_ENV_DIR "$INSTDIR\runtime-env"
  have_py_dir:

  WriteRegStr HKCU "Software\ScoreMakerHub" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "Software\ScoreMakerHub" "RuntimeEnvDir" "$PYTHON_ENV_DIR"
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

  ; Generate desktop config, isolate Python/uv dirs, and add Python bin / uv / ffmpeg to user PATH
  ExecWait '"$INSTDIR\${SETUP_EXE}" install --install-dir "$INSTDIR" --runtime-env-dir "$PYTHON_ENV_DIR" --skip-venvs --add-to-path'

  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk" "$INSTDIR\uninstall.exe"
  CreateShortCut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
SectionEnd

Section /o "安装时初始化 5 个 Python 推理环境 (需联网下载 PyTorch)" SecPythonEnvs
  StrCmp $PYTHON_ENV_DIR "" 0 envs_have_py_dir
    StrCpy $PYTHON_ENV_DIR "$INSTDIR\runtime-env"
  envs_have_py_dir:
  ExecWait '"$INSTDIR\${SETUP_EXE}" install --install-dir "$INSTDIR" --runtime-env-dir "$PYTHON_ENV_DIR" --mirror cn --add-to-path'
SectionEnd

Section "Uninstall"
  Delete "$DESKTOP\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"

  ReadRegStr $PYTHON_ENV_DIR HKCU "Software\ScoreMakerHub" "RuntimeEnvDir"
  StrCmp $PYTHON_ENV_DIR "" 0 un_have_py_dir
    StrCpy $PYTHON_ENV_DIR "$INSTDIR\runtime-env"
  un_have_py_dir:

  ; Clean Score Maker Hub entries from HKCU\Environment\Path before removing smh-setup.exe
  IfFileExists "$INSTDIR\${SETUP_EXE}" 0 skip_clean_path
    ExecWait '"$INSTDIR\${SETUP_EXE}" clean-path --install-dir "$INSTDIR" --runtime-env-dir "$PYTHON_ENV_DIR"'
  skip_clean_path:

  RMDir /r "$INSTDIR\bin"
  RMDir /r "$INSTDIR\runtimes"
  RMDir /r "$INSTDIR\tools"
  Delete "$INSTDIR\uninstall.exe"

  MessageBox MB_YESNO|MB_ICONQUESTION "是否同时删除用户数据、模型权重与 Python 依赖目录?$\n$INSTDIR\data$\n$PYTHON_ENV_DIR$\n$\nRemove user data, model weights, and Python environment?" IDYES remove_data IDNO keep_data
  remove_data:
    RMDir /r "$INSTDIR\data"
    RMDir /r "$INSTDIR\runtime-env"
    RMDir /r "$PYTHON_ENV_DIR"
    Delete "$INSTDIR\config.yaml"
    RMDir "$INSTDIR"
  keep_data:

  DeleteRegKey HKCU "${UNINSTALL_REG_KEY}"
  DeleteRegKey HKCU "Software\ScoreMakerHub"
SectionEnd
