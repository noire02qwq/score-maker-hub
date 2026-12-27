# 模型权重下载与 HF Token 配置指南

所有模型权重均存放在 `data/models/` 目录（已被 `.gitignore` 忽略，**禁止提交至 Git**）。

## 1. 权重目录约定

| 权重 ID | 本地目录（相对 `data/models/`） | 关键文件 | 预估体积 | 鉴权 | 许可 |
| --- | --- | --- | --- | --- | --- |
| `muscriptor-small` | `muscriptor/small/` | `model.safetensors` | ~400 MB | **需要 `HF_TOKEN`** | CC BY-NC 4.0（非商用） |
| `muscriptor-medium` | `muscriptor/medium/` | `model.safetensors` | ~1.2 GB | **需要 `HF_TOKEN`** | CC BY-NC 4.0（非商用） |
| `muscriptor-large` | `muscriptor/large/` | `model.safetensors` | ~5.5 GB | **需要 `HF_TOKEN`** | CC BY-NC 4.0（非商用） |
| `duet` | `duet/` | `config.json`, `model.safetensors` | ~450 MB | 公开 | CC BY-NC 4.0（非商用） |
| `transkun-v2` | `transkun-v2/` | 随包内置 / 可选自定义权重 | ~220 MB | 公开 | MIT |
| `bytedance-piano` | `bytedance-piano/` | `note_F1=0.9677_pedal_F1=0.9186.pth` | ~172 MB | 公开（Zenodo） | CC BY 4.0 |
| `aria-amt-medium-double` | `aria-amt/` | `piano-medium-double-1.0.safetensors` | ~1.4 GB | 公开（`loubb/aria-midi`） | 见上游说明 |

## 2. 配置 Hugging Face Token（MuScriptor 必选）

1. 打开 <https://huggingface.co/MuScriptor/muscriptor-large> 并同意 CC BY-NC 4.0 许可（`small`/`medium` 同理）。
2. 打开 <https://huggingface.co/settings/tokens> 创建只读 Access Token（`hf_...`）。
3. 在工作台**「设置」页**填入 Token 并保存（或在 `.env` 中设置 `HF_TOKEN=hf_...`）。

## 3. 一键下载与状态查看

```powershell
# 查看本地所有权重就绪状态
powershell -File scripts\services.ps1 weights status

# 下载全部权重（默认走 hf-mirror 国内镜像）
powershell -File scripts\services.ps1 weights all -Source hf-mirror

# 仅下载指定模型
powershell -File scripts\services.ps1 weights duet
powershell -File scripts\services.ps1 weights muscriptor-small
```

> 若你本机 `E:\duet-gui\models\DuET` 或 `E:\muscriptor-gui\data\models` 已有缓存权重，脚本会自动提示并优先复用，避免重复下载。

## 4. 各模型完整产物与 MusicXML 说明

工作台保证所有 5 个模型在成功完成后至少输出一份可读的 `score.musicxml`：

- **自带xml（置顶显示）**：
  - **DuET**：原生输出 `score.musicxml`、`score.mid`、`performance.mid`、`review.json`、`notes.json`、`score.npz`、`frames.csv`、`report.json`（可选经 `runtime-band` MuseScore 4 渲染 `score.pdf`）。
  - **MuScriptor**：输出 `transcription.mid`（听感）、`score.mid`（量化）、`notes.json`、`beat_grid.json`、`report.json`；优先调用官方 `muscriptor --format sheets` 生成 `score.musicxml`、`full_score.pdf` 与分谱/六线谱 PDF，无 MuseScore 4 时自动回退至内置多乐器 MusicXML 转换器。
- **适配转xml（自动调用嫁接自 DuET 的非推理制谱模块）**：
  - **Transkun**：`score.musicxml`、`transcription.mid`、`notes.json`、`report.json`。
  - **ByteDance Piano**：`score.musicxml`、`transcription.mid`、`notes.json`、`pedals.json`、`report.json`。
  - **Aria-AMT**：`score.musicxml`、`transcription.mid`、`notes.json`、`aria.log`、`transcribe.log`、`report.json`。
