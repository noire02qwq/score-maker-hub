# Spec: 五大模型适配器与薄运行时契约（`model-adapters`）

## 1. 模型能力与权重目录

| `model_id` | 排序 / 标签 | 运行时 | 权重目录 (`data/models/...`) | 鉴权 | CUDA 门控 | 接受输入 | 核心输出（均保证含 `score.musicxml`） |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `duet` | #1 · `自带xml` | `runtime-piano` (`duet-transkun` venv, Py3.11) | `duet/` | 公开 | 推荐 CUDA（CPU 可跑） | 音频 + `.mid .midi` | `score.musicxml`, `score.mid`, `performance.mid`, `review.json`, `notes.json`, `score.npz`, `frames.csv`, `report.json`（可选经 `runtime-band` 渲染 `score.pdf`） |
| `muscriptor` | #2 · `自带xml` | `runtime-band` (Py3.12) | `muscriptor/{small,medium,large}/` | 必需 `HF_TOKEN` | `large` 自动半精度适配 8GB+ CUDA | `.wav .mp3 .flac .ogg .m4a` | `score.musicxml`, `transcription.mid`, `score.mid`, `notes.json`, `beat_grid.json`, `report.json`（有 MuseScore 4 时走 `--format sheets` 输出 `full_score.pdf` 与分谱/六线谱 PDF） |
| `transkun` | #3 · `适配转xml` | `runtime-piano` (`duet-transkun` venv, Py3.11) | `transkun-v2/`（内置/可选自定义） | 公开 | CPU / CUDA | 音频 | `score.musicxml`, `transcription.mid`, `notes.json`, `report.json` |
| `bytedance` | #4 · `适配转xml` | `runtime-piano` (`bytedance` venv, Py3.11 + `numpy<2.0`) | `bytedance-piano/` | 公开（Zenodo） | CPU / CUDA | 音频 | `score.musicxml`, `transcription.mid`（含 CC64 踏板）, `notes.json`, `pedals.json`, `report.json` |
| `aria_amt` | #5 · `适配转xml` | `runtime-piano` (`aria` venv, Py3.11) | `aria-amt/` | 公开（`loubb/aria-midi`） | **刚需 CUDA**（`q8` 需 BF16） | 音频 | `score.musicxml`, `transcription.mid`, `notes.json`, `aria.log`, `transcribe.log`, `report.json` |

## 2. Python 薄运行层内部契约（零业务路由）

每个 Python 运行时容器仅暴露：
- `GET /internal/health`：存活与当前空闲/运行状态。
- `GET /internal/capabilities`：CUDA 联合探测结果（复用 `runtimes/common/cuda_probe.py`）、可用 venv 列表。
- `POST /internal/execute`：接收 `{ task_id, model_id, input_path, output_dir, config, hf_token, hf_endpoint }`，拉起对应隔离 venv 子进程，流式输出 NDJSON/SSE 进度与实时音符事件。
- `POST /internal/cancel/{task_id}`：向运行中子进程发送终止信号并确保显存释放。
- `POST /internal/engrave-pdf`（仅 `runtime-band`）：调用独立 MuseScore 4 CLI 子进程将 `score.musicxml` 转为 `score.pdf`。
