# Docker Compose 封装：固定项目名 score-maker-hub，绝不影响其他项目容器

$script:ComposeProject = "score-maker-hub"

function Test-DockerEngine {
    $docker = Get-ToolExe -Names @("docker.exe", "docker")
    if (-not $docker) { return $false }
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    & $docker info 1>$null 2>$null
    $ok = ($LASTEXITCODE -eq 0)
    $ErrorActionPreference = $prev
    return $ok
}

function Get-ComposeArgs {
    param([switch]$Gpu)
    $base = Join-Path $script:RepoRoot "docker-compose.yml"
    $argsList = @("compose", "-p", $script:ComposeProject, "-f", $base)
    if ($Gpu) {
        $gpuFile = Join-Path $script:RepoRoot "docker-compose.gpu.yml"
        $argsList += @("-f", $gpuFile)
    }
    return $argsList
}

function Invoke-ProjectCompose {
    param(
        [string[]]$ComposeSubArgs,
        [switch]$Gpu
    )
    $docker = Get-ToolExe -Names @("docker.exe", "docker")
    if (-not $docker) {
        throw "未找到 docker 命令，请先安装/启动 Docker Desktop。"
    }
    $fullArgs = (Get-ComposeArgs -Gpu:$Gpu) + $ComposeSubArgs
    Write-Host ">> docker $($fullArgs -join ' ')" -ForegroundColor DarkGray
    & $docker @fullArgs
    if ($LASTEXITCODE -ne 0) {
        throw "docker compose 命令失败 (exit $LASTEXITCODE)"
    }
}
