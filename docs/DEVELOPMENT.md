# 本地开发、TDD 与提交规范

## 1. 环境红线

- **严禁向 C 盘安装任何全局依赖**。
- 复用本机已有工具：Go（`D:\dev\go`）、Node / pnpm、Docker、Conda Python。
- 仓库内缓存隔离：`.cache/pnpm-store`、`.cache/uv`、`.cache/run`。
- 若本机缺失 `pnpm` / `uv` 等全局 CLI，`scripts/services.ps1` 统一安装至 `D:\Tools`。

## 2. TDD 红-绿-重构（Red-Green-Refactor）开发纪律

所有新增逻辑与 Bug 修复必须遵循 TDD 闭环：

1. **Red（红）**：先编写描述预期行为的单元测试，运行测试并确认**按预期失败**。
2. **Green（绿）**：编写**最小必要**的生产代码使测试通过，不提前过度设计。
3. **Refactor（重构）**：在测试全绿保护下整理命名、边界与重复逻辑，再次运行测试确认全绿。

常用测试命令：
- **Go 后端**：`Set-Location backend; go test -v ./...`
- **Vue/TS 前端**：`Set-Location frontend; pnpm test`（Vitest）及 `pnpm build`（`vue-tsc --noEmit && vite build`）
- **Python 运行时**：`pytest` / `python -m unittest`

## 3. 及时分批提交（Atomic Batched Commits）

- **禁止**把大量不相关改动攒成一个巨型 commit。
- 每完成一个独立可验证的子单元（如：规格文档更新、单个架构文档、后端某领域单测+实现、前端某个主题/组件切片），立即做一次提交。
- 统一使用 **Conventional Commits** 格式：
  - `feat(<scope>): ...`（新功能）
  - `fix(<scope>): ...`（缺陷修复）
  - `docs(<scope>): ...`（规格/架构/说明文档）
  - `test(<scope>): ...`（仅补充测试）
  - `refactor(<scope>): ...`（重构）
  - `chore(<scope>): ...`（构建/脚本/配置）

## 4. 本地一键开发模式（无需启动 MySQL 容器）

```powershell
# 一键准备依赖
powershell -File scripts\services.ps1 deps

# 启动 Mock 本地开发模式（后端内存存储 + Vite 热更新 5175）
powershell -File scripts\services.ps1 up -Mode local -Mock

# 停止本地进程
powershell -File scripts\services.ps1 down
```

## 5. Git 分支策略

- `master`：仅保存 OpenSpec / 整体规格书与稳定发版里程碑。
- `dev`：日常开发集成分支（自 `master` 拉出）。
- `feat/<phase>` / `fix/<issue>`：每个开发阶段从 `dev` 拉出新分支，验证通过并经用户验收后再合回 `dev`。
- **实时推送**：每次原子提交完成后立即执行 `git push` 推送至 `origin`，确保远端分支实时同步。

## 6. 下期 Wails 全依赖打包演进

- `backend/pkg/data` 通过 `TaskRepo` / `SettingRepo` 抽象存储层：Docker 版使用 MySQL 8.0，下期 Wails 单机安装包切换纯 Go SQLite 驱动，业务与前端零改动。
- `frontend/src/api/client.ts` 已预留 `window.go.main.App.GetApiBase()` 注入优先级，下期无缝内嵌至 Wails WebView。
