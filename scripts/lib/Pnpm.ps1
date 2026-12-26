# pnpm 定位与安装（缺失时仅安装到 D:\Tools\pnpm，严禁写 C 盘）

function Get-PnpmCmd {
    return Get-ToolExe -Names @("pnpm.cmd", "pnpm.exe", "pnpm") -ExtraPaths @(
        "D:\Tools\pnpm\pnpm.cmd",
        "D:\Tools\pnpm\pnpm.exe"
    )
}

function Install-PnpmToDDrive {
    $targetDir = "D:\Tools\pnpm"
    if (-not (Test-Path -LiteralPath $targetDir)) {
        New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
    }
    $npm = Get-ToolExe -Names @("npm.cmd", "npm") -ExtraPaths @("D:\Program Files\nodejs\npm.cmd", "D:\Tools\nodejs\npm.cmd")
    if (-not $npm) {
        throw "未检测到 npm（仅用于首次引导安装 pnpm 至 D:\Tools\pnpm），请先安装 Node.js 至 D:\Tools\nodejs。"
    }
    $registry = if ($env:PNPM_REGISTRY) { $env:PNPM_REGISTRY } else { "https://registry.npmmirror.com" }
    $bootstrapCache = Join-Path $script:RepoRoot ".cache\pnpm-bootstrap"
    Write-Host "未检测到 pnpm，准备引导安装 pnpm@10.34.10 至 $targetDir（绝不写入 C 盘）..." -ForegroundColor Cyan
    $prevPrefix = $env:NPM_CONFIG_PREFIX
    $prevCache = $env:NPM_CONFIG_CACHE
    try {
        $env:NPM_CONFIG_PREFIX = $targetDir
        $env:NPM_CONFIG_CACHE = $bootstrapCache
        & $npm install -g pnpm@10.34.10 --registry=$registry --no-audit --no-fund
        if ($LASTEXITCODE -ne 0) {
            throw "pnpm 安装至 $targetDir 失败 (exit $LASTEXITCODE)"
        }
    } finally {
        $env:NPM_CONFIG_PREFIX = $prevPrefix
        $env:NPM_CONFIG_CACHE = $prevCache
        Remove-Item -Recurse -Force $bootstrapCache -ErrorAction SilentlyContinue
    }
    $pnpm = Get-PnpmCmd
    if (-not $pnpm) {
        throw "pnpm 安装完成但未在 $targetDir 找到 pnpm.cmd"
    }
    Write-Host "pnpm 已就绪: $pnpm" -ForegroundColor Green
    return $pnpm
}

function Ensure-Pnpm {
    $pnpm = Get-PnpmCmd
    if ($pnpm) { return $pnpm }
    return Install-PnpmToDDrive
}
