# Spec: 五大模型适配器与薄运行时契约（`model-adapters`）

> 返回导航：[openspec/README.md](../../README.md) · 版本链规格：[docs/specs/README.md](../../../docs/specs/README.md)

## 1. 模型能力与权重目录

| `model_id` | 排序 / 标签 | 运行时 | 权重目录 (`data/models/...`) | 鉴权 | CUDA 门控 | 接受输入 | 核心输出（均保证含 `score.musicxml`） |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `duet` | #1 · `自带xml` | `runtime-piano` (`duet-transkun` venv, Py3.11) | `duet/` | 公开 | 推荐 CUDA（CPU 可跑） | 音频 + `.mid .midi` | `score.musicxml`, `score.mid`, `performance.mid`, `review.json`, `notes.json`, `score.npz`, `frames.csv`, `report.json`（可选经 `runtime-band` 渲染 `score.pdf`） |
| `muscriptor` | #2 · `自带xml` | `runtime-band` (Py3.12) | `muscriptor/{small,medium,large}/` | 必需 `HF_TOKEN` | `large` 自动半精度适配 8GB+ CUDA | `.wav .mp3 .flac .ogg .m4a` | `score.musicxml`, `transcription.mid`, `score.mid`, `notes.json`, `beat_grid.json`, `report.json`（有 MuseScore 4 时走 `--format sheets` 输出 `full_score.pdf` 与分谱/六线谱 PDF） |
| `transkun` | #3 · `适配转xml` | `runtime-piano` (`duet-transkun` venv, Py3.11) | `transkun-v2/`（内置/可选自定义） | 公开 | CPU / CUDA | 音频 | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `report.json` |
| `bytedance` | #4 · `适配转xml` | `runtime-piano` (`bytedance` venv, Py3.11 + `numpy<2.0`) | `bytedance-piano/` | 公开（Zenodo） | CPU / CUDA | 音频 | `score.musicxml`（含游标对齐延音踏板）, `transcription.mid`（含 CC64 踏板）, `notes.json`, `pedals.json`, `report.json` |
| `aria_amt` | #5 · `适配转xml` | `runtime-piano` (`aria` venv, Py3.11) | `aria-amt/` | 公开（`loubb/aria-midi`） | **刚需 CUDA**（`q8` 需 BF16） | 音频 | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `aria.log`, `transcribe.log`, `report.json` |

## 2. Python 薄运行层内部契约与显存保障

- 仅暴露：`/internal/health`、`/internal/capabilities`、`/internal/execute`、`/internal/cancel/{task_id}` 及 `runtime-band` 专属 `/internal/engrave-pdf`。
- 默认配置 `shm_size: "2gb"` 与 `PYTORCH_CUDA_ALLOC_CONF=expandable_segments:True`。
- `runtimes/common/gpu_memory.py` 统一低峰值半精度加载（MuScriptor Large 实测 8 GB 显卡峰值 **2.55 GB**）、分段/批大小自适应与 OOM 降档/回退。
- `runtimes/common/midi_to_musicxml.py` 嫁接自 DuET `readable`，提供零推理 MusicXML 4.0 生成与**真实游标对齐的非重叠延音踏板记号**。
