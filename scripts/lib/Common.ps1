# 公共工具函数：路径解析、.env 加载、缓存隔离（严禁写入 C 盘）

$script:RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path

function Use-ProjectCaches {
    $cacheRoot = Join-Path $script:RepoRoot ".cache"
    foreach ($sub in @("npm", "uv", "uv\python", "pip", "run", "tmp")) {
        $dir = Join-Path $cacheRoot $sub
        if (-not (Test-Path -LiteralPath $dir)) {
            New-Item -ItemType Directory -Force -Path $dir | Out-Null
        }
    }
    $env:NPM_CONFIG_CACHE = Join-Path $cacheRoot "npm"
    $env:UV_CACHE_DIR = Join-Path $cacheRoot "uv"
    $env:UV_PYTHON_INSTALL_DIR = Join-Path $cacheRoot "uv\python"
    $env:PIP_CACHE_DIR = Join-Path $cacheRoot "pip"
    if (-not $env:GOPATH) {
        if (Test-Path "D:\dev\go\path") {
            $env:GOPATH = "D:\dev\go\path"
            $env:GOMODCACHE = "D:\dev\go\path\pkg\mod"
            $env:GOCACHE = "D:\dev\go\cache"
        }
    }
}

function Import-ProjectEnv {
    $envFile = Join-Path $script:RepoRoot ".env"
    if (-not (Test-Path -LiteralPath $envFile)) {
        $envFile = Join-Path $script:RepoRoot ".env.example"
    }
    if (-not (Test-Path -LiteralPath $envFile)) { return }
    Get-Content -LiteralPath $envFile -Encoding UTF8 | ForEach-Object {
        $line = $_.Trim()
        if (-not $line -or $line.StartsWith("#")) { return }
        $idx = $line.IndexOf("=")
        if ($idx -lt 1) { return }
        $key = $line.Substring(0, $idx).Trim()
        $val = $line.Substring($idx + 1).Trim()
        if (-not [Environment]::GetEnvironmentVariable($key, "Process")) {
            [Environment]::SetEnvironmentVariable($key, $val, "Process")
        }
    }
}

function Get-ServicePorts {
    Import-ProjectEnv
    return @{
        Frontend = if ($env:FRONTEND_PORT) { [int]$env:FRONTEND_PORT } else { 947 }
        Backend  = if ($env:BACKEND_PORT) { [int]$env:BACKEND_PORT } else { 24000 }
        MySQL    = if ($env:MYSQL_PORT) { [int]$env:MYSQL_PORT } else { 24306 }
        Band     = if ($env:RUNTIME_BAND_PORT) { [int]$env:RUNTIME_BAND_PORT } else { 24201 }
        Piano    = if ($env:RUNTIME_PIANO_PORT) { [int]$env:RUNTIME_PIANO_PORT } else { 24202 }
        ViteDev  = if ($env:VITE_DEV_PORT) { [int]$env:VITE_DEV_PORT } else { 5175 }
    }
}

function Get-ToolExe {
    param([string[]]$Names, [string[]]$ExtraPaths = @())
    foreach ($n in $Names) {
        $cmd = Get-Command $n -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($cmd -and $cmd.Source) { return $cmd.Source }
    }
    foreach ($p in $ExtraPaths) {
        if ($p -and (Test-Path -LiteralPath $p)) { return $p }
    }
    return $null
}

function Get-GoExe {
    return Get-ToolExe -Names @("go") -ExtraPaths @("D:\Tools\go\bin\go.exe", "D:\dev\go\bin\go.exe")
}

function Get-NpmCmd {
    return Get-ToolExe -Names @("npm.cmd", "npm") -ExtraPaths @("D:\Tools\nodejs\npm.cmd")
}

function Wait-HttpReady {
    param([string]$Url, [int]$TimeoutSeconds = 40)
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        try {
            $resp = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec 3
            if ($resp.StatusCode -ge 200 -and $resp.StatusCode -lt 500) {
                return $true
            }
        } catch {
            Start-Sleep -Seconds 1
        }
    }
    return $false
}
