# 模型权重目录查看与一键预下载（全部写入 data/models/，已 .gitignore）

function Get-WeightManifest {
    return @(
        @{
            Id = "muscriptor-small"
            SubDir = "muscriptor/small"
            Files = @(
                @{ Name = "model.safetensors"; Hf = "https://huggingface.co/MuScriptor/muscriptor-small/resolve/main/model.safetensors"; Mirror = "https://hf-mirror.com/MuScriptor/muscriptor-small/resolve/main/model.safetensors" }
            )
            RequiresHFToken = $true
            EstMB = 400
            LocalHints = @("E:\muscriptor-gui\data\models\small")
        },
        @{
            Id = "muscriptor-medium"
            SubDir = "muscriptor/medium"
            Files = @(
                @{ Name = "model.safetensors"; Hf = "https://huggingface.co/MuScriptor/muscriptor-medium/resolve/main/model.safetensors"; Mirror = "https://hf-mirror.com/MuScriptor/muscriptor-medium/resolve/main/model.safetensors" }
            )
            RequiresHFToken = $true
            EstMB = 1200
            LocalHints = @("E:\muscriptor-gui\data\models\medium")
        },
        @{
            Id = "muscriptor-large"
            SubDir = "muscriptor/large"
            Files = @(
                @{ Name = "model.safetensors"; Hf = "https://huggingface.co/MuScriptor/muscriptor-large/resolve/main/model.safetensors"; Mirror = "https://hf-mirror.com/MuScriptor/muscriptor-large/resolve/main/model.safetensors" }
            )
            RequiresHFToken = $true
            EstMB = 5500
            LocalHints = @("E:\muscriptor-gui\data\models\large", "E:\muscriptor-gui\data\models")
        },
        @{
            Id = "duet"
            SubDir = "duet"
            Files = @(
                @{ Name = "config.json"; Hf = "https://huggingface.co/Wayne42/DuET/resolve/main/config.json"; Mirror = "https://hf-mirror.com/Wayne42/DuET/resolve/main/config.json" },
                @{ Name = "model.safetensors"; Hf = "https://huggingface.co/Wayne42/DuET/resolve/main/model.safetensors"; Mirror = "https://hf-mirror.com/Wayne42/DuET/resolve/main/model.safetensors" }
            )
            RequiresHFToken = $false
            EstMB = 450
            LocalHints = @("E:\duet-gui\models\DuET")
        },
        @{
            Id = "bytedance-piano"
            SubDir = "bytedance-piano"
            Files = @(
                @{ Name = "note_F1=0.9677_pedal_F1=0.9186.pth"; Hf = "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1"; Mirror = "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1" }
            )
            RequiresHFToken = $false
            EstMB = 172
            LocalHints = @()
        },
        @{
            Id = "aria-amt-medium-double"
            SubDir = "aria-amt"
            Files = @(
                @{ Name = "piano-medium-double-1.0.safetensors"; Hf = "https://huggingface.co/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true"; Mirror = "https://hf-mirror.com/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true" }
            )
            RequiresHFToken = $false
            EstMB = 1400
            LocalHints = @()
        }
    )
}

function Show-WeightsStatus {
    $modelsRoot = Join-Path $script:RepoRoot "data\models"
    Write-Host "模型权重根目录: $modelsRoot" -ForegroundColor Cyan
    foreach ($entry in Get-WeightManifest) {
        $dir = Join-Path $modelsRoot ($entry.SubDir -replace "/", "\")
        $okCount = 0
        $bytes = 0L
        foreach ($f in $entry.Files) {
            $p = Join-Path $dir $f.Name
            if (Test-Path -LiteralPath $p) {
                $len = (Get-Item -LiteralPath $p).Length
                if ($len -gt 1024) {
                    $okCount++
                    $bytes += $len
                }
            }
        }
        $status = if ($okCount -eq $entry.Files.Count) { "[READY]" } else { "[MISS ]" }
        $color = if ($okCount -eq $entry.Files.Count) { "Green" } else { "Yellow" }
        $mb = [math]::Round($bytes / 1MB, 1)
        $hint = ""
        if ($okCount -lt $entry.Files.Count) {
            foreach ($h in $entry.LocalHints) {
                if (Test-Path -LiteralPath $h) {
                    $hint = " (本机发现可用缓存: $h)"
                    break
                }
            }
        }
        Write-Host ("  {0} {1,-26} {2,6} MB / ~{3,4} MB{4}" -f $status, $entry.Id, $mb, $entry.EstMB, $hint) -ForegroundColor $color
    }
    Write-Host "  [BUILT] transkun-v2                (随包内置/可选自定义权重)" -ForegroundColor Cyan
}

function Download-Weights {
    param([string]$Target = "all", [string]$Source = "hf-mirror")
    Import-ProjectEnv
    $modelsRoot = Join-Path $script:RepoRoot "data\models"
    $curl = Get-ToolExe -Names @("curl.exe", "curl")
    $manifest = Get-WeightManifest
    if ($Target -ne "all") {
        $manifest = @($manifest | Where-Object { $_.Id -eq $Target })
        if ($manifest.Count -eq 0) {
            throw "未知权重 ID: $Target（可用: all, status, muscriptor-small, muscriptor-medium, muscriptor-large, duet, bytedance-piano, aria-amt-medium-double）"
        }
    }

    foreach ($entry in $manifest) {
        $dir = Join-Path $modelsRoot ($entry.SubDir -replace "/", "\")
        New-Item -ItemType Directory -Force -Path $dir | Out-Null

        if ($entry.RequiresHFToken -and -not $env:HF_TOKEN) {
            Write-Warning "跳过 $($entry.Id)：未在 .env 中配置 HF_TOKEN（MuScriptor 为 gated 模型）。"
            continue
        }

        foreach ($f in $entry.Files) {
            $dst = Join-Path $dir $f.Name
            if ((Test-Path -LiteralPath $dst) -and ((Get-Item -LiteralPath $dst).Length -gt 1024)) {
                Write-Host "已存在跳过: $($entry.Id)/$($f.Name)" -ForegroundColor DarkGray
                continue
            }
            # 优先复用本机已有参考项目权重
            $copied = $false
            foreach ($h in $entry.LocalHints) {
                $cand = Join-Path $h $f.Name
                if (Test-Path -LiteralPath $cand) {
                    Write-Host "从本机缓存复制: $cand -> $dst" -ForegroundColor Cyan
                    Copy-Item -LiteralPath $cand -Destination $dst -Force
                    $copied = $true
                    break
                }
            }
            if ($copied) { continue }

            $url = if ($Source -eq "hf") { $f.Hf } else { $f.Mirror }
            Write-Host "下载 $($entry.Id)/$($f.Name) <- $url" -ForegroundColor Cyan
            if ($curl) {
                $curlArgs = @("-L", "--fail", "--retry", "3", "-C", "-", "-o", $dst, $url)
                if ($entry.RequiresHFToken -and $env:HF_TOKEN) {
                    $curlArgs = @("-H", "Authorization: Bearer $($env:HF_TOKEN)") + $curlArgs
                }
                & $curl @curlArgs
                if ($LASTEXITCODE -ne 0) {
                    throw "下载失败: $url"
                }
            } else {
                $headers = @{}
                if ($entry.RequiresHFToken -and $env:HF_TOKEN) {
                    $headers["Authorization"] = "Bearer $($env:HF_TOKEN)"
                }
                Invoke-WebRequest -Uri $url -Headers $headers -OutFile $dst -UseBasicParsing
            }
        }
    }
    Show-WeightsStatus
}
