# 本机 nvidia-smi 与 Docker GPU 透传探测

function Get-HostCuda {
    $exe = Get-ToolExe -Names @("nvidia-smi.exe", "nvidia-smi")
    if (-not $exe) {
        return [pscustomobject]@{
            Available = $false
            Name      = ""
            MemoryMiB = 0
            Driver    = ""
            Reason    = "未找到 nvidia-smi，本机可能未安装 NVIDIA 驱动"
        }
    }
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    $out = & $exe --query-gpu=name,memory.total,driver_version --format=csv,noheader 2>&1
    $code = $LASTEXITCODE
    $ErrorActionPreference = $prev
    if ($code -ne 0 -or -not $out) {
        return [pscustomobject]@{
            Available = $false
            Name      = ""
            MemoryMiB = 0
            Driver    = ""
            Reason    = "nvidia-smi 执行失败"
        }
    }
    $first = ($out | Select-Object -First 1).ToString().Trim()
    $parts = $first.Split(",") | ForEach-Object { $_.Trim() }
    $mem = 0
    if ($parts.Count -ge 2 -and $parts[1] -match "(\d+)") {
        $mem = [int]$matches[1]
    }
    return [pscustomobject]@{
        Available = $true
        Name      = if ($parts.Count -ge 1) { $parts[0] } else { "" }
        MemoryMiB = $mem
        Driver    = if ($parts.Count -ge 3) { $parts[2] } else { "" }
        Reason    = ""
    }
}

function Format-HostCuda {
    param($Info)
    if ($Info.Available) {
        return "本机 GPU: $($Info.Name) ($($Info.MemoryMiB) MiB, Driver $($Info.Driver))"
    }
    return "本机 GPU 不可用: $($Info.Reason)"
}

function Test-DockerGpu {
    $docker = Get-ToolExe -Names @("docker.exe", "docker")
    if (-not $docker) { return $false }
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    & $docker run --rm --gpus all nvidia/cuda:12.4.1-base-ubuntu22.04 nvidia-smi 1>$null 2>$null
    $ok = ($LASTEXITCODE -eq 0)
    $ErrorActionPreference = $prev
    return $ok
}
