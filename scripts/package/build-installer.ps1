# Build Windows NSIS installer (supports custom install directory)
param(
    [string]$Version = "0.2.0",
    [switch]$SkipDesktopBuild
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\..\lib\Common.ps1"

if (-not $SkipDesktopBuild) {
    & "$PSScriptRoot\build-desktop.ps1" -Version $Version
    if ($LASTEXITCODE -ne 0) { throw "桌面构建失败" }
}

$makensis = Get-ToolExe -Names @("makensis.exe", "makensis") -ExtraPaths @(
    "C:\Program Files (x86)\NSIS\makensis.exe",
    "C:\Program Files\NSIS\makensis.exe",
    "D:\Tools\NSIS\makensis.exe"
)
if (-not $makensis) {
    throw "未找到 makensis.exe（请安装 NSIS 后重试）"
}

$distRoot = Join-Path $script:RepoRoot "dist\desktop\windows-amd64"
$outDir = Join-Path $script:RepoRoot "dist\installer"
New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$outFile = Join-Path $outDir "ScoreMakerHub-Setup-$Version-windows-amd64.exe"
$nsiFile = Join-Path $script:RepoRoot "installer\windows\project.nsi"

Write-Host "打包 Windows NSIS 安装器: $outFile" -ForegroundColor Cyan
& $makensis "/INPUTCHARSET" "UTF8" "/DAPP_VERSION=$Version" "/DDIST_ROOT=$distRoot" "/DOUT_FILE=$outFile" $nsiFile
if ($LASTEXITCODE -ne 0) {
    throw "NSIS 打包失败 (exit $LASTEXITCODE)"
}
$releaseDir = Join-Path $script:RepoRoot "releases\v$Version"
New-Item -ItemType Directory -Force -Path $releaseDir | Out-Null
Copy-Item -LiteralPath $outFile -Destination $releaseDir -Force
Write-Host "Windows 安装包已生成: $outFile (并已同步至 $releaseDir)" -ForegroundColor Green
