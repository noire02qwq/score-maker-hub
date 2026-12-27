# Score Maker Hub 一键依赖安装、Docker 多容器起停与模型权重管理脚本
#
# 用法示例：
#   powershell -File scripts\services.ps1 deps
#   powershell -File scripts\services.ps1 cuda
#   powershell -File scripts\services.ps1 build [-Gpu | -CpuOnly]
#   powershell -File scripts\services.ps1 up [-Mode auto|docker|local] [-Gpu] [-Build] [-Mock]
#   powershell -File scripts\services.ps1 down
#   powershell -File scripts\services.ps1 restart [-Mode ...] [-Gpu]
#   powershell -File scripts\services.ps1 status
#   powershell -File scripts\services.ps1 logs [service] [-Follow]
#   powershell -File scripts\services.ps1 weights [all|status|<model_id>] [-Source hf-mirror|hf]
#   powershell -File scripts\services.ps1 migrate [up|down|status|version] [-Mode mysql|sqlite]

param(
    [Parameter(Position = 0)]
    [ValidateSet("deps", "cuda", "build", "up", "down", "restart", "status", "logs", "weights", "migrate", "help")]
    [string]$Command = "help",
    [Parameter(Position = 1)]
    [string]$Target = "",
    [ValidateSet("docker", "local", "auto", "mysql", "sqlite")]
    [string]$Mode = "auto",
    [switch]$Gpu,
    [switch]$CpuOnly,
    [switch]$Build,
    [switch]$Mock,
    [switch]$Follow,
    [ValidateSet("hf-mirror", "hf")]
    [string]$Source = "hf-mirror"
)

$ErrorActionPreference = "Stop"
. "$PSScriptRoot\lib\Common.ps1"
. "$PSScriptRoot\lib\Pnpm.ps1"
. "$PSScriptRoot\lib\Uv.ps1"
. "$PSScriptRoot\lib\Cuda.ps1"
. "$PSScriptRoot\lib\Docker.ps1"
. "$PSScriptRoot\lib\Weights.ps1"

function Show-Help {
    Write-Host @"
Score Maker Hub 统一运维入口 (默认前端端口: 947)

命令:
  deps                                    安装项目依赖（复用本机 Go/Node，缺失 pnpm/uv 装至 D:\Tools）
  cuda                                    检测本机 nvidia-smi 与 Docker GPU 透传
  build [-Gpu | -CpuOnly]                 构建 5 容器镜像
  up [-Mode auto|docker|local] [-Gpu] [-Build] [-Mock]
                                          一键启动多容器或本地开发进程
  down                                    停止本项目容器与本地进程（不影响其他项目）
  restart [-Mode ...] [-Gpu]              先停后起
  status                                  查看服务状态与健康检查
  logs [service] [-Follow]                查看容器日志
  weights [status|all|<id>] [-Source ...] 查看或预下载模型权重至 data/models/
  migrate [up|down|status|version] [-Mode mysql|sqlite]
                                          执行 pressly/goose v3 数据库迁移
  help                                    显示本帮助
"@
}

function Stop-LocalProc {
    param([string]$Name)
    $pidFile = Join-Path $script:RepoRoot ".cache\run\$Name.pid"
    if (-not (Test-Path -LiteralPath $pidFile)) { return }
    $procId = (Get-Content -LiteralPath $pidFile -ErrorAction SilentlyContinue | Select-Object -First 1)
    if ($procId) {
        $prev = $ErrorActionPreference
        $ErrorActionPreference = "Continue"
        & taskkill.exe /PID $procId /T /F 1>$null 2>$null
        $ErrorActionPreference = $prev
        Write-Host "已停止本地进程 $Name (PID $procId)" -ForegroundColor Yellow
    }
    Remove-Item -LiteralPath $pidFile -Force -ErrorAction SilentlyContinue
}

function Stop-All {
    foreach ($n in @("frontend", "backend", "runtime-band", "runtime-piano")) {
        Stop-LocalProc $n
    }
    if (Test-DockerEngine) {
        Invoke-ProjectCompose -ComposeSubArgs @("down")
    }
}

function Invoke-Deps {
    Use-ProjectCaches
    Import-ProjectEnv

    $pnpm = Ensure-Pnpm
    Write-Host "[1/3] 前端依赖: pnpm install -> frontend/node_modules (store: $env:PNPM_STORE_DIR)" -ForegroundColor Cyan
    Push-Location (Join-Path $script:RepoRoot "frontend")
    try {
        & $pnpm install --store-dir $env:PNPM_STORE_DIR
        if ($LASTEXITCODE -ne 0) { throw "pnpm install 失败" }
    } finally {
        Pop-Location
    }

    $go = Get-GoExe
    if (-not $go) { throw "未检测到 go，请先安装 Go 至 D:\Tools\go" }
    Write-Host "[2/3] 后端依赖: go mod download" -ForegroundColor Cyan
    Push-Location (Join-Path $script:RepoRoot "backend")
    try {
        & $go mod download
        if ($LASTEXITCODE -ne 0) { throw "go mod download 失败" }
    } finally {
        Pop-Location
    }

    Write-Host "[3/3] 检查 Python uv（缺失则装入 D:\Tools\uv）" -ForegroundColor Cyan
    $uv = Ensure-Uv
    Write-Host "uv 已就绪: $uv" -ForegroundColor Green
    Write-Host "项目基础依赖已就绪。各模型重量级 Python 环境推荐通过 Docker 运行或按需在 runtimes/ 内用 uv 同步。" -ForegroundColor Green
}

function Resolve-DockerGpuMode {
    param(
        [switch]$ForceGpu,
        [switch]$ForceCpu
    )
    if ($ForceCpu) {
        Write-Host "已指定 -CpuOnly，将构建/启动纯 CPU 运行时镜像。" -ForegroundColor Cyan
        return $false
    }
    if ($ForceGpu) {
        $hostCuda = Get-HostCuda
        if (-not $hostCuda.Available) {
            throw "已指定 -Gpu 但本机 CUDA 不可用：$($hostCuda.Reason)"
        }
        Write-Host (Format-HostCuda $hostCuda) -ForegroundColor Green
        Write-Host "校验 Docker GPU 透传..." -ForegroundColor Cyan
        if (-not (Test-DockerGpu)) {
            throw "Docker 无法访问 GPU，请检查 NVIDIA Container Toolkit 与 WSL2 配置。"
        }
        return $true
    }
    # 自动探测：有 GPU 且 Docker 支持透传时自动启用 CUDA，否则自动回退 CPU
    $hostCuda = Get-HostCuda
    if ($hostCuda.Available -and (Test-DockerGpu)) {
        Write-Host "$(Format-HostCuda $hostCuda)（自动启用 Docker GPU/CUDA 构建与透传）" -ForegroundColor Green
        return $true
    }
    Write-Host "未检测到可用的 Docker GPU 透传，自动使用 CPU 版 PyTorch 构建/启动。" -ForegroundColor Yellow
    return $false
}

function Invoke-Up {
    Use-ProjectCaches
    Import-ProjectEnv
    $ports = Get-ServicePorts
    $resolvedMode = if ($Mode -eq "auto") {
        if (Test-DockerEngine -and -not $Mock) { "docker" } else { "local" }
    } else {
        $Mode
    }

    if ($resolvedMode -eq "docker") {
        if (-not (Test-DockerEngine)) {
            throw "Docker 引擎未启动，请先启动 Docker Desktop 或使用 -Mode local -Mock"
        }
        $useGpu = Resolve-DockerGpuMode -ForceGpu:$Gpu -ForceCpu:$CpuOnly
        $upArgs = @("up", "-d")
        if ($Build) { $upArgs += "--build" }
        Invoke-ProjectCompose -ComposeSubArgs $upArgs -Gpu:$useGpu
        Write-Host "等待服务就绪..." -ForegroundColor Cyan
        $feUrl = "http://localhost:$($ports.Frontend)"
        $beUrl = "http://127.0.0.1:$($ports.Backend)/api/v1/health"
        if (Wait-HttpReady -Url $beUrl -TimeoutSeconds 60) {
            Write-Host "后端已就绪: $beUrl" -ForegroundColor Green
        } else {
            Write-Warning "后端尚未在 60s 内就绪，请运行 services.ps1 logs backend 排查。"
        }
        Write-Host "前端入口: $feUrl" -ForegroundColor Green
        return
    }

    # Local mode (Mock uses memory store, zero Docker/MySQL dependency)
    $go = Get-GoExe
    $pnpm = Ensure-Pnpm
    if (-not $go -or -not $pnpm) {
        throw "本地模式需要 go 与 pnpm"
    }
    $runDir = Join-Path $script:RepoRoot ".cache\run"
    New-Item -ItemType Directory -Force -Path $runDir | Out-Null

    Stop-LocalProc "backend"
    Stop-LocalProc "frontend"

    $env:STORAGE_MODE = if ($Mock) { "memory" } else { $env:STORAGE_MODE }
    $env:HTTP_ADDR = "127.0.0.1:$($ports.Backend)"
    $env:VITE_DEV_PORT = "$($ports.ViteDev)"
    $env:VITE_DEV_API = "http://127.0.0.1:$($ports.Backend)"

    $beExe = Join-Path $runDir "smh-backend.exe"
    Push-Location (Join-Path $script:RepoRoot "backend")
    try {
        & $go build -o $beExe ./cmd/server
        if ($LASTEXITCODE -ne 0) { throw "编译后端失败" }
    } finally {
        Pop-Location
    }

    $beProc = Start-Process -FilePath $beExe -WorkingDirectory (Join-Path $script:RepoRoot "backend") `
        -RedirectStandardOutput (Join-Path $runDir "backend.log") `
        -RedirectStandardError (Join-Path $runDir "backend.err.log") `
        -PassThru -WindowStyle Hidden
    Set-Content -LiteralPath (Join-Path $runDir "backend.pid") -Value $beProc.Id -Encoding ascii

    $feProc = Start-Process -FilePath $pnpm -ArgumentList @("run", "dev") `
        -WorkingDirectory (Join-Path $script:RepoRoot "frontend") `
        -RedirectStandardOutput (Join-Path $runDir "frontend.log") `
        -RedirectStandardError (Join-Path $runDir "frontend.err.log") `
        -PassThru -WindowStyle Hidden
    Set-Content -LiteralPath (Join-Path $runDir "frontend.pid") -Value $feProc.Id -Encoding ascii

    if (Wait-HttpReady -Url "http://127.0.0.1:$($ports.Backend)/api/v1/health" -TimeoutSeconds 20) {
        Write-Host "本地后端已就绪: http://127.0.0.1:$($ports.Backend)" -ForegroundColor Green
    }
    Write-Host "本地前端开发服: http://127.0.0.1:$($ports.ViteDev)" -ForegroundColor Green
}

function Show-Status {
    Import-ProjectEnv
    $ports = Get-ServicePorts
    if (Test-DockerEngine) {
        Invoke-ProjectCompose -ComposeSubArgs @("ps")
    } else {
        Write-Host "Docker 引擎未运行。" -ForegroundColor Yellow
    }
    foreach ($pair in @(
        @{ Name = "后端 /health"; Url = "http://127.0.0.1:$($ports.Backend)/api/v1/health" },
        @{ Name = "前端入口"; Url = "http://127.0.0.1:$($ports.Frontend)" }
    )) {
        try {
            $resp = Invoke-WebRequest -Uri $pair.Url -UseBasicParsing -TimeoutSec 3
            Write-Host "  [OK] $($pair.Name): $($pair.Url) (HTTP $($resp.StatusCode))" -ForegroundColor Green
        } catch {
            Write-Host "  [--] $($pair.Name): $($pair.Url) (不可达)" -ForegroundColor DarkGray
        }
    }
}

switch ($Command) {
    "help" { Show-Help }
    "deps" { Invoke-Deps }
    "cuda" {
        $info = Get-HostCuda
        Write-Host (Format-HostCuda $info) -ForegroundColor ($(if ($info.Available) { "Green" } else { "Yellow" }))
        if (Test-DockerEngine) {
            Write-Host "Docker 引擎: 运行中" -ForegroundColor Green
        } else {
            Write-Host "Docker 引擎: 未运行（跳过 Docker GPU 探针）" -ForegroundColor Yellow
        }
    }
    "build" {
        $useGpu = Resolve-DockerGpuMode -ForceGpu:$Gpu -ForceCpu:$CpuOnly
        Invoke-ProjectCompose -ComposeSubArgs @("build") -Gpu:$useGpu
    }
    "up" { Invoke-Up }
    "down" { Stop-All }
    "restart" { Stop-All; Invoke-Up }
    "status" { Show-Status }
    "logs" {
        $sub = @("logs")
        if ($Follow) { $sub += "-f" }
        if ($Target) { $sub += $Target }
        Invoke-ProjectCompose -ComposeSubArgs $sub
    }
    "weights" {
        if (-not $Target -or $Target -eq "status") {
            Show-WeightsStatus
        } else {
            Download-Weights -Target $Target -Source $Source
        }
    }
    "migrate" {
        Use-ProjectCaches
        Import-ProjectEnv
        $go = Get-GoExe
        if (-not $go) { throw "未检测到 go，无法执行数据库迁移" }
        $action = if ($Target) { $Target } else { "status" }
        $dbMode = if ($Mode -eq "mysql" -or $Mode -eq "sqlite") { $Mode } elseif ($env:STORAGE_MODE) { $env:STORAGE_MODE } else { "mysql" }
        Push-Location (Join-Path $script:RepoRoot "backend")
        try {
            & $go run ./cmd/migrate -mode $dbMode $action
            if ($LASTEXITCODE -ne 0) { throw "数据库迁移失败 (mode=$dbMode action=$action)" }
        } finally {
            Pop-Location
        }
    }
}
