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
!define UNINSTALL_REG_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\ScoreMakerHub"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "${OUT_FILE}"
InstallDir "$LOCALAPPDATA\ScoreMakerHub"
InstallDirRegKey HKCU "Software\ScoreMakerHub" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!define MUI_ABORTWARNING

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\..\LICENSE"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "English"

Section "Main" SecMain
  SetOutPath "$INSTDIR"
  File /r "${DIST_ROOT}\*"

  WriteRegStr HKCU "Software\ScoreMakerHub" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteUninstaller "$INSTDIR\uninstall.exe"

  ; Generate desktop config & prepare directory layout (never installs CUDA)
  ExecWait '"$INSTDIR\${SETUP_EXE}" install --install-dir "$INSTDIR" --skip-venvs'

  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk" "$INSTDIR\uninstall.exe"
  CreateShortCut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
SectionEnd

Section "Uninstall"
  Delete "$DESKTOP\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"

  RMDir /r "$INSTDIR\bin"
  RMDir /r "$INSTDIR\runtimes"
  Delete "$INSTDIR\uninstall.exe"

  MessageBox MB_YESNO|MB_ICONQUESTION "是否同时删除用户数据与模型权重目录 ($INSTDIR\data)?$\nRemove user data and model weights directory?" IDYES remove_data IDNO keep_data
  remove_data:
    RMDir /r "$INSTDIR\data"
    RMDir /r "$INSTDIR\runtime-env"
    RMDir /r "$INSTDIR\tools"
    Delete "$INSTDIR\config.yaml"
    RMDir "$INSTDIR"
  keep_data:

  DeleteRegKey HKCU "${UNINSTALL_REG_KEY}"
  DeleteRegKey HKCU "Software\ScoreMakerHub"
SectionEnd
