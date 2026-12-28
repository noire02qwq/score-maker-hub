# 贡献指南（CONTRIBUTING）

感谢关注并参与 **score-maker-hub（聚合扒谱工作台）** 的开发。本指南汇总日常协作所需的环境准备、双轨规格流程、分支策略、测试矩阵与合规红线；AI 编程助手请参阅 [AGENTS.md](./AGENTS.md)，更多本地开发细节请参阅 [docs/DEVELOPMENT.md](./docs/DEVELOPMENT.md)。

> 返回总览：[README.md](./README.md) · 系统架构：[docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md) · 文档索引：[docs/README.md](./docs/README.md)

---

## 1. 开发环境准备

| 工具 | 推荐版本 | 说明 |
| --- | --- | --- |
| **Go** | `1.25.x` | 后端（Kratos v2 + Goose）、Wails 桌面壳、`smh-setup` 引导器 |
| **Node.js / pnpm** | `Node 22` / `pnpm 10.34` | 前端 Vite + Vue 3 + TypeScript + Naive UI + `vue-i18n` |
| **Python / uv** | `Python 3.11 / 3.12` + `uv` | 推理运行时与 `runtimes/common` 单测 |
| **Docker Desktop** | 可选 | 运行 5 容器本地服务（默认入口 `http://localhost:947`） |
| **打包工具** | 可选 | Windows：`NSIS`（`makensis`）；Linux：`nfpm`；macOS：Xcode CLT（`pkgbuild`/`productbuild`） |

> **已分区 Windows 开发机磁盘红线**：在**已分区的 Windows 开发机**上，**严禁向 `C:\` 安装任何全局依赖**（未分区 Windows 或 macOS / Linux 开发机不受此限）。建议各平台统一将 `pnpm` / `uv` 缓存隔离至仓库内 `.cache/` 目录（如 `.cache/pnpm-store`、`.cache/uv`），已分区 Windows 上缺失的 CLI 工具统一安装到非系统盘（如 `D:\Tools`）。

Go 依赖请保持与 **Go 1.25** 兼容（当前锁定 `goose/v3@v3.26.0`、`modernc.org/sqlite@v1.40.0`、`wails/v2@v2.11.0`），避免触发 Go 自动下载更高版本 toolchain。

---

## 2. 双轨规格先行流程

本仓库采用**版本链 + 架构分模块**双轨规格体系，两者必须互链且与代码同步演进：

1. **版本链规格（[`docs/specs/`](./docs/specs/README.md)）**：命名格式 `<major>-<minor>-<patch>.md`（如 [0-1-0.md](./docs/specs/0-1-0.md)、[0-2-0.md](./docs/specs/0-2-0.md)），记录每个版本的基线与增量改动。
   - **已冻结的历史版本快照（如 `docs/specs/0-1-0.md`）不可修改**。
2. **架构分模块规格（[`openspec/specs/`](./openspec/README.md)）**：按功能域维护最新全量模块契约（如 `db-migrations`、`i18n`、`desktop-wails-installer`、`ops-scripts` 等）。

开发新特性或跨版本改动前，先补齐对应的版本链文档并同步更新受影响的 OpenSpec 模块，确认后再拉分支实施。若实现过程中调整了设计，须在**同一分支**内同步更新双轨规格。

---

## 3. 分支模型与提交规范

- `master`：稳定发版分支（已发布基线 **`v0.1.0`**）。
- `dev`：日常开发集成分支（当前推进 **`v0.2.0`**）。
- 短期工作分支：始终从 `dev` 拉出：
  - `feat/<topic>`：新功能
  - `fix/<issue>`：缺陷修复
  - `docs/<topic>`：规格 / 架构 / 指南文档
  - `chore/<topic>`：构建 / 脚本 / 依赖维护

### 提交规范

- 采用 **原子提交（Atomic Commits）**，避免将不相关改动混入同一提交。
- 统一使用 **Conventional Commits**：`feat(<scope>): ...`、`fix(<scope>): ...`、`docs(<scope>): ...`、`style(<scope>): ...`、`test(<scope>): ...`、`refactor(<scope>): ...`、`chore(<scope>): ...`。
- 合并回 `dev` 时使用 **`git merge --no-ff <branch>`** 保留分支上下文，合并后删除已合入的短期分支并推送 `origin/dev`。

---

## 4. TDD 与测试验证矩阵

新增逻辑与缺陷修复遵循 **Red-Green-Refactor**：先编写能复现预期行为的失败测试，再以最小实现使其通过，最后在测试保护下重构。

| 模块 | 验证命令 | 说明 |
| --- | --- | --- |
| **Go 后端** | `cd backend && go test -v ./...` | 覆盖 Goose MySQL/SQLite 迁移、SQLite CRUD 与业务服务 |
| **Wails 桌面壳** | `cd desktop && go test -v ./...` | 路径规划、诊断与子进程管理 |
| **安装引导器** | `cd installer/bootstrapper && go test -v ./...` | 依赖检测与非 CUDA 安装策略 |
| **前端单测** | `cd frontend && pnpm test` | Vitest（含 `i18n.spec.ts` 中英文键集完整性校验） |
| **前端构建** | `cd frontend && pnpm run build` | 执行 `vue-tsc --noEmit && vite build` |
| **Python 通用层** | `python -m unittest discover -s runtimes/common -p "test_*.py" -v` | 含 `SMH_VENVS_DIR` 桌面 venv 解析测试 |
| **容器 MusicXML 回归** | `docker exec score-maker-hub-runtime-band-1 python -m unittest discover -s /app/runtimes/common -p "test_midi_to_musicxml.py" -v` | 完整验证 MusicXML 4.0 与非重叠延音踏板 |
| **Shell 语法检查** | `bash -n scripts/services.sh scripts/lib/*.sh scripts/package/*.sh installer/linux/*.sh installer/linux/scripts/*.sh installer/macos/scripts/postinstall` | 校验所有 `.sh` 语法 |

> Windows PowerShell 环境下可用 `Set-Location` 与 `;` 替代 `cd ... && ...`。

---

## 5. 跨平台运维脚本双端同步规范

`scripts/` 下的运维与打包脚本必须保持 **Windows PowerShell（`*.ps1`）** 与 **macOS / Linux Bash（`*.sh`）** 功能等价、同步演进：

- 改动任意 `.ps1` 脚本时，须在同一分支同步更新对应 `.sh` 脚本（反之亦然）。
- `.sh` 脚本必须兼容 **macOS 默认 Bash 3.2** 与 **Linux Bash 5.x**：禁止使用 `declare -A`、`${var,,}` / `${var^^}`、`mapfile` 等 Bash 4+ 特性。
- 换行符由 `.gitattributes` 统一约束（`*.sh` 强制 LF、`*.ps1` 强制 CRLF），并保持 `.sh` 文件的 `100755` 可执行权限。

---

## 6. 国际化（i18n）与桌面安装包贡献要求

- **国际化（`zh-CN` / `en-US`）**：
  - 新增或修改前端可见文案时，必须同步更新 `frontend/src/i18n/locales/zh-CN.ts` 与 `frontend/src/i18n/locales/en-US.ts`，并确保 `pnpm test` 中的 `i18n.spec.ts` 通过。
  - 排版类 `.heti.smh-prose` 仅作用于 `zh-CN` 中文正文容器，切勿影响英文模式排版。
- **桌面安装包与 `smh-setup`**：
  - **Windows（NSIS）**支持自定义安装目录，内置 `uv`、LGPL `ffmpeg` 与 WebView2 Evergreen 引导器，组件页提供可选「安装时初始化 5 个 Python 推理环境」；**macOS（`.dmg`）**拖拽至 `/Applications/`，**Linux（`.deb` / `.rpm`）**使用系统默认路径 `/opt/score-maker-hub/`（支持 `scripts/package/build-linux-docker.{ps1,sh}` 本地 Docker 构建）。
  - `installer/bootstrapper`（`smh-setup`）严格排除 NVIDIA 驱动、CUDA Toolkit 与 cuDNN 自动安装，仅通过只读 `nvidia-smi` 探测决定 PyTorch wheel 版本。
  - 本地打包产物输出至 `dist/installer/` 并同步到 `releases/v<ver>/`，两个目录均已加入 `.gitignore`，仅供后续发布 GitHub Release 使用。

---

## 7. 文档纯净与许可合规

- **文档纯净**：文档、注释、脚本与配置须保持完全自包含，不要提及已废弃的历史原型项目或硬编码个人本地路径。
- **开源许可**：本仓库源码采用 **Apache License 2.0**（见 [LICENSE](./LICENSE)）。
- **权重与外部二进制红线**：
  - 严禁向 Git 仓库或原生桌面安装包提交任何模型权重（尤其 **MuScriptor** / **DuET** 的 CC BY-NC 4.0 权重）或 **MuseScore 4**（GPL-3.0）二进制。
  - 新增第三方开源依赖、字体或工具时，请同步更新 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)。

---

## 8. 提交 / 合并前自检清单

- [ ] 已从 `dev` 拉出对应分支，改动范围聚焦且采用 Conventional Commits 提交。
- [ ] 若涉及契约或版本变动，已同步更新 `docs/specs/<version>.md` 与 `openspec/specs/<module>/spec.md`（未修改 `0-1-0.md` 等冻结快照）。
- [ ] 若改动 `scripts/*.ps1`，已同步更新对应 `.sh`（LF、Bash 3.2 兼容、`bash -n` 通过）。
- [ ] 若改动前端文案，已同步更新 `zh-CN.ts` 与 `en-US.ts` 且 `i18n.spec.ts` 通过。
- [ ] 受影响模块的测试、构建与文档相对链接检查均已通过。
- [ ] 未提交 `releases/`、`dist/`、`.cache/`、模型权重或 `.env` 等被忽略文件。
