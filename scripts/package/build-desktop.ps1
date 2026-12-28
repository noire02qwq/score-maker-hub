# Build Wails v2 desktop bundle + smh-setup provisioner + bundled tools (Windows PowerShell)
param(
    [string]$Version = "0.2.0",
    [switch]$SkipFrontendBuild,
    [switch]$SkipBundleTools
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\..\lib\Common.ps1"
. "$PSScriptRoot\..\lib\Pnpm.ps1"

Use-ProjectCaches
$go = Get-GoExe
if (-not $go) { throw "未检测到 go，无法构建桌面端" }

$distRoot = Join-Path $script:RepoRoot "dist\desktop\windows-amd64"
$binDir = Join-Path $distRoot "bin"
$toolsDir = Join-Path $distRoot "tools"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null

function Get-CachedFile {
    param(
        [string]$Url,
        [string]$DestPath,
        [string]$Label
    )
    if ((Test-Path -LiteralPath $DestPath) -and ((Get-Item -LiteralPath $DestPath).Length -gt 0)) {
        Write-Host "  复用缓存: $Label ($DestPath)" -ForegroundColor DarkGray
        return
    }
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $DestPath) | Out-Null
    Write-Host "  下载 $Label ..." -ForegroundColor Cyan
    $tmp = "$DestPath.download"
    if (Test-Path -LiteralPath $tmp) { Remove-Item -Force $tmp }
    Invoke-WebRequest -Uri $Url -OutFile $tmp -UseBasicParsing
    Move-Item -Force -LiteralPath $tmp -Destination $DestPath
}

if (-not $SkipFrontendBuild) {
    $pnpm = Ensure-Pnpm
    Write-Host "[1/5] 构建前端静态资源..." -ForegroundColor Cyan
    Push-Location (Join-Path $script:RepoRoot "frontend")
    try {
        if (-not (Test-Path -LiteralPath "node_modules")) {
            & $pnpm install --frozen-lockfile --store-dir $env:PNPM_STORE_DIR
            if ($LASTEXITCODE -ne 0) { throw "前端依赖安装失败" }
        }
        $env:NODE_OPTIONS = "--max-old-space-size=4096"
        & $pnpm run build
        if ($LASTEXITCODE -ne 0) { throw "前端构建失败" }
    } finally {
        Pop-Location
    }
}

Write-Host "[2/5] 同步 frontend/dist -> desktop/frontend_dist..." -ForegroundColor Cyan
$embedDir = Join-Path $script:RepoRoot "desktop\frontend_dist"
if (Test-Path -LiteralPath $embedDir) {
    Remove-Item -Recurse -Force $embedDir
}
Copy-Item -Recurse -Force (Join-Path $script:RepoRoot "frontend\dist") $embedDir

Write-Host "[3/5] 构建 Wails 桌面主程序 (ScoreMakerHub.exe)..." -ForegroundColor Cyan
$desktopExe = Join-Path $binDir "ScoreMakerHub.exe"
Push-Location (Join-Path $script:RepoRoot "desktop")
try {
    & $go build -tags "desktop,production" -ldflags "-s -w -H windowsgui" -o $desktopExe .
    if ($LASTEXITCODE -ne 0) { throw "构建 ScoreMakerHub.exe 失败" }
} finally {
    Pop-Location
}

Write-Host "[4/5] 构建共享引导器 (smh-setup.exe) 并拷贝 runtimes/..." -ForegroundColor Cyan
$setupExe = Join-Path $binDir "smh-setup.exe"
Push-Location (Join-Path $script:RepoRoot "installer\bootstrapper")
try {
    & $go build -ldflags "-s -w" -o $setupExe .
    if ($LASTEXITCODE -ne 0) { throw "构建 smh-setup.exe 失败" }
} finally {
    Pop-Location
}

$rtDst = Join-Path $distRoot "runtimes"
if (Test-Path -LiteralPath $rtDst) { Remove-Item -Recurse -Force $rtDst }
Copy-Item -Recurse -Force (Join-Path $script:RepoRoot "runtimes") $rtDst
Get-ChildItem -Recurse $rtDst -Directory -Filter "__pycache__" | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue

if (-not $SkipBundleTools) {
    Write-Host "[5/5] 打包内置工具 (uv + LGPL ffmpeg + WebView2 引导器)..." -ForegroundColor Cyan
    $cacheDir = Join-Path $script:RepoRoot ".cache\package-tools\windows-amd64"
    $uvZip = Join-Path $cacheDir "uv-0.14.0-x86_64-pc-windows-msvc.zip"
    $ffZip = Join-Path $cacheDir "ffmpeg-master-latest-win64-lgpl.zip"
    $wv2Exe = Join-Path $cacheDir "MicrosoftEdgeWebview2Setup.exe"

    Get-CachedFile -Url "https://github.com/astral-sh/uv/releases/download/0.14.0/uv-x86_64-pc-windows-msvc.zip" -DestPath $uvZip -Label "uv 0.14.0"
    Get-CachedFile -Url "https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-lgpl.zip" -DestPath $ffZip -Label "FFmpeg LGPL (win64)"
    Get-CachedFile -Url "https://go.microsoft.com/fwlink/p/?LinkId=2124703" -DestPath $wv2Exe -Label "WebView2 Evergreen Bootstrapper"

    if (Test-Path -LiteralPath $toolsDir) { Remove-Item -Recurse -Force $toolsDir }
    $uvDst = Join-Path $toolsDir "uv"
    $ffDst = Join-Path $toolsDir "ffmpeg"
    $wv2Dst = Join-Path $toolsDir "webview2"
    New-Item -ItemType Directory -Force -Path $uvDst, $ffDst, $wv2Dst | Out-Null

    # Extract uv.exe
    $uvExtract = Join-Path $cacheDir "uv-extract"
    if (Test-Path -LiteralPath $uvExtract) { Remove-Item -Recurse -Force $uvExtract }
    Expand-Archive -LiteralPath $uvZip -DestinationPath $uvExtract -Force
    $uvFound = Get-ChildItem -Path $uvExtract -Recurse -Filter "uv.exe" | Select-Object -First 1
    if (-not $uvFound) { throw "uv.exe 未在压缩包中找到: $uvZip" }
    Copy-Item -LiteralPath $uvFound.FullName -Destination (Join-Path $uvDst "uv.exe") -Force
    Remove-Item -Recurse -Force $uvExtract

    # Extract only ffmpeg.exe and ffprobe.exe to keep installer lean
    $ffExtract = Join-Path $cacheDir "ffmpeg-extract"
    if (Test-Path -LiteralPath $ffExtract) { Remove-Item -Recurse -Force $ffExtract }
    Expand-Archive -LiteralPath $ffZip -DestinationPath $ffExtract -Force
    $ffFound = Get-ChildItem -Path $ffExtract -Recurse -Filter "ffmpeg.exe" | Select-Object -First 1
    if (-not $ffFound) { throw "ffmpeg.exe 未在压缩包中找到: $ffZip" }
    Copy-Item -LiteralPath $ffFound.FullName -Destination (Join-Path $ffDst "ffmpeg.exe") -Force
    $fpFound = Get-ChildItem -Path $ffExtract -Recurse -Filter "ffprobe.exe" | Select-Object -First 1
    if ($fpFound) {
        Copy-Item -LiteralPath $fpFound.FullName -Destination (Join-Path $ffDst "ffprobe.exe") -Force
    }
    Remove-Item -Recurse -Force $ffExtract

    # Copy WebView2 bootstrapper
    Copy-Item -LiteralPath $wv2Exe -Destination (Join-Path $wv2Dst "MicrosoftEdgeWebview2Setup.exe") -Force

    foreach ($req in @(
        (Join-Path $uvDst "uv.exe"),
        (Join-Path $ffDst "ffmpeg.exe"),
        (Join-Path $wv2Dst "MicrosoftEdgeWebview2Setup.exe")
    )) {
        if (-not (Test-Path -LiteralPath $req) -or (Get-Item -LiteralPath $req).Length -eq 0) {
            throw "内置工具校验失败，缺失或为空: $req"
        }
    }
}

Write-Host "桌面构建完成: $distRoot (v$Version)" -ForegroundColor Green
