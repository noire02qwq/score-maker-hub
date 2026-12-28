# 本地开发、TDD 与提交规范

> 返回总览：[项目总 README](../README.md) · 文档索引：[docs/README.md](./README.md)

## 1. 环境红线

- **已分区 Windows 开发机严禁向 C 盘安装任何全局依赖**（未分区 Windows 或 macOS / Linux 开发机不受此限）。
- 复用本机已有工具：Go（`D:\dev\go`）、Node / `pnpm`、Docker、Conda Python。
- 仓库内缓存隔离：`.cache/pnpm-store`、`.cache/uv`、`.cache/run`。
- 若本机缺失 `pnpm` / `uv` 等全局 CLI，`scripts/services.ps1` 统一安装至 `D:\Tools`。

## 2. 双轨规格文档规范（版本链 + 架构分模块）

本仓库通过两条互链、严格同步的规格路线规范设计与开发：

1. **版本链规格（[`docs/specs/`](./specs/README.md)）**：命名格式 `<major>-<minor>-<patch>.md`（如 [0-1-0.md](./specs/0-1-0.md)、[0-2-0.md](./specs/0-2-0.md)），按版本记录基线与增量改动。
2. **架构分模块规格（[`openspec/specs/`](../openspec/README.md)）**：按功能域维护最新全量模块契约（如 `workspace-shell`、`db-migrations`、`i18n`、`desktop-wails-installer` 等）。

**执行流程**：进入新版本前先补齐对应的 `docs/specs/<version>.md` 与受影响的 `openspec/specs/<module>/spec.md`，确认后再从 `dev` 拉分支开发；实现过程中若有设计变更，必须在同一分支同步更新双轨规格。

> **运维脚本双端同步**：`scripts/` 下所有 PowerShell 脚本（`*.ps1`）须同步维护等价的 macOS/Linux Bash 脚本（`*.sh`，兼容 Bash 3.2+ 与 LF 换行），并在同一分支/提交集中一起变更。

## 3. TDD 红-绿-重构（Red-Green-Refactor）开发纪律

所有新增逻辑与 Bug 修复必须遵循 TDD 闭环：

1. **Red（红）**：先编写描述预期行为的单元测试，运行测试并确认按预期失败。
2. **Green（绿）**：编写最小必要的生产代码使测试通过，不过度设计。
3. **Refactor（重构）**：在测试全绿保护下整理命名、边界与重复逻辑，再次运行测试确认全绿。

### 常用测试命令

```powershell
# Go 后端（当前 34 条用例，含 Goose MySQL/SQLite 迁移与 SQLite 全量 CRUD）
Set-Location backend; go test -v ./...

# Wails 桌面端与安装引导器（当前 4 + 6 条用例）
Set-Location desktop; go test -v ./...
Set-Location installer\bootstrapper; go test -v ./...

# Vue/TS 前端（Vitest，当前 6 文件 / 21 条用例，含 i18n 键集完整性校验）
Set-Location frontend; pnpm test
Set-Location frontend; pnpm run build   # vue-tsc --noEmit && vite build

# Python 通用模块（含 SMH_VENVS_DIR 桌面解析单测）
python -m unittest discover -s runtimes/common -p "test_*.py" -v

# Python 容器隔离 venv 内验证全量 9 条 MusicXML 与踏板回归测试
docker exec score-maker-hub-runtime-band-1 python -m unittest discover -s /app/runtimes/common -p "test_midi_to_musicxml.py" -v
docker exec score-maker-hub-runtime-piano-1 /opt/venvs/bytedance/bin/python -m unittest discover -s /app/runtimes/common -p "test_midi_to_musicxml.py" -v

# macOS/Linux Shell 脚本语法检查（需 Git Bash / bash）
bash -n scripts/services.sh scripts/lib/*.sh scripts/package/*.sh installer/linux/*.sh installer/linux/scripts/*.sh installer/macos/scripts/postinstall
```

> **提示**：Windows 宿主机若偶发 `vue-tsc` 内存不足，可在 Docker `frontend` 容器内执行生产构建验证（`node:22-alpine` 会完整运行 `vue-tsc --noEmit && vite build`）。

## 4. 及时分批提交（Atomic Batched Commits）

- **禁止**把不相关改动攒成一个巨型 commit。
- 每完成一个独立可验证的子单元立即提交，统一使用 **Conventional Commits**：
  - `feat(<scope>): ...`（新功能）
  - `fix(<scope>): ...`（缺陷修复）
  - `docs(<scope>): ...`（规格/架构/说明文档）
  - `style(<scope>): ...`（主题/样式调整）
  - `test(<scope>): ...`（仅补充测试）
  - `refactor(<scope>): ...`（重构）
  - `chore(<scope>): ...`（构建/脚本/配置）

## 5. 本地一键开发模式（无需启动 MySQL 容器）

```powershell
# Windows PowerShell
powershell -File scripts\services.ps1 deps
powershell -File scripts\services.ps1 up -Mode local -Mock
powershell -File scripts\services.ps1 down
```

```bash
# macOS / Linux Bash
./scripts/services.sh deps
./scripts/services.sh up --mode local --mock
./scripts/services.sh down
```

## 6. Git 分支策略

- `master`：稳定发版分支（当前已发布 Pre-release **`v0.1.0`**）与规范文档基线。
- `dev`：日常开发集成分支。
- `feat/<phase>` / `fix/<issue>`：每个开发阶段从 `dev` 拉出新分支，验证通过并经用户验收后再合回 `dev`。
- **实时推送**：每次原子提交完成后立即执行 `git push` 推送至 `origin`。

## 7. Wails v2 桌面端开发与本地打包

- `backend/pkg/data` 已实现 `MySQLStore` 与纯 Go 零 CGO `SQLiteStore`（`modernc.org/sqlite` + WAL），统一由 `pressly/goose` v3 嵌入式迁移托管。
- `desktop/` 封装 Wails v2 桌面壳、进程内 Kratos 后端、受管 Python 子进程与原生绑定（`GetApiBase` / `SelectDirectory` / `OpenInFileManager` / `GetDesktopInfo` / `RunDiagnostics` / `RunRepair`）。
- 打包脚本双端同步：`scripts/package/build-{desktop,installer}.{ps1,sh}`，产物输出至 `dist/installer/`。
