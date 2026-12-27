# runtime-piano · 钢琴多模型运行时

基于 **Python 3.11 + `uv`** 的薄执行容器（宿主机映射 `:24202 → :8202`），在同一镜像内隔离维护 **3 个独立 venv**，承载 4 个钢琴扒谱模型。

> 返回上级：[runtimes/README.md](../README.md) · 返回总览：[项目总 README](../../README.md)

## 目录与隔离虚拟环境

> 独立桌面模式下，`runner.py` 会优先读取 `SMH_VENVS_DIR` 解析 `<DataRoot>/runtime-env/venvs/<venv>`，未设置时回退到容器 `/opt/venvs/` 或本地 `.venv`。

```text
runtimes/piano/
├── Dockerfile                    # python:3.11-slim + uv + 3 个隔离 venv（构建期校验 torch.version.cuda）
├── pyproject.toml                # 薄执行壳依赖
├── runner.py                     # 按 model_id 调度隔离 venv 子进程（/internal/*）
├── envs/
│   ├── duet-transkun/pyproject.toml # venv 1: DuET + Transkun V2
│   ├── bytedance/pyproject.toml     # venv 2: ByteDance Piano（强约束 numpy<2.0）
│   └── aria/pyproject.toml          # venv 3: EleutherAI Aria-AMT
└── adapters/
    ├── duet_worker.py            # 自带xml：透传 engraving_config / title，OOM 自动回退 CPU
    ├── transkun_worker.py        # 适配转xml：进程内直调规避 pkg_resources，自动导出 notes.json / pedals.json / score.musicxml
    ├── bytedance_worker.py       # 适配转xml：librosa.load + ffmpeg 回退，显存自适应降段，导出 pedals.json 与含踏板 score.musicxml
    └── aria_worker.py            # 适配转xml：单短横线 CLI 参数、FFmpeg 补丁、进程组清理、bs/q8 自适应与 score.musicxml
```

## 完整产物保障

| 模型 | 标签 | 隔离 venv | 产物 |
| --- | --- | --- | --- |
| `duet` | `自带xml` | `/opt/venvs/duet-transkun` | `score.musicxml`, `score.mid`, `performance.mid`, `review.json`, `notes.json`, `score.npz`, `frames.csv`, `report.json`（可选 `score.pdf`） |
| `transkun` | `适配转xml` | `/opt/venvs/duet-transkun` | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `report.json` |
| `bytedance` | `适配转xml` | `/opt/venvs/bytedance` | `score.musicxml`（含游标对齐延音踏板）, `transcription.mid`, `notes.json`, `pedals.json`, `report.json` |
| `aria_amt` | `适配转xml` | `/opt/venvs/aria` | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `aria.log`, `transcribe.log`, `report.json` |
