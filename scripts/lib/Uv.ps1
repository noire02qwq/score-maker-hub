# uv 环境定位与安装（缺失时仅安装到 D:\Tools\uv，严禁写 C 盘）

function Get-UvExe {
    return Get-ToolExe -Names @("uv.exe", "uv") -ExtraPaths @(
        "D:\Tools\uv\uv.exe",
        "D:\Tools\bin\uv.exe"
    )
}

function Install-UvToDDrive {
    $targetDir = "D:\Tools\uv"
    if (-not (Test-Path -LiteralPath $targetDir)) {
        New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
    }
    Write-Host "未检测到 uv，准备安装至 $targetDir（绝不写入 C 盘）..." -ForegroundColor Cyan
    $env:UV_INSTALL_DIR = $targetDir
    $env:UV_NO_MODIFY_PATH = "1"
    $installer = Invoke-RestMethod -Uri "https://astral.sh/uv/install.ps1" -UseBasicParsing
    Invoke-Expression $installer
    $uv = Get-UvExe
    if (-not $uv) {
        throw "uv 安装完成但未在 $targetDir 找到 uv.exe"
    }
    Write-Host "uv 已就绪: $uv" -ForegroundColor Green
    return $uv
}

function Ensure-Uv {
    $uv = Get-UvExe
    if ($uv) { return $uv }
    return Install-UvToDDrive
}
