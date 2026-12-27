# Score Maker Hub · 系统架构与分层模块边界

本文档明确前端、Go Kratos 后端、数据库、Python 运行时与 Docker 卷之间的**严格职责边界**，核心原则是：**一切业务路由、调度、门控与文件管理收口在 Go 层，Python 部分只承担最小必要的模型推理执行**。

> 返回总览：[项目总 README](../README.md) · 版本链规格：[specs/README.md](./specs/README.md) · 文档索引：[docs/README.md](./README.md)

---

## 1. 系统上下文与双部署拓扑

### 1.1 Docker 5 容器拓扑

```mermaid
flowchart LR
    U[浏览器] --> FE[frontend 容器<br/>Nginx + Vue3/TS/NaiveUI<br/>:947 → :80]
    FE -->|/api & SSE 反代| BE[backend 容器<br/>Go 1.25 Kratos v2 + Goose<br/>:24000 → :8000]
    BE --> DB[(mysql 容器<br/>MySQL 8.0<br/>127.0.0.1:24306 → :3306)]
    BE -->|POST /internal/execute<br/>SSE / NDJSON| W1[runtime-band<br/>Python 3.12 + uv + shm 2G<br/>MuScriptor + MuseScore 4<br/>:24201 → :8201]
    BE -->|POST /internal/execute<br/>NDJSON| W2[runtime-piano<br/>Python 3.11 + uv + shm 2G<br/>DuET / Transkun / ByteDance / Aria-AMT<br/>:24202 → :8202]
    BE <--> VOL[(共享绑定卷 /data<br/>uploads / outputs / models)]
    W1 <--> VOL
    W2 <--> VOL
```

### 1.2 Wails v2 独立桌面拓扑

```mermaid
flowchart LR
    WV[Wails v2 原生 WebView<br/>内嵌 frontend/dist] -->|"127.0.0.1:<port> & 原生绑定"| BE[进程内 Go Kratos 后端<br/>Goose 自动迁移]
    BE --> SQ[(SQLite WAL<br/>modernc.org/sqlite<br/>data/score_maker_hub.db)]
    BE -->|"受管本地子进程"| RB[runtime-band<br/>SMH_VENVS_DIR/band]
    BE -->|"受管本地子进程"| RP[runtime-piano<br/>SMH_VENVS_DIR/piano-*]
```

---

## 2. 分层架构与模块职责

### 2.1 前端分层（`frontend/src/`）
```text
views/        页面编排层（DashboardView / StudioView / ManageView / SettingsView）
  └── components/  展示与交互组件（layout / common / model-forms / live / preview）
        ├── stores/      Pinia 状态层（theme / settings / tasks / studio）
        ├── i18n/        vue-i18n 国际化（zh-CN / en-US 语言包与键集校验）
        └── api/         HTTP / SSE 客户端（统一封装基址与 Wails 原生桌面桥接）
```
- **排版隔离边界**：`sivan/heti` 的 `.heti.smh-prose` 类仅允许应用于 `zh-CN` 下的说明段落、引导文本、报告与使用说明正文，切换 `en-US` 时自动降级为简洁西文排版，严禁包裹 Naive UI 交互控件。
- **Wails 桌面桥接**：`client.ts` 对接 `GetApiBase()`、`SelectDirectory()`、`OpenInFileManager()`、`GetDesktopInfo()`、`RunDiagnostics()`、`RunRepair()`。
- **前端禁止**：直接请求 Python 运行时端口（`24201`/`24202`）、直接读写本地路径或跳过 Go 层做门控判定。
- 详见 [frontend/README.md](../frontend/README.md)。

### 2.2 Go Kratos 后端分层（`backend/pkg/`）
```text
server/   传输层：Kratos HTTP Server、CORS、SSE 响应头与超时策略
  └── service/  接口层：全量对外 /api/v1/* 路由、参数校验、脱敏返回
        └── biz/      领域层：状态机、严格串行调度器、模型注册表、门控逻辑、权重管理、产物打包
              ├── data/     仓储层：TaskRepo / SettingRepo 接口 + MySQL / SQLite (modernc WAL) / Memory + Goose 迁移
              └── runner/   适配器层：调用 runtime-band / runtime-piano 的轻量内部 HTTP/SSE 客户端
```
- **Go 层独占职责**：
  1. 对外全部 REST/SSE 路由（含 `/api/v1/fs/dirs` 与 `/api/v1/fs/mkdir` 安全目录浏览）。
  2. 任务状态机（`draft` ↔ `queued` ↔ `running` → `completed`/`failed`）与全局严格串行队列。
  3. 排队拖拽排序持久化（`queue_order`）、停止运行中任务并拉起下一条。
  4. HF Token 脱敏存储、跨 HF 重定向鉴权保留（非 HF CDN 自动剥离）、CUDA 联合门控与模型权重下载管理。
  5. 产物文件树递归扫描、防路径穿越单文件流式读取、ZIP 流式打包下载、双次删除的物理目录清理。
  6. `DuET` 任务完成后按需 best-effort 调用 `runtime-band` 的 `POST /internal/engrave-pdf` 生成可选 `score.pdf`（未装 MuseScore 4 时静默跳过）。
  7. 通过 `github.com/pressly/goose/v3` 执行 `backend/migrations/{mysql,sqlite}` 双嵌入方言自动迁移（并提供 `cmd/migrate` CLI），同时维护 `locale` 设置与模型结构化 i18n key。
- 详见 [backend/README.md](../backend/README.md)。

### 2.3 Python 运行时层（`runtimes/`）— 最小职责红线

Python 运行时**无状态、无业务路由、无数据库连接**，仅通过 `uv` 管理隔离虚拟环境并在独立子进程中执行推理（任务完成或被停止时子进程退出，OS 自动 100% 回收 GPU 显存）。

| ✅ 允许 Python 承担（Allow-List） | ❌ 禁止 Python 承担（Deny-List） |
| --- | --- |
| `GET /internal/health` 存活检查 | 对外公开业务 API 路由（`/api/v1/*`） |
| `GET /internal/capabilities` 返回 `cuda_probe` 与可用 venv 列表 | 数据库连接、任务记录增删改查 |
| `POST /internal/execute` 启动对应 `uv` venv 子进程跑模型并流式上报进度/实时音符事件 | 全局排队、并发控制或拖拽排序 |
| `POST /internal/cancel/{task_id}` 终止当前子进程组以释放显存 | `HF_TOKEN` / 主题 / 默认输出路径等系统设置持久化 |
| `POST /internal/engrave-pdf`（仅 `runtime-band`）调用外部 MuseScore 4 CLI 将 MusicXML 转为 PDF | 产物文件树扫描、ZIP 打包、双次删除逻辑 |

### 2.4 Python 运行时为何拆分为 2 个容器
- **`runtime-band`（Python 3.12）**：运行 `muscriptor==0.4.0`（CUDA 默认 `cu126`，`shm_size: "2gb"`）并承载可选的外部 `MuseScore 4` CLI。
- **`runtime-piano`（Python 3.11，`shm_size: "2gb"`）**：同一基础镜像内通过 `uv` 隔离 3 个独立 venv：
  - `/opt/venvs/duet-transkun`（DuET + Transkun v2）
  - `/opt/venvs/bytedance`（**强约束 `numpy<2.0`** + `torchlibrosa` + `piano_transcription_inference`）
  - `/opt/venvs/aria`（`aria-amt` + `safetensors`）
- **`SMH_VENVS_DIR` 桌面 venv 发现**：`runtimes/band/runner.py` 与 `runtimes/piano/runner.py` 均优先读取环境变量 `SMH_VENVS_DIR` 解析独立桌面安装后的 Python 虚拟环境，未设置时兼容容器 `/opt/venvs/` 与本地 `.venv`。

### 2.5 共享非推理工具与制谱模块（`runtimes/common/`）
- `midi_to_musicxml.py`：嫁接自 DuET `readable` 的纯 Python 非推理可读制谱算法（`DIV=24`、`duple_split`、`type_of`、`beam`、`Speller`、`key_alters` 与小节内临时变音记号跟踪），仅依赖标准库与 `mido`。支持 `piano`/`band` 双模式及**真实谱表游标对齐的非重叠延音踏板记号**（`pedals.json` 优先，其次 MIDI `CC64`）。
- `gpu_memory.py`：统一 `PYTORCH_CUDA_ALLOC_CONF=expandable_segments:True`、显存探测、`bfloat16`/`float16` 精度选型、切片/批大小降档与显存回收。
- `cuda_probe.py`、`proc_runner.py`、`torch_compat.py`、`aria_compat.py`、`sitecustomize.py`：提供联合 CUDA 探测、进程组管理与上游框架兼容垫片。
- 详见 [runtimes/common/README.md](../runtimes/common/README.md)。

---

## 3. 存储与安全边界

- **共享数据卷**：
  - `uploads`（音频/MIDI 上传）：`backend` 读写，`runtime-*` **只读 (`:ro`)**。
  - `outputs`（扒谱产物）：`backend` 与 `runtime-*` 读写；Go 层严格校验路径前缀防止路径穿越。
  - `models`（模型权重）：统一挂载于 `/data/models`，已被 `.gitignore` 忽略。
- **MySQL 8.0**：默认仅绑定宿主机 `127.0.0.1:24306`，不暴露公网。

---

## 4. Wails v2 独立桌面与跨平台安装器架构

- **桌面应用（`desktop/`）**：Wails v2 内嵌 `frontend/dist` 与进程内 Go Kratos 后端（仅绑定 `127.0.0.1:<port>`），默认启用 `SQLiteStore`（`modernc.org/sqlite` + WAL + Goose 自动迁移），并通过 `RuntimeSupervisor` 托管本地 `runtime-band` / `runtime-piano` 子进程（退出时完整清理进程组）。
- **共享引导器（`installer/bootstrapper/`，`smh-setup`）**：纯 Go 跨平台检测/补装/修复引导器，自动识别 OS 与 Linux `/etc/os-release`（Debian/Ubuntu 与 Fedora/RHEL），严格排除 CUDA/驱动安装（仅只读探测 `nvidia-smi` 选 `cu126`/`cpu` wheel）。
- **多平台安装包**：Windows NSIS（支持自定义安装目录 `<InstallDir>`，全自包含）；macOS `.pkg`（默认 `/Applications/ScoreMakerHub.app`，数据落入 `~/Library/Application Support/ScoreMakerHub/`）；Linux `.deb` / `.rpm`（`nfpm` 构建，默认 `/opt/score-maker-hub/`，数据落入 `$XDG_DATA_HOME/score-maker-hub/`）。
