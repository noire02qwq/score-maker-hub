# Build Wails v2 desktop bundle + smh-setup provisioner (Windows PowerShell)
param(
    [string]$Version = "0.2.0",
    [switch]$SkipFrontendBuild
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\..\lib\Common.ps1"
. "$PSScriptRoot\..\lib\Pnpm.ps1"

Use-ProjectCaches
$go = Get-GoExe
if (-not $go) { throw "未检测到 go，无法构建桌面端" }

$distRoot = Join-Path $script:RepoRoot "dist\desktop\windows-amd64"
$binDir = Join-Path $distRoot "bin"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null

if (-not $SkipFrontendBuild) {
    $pnpm = Ensure-Pnpm
    Write-Host "[1/4] 构建前端静态资源..." -ForegroundColor Cyan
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

Write-Host "[2/4] 同步 frontend/dist -> desktop/frontend_dist..." -ForegroundColor Cyan
$embedDir = Join-Path $script:RepoRoot "desktop\frontend_dist"
if (Test-Path -LiteralPath $embedDir) {
    Remove-Item -Recurse -Force $embedDir
}
Copy-Item -Recurse -Force (Join-Path $script:RepoRoot "frontend\dist") $embedDir

Write-Host "[3/4] 构建 Wails 桌面主程序 (ScoreMakerHub.exe)..." -ForegroundColor Cyan
$desktopExe = Join-Path $binDir "ScoreMakerHub.exe"
Push-Location (Join-Path $script:RepoRoot "desktop")
try {
    & $go build -tags "desktop,production" -ldflags "-s -w -H windowsgui" -o $desktopExe .
    if ($LASTEXITCODE -ne 0) { throw "构建 ScoreMakerHub.exe 失败" }
} finally {
    Pop-Location
}

Write-Host "[4/4] 构建共享引导器 (smh-setup.exe) 并拷贝 runtimes/..." -ForegroundColor Cyan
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

Write-Host "桌面构建完成: $distRoot (v$Version)" -ForegroundColor Green
