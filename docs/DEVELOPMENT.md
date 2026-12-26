# 本地开发与协作规范

## 1. 环境红线

- **严禁向 C 盘安装任何全局依赖**。
- 复用本机已有工具：Go（`D:\dev\go`）、Node/npm、Docker、Conda Python。
- 仓库内缓存隔离：`.cache/npm`、`.cache/uv`、`.cache/run`。
- 若本机缺失 `uv` 等全局 CLI，`scripts/services.ps1` 统一安装至 `D:\Tools\uv`。

## 2. 本地一键开发模式（无需启动 MySQL 容器）

```powershell
# 一键准备依赖
powershell -File scripts\services.ps1 deps

# 启动 Mock 本地开发模式（后端内存存储 + Vite 热更新 5175）
powershell -File scripts\services.ps1 up -Mode local -Mock

# 停止本地进程
powershell -File scripts\services.ps1 down
```

## 3. Git 分支策略

- `master`：仅保存 OpenSpec 规格与稳定发版里程碑。
- `dev`：日常开发集成分支（自 `master` 拉出）。
- `feat/<phase>` / `fix/<issue>`：每个开发阶段从 `dev` 拉出新分支，本地验证并通过用户验收后再合回 `dev`。

## 4. 下期 Wails 全依赖打包演进

- `backend/pkg/data` 通过 `TaskRepo` / `SettingRepo` 抽象存储层：Docker 版使用 MySQL 8.0，下期 Wails 单机安装包切换纯 Go SQLite 驱动，业务与前端零改动。
- `frontend/src/api/client.ts` 已预留 `window.go.main.App.GetApiBase()` 注入优先级，下期无缝内嵌至 Wails WebView。
