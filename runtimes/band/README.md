# runtime-band · 乐队多乐器运行时

基于 **Python 3.12 + `uv`** 的薄执行容器（宿主机映射 `:24201 → :8201`），负责运行 **MuScriptor 0.4.0** 并提供可选的 **MuseScore 4 CLI** PDF 渲染入口。

> 返回上级：[runtimes/README.md](../README.md) · 返回总览：[项目总 README](../../README.md)

## 文件说明

```text
runtimes/band/
├── Dockerfile                    # python:3.12-slim + uv + muscriptor==0.4.0（支持 DEVICE=cpu|cuda）
├── pyproject.toml                # 运行时依赖声明
├── runner.py                     # FastAPI 薄执行壳（/internal/health|capabilities|execute|cancel|engrave-pdf）
└── adapters/
    ├── muscriptor_worker.py      # MuScriptor 低峰值显存自适应加载、实时音符事件流与 --format sheets 制谱
    └── engrave_pdf.py            # MuseScore 4 CLI 独立子进程封装（GPL-3.0 隔离边界）
```

## 核心特性

- **低峰值显存加载（8 GB GPU 可跑 Large）**：CUDA 模式下先于 CPU 构建与加载 `safetensors`，根据可用显存自动转换为 `bfloat16`/`float16`（条件编码器保持 `fp32`）后再迁入显存；RTX 4070 8 GB 上 `muscriptor-large`（1.3B）实测峰值显存仅 **2.55 GB**。
- **OOM 自动恢复**：启用 `PYTORCH_CUDA_ALLOC_CONF=expandable_segments:True`；`auto` 模式下显存不足自动降半精度或回退 CPU。
- **完整乐谱产物（`自带xml`）**：输出听感版 `transcription.mid` 与量化版 `score.mid`；检测到 MuseScore 4 CLI 时调用官方 `write_sheets()` 生成 `score.musicxml`、`full_score.pdf` 与分谱/六线谱 PDF；无头环境未安装 MuseScore 4 时自动回退至 [common/midi_to_musicxml.py](../common/midi_to_musicxml.py)（`mode="band"`）。
- **构建参数**：默认 `DEVICE=cpu`，叠加 `docker-compose.gpu.yml` 时自动使用 `DEVICE=cuda` 与 `TORCH_INDEX=https://download.pytorch.org/whl/cu126`；Compose 默认配置 `shm_size: "2gb"`。
- **桌面独立 venv 支持**：`runner.py` 优先读取环境变量 `SMH_VENVS_DIR` 定位 `<InstallDir>/runtime-env/venvs/band`。
