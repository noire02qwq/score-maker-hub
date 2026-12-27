<p align="center">
  <img src="./frontend/public/favicon.svg" alt="Score Maker Hub" width="76" height="76" />
</p>

<h1 align="center">Score Maker Hub · 聚合扒谱工作台</h1>

<p align="center">
  <a href="https://vuejs.org/"><img src="https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3.5" /></a>
  <a href="https://vite.dev/"><img src="https://img.shields.io/badge/Vite-6.2-646CFF?style=flat-square&logo=vite&logoColor=white" alt="Vite 6.2" /></a>
  <a href="https://www.typescriptlang.org/"><img src="https://img.shields.io/badge/TypeScript-5.7-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript 5.7" /></a>
  <a href="https://www.naiveui.com/"><img src="https://img.shields.io/badge/Naive%20UI-2.41-18A058?style=flat-square" alt="Naive UI 2.41" /></a>
  <a href="https://pinia.vuejs.org/"><img src="https://img.shields.io/badge/Pinia-3.0-FFD859?style=flat-square&logo=pinia&logoColor=black" alt="Pinia 3.0" /></a>
  <a href="https://pnpm.io/"><img src="https://img.shields.io/badge/pnpm-10.34-F69220?style=flat-square&logo=pnpm&logoColor=white" alt="pnpm 10.34" /></a>
  <br />
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.25" /></a>
  <a href="https://go-kratos.dev/"><img src="https://img.shields.io/badge/Kratos-v2.9.2-2B579A?style=flat-square" alt="Kratos v2.9.2" /></a>
  <a href="https://www.mysql.com/"><img src="https://img.shields.io/badge/MySQL-8.0-4479A1?style=flat-square&logo=mysql&logoColor=white" alt="MySQL 8.0" /></a>
  <a href="https://www.python.org/"><img src="https://img.shields.io/badge/Python-3.11%20%7C%203.12-3776AB?style=flat-square&logo=python&logoColor=white" alt="Python 3.11 | 3.12" /></a>
  <a href="https://docs.astral.sh/uv/"><img src="https://img.shields.io/badge/uv-managed-DE5FE9?style=flat-square" alt="uv" /></a>
  <a href="https://pytorch.org/"><img src="https://img.shields.io/badge/PyTorch-CUDA%20%7C%20CPU-EE4C2C?style=flat-square&logo=pytorch&logoColor=white" alt="PyTorch CUDA | CPU" /></a>
  <a href="https://docs.docker.com/compose/"><img src="https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker Compose" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-C8102E?style=flat-square" alt="Apache-2.0 License" /></a>
</p>

聚合 **DuET**、**MuScriptor**、**Transkun**、**ByteDance Piano Transcription**、**Aria-AMT** 五大开源钢琴谱与乐队多乐器谱模型的桌面级 Web 工作台。

后端采用 **Go Kratos v2**（统一路由、串行队列、状态机、硬件与 Token 门控、ZIP 导出），前端采用 **Vite + TypeScript + Vue 3 + Naive UI**（**`nord-stage`** 红白灰浅色 / **`yamaha-montage`** 黑蓝白深色双旗舰硬件主题、**霞鹜文楷** + **sivan/heti** 中文排版规范），推理层由 **Python + uv** 最小化薄执行器承担。

> 默认前端访问端口：**`947`**（`http://localhost:947`）。

## 架构概览

```mermaid
flowchart LR
    U[浏览器 / 下期 Wails] --> FE[frontend 容器<br/>Nginx + Vue3 + NaiveUI<br/>宿主机 :947 → :80]
    FE -->|/api & SSE 反代| BE[backend 容器<br/>Go Kratos v2<br/>宿主机 :24000 → :8000]
    BE --> DB[(mysql 容器<br/>MySQL 8.0<br/>宿主机 :24306 → :3306)]
    BE -->|HTTP / SSE| W1[runtime-band<br/>Python 3.12 + uv + MuScriptor<br/>宿主机 :24201 → :8201]
    BE -->|HTTP / NDJSON| W2[runtime-piano<br/>Python 3.11 + uv 多隔离 venv<br/>宿主机 :24202 → :8202]
    BE <--> VOL[(共享卷 /data<br/>uploads / outputs / models)]
    W1 <--> VOL
    W2 <--> VOL
```

## 3 步一键快速启动

前置环境：Docker Desktop（Windows WSL2）。本项目**严禁向 C 盘安装任何全局依赖**，项目缓存自动落盘至仓库 `.cache/`，如需新装缺失工具（如 `uv`）统一目标 `D:\Tools`。

```powershell
# 1. 复制配置模板（按需填入 HF_TOKEN、自定义输出根等）
Copy-Item .env.example .env

# 2. 构建 5 容器镜像（CPU 默认；有 NVIDIA GPU 可加 -Gpu）
powershell -File scripts\services.ps1 build -Gpu

# 3. 一键启动多容器（自动检查 CUDA 与端口就绪）
powershell -File scripts\services.ps1 up -Mode docker -Gpu
```

启动完成后打开：**`http://localhost:947`**

## 一键运维脚本（`scripts\services.ps1`）

| 命令 | 说明 |
| --- | --- |
| `services.ps1 deps` | 一键安装项目依赖（复用本机 Go/Node，缺失 `pnpm`/`uv` 装至 `D:\Tools`，缓存入 `.cache/`） |
| `services.ps1 cuda` | 检测本机 `nvidia-smi`、Docker GPU 透传与运行时 PyTorch CUDA |
| `services.ps1 build [-Gpu \| -CpuOnly]` | 构建 5 容器镜像 |
| `services.ps1 up [-Mode auto\|docker\|local] [-Gpu] [-Build] [-Mock]` | 一键启动全部服务 |
| `services.ps1 down` | 仅停止 `score-maker-hub`（不影响 `muscriptor-gui`、`duet-gui`） |
| `services.ps1 restart [-Mode ...] [-Gpu]` | 重启服务 |
| `services.ps1 status` | 查看容器/进程状态与 `/api/v1/health` |
| `services.ps1 logs [service] [-Follow]` | 查看日志 |
| `services.ps1 weights [model\|all\|status] [-Source hf-mirror\|hf]` | 一键预下载/校验本地模型权重至 `data/models/` |

## 支持的五大扒谱模型

> 所有模型均保证至少输出一份可供 OSMD / MuseScore 阅读的 **`score.musicxml`**。制作页将原生支持的 **DuET** 与 **MuScriptor** 置顶并标注「**自带xml**」；其余模型（以及无头环境下的 MuScriptor）自动调用嫁接自 DuET 的纯 Python 非推理制谱器生成 MusicXML 4.0，标注「**适配转xml**」。

| 模型 | MusicXML | 定位 | 鉴权门控 | 硬件建议 | 主要产物 |
| --- | --- | --- | --- | --- | --- |
| **DuET** | 自带xml | 钢琴演奏 → 可读五线谱 | 公开可下（CC BY-NC 4.0） | CPU 可跑（较慢），推荐 CUDA | `score.musicxml`, `score.mid`, `performance.mid`, `review.json`, `notes.json`, `score.npz`, `frames.csv`, `report.json`（可选 `score.pdf`） |
| **MuScriptor** | 自带xml | 多乐器/乐队全曲实时扒谱（支持 `--format sheets`） | **强依赖 `HF_TOKEN`**（CC BY-NC 4.0 Gated） | `small` CPU 可跑；`medium` 推荐 GPU；`large` 自动半精度适配 8GB+ CUDA | `score.musicxml`, `transcription.mid`, `score.mid`, `notes.json`, `beat_grid.json`, `report.json`（有 MuseScore 4 时额外输出 `full_score.pdf` 与分谱/六线谱 PDF） |
| **Transkun** | 适配转xml | 高精度钢琴音频 → MIDI | 无需 HF Token | CPU / CUDA 均可 | `score.musicxml`, `transcription.mid`, `notes.json`, `report.json` |
| **ByteDance Piano** | 适配转xml | 高分辨率钢琴 + 踏板转录 | 无需 HF Token | CPU / CUDA 均可（独立 `numpy<2.0` venv） | `score.musicxml`, `transcription.mid`, `notes.json`, `pedals.json`, `report.json` |
| **Aria-AMT** | 适配转xml | Seq2Seq 鲁棒钢琴转录 | 无需 Gated Token | **强推荐/刚需 CUDA**（支持 `q8` BF16 加速） | `score.musicxml`, `transcription.mid`, `notes.json`, `aria.log`, `transcribe.log`, `report.json` |

> **大文件说明**：所有模型权重（`data/models/`）、上传音频（`data/uploads/`）与输出产物（`data/outputs/`）均已在 `.gitignore` 中忽略。可在**设置页**在线管理/下载模型本体，或通过 `scripts\services.ps1 weights all` 在本机开发时一键拉齐。

## 参考项目与致谢

- 本机参考 GUI 项目：`muscriptor-gui`、`duet-gui`（noire02qwq，MIT）
- 上游模型仓库：[wei-zeng98/DuET](https://github.com/wei-zeng98/DuET)、[muscriptor/muscriptor](https://github.com/muscriptor/muscriptor)、[Yujia-Yan/Transkun](https://github.com/Yujia-Yan/Transkun)、[bytedance/piano_transcription](https://github.com/bytedance/piano_transcription)、[EleutherAI/aria-amt](https://github.com/EleutherAI/aria-amt)
- 排版与字体：[sivan/heti](https://github.com/sivan/heti)（MIT）、[lxgw/LxgwWenKai](https://github.com/lxgw/LxgwWenKai)（SIL OFL-1.1）
- 详见 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)

## 文档索引

- [整体规格书（人类可读）](./docs/SPEC.md)
- [系统架构与分层模块边界](./docs/ARCHITECTURE.md)
- [OpenSpec 分模块规格](./openspec/project.md)
- [Docker 部署与运维指南](./docs/DEPLOYMENT.md)
- [模型权重下载与 HF Token 配置](./docs/MODELS.md)
- [本地开发、TDD 与提交规范](./docs/DEVELOPMENT.md)

## 开源许可

本仓库源代码采用 **Apache License 2.0**（见 [LICENSE](./LICENSE)），按参考项目中最严格的宽松代码协议收窄选用（`bytedance/piano_transcription` 与 `EleutherAI/aria-amt` 为 Apache-2.0）。

> **非商业提示**：本仓库不打包任何模型权重。若搭配 **MuScriptor** 或 **DuET** 的官方预训练权重使用，相关权重的许可为 **CC BY-NC 4.0（仅限非商业用途）**，且需自行遵守对应模型页的使用条款。
