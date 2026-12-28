# Build Linux .deb and .rpm installers locally via Ubuntu 24.04 Docker builder
param(
    [string]$Version = "0.2.0",
    [switch]$RebuildImage
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\..\lib\Common.ps1"

$imageTag = "score-maker-hub-linux-pkg-builder:24.04"
$dockerfile = Join-Path $script:RepoRoot "installer\linux\Dockerfile.build"

$existing = $false
$prevEap = $ErrorActionPreference
$ErrorActionPreference = "Continue"
docker image inspect $imageTag *> $null
if ($LASTEXITCODE -eq 0) { $existing = $true }
$ErrorActionPreference = $prevEap
if ($RebuildImage -or -not $existing) {
    Write-Host "[1/2] 构建 Linux 打包镜像: $imageTag ..." -ForegroundColor Cyan
    docker build -t $imageTag -f $dockerfile $script:RepoRoot
    if ($LASTEXITCODE -ne 0) { throw "构建 Linux 打包镜像失败" }
}

$goCacheDir = Join-Path $script:RepoRoot ".cache\linux-pkg-go"
New-Item -ItemType Directory -Force -Path $goCacheDir | Out-Null

Write-Host "[2/2] 在 Docker 容器内打包 .deb / .rpm (v$Version)..." -ForegroundColor Cyan
docker run --rm `
    -v "${script:RepoRoot}:/workspace" `
    -v "${goCacheDir}:/root/go" `
    -w /workspace `
    $imageTag `
    bash -c "chmod +x scripts/package/*.sh scripts/lib/*.sh && ./scripts/package/build-installer.sh --version $Version --skip-frontend-build"
if ($LASTEXITCODE -ne 0) { throw "Docker Linux 打包失败" }

Write-Host "Linux 本地打包完成，请查看 releases/v$Version/" -ForegroundColor Green
