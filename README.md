<p align="center">
  <img src="./frontend/public/favicon.svg" alt="Score Maker Hub" width="76" height="76" />
</p>

<h1 align="center">Score Maker Hub · 聚合扒谱工作台</h1>

<p align="center">
  <a href="https://github.com/noire02qwq/score-maker-hub/releases/tag/v0.1.0"><img src="https://img.shields.io/badge/Release-v0.1.0%20%E5%86%85%E6%B5%8B%E7%89%88-C8102E?style=flat-square" alt="Release v0.1.0" /></a>
  <img src="https://img.shields.io/badge/dev-v0.2.0-2998FF?style=flat-square" alt="dev v0.2.0" />
  <a href="https://vuejs.org/"><img src="https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3.5" /></a>
  <a href="https://vite.dev/"><img src="https://img.shields.io/badge/Vite-6.2-646CFF?style=flat-square&logo=vite&logoColor=white" alt="Vite 6.2" /></a>
  <a href="https://www.typescriptlang.org/"><img src="https://img.shields.io/badge/TypeScript-5.7-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript 5.7" /></a>
  <a href="https://www.naiveui.com/"><img src="https://img.shields.io/badge/Naive%20UI-2.41-18A058?style=flat-square" alt="Naive UI 2.41" /></a>
  <a href="https://vue-i18n.intlify.dev/"><img src="https://img.shields.io/badge/vue--i18n-zh--CN%20%7C%20en--US-42B883?style=flat-square" alt="vue-i18n" /></a>
  <a href="https://pnpm.io/"><img src="https://img.shields.io/badge/pnpm-10.34-F69220?style=flat-square&logo=pnpm&logoColor=white" alt="pnpm 10.34" /></a>
  <br />
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.25" /></a>
  <a href="https://go-kratos.dev/"><img src="https://img.shields.io/badge/Kratos-v2.9.2-2B579A?style=flat-square" alt="Kratos v2.9.2" /></a>
  <a href="https://github.com/pressly/goose"><img src="https://img.shields.io/badge/goose-v3-4B5563?style=flat-square" alt="goose v3" /></a>
  <a href="https://www.mysql.com/"><img src="https://img.shields.io/badge/MySQL-8.0-4479A1?style=flat-square&logo=mysql&logoColor=white" alt="MySQL 8.0" /></a>
  <a href="https://sqlite.org/"><img src="https://img.shields.io/badge/SQLite-modernc%20WAL-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite" /></a>
  <a href="https://wails.io/"><img src="https://img.shields.io/badge/Wails-v2-DF0000?style=flat-square" alt="Wails v2" /></a>
  <a href="https://www.python.org/"><img src="https://img.shields.io/badge/Python-3.11%20%7C%203.12-3776AB?style=flat-square&logo=python&logoColor=white" alt="Python 3.11 | 3.12" /></a>
  <a href="https://docs.astral.sh/uv/"><img src="https://img.shields.io/badge/uv-managed-DE5FE9?style=flat-square" alt="uv" /></a>
  <a href="https://docs.docker.com/compose/"><img src="https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker Compose" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-C8102E?style=flat-square" alt="Apache-2.0 License" /></a>
</p>

聚合 **DuET**、**MuScriptor**、**Transkun V2**、**ByteDance Piano Transcription**、**Aria-AMT** 五大开源钢琴谱与乐队多乐器谱模型的桌面级工作台，同时支持 **Docker 5 容器本地服务**（默认入口 **`http://localhost:947`**）与 **Wails v2 原生桌面安装包**（Win / macOS / Debian / Fedora）两种运行与交付形态。

- **后端**：**Go 1.25 + Kratos v2 + `pressly/goose` v3**（独占全部对外 REST/SSE 路由、严格串行队列、门控、目录浏览与流式 ZIP 导出；内置 MySQL 8.0 / SQLite 双嵌入方言自动迁移）。
- **前端**：**Vite 6 + TypeScript + Vue 3 + Naive UI + `vue-i18n`**（`nord-stage` 红白灰浅色 / `yamaha-montage` 黑蓝白深色双主题、**霞鹜文楷** + **sivan/heti** 中文排版、设置页即时切换中英文）。
- **推理层**：**Python + `uv`** 最小化无状态薄执行器，内置 **GPU 显存自适应**、**MusicXML 4.0（含非重叠延音踏板）**统一输出与 `SMH_VENVS_DIR` 桌面隔离环境发现。
- **桌面壳与安装器**：**Wails v2**（内嵌前端 + 进程内 Kratos + SQLite WAL + 受管 Python 子进程）与共享 Go 引导器 **`smh-setup`**（Windows NSIS 自定义目录 / macOS `.pkg` / Linux `.deb` & `.rpm`）。

---

## 核心特性一览

- **全模型统一输出 MusicXML 4.0**：`DuET` 与 `MuScriptor` 置顶并标注「`自带xml`」；其余模型（以及无头容器环境下的 MuScriptor）自动复用嫁接自 DuET 的纯 Python 非推理制谱器生成 `score.musicxml` 并标注「`适配转xml`」。
- **完整且不重叠的延音踏板记号**：支持从 `pedals.json` 与 MIDI `CC64` 解析延音踏板，并严格吸附对齐到左手谱表（Staff 2）真实游标，杜绝同游标堆积重叠与小节末尾悬空 `start`。
- **GPU 显存自适应（8 GB 显卡友好）**：默认启用 `PYTORCH_CUDA_ALLOC_CONF=expandable_segments:True` 与 `shm_size: "2gb"`；`MuScriptor Large`（1.3B）采用 CPU 构建后转 `bfloat16`/`float16` 加载，RTX 4070 8 GB 实测峰值显存仅 **2.55 GB**；全模型支持 OOM 自动降档/回退 CPU。
- **中英双语国际化（`zh-CN` / `en-US`）**：设置页提供即时语言切换并双端持久化（`localStorage` + 后端 `app_settings.locale`）；同步联动 Naive UI 内置组件文案、后端模型结构化文案键与完整双语 `#user-guide` 使用说明。
- **`pressly/goose` v3 数据库版本迁移**：MySQL 8.0 与纯 Go 零 CGO SQLite（`modernc.org/sqlite`，WAL 模式）双嵌入方言 SQL，服务启动自动执行迁移，并提供 `backend/cmd/migrate` CLI 与 `services.{ps1,sh} migrate` 命令。
- **双旗舰硬件主题与流畅单屏工作台**：`nord-stage`（浅色 · Nord Stage 4）与 `yamaha-montage`（深色 · Yamaha Montage M8x）；无双重标题、毛玻璃加载蒙版、MuScriptor 双栏实时音符块轨、严格串行队列、拖拽排期、双次删除与一键导出 ZIP。
- **双形态部署与跨平台打包**：既可通过 Docker Compose 一键起 5 容器本地服务，也可通过 Wails v2 + `smh-setup` 打成原生安装包（**Windows 自定义安装目录 NSIS `.exe`、macOS 默认 `.pkg`、Linux Debian `.deb` / Fedora `.rpm`**），安装器自动检测并补装除 CUDA 外全部依赖。

---

## 架构概览

### 形态 A：Docker 5 容器本地服务

```mermaid
flowchart LR
    U[浏览器] --> FE[frontend 容器<br/>Nginx + Vue3 + NaiveUI<br/>宿主机 :947 → :80]
    FE -->|/api & SSE 反代| BE[backend 容器<br/>Go 1.25 Kratos v2 + Goose<br/>宿主机 :24000 → :8000]
    BE --> DB[(mysql 容器<br/>MySQL 8.0<br/>127.0.0.1:24306 → :3306)]
    BE -->|POST /internal/execute<br/>SSE / NDJSON| W1[runtime-band<br/>Python 3.12 + uv + shm 2G<br/>MuScriptor + 可选 MuseScore 4<br/>宿主机 :24201 → :8201]
    BE -->|POST /internal/execute<br/>NDJSON| W2[runtime-piano<br/>Python 3.11 + uv + shm 2G<br/>DuET / Transkun / ByteDance / Aria-AMT<br/>宿主机 :24202 → :8202]
    BE <--> VOL[(共享卷 /data<br/>uploads / outputs / models)]
    W1 <--> VOL
    W2 <--> VOL
```

### 形态 B：Wails v2 独立桌面应用

```mermaid
flowchart LR
    WV[Wails v2 原生 WebView<br/>内嵌 frontend/dist] -->|"127.0.0.1:<port> & 原生绑定"| BE[进程内 Go Kratos 后端<br/>Goose 自动迁移]
    BE --> SQ[(SQLite WAL<br/>modernc.org/sqlite<br/>data/score_maker_hub.db)]
    BE -->|"受管本地子进程"| RB[runtime-band<br/>SMH_VENVS_DIR/band]
    BE -->|"受管本地子进程"| RP[runtime-piano<br/>SMH_VENVS_DIR/piano-*]
```

---

## 仓库目录结构

```text
score-maker-hub/
├── frontend/                     # Vite + TS + Vue 3 + Naive UI + vue-i18n 前端工作台（[README](./frontend/README.md)）
│   ├── public/favicon.svg        # 定制 Nord Lead + 高音谱号图标
│   └── src/                      # api / assets / components / i18n / layouts / router / stores / styles / views
├── backend/                      # Go 1.25 + Kratos v2 + Goose 核心后端（[README](./backend/README.md)）
│   ├── cmd/server/ & cmd/migrate/# 服务启动入口与数据库迁移 CLI
│   ├── configs/ & migrations/    # config.yaml 与 mysql/sqlite 双嵌入 Goose SQL
│   └── pkg/                      # conf / data / biz / runner / server / service
├── runtimes/                     # Python 最小化无状态执行层（[README](./runtimes/README.md)）
│   ├── band/                     # runtime-band：MuScriptor 0.4.0 + MuseScore 4 CLI（[README](./runtimes/band/README.md)）
│   ├── piano/                    # runtime-piano：3 个隔离 venv × 4 钢琴模型（[README](./runtimes/piano/README.md)）
│   └── common/                   # 共享显存自适应、CUDA 探测、MusicXML 嫁接制谱与桌面 venv 解析（[README](./runtimes/common/README.md)）
├── desktop/                      # Wails v2 桌面壳（内嵌 frontend/dist + 进程内 Kratos/SQLite + 受管子进程）
├── installer/                    # 跨平台安装器与共享引导器
│   ├── bootstrapper/             # smh-setup：Go 跨平台环境检测/补装/修复引导器（排除 CUDA）
│   ├── windows/                  # NSIS 脚本（支持自定义安装目录）
│   ├── macos/                    # .pkg 安装描述、Info.plist 与 postinstall
│   └── linux/                    # nfpm.yaml（.deb / .rpm）、.desktop、launcher.sh 与安装脚本
├── scripts/                      # PowerShell + macOS/Linux Bash 双端同步运维与打包脚本（[README](./scripts/README.md)）
│   ├── services.ps1 / .sh        # 统一运维入口（deps/cuda/build/up/down/restart/status/logs/weights/migrate）
│   ├── lib/                      # Common / Pnpm / Uv / Cuda / Docker / Weights（.ps1 + .sh）
│   └── package/                  # build-desktop.{ps1,sh} 与 build-installer.{ps1,sh}
├── docs/                         # 人类可读设计文档与版本链规格 docs/specs/（[README](./docs/README.md)）
├── openspec/                     # OpenSpec 架构分模块规格（[README](./openspec/README.md)）
├── .github/workflows/            # release-desktop.yml（跨平台桌面端与安装包 CI/CD）
├── .gitattributes                # 强制 *.sh LF 与 *.ps1 CRLF
├── docker-compose.yml            # 5 容器基础编排（默认 CPU，shm_size 2G，expandable_segments）
├── docker-compose.gpu.yml        # NVIDIA GPU 透传与 CUDA (cu126) 构建覆盖
├── .env.example                  # 环境变量配置模板（复制为 .env 后按需修改）
├── data/                         # 运行时共享挂载目录（uploads/outputs/models，已忽略出 Git）
├── LICENSE                       # Apache License 2.0
├── THIRD_PARTY_NOTICES.md        # 第三方组件与模型权重许可声明
├── CONTRIBUTING.md               # 贡献指南（双轨规格、分支流、TDD 与合规）
└── AGENTS.md                     # AI 编程助手协作规范与工程红线
```

---

## 文档树导航

- **根目录总览**
  - [README.md](./README.md)（本文档：项目全貌、双链路运行与打包指南、文档树导航）
  - [CONTRIBUTING.md](./CONTRIBUTING.md)（贡献指南：双轨规格、分支流、TDD 与测试矩阵）
  - [AGENTS.md](./AGENTS.md)（AI 编程助手协作规范、架构边界与工程红线）
  - [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)（上游模型、字体、框架与许可声明）
  - [LICENSE](./LICENSE)（Apache-2.0）
- **整体设计与运维（[`docs/`](./docs/README.md)）**
  - [docs/specs/README.md](./docs/specs/README.md) — **版本链规格目录**（[0-1-0.md](./docs/specs/0-1-0.md) 基线 · [0-2-0.md](./docs/specs/0-2-0.md) 已合入 `dev`）
  - [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md) — 系统架构、分层职责、Python 最小边界红线与 Wails 桌面架构
  - [docs/DEPLOYMENT.md](./docs/DEPLOYMENT.md) — Docker 5 容器部署、桌面端打包部署、单服务重建与故障排查
  - [docs/MODELS.md](./docs/MODELS.md) — 7 个模型权重下载、HF Token 分仓库许可与产物说明
  - [docs/DEVELOPMENT.md](./docs/DEVELOPMENT.md) — 环境红线、双轨规格规范、TDD、测试命令与 Git 协作规范
- **各代码层模块文档**
  - [frontend/README.md](./frontend/README.md) — 前端目录、i18n、双主题、组件与 `pnpm` 命令
  - [backend/README.md](./backend/README.md) — 后端目录、Goose 迁移、SQLite/MySQL、`/api/v1/*` 接口表与 Go 命令
  - [runtimes/README.md](./runtimes/README.md) — Python 薄运行层总览与 `/internal/*` 契约
    - [runtimes/band/README.md](./runtimes/band/README.md) — `runtime-band`（MuScriptor + MuseScore 4）
    - [runtimes/piano/README.md](./runtimes/piano/README.md) — `runtime-piano`（3 个隔离 venv × 4 模型）
    - [runtimes/common/README.md](./runtimes/common/README.md) — `common` 共享工具库与回归单测
  - [scripts/README.md](./scripts/README.md) — 双端运维与打包脚本（`.ps1` + `.sh`）说明
- **OpenSpec 架构分模块规格（[`openspec/`](./openspec/README.md)）**
  - [openspec/project.md](./openspec/project.md)
  - [workspace-shell](./openspec/specs/workspace-shell/spec.md) · [dashboard](./openspec/specs/dashboard/spec.md) · [studio](./openspec/specs/studio/spec.md) · [task-queue](./openspec/specs/task-queue/spec.md) · [settings-gate](./openspec/specs/settings-gate/spec.md) · [model-adapters](./openspec/specs/model-adapters/spec.md) · [db-migrations](./openspec/specs/db-migrations/spec.md) · [i18n](./openspec/specs/i18n/spec.md) · [desktop-wails-installer](./openspec/specs/desktop-wails-installer/spec.md) · [ops-scripts](./openspec/specs/ops-scripts/spec.md)

---

## 规格文档规范（双轨制）

本仓库通过**版本链**与**架构分模块**两条互链、同步演进的轨道规范设计与变更：

- **版本链规格（[`docs/specs/`](./docs/specs/README.md)）**：命名格式 `<major>-<minor>-<patch>.md`（如 `0-1-0.md`、`0-2-0.md`），记录每个版本的基线与增量改动，便于评审与回溯。
- **架构分模块规格（[`openspec/specs/`](./openspec/README.md)）**：命名格式 `<module>/spec.md`，按系统模块维护最新全量契约，便于设计与实现对齐。
- **运维脚本双端同步**：`scripts/` 下的 PowerShell（`*.ps1`）与 macOS/Linux Bash（`*.sh`，兼容 Bash 3.2+ 与 LF 换行）须保持同步演进（详见 [ops-scripts](./openspec/specs/ops-scripts/spec.md)）。
- 完整协作流程见 [docs/DEVELOPMENT.md](./docs/DEVELOPMENT.md)。

---

## 支持的五大扒谱模型

> 所有模型均保证至少输出一份可供 OSMD / MuseScore 阅读的 **`score.musicxml`**。制作页将原生支持的 **DuET** 与 **MuScriptor** 置顶并标注「**自带xml**」；其余模型（以及无头环境下的 MuScriptor）自动调用嫁接自 DuET 的纯 Python 非推理制谱器生成 MusicXML 4.0，标注「**适配转xml**」。

| 排序 | 模型 | MusicXML | 定位 | 鉴权门控 | 硬件建议 | 主要产物 |
| --- | --- | --- | --- | --- | --- | --- |
| #1 | **DuET** | `自带xml` | 钢琴音频 / 演奏 MIDI → 可读五线谱 | 公开（CC BY-NC 4.0） | CPU / CUDA 均可 | `score.musicxml`, `score.mid`, `performance.mid`, `review.json`, `notes.json`, `score.npz`, `frames.csv`, `report.json`（可选 `score.pdf`） |
| #2 | **MuScriptor** | `自带xml` | 多乐器/乐队全曲实时扒谱（支持 `--format sheets`） | **强依赖 `HF_TOKEN`**（CC BY-NC 4.0 Gated） | `small` CPU 可跑；`medium` 推荐 GPU；`large` 自动半精度适配 8 GB+ CUDA | `score.musicxml`, `transcription.mid`, `score.mid`, `notes.json`, `beat_grid.json`, `report.json`（有 MuseScore 4 时额外输出 `full_score.pdf` 与分谱/六线谱 PDF） |
| #3 | **Transkun V2** | `适配转xml` | 高精度钢琴音频 → MIDI | 公开（MIT） | CPU / CUDA 均可 | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `report.json` |
| #4 | **ByteDance Piano** | `适配转xml` | 高分辨率钢琴 + 踏板转录 | 公开（CC BY 4.0） | CPU / CUDA 均可（独立 `numpy<2.0` venv） | `score.musicxml`（含游标对齐延音踏板）, `transcription.mid`, `notes.json`, `pedals.json`, `report.json` |
| #5 | **Aria-AMT** | `适配转xml` | Seq2Seq 鲁棒钢琴转录 | 公开（`loubb/aria-midi`） | **刚需 CUDA**（支持 `q8` BF16 加速） | `score.musicxml`, `transcription.mid`, `notes.json`（有 CC64 时含 `pedals.json`）, `aria.log`, `transcribe.log`, `report.json` |

---

## 双链路运行与打包指南

> **开发机磁盘红线（仅限已分区 Windows 系统）**：在**已分区的 Windows 开发机**上，**严禁向 C 盘安装任何全局依赖**，缺失工具装至非系统盘（如 `D:\Tools`）；未分区 Windows 或 macOS / Linux 开发机不受此限。所有平台均建议将项目缓存落入仓库 `.cache/`。

### 链路一：Docker 多容器本地服务

前置环境：Docker Desktop（Windows WSL2 / macOS / Linux Docker Engine）。

**Windows PowerShell：**

```powershell
# 1. 复制配置模板（按需填入 HF_TOKEN、自定义输出根等）
Copy-Item .env.example .env

# 2. 构建 5 容器镜像（省略参数自动探测 GPU/CPU；也可显式指定 -Gpu 或 -CpuOnly）
powershell -File scripts\services.ps1 build

# 3. 一键启动全部 5 容器（启动后后端自动执行 Goose MySQL 迁移并校验健康状态）
powershell -File scripts\services.ps1 up -Mode docker

# 4. 查看状态 / 日志 / 手动查看迁移版本
powershell -File scripts\services.ps1 status
powershell -File scripts\services.ps1 logs backend -Follow
powershell -File scripts\services.ps1 migrate status -Mode mysql
```

**macOS / Linux Bash：**

```bash
cp -n .env.example .env
./scripts/services.sh build
./scripts/services.sh up --mode docker
./scripts/services.sh status
./scripts/services.sh logs backend -f
./scripts/services.sh migrate status --mode mysql
```

启动后浏览器打开 **`http://localhost:947`**：
1. **设置页**：可切换 **简体中文 / English**；完成 CUDA 联合检测；如需使用 MuScriptor，分别同意 Small/Medium/Large 仓库许可并填入 `HF_TOKEN`；在「模型权重下载管理」一键拉取所需权重（或命令行 `weights all`）。
2. **制作页**：点击主页「开始制谱」→「配置」选模型与上传音频 →「编写」调整参数并点击「开始运行」→「预览」浏览 MIDI 钢琴卷帘、MusicXML 五线谱、PDF 或导出 ZIP。
3. **管理页**：全部 / 配置中 / 排队运行中 / 已完成四组，支持拖拽排期、停止并自动接替下一条、已完成条目「导出 ZIP」及双次确认删除。

> **日常单服务快速重建**：仅修改前后端代码时，直接重建对应镜像即可，避免触发大型 Python 运行时（10 GB / 33 GB）重建：
> ```powershell
> docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml build frontend backend
> docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml up -d --no-build frontend backend
> ```

---

### 链路二：Wails v2 独立桌面应用与跨平台打包

目标：全新电脑**只需下载一个原生安装包**即可使用完整应用（嵌入式 SQLite WAL + Goose 自动迁移 + 进程内 Kratos 后端 + 受管本地 Python 子进程）。

| 平台 | 产出安装包 | 安装路径与数据目录 | 依赖补装策略（**均排除 CUDA**） |
| --- | --- | --- | --- |
| **Windows (`amd64`)** | `ScoreMakerHub-Setup-<ver>-windows-amd64.exe`（NSIS GUI） | **支持浏览自定义程序安装目录与独立 Python 依赖目录**，程序、运行时、缓存与数据全自包含（零 C 盘缓存泄漏） | 内置 `uv` + LGPL `ffmpeg` + WebView2 引导器；自动将 Python/`uv`/`ffmpeg` 添加至用户 `PATH`（卸载自动清理）；NSIS 可勾选「安装时初始化 5 个 Python 推理环境」 |
| **macOS (`arm64` / `amd64`)** | `ScoreMakerHub-<ver>-macos-<arch>.dmg` | 拖拽安装至 `/Applications/ScoreMakerHub.app`；可写数据与运行时落入 `~/Library/Application Support/ScoreMakerHub/` | 内置 `uv`（及可选 `ffmpeg`）；首次运行在设置页一键准备用户可写运行时（免 root） |
| **Linux Debian/Ubuntu (`amd64` / `arm64`)** | `score-maker-hub_<ver>_<arch>.deb`（`nfpm`） | 系统默认 `/opt/score-maker-hub/` + `.desktop`；数据与运行时落入 `~/.local/share/score-maker-hub/` | `apt` 自动补装 `webkit2gtk` / `gtk3` / `ffmpeg` / `libsndfile1` / `git` |
| **Linux Fedora/RHEL (`amd64` / `arm64`)** | `score-maker-hub-<ver>.<arch>.rpm`（`nfpm`） | 系统默认 `/opt/score-maker-hub/` + `.desktop`；数据与运行时落入 `~/.local/share/score-maker-hub/` | `dnf` 自动补装 `webkit2gtk4.1` / `gtk3` / `ffmpeg-free` / `libsndfile` / `git` |

**本地打包命令（产物输出至 `dist/installer/` 并同步至 `releases/v<ver>/`，均已被 `.gitignore` 忽略，仅用于后续发布 GitHub Release）：**

```powershell
# Windows（需本机 Go 1.25 + pnpm + NSIS）
powershell -File scripts\package\build-installer.ps1 -Version 0.2.0

# 在 Windows 上通过本地 Ubuntu 24.04 Docker 镜像离线打包 Linux .deb + .rpm
powershell -File scripts\package\build-linux-docker.ps1 -Version 0.2.0
```

```bash
# macOS（生成 .dmg） / Linux（需 nfpm，生成 .deb + .rpm）
./scripts/package/build-installer.sh --version 0.2.0
# 或在任意安装了 Docker 的主机上打包 Linux .deb + .rpm
./scripts/package/build-linux-docker.sh --version 0.2.0
```

**自动化跨平台发包 CI**：推送 `v*` 标签或手动触发 [.github/workflows/release-desktop.yml](./.github/workflows/release-desktop.yml)，自动在 `windows-latest` / `macos-latest` / `ubuntu-24.04` 跑完测试并产出全部原生安装包。

---

## 一键运维脚本速查（`scripts/services.{ps1,sh}`）

| 命令 | Windows PowerShell | macOS / Linux Bash | 说明 |
| --- | --- | --- | --- |
| `deps` | `scripts\services.ps1 deps` | `./scripts/services.sh deps` | 安装前端 `pnpm`、后端 Go 依赖并准备 `uv` |
| `cuda` | `scripts\services.ps1 cuda` | `./scripts/services.sh cuda` | 检测本机 `nvidia-smi` 与 Docker 引擎状态 |
| `build` | `scripts\services.ps1 build [-Gpu \| -CpuOnly]` | `./scripts/services.sh build [--gpu \| --cpu-only]` | 构建 5 容器镜像（默认自动探测 GPU） |
| `up` | `scripts\services.ps1 up [-Mode auto\|docker\|local] [-Gpu] [-Mock]` | `./scripts/services.sh up [--mode auto\|docker\|local] [--gpu] [--mock]` | 一键启动多容器或本地开发进程 |
| `down` | `scripts\services.ps1 down` | `./scripts/services.sh down` | 仅停止 `score-maker-hub` |
| `restart` | `scripts\services.ps1 restart [-Mode ...] [-Gpu]` | `./scripts/services.sh restart [--mode ...] [--gpu]` | 先停后起 |
| `status` | `scripts\services.ps1 status` | `./scripts/services.sh status` | 查看容器状态与前后端 HTTP 健康检查 |
| `logs` | `scripts\services.ps1 logs [service] [-Follow]` | `./scripts/services.sh logs [service] [-f]` | 查看并跟踪容器日志 |
| `weights` | `scripts\services.ps1 weights [status\|all\|<id>] [-Source ...]` | `./scripts/services.sh weights [status\|all\|<id>] [--source ...]` | 预下载/校验模型权重至 `data/models/` |
| `migrate` | `scripts\services.ps1 migrate [up\|down\|status\|version] [-Mode mysql\|sqlite]` | `./scripts/services.sh migrate [up\|down\|status\|version] [--mode mysql\|sqlite]` | 执行 `pressly/goose` v3 数据库迁移 |

---

## 致谢与开源许可

- **上游模型仓库**：[wei-zeng98/DuET](https://github.com/wei-zeng98/DuET)、[muscriptor/muscriptor](https://github.com/muscriptor/muscriptor)、[Yujia-Yan/Transkun](https://github.com/Yujia-Yan/Transkun)、[bytedance/piano_transcription](https://github.com/bytedance/piano_transcription)、[EleutherAI/aria-amt](https://github.com/EleutherAI/aria-amt)
- **排版与字体**：[sivan/heti](https://github.com/sivan/heti)（MIT）、[lxgw/LxgwWenKai](https://github.com/lxgw/LxgwWenKai)（SIL OFL-1.1）
- **完整声明**：详见 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)

本仓库源代码采用 **Apache License 2.0**（见 [LICENSE](./LICENSE)）。

> **非商业提示**：本仓库及原生安装包均不打包任何模型权重。若搭配 **MuScriptor** 或 **DuET** 的官方预训练权重使用，相关权重的许可为 **CC BY-NC 4.0（仅限非商业用途）**，且需自行遵守对应模型页的使用条款。
