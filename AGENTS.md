# AGENTS.md · AI 编程助手协作规范

本文件为在本仓库工作的 AI 编程助手（Agents）提供**可直接执行的架构边界、工程红线与验证指令**。人类贡献者请参阅 [CONTRIBUTING.md](./CONTRIBUTING.md) 与 [docs/DEVELOPMENT.md](./docs/DEVELOPMENT.md)。

---

## 1. 项目定位与双形态拓扑

**score-maker-hub（聚合扒谱工作台）**聚合 **DuET / MuScriptor / Transkun V2 / ByteDance Piano / Aria-AMT** 五大开源扒谱模型，同时支持两种运行与交付形态：

- **Docker 5 容器本地服务**（默认入口 `http://localhost:947`）：`frontend`（`:947→:80`）、`backend`（`:24000→:8000`）、`mysql`（`127.0.0.1:24306→:3306`）、`runtime-band`（`:24201→:8201`）、`runtime-piano`（`:24202→:8202`）。
- **Wails v2 原生桌面安装包**（目标平台：Windows `amd64` 自定义目录 NSIS `.exe`、macOS `arm64`/`amd64` `.dmg`、Linux Debian `.deb` 与 Fedora `.rpm`）：内嵌 `frontend/dist` + 进程内 Go Kratos（`AssetServer.Handler` `/api/*` 代理 + 启动前 `StartBackend`）+ SQLite WAL + 受管本地 Python 子进程 + 内置 `uv` / LGPL `ffmpeg` / Windows WebView2 引导器。

---

## 2. 架构分层与职责红线

| 目录 | 技术栈 | 允许职责 | 严禁行为 |
| --- | --- | --- | --- |
| `backend/` | Go 1.25 + Kratos v2 + `pressly/goose` v3 | 独占全部对外 `/api/v1/*` 路由、严格串行任务队列、门控（HF Token / CUDA）、目录浏览、流式 ZIP 导出、MySQL 8.0 & 纯 Go 零 CGO SQLite（`modernc.org/sqlite` WAL）双嵌入方言迁移 | 不得跳过 Goose 直接手写未入版本的表结构变更；不得引入 CGO 依赖破坏桌面端零 CGO 构建 |
| `runtimes/` | Python 3.11 / 3.12 + `uv` | **最小化无状态薄执行器**，仅暴露白名单 `/internal/*` 接口；支持通过 `SMH_VENVS_DIR` 解析桌面端隔离 venv；共享显存自适应与 MusicXML 4.0 制谱逻辑位于 `runtimes/common/` | **严禁**写入业务路由、任务状态机、数据库访问或对外鉴权 |
| `frontend/` | Vite 6 + Vue 3.5 + TypeScript + Naive UI + `vue-i18n` | 工作台 UI、`nord-stage` / `yamaha-montage` 双主题、`zh-CN` / `en-US` 双语；`.heti.smh-prose` **仅作用于 `zh-CN` 中文正文容器** | 新增/修改 UI 文案时不得只改单一语言文件（`zh-CN.ts` 与 `en-US.ts` 必须严格同构，由 `i18n.spec.ts` 强制校验） |
| `desktop/` | Wails v2 + Go | 原生 WebView 壳、进程内 Kratos 后端、受管 Python 子进程生命周期、原生目录选择与诊断修复桥接 | 不得复制 `backend/` 业务逻辑 |
| `installer/bootstrapper/` | `smh-setup`（纯 Go 标准库） | 检测与补装非 CUDA 系统依赖、准备用户可写隔离 Python venv、只读探测 `nvidia-smi` 选择 `cu126`/`cpu` wheel | **严禁安装 NVIDIA 驱动、CUDA Toolkit 或 cuDNN** |

---

## 3. 强制工程红线

1. **Windows 分区磁盘红线**：仅适用于**已分区的 Windows 开发机**（未分区 Windows 或 macOS / Linux 开发机不受此限）——**严禁向 `C:\` 安装任何全局依赖**。项目缓存建议统一落入仓库 `.cache/`（如 `pnpm --store-dir e:\score-maker-hub\.cache\pnpm-store`）；缺失 CLI 工具安装到非系统盘（如 `D:\Tools`）。
2. **Go 1.25 依赖版本锁定**：保持 Go 1.25 兼容依赖版本（`github.com/pressly/goose/v3@v3.26.0`、`modernc.org/sqlite@v1.40.0`、`github.com/wailsapp/wails/v2@v2.11.0`），避免触发 Go toolchain 自动下载升级。
3. **双轨规格同步（版本链 + 架构分模块）**：变更前或同一分支内必须同步更新版本链规格 `docs/specs/<major>-<minor>-<patch>.md` 与受影响的架构模块规格 `openspec/specs/<module>/spec.md`。**严禁修改已冻结的历史版本快照（如 `docs/specs/0-1-0.md`）**。
4. **运维与打包脚本双端同步**：`scripts/` 下任何 `.ps1` 改动必须在同一分支同步更新对应的 macOS/Linux `.sh`：
   - 兼容 macOS Bash 3.2 与 Linux Bash 5.x（禁止 `declare -A`、`${var,,}` 等 Bash 4+ 特性）。
   - `.gitattributes` 强制 `*.sh` 为 LF、`*.ps1` 为 CRLF；保持 `.sh` 文件 `100755` 可执行权限并通过 `bash -n`。
5. **文档与配置纯净**：所有文档、注释、脚本与配置必须完全自包含，**严禁提及已废弃的历史原型项目或硬编码本地开发者绝对路径**。
6. **开源许可与发布包边界**：源码统一 Apache-2.0；严禁将模型权重（含 CC BY-NC 4.0）或 GPL-3.0 的 MuseScore 4 打包进仓库或桌面安装包；`releases/` 与 `dist/` 必须保持 `.gitignore` 忽略，**严禁提交安装包二进制**。
7. **Docker 大镜像保护**：`runtime-band`（~10 GB）与 `runtime-piano`（~33 GB）镜像体积巨大。仅修改前后端代码时，**严禁全量重建**它们，只重建 `frontend` / `backend`。

---

## 4. Git 工作流与 TDD 纪律

- **分支模型**：始终从 `dev` 拉出短期分支（`feat/*` / `fix/*` / `docs/*` / `chore/*`），完成验证后以 `--no-ff` 合回 `dev`，删除特性分支并推送 `origin/dev`。
- **TDD（Red-Green-Refactor）**：新增逻辑与缺陷修复先写失败测试 → 最小实现转绿 → 保护下重构。
- **原子提交**：按独立可验证子单元提交，使用 Conventional Commits（`feat` / `fix` / `docs` / `style` / `test` / `refactor` / `chore`）。
- **验证先于合并**：合并回 `dev` 前必须跑完受影响模块的全量测试、文档链接校验与脚本语法检查。

---

## 5. 高频验证命令速查

```powershell
# Go 后端 / Wails 桌面端 / 安装引导器
Set-Location backend; go test -v ./...
Set-Location desktop; go test -v ./...
Set-Location installer\bootstrapper; go test -v ./...

# Vue/TS 前端（Vitest + i18n 键集校验 + 生产构建）
Set-Location frontend; pnpm test
Set-Location frontend; pnpm run build   # vue-tsc --noEmit && vite build

# Python 通用模块单测
python -m unittest discover -s runtimes/common -p "test_*.py" -v

# Shell 脚本语法检查（Git Bash / bash）
bash -n scripts/services.sh scripts/lib/*.sh scripts/package/*.sh installer/linux/*.sh installer/linux/scripts/*.sh installer/macos/scripts/postinstall

# Docker 单服务快速重建（不触碰 runtime-band / runtime-piano）
docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml build frontend backend
docker compose -p score-maker-hub -f docker-compose.yml -f docker-compose.gpu.yml up -d --no-build frontend backend
```

> 详细背景与完整安装说明见 [README.md](./README.md)、[docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md) 与 [docs/DEPLOYMENT.md](./docs/DEPLOYMENT.md)。
