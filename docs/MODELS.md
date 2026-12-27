# 模型权重下载、HF Token 与完整产物指南

所有模型权重均存放在 `data/models/` 目录（已被 `.gitignore` 忽略，**禁止提交至 Git**）。

> 返回总览：[项目总 README](../README.md) · 部署指南：[DEPLOYMENT.md](./DEPLOYMENT.md) · 运行时说明：[runtimes/README.md](../runtimes/README.md)

## 1. 权重目录约定

| 权重 ID | 本地目录（相对 `data/models/`） | 关键文件 | 预估/实测体积 | 鉴权 | 国内镜像 | 许可 |
| --- | --- | --- | --- | --- | --- | --- |
| `duet` | `duet/` | `config.json`, `model.safetensors` | ~428 MB | 公开 | `hf-mirror.com` | CC BY-NC 4.0（非商用） |
| `muscriptor-small` | `muscriptor/small/` | `config.json`, `model.safetensors` | ~412 MB | **需要 `HF_TOKEN`** | ModelScope CDN | CC BY-NC 4.0（非商用） |
| `muscriptor-medium` | `muscriptor/medium/` | `config.json`, `model.safetensors` | ~1.2 GB | **需要 `HF_TOKEN`** | ModelScope CDN | CC BY-NC 4.0（非商用） |
| `muscriptor-large` | `muscriptor/large/` | `config.json`, `model.safetensors` | ~5.5 GB | **需要 `HF_TOKEN`** | ModelScope CDN | CC BY-NC 4.0（非商用） |
| `transkun-v2` | `transkun-v2/` | 随包内置 / 可选自定义权重 | ~220 MB | 公开 | 内置 | MIT |
| `bytedance-piano` | `bytedance-piano/` | `note_F1=0.9677_pedal_F1=0.9186.pth` | ~172 MB | 公开（Zenodo） | Zenodo 直链 | CC BY 4.0 |
| `aria-amt-medium-double` | `aria-amt/` | `piano-medium-double-1.0.safetensors` | ~447 MB | 公开（`loubb/aria-midi`） | `hf-mirror.com` | 见上游说明 |

## 2. 配置 Hugging Face Token（MuScriptor 必选）

1. **分别打开对应规格页面**并同意 CC BY-NC 4.0 许可（三个仓库独立授权，漏同意会报 HTTP 403）：
   - Small: <https://huggingface.co/MuScriptor/muscriptor-small>
   - Medium: <https://huggingface.co/MuScriptor/muscriptor-medium>
   - Large: <https://huggingface.co/MuScriptor/muscriptor-large>
2. 打开 <https://huggingface.co/settings/tokens> 创建只读 Access Token（`hf_...`）。
3. 在工作台**「设置」页**填入 Token 并保存（或在 `.env` 中设置 `HF_TOKEN=hf_...`）。

## 3. 一键下载与状态查看

```powershell
# 查看本地所有权重就绪状态
powershell -File scripts\services.ps1 weights status

# 下载全部权重（默认使用国内镜像源）
powershell -File scripts\services.ps1 weights all -Source hf-mirror

# 仅下载指定模型
powershell -File scripts\services.ps1 weights duet
powershell -File scripts\services.ps1 weights muscriptor-small
```

> 亦可直接在前端**「设置 → 模型权重下载管理」**在线单下、批量下载或取消。若本机 `E:\duet-gui\models\DuET` 或 `E:\muscriptor-gui\data\models` 已有缓存权重，脚本会优先复用。

## 4. 各模型完整产物与 MusicXML / 延音踏板说明

工作台保证所有 5 个模型在成功完成后至少输出一份可供 OSMD / MuseScore 4 阅读的 **`score.musicxml`**：

- **`自带xml`（制作页置顶显示）**：
  - **DuET**：原生输出 `score.musicxml`、`score.mid`、`performance.mid`、`review.json`、`notes.json`、`score.npz`、`frames.csv`、`report.json`（可选经 `runtime-band` MuseScore 4 渲染 `score.pdf`）。
  - **MuScriptor**：输出听感版 `transcription.mid` 与量化版 `score.mid`、`notes.json`、`beat_grid.json`、`report.json`；优先调用官方 `muscriptor --format sheets` 生成 `score.musicxml`、`full_score.pdf` 与分谱/六线谱 PDF，无 MuseScore 4 的无头环境自动回退至内置多乐器 MusicXML 转换器（`mode="band"`）。
- **`适配转xml`（自动调用嫁接自 DuET 的非推理制谱模块）**：
  - **Transkun**：`score.musicxml`、`transcription.mid`、`notes.json`（有 `CC64` 踏板时含 `pedals.json`）、`report.json`。
  - **ByteDance Piano**：`score.musicxml`、`transcription.mid`、`notes.json`、`pedals.json`、`report.json`。
  - **Aria-AMT**：`score.musicxml`、`transcription.mid`、`notes.json`（有 `CC64` 踏板时含 `pedals.json`）、`aria.log`、`transcribe.log`、`report.json`。

> **延音踏板对齐保障**：[midi_to_musicxml.py](../runtimes/common/midi_to_musicxml.py) 按 **`pedals.json` > MIDI `CC64`** 优先级读取延音踏板，并将其严格吸附对齐到左手谱表（Staff 2）真实存在的音符/休止符游标，保证每个游标最多 1 条 `<pedal>`、零重叠、零小节末尾悬空 `start`。
