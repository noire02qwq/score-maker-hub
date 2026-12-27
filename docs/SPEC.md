# Score Maker Hub · 整体规格书（SPEC v1.0）

> 本文档是面向人类阅读的**整体规格书**，与分模块的 [`openspec/specs/`](../openspec/specs/) 保持同步。每阶段里程碑（M0–M4）变更后均须同步更新本文档。

---

## 1. 产品愿景与核心模型

**Score Maker Hub** 是一个聚合 5 种开源钢琴谱与乐队多乐器谱模型的桌面级 Web 工作台，下期规划使用 **Wails v2** 进行全依赖桌面打包安装。

| 模型 | MusicXML | 仓库 / 来源 | 定位 | 鉴权与硬件门控 | 核心产物 |
| --- | --- | --- | --- | --- | --- |
| **DuET** | 自带xml | `wei-zeng98/DuET` | 钢琴音频 / 演奏 MIDI → 可读五线谱 | 公开（CC BY-NC 4.0）；推荐 CUDA | `score.musicxml`, `score.mid`, `performance.mid`, `review.json`, `notes.json`, `score.npz`, `frames.csv`, `report.json`（可选 `score.pdf`） |
| **MuScriptor** | 自带xml | `muscriptor/muscriptor` | 乐队/多乐器全曲实时扒谱（支持 `--format sheets`） | **强依赖 `HF_TOKEN`**（CC BY-NC 4.0 Gated）；`large` 自动半精度适配 8GB+ CUDA | `score.musicxml`, `transcription.mid`, `score.mid`, `notes.json`, `beat_grid.json`, `report.json`（有 MuseScore 4 时输出 `full_score.pdf` 与分谱/六线谱 PDF） |
| **Transkun** | 适配转xml | `Yujia-Yan/Transkun` | 高精度钢琴音频 → 演奏 MIDI | 公开（MIT） | `score.musicxml`, `transcription.mid`, `notes.json`, `report.json` |
| **ByteDance Piano** | 适配转xml | `bytedance/piano_transcription` | 高分辨率钢琴 + 踏板（CC64）转录 | 公开（CC BY 4.0）；独立 `numpy<2.0` venv | `score.musicxml`, `transcription.mid`, `notes.json`, `pedals.json`, `report.json` |
| **Aria-AMT** | 适配转xml | `EleutherAI/aria-amt` | Seq2Seq 鲁棒钢琴转录 | 公开；**刚需 CUDA**（`q8` 需 BF16） | `score.musicxml`, `transcription.mid`, `notes.json`, `aria.log`, `transcribe.log`, `report.json` |

---

## 2. 视觉主题与中文排版

### 2.1 双旗舰硬件灵感主题

| 主题 ID | 中文名称 | 灵感硬件 | 主色系 | 核心色板 Tokens |
| --- | --- | --- | --- | --- |
| **`nord-stage`**（默认） | Nord Stage 4（浅色） | Clavia Nord Stage 4 舞台电钢琴 | **红 / 白 / 灰** | 底色 `#F5F5F4` · 卡片 `#FFFFFF` · 次级 `#EBEBEB` · 边框 `#D8D8DC` · 正文 `#18181B` · 辅文 `#52525B` · 主色 **Nord Red** `#C8102E` · 悬停 `#A80D26` · LED 琥珀 `#D97706` |
| **`yamaha-montage`** | Yamaha Montage M8x（深色） | Yamaha Montage M8x 旗舰合成器 | **黑 / 蓝 / 白** | 底色 `#0B0D11` · 卡片 `#131720` · 次级 `#1A202C` · 边框 `#263042` · 正文 `#F4F7FB` · 辅文 `#94A3B8` · 主色 **Super Knob Blue** `#2998FF` · 悬停 `#4DAEFF` · 高亮 `#38BDF8` |

- 同时支持 `system`（跟随操作系统明暗自动映射至 `nord-stage` 或 `yamaha-montage`）。
- 兼容历史标识：`light` 自动归一化为 `nord-stage`，`dark` 自动归一化为 `yamaha-montage`。

### 2.2 字体与排版规范
- 全站主字体：**霞鹜文楷（`LXGW WenKai`）**，通过 `@fontsource/lxgw-wenkai` 本地打包，离线可用。
- 中文正文排版：**`sivan/heti`**，仅作用于 `.heti.smh-prose` 正文说明容器，严格隔离于 Naive UI 控件之外。
- 路径、端口、BPM、时间戳、命令使用等宽字体。

---

## 3. 页面与功能规格

### 3.1 全局侧边栏导航壳
- 导航项：**主页 / 制作 / 管理 / 设置**。
- 展开宽度 `220px`（图标 + 文案），收起宽度 `64px`（**仅图标** + Tooltip），状态持久化。
- 顶栏显示当前模块标题、后端在线与存储模式徽章、以及一键切换 `nord-stage` / `yamaha-montage` 按钮。

### 3.2 主页看板（`/`）
- **「开始制谱」大按钮**（视觉主焦点），点击新建草稿并跳转至制作页「配置」Tab。
- 3 张 KPI 统计卡片：**配置中**、**排队运行中**、**已完成**（点击直达管理页对应 Tab）。
- 最近内容区展示各状态最近条目（点击进入对应工作页）。
- 环境就绪状态条：CUDA 联合状态、HF Token 状态、本地模型权重就绪数、默认前端端口 `947`。

### 3.3 制作工作台（`/studio`）
上方固定 3 个 Tab：**配置 / 编写 / 预览**；**三个子页均提供「回主页」按钮**。
1. **配置**：选择 5 大模型（**DuET** 与 **MuScriptor** 置顶并标注「自带xml」，其余模型标注「适配转xml」；实时应用 Token / CUDA 门控与权重提示）；上传音频（DuET 额外支持 `.mid/.midi`），**任务名自动取文件名去后缀**；设置输出目录父路径（留空则取全局默认路径）。
2. **编写**：渲染对应模型专属参数与特色功能（如 MuScriptor 大小版切换、乐器约束、**SSE 实时音符块轨 Canvas**）；点击「开始运行」进入全局串行队列；退出页面后端仍继续后台串行运行。
   - **已落地 API（M3）**：`GET /api/v1/models/muscriptor/instruments`、`GET /api/v1/tasks/{id}/events`（SSE 实时流 + 断线重连历史回放）、`POST /internal/execute`、`POST /internal/cancel/{task_id}`、`POST /internal/engrave-pdf`。
3. **预览**：左侧为本次产物**递归文件树**；顶部提供**导出成果 ZIP** 按钮；右侧支持 MIDI 音频播放 + 同步钢琴卷帘（点击试听单音）、PDF 阅读器、OSMD 五线谱、原音频播放器、JSON/CSV 文本预览。
   - **已落地 API（M4）**：`GET /api/v1/tasks/{id}/artifacts/tree`、`GET /api/v1/tasks/{id}/artifacts/file?path=...`（支持 HTTP Range 与防路径穿越）、`GET /api/v1/tasks/{id}/artifacts/zip`（流式打包导出）。

### 3.4 任务管理（`/manage`）
顶部 4 个 Tab：**全部 / 配置中 / 排队运行中 / 已完成**（带数量角标）。
- **严格全局串行调度**：任意时刻最多 1 条 `running`（保护 8 GB 显存）。
- **排队运行中**：`running` 锁定置顶不可拖动；其余 `queued` 条目支持**拖拽调整顺序**并持久化。
- **停止任务**：停止 `queued` 退回配置中；停止 `running` 终止子进程 100% 释放显存、退回配置中并**立即自动启动下一条**。
- **删除条目（双次弹窗）**：第一次弹窗选择「仅删除记录」或「同时删除输出目录」；第二次弹窗明确展示任务名、路径与风险警示，确认后执行。
- **已落地 API（M2）**：
  - `GET /api/v1/dashboard`
  - `GET /api/v1/tasks?tab=all|draft|queue|completed`、`POST /api/v1/tasks`、`GET/PUT/DELETE /api/v1/tasks/{id}`
  - `POST /api/v1/tasks/{id}/start`、`POST /api/v1/tasks/{id}/stop`、`PUT /api/v1/queue/reorder`

### 3.5 设置页（`/settings`）
- **主题切换**：`nord-stage`（红白灰）/ `yamaha-montage`（黑蓝白）/ `system`，带色板预览条。
- **HF Token 配置**：密文保存/清除、镜像源切换（默认 `https://hf-mirror.com`）、前往获取 Token 与同意 MuScriptor 许可的外链。
- **默认输出路径**：配置并展示 Docker 宿主机映射。
- **本机 CUDA 联合检测**：汇总 `nvidia-smi` + `torch.cuda.is_available()` 结果，附驱动与 CUDA 下载链接。
- **模型权重下载管理**：展示 7 个权重条目本地状态、体积、路径与许可；支持在线下载单个/全部权重（开发时亦可通过 `scripts\services.ps1 weights all` 一键拉齐）。
- **已落地 API（M1）**：
  - `GET /api/v1/settings`、`PUT /api/v1/settings`
  - `GET /api/v1/system/capabilities`、`POST /api/v1/system/cuda/probe`
  - `GET /api/v1/models/weights`、`POST /api/v1/models/weights/{id}/download`、`POST /api/v1/models/weights/{id}/cancel`、`POST /api/v1/models/weights/download-all`

---

## 4. 系统架构、数据层与容器部署

- **5 容器编排（固定项目名 `score-maker-hub`）**：
  - `frontend`（Nginx + Vue 3 / Naive UI）：宿主机 **`947`** → `:80`
  - `backend`（Go 1.25 Kratos v2）：宿主机 `24000` → `:8000`
  - `mysql`（MySQL 8.0）：宿主机 `127.0.0.1:24306` → `:3306`
  - `runtime-band`（Python 3.12 + `uv` + MuScriptor + MuseScore 4 CLI）：宿主机 `24201` → `:8201`
  - `runtime-piano`（Python 3.11 + `uv` 多隔离 venv）：宿主机 `24202` → `:8202`
- **分层与边界**：详见 [docs/ARCHITECTURE.md](./ARCHITECTURE.md)。Python 层仅承担最小推理执行，一切路由、队列、门控与文件打包均在 Go 层完成。
- **核心数据库表**：`tasks`（含 `queue_order` 与 `model_config_json`）、`app_settings`（键值配置）。Go `pkg/data` 通过仓储接口抽象，支持未来 Wails 桌面版无缝切换 SQLite。

---

## 5. 一键脚本与工程规范

- **统一脚本**：`scripts/services.ps1` 支持 `deps` / `cuda` / `build` / `up` / `down` / `restart` / `status` / `logs` / `weights`（前端包管理统一使用 **`pnpm`**，后端 Go，Python 运行时 `uv`）。
- **磁盘红线**：全程严禁向 C 盘安装全局依赖；缓存落入 `.cache/`；缺失工具装至 `D:\Tools`。
- **大文件忽略**：模型本体（`data/models/`）、上传音频、输出产物与缓存均被 `.gitignore` 忽略。
- **开发纪律**：严格遵循 **TDD 红-绿-重构** 与 **及时分批原子提交**；Git 分支流为 `master` → `dev` → `feat/*` / `fix/*`。
- **开源许可**：源代码采用 **Apache License 2.0**（自 MIT 收窄选用）；MuScriptor 与 DuET 模型权重为 **CC BY-NC 4.0**（非商用），不随仓库分发。
