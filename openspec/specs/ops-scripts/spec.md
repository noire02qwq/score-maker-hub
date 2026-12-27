# Spec: 一键运维脚本与文档（`ops-scripts`）

> 返回导航：[openspec/README.md](../../README.md) · 部署指南：[docs/DEPLOYMENT.md](../../../docs/DEPLOYMENT.md)

## 1. 双端同步规范（强制）

- **`scripts/` 下所有 PowerShell 脚本必须同步维护等价的 macOS / Linux Bash 脚本**，并在同一分支/提交集中一起新增或修改（反之亦然）：
  - `scripts/services.ps1` ↔ `scripts/services.sh`
  - `scripts/lib/{Common,Pnpm,Uv,Cuda,Docker,Weights}.ps1` ↔ `scripts/lib/{common,pnpm,uv,cuda,docker,weights}.sh`
  - `scripts/package/build-{desktop,installer}.ps1` ↔ `scripts/package/build-{desktop,installer}.sh`（`v0.2.0` 打包阶段新增）
- **一致性要求**：子命令名、参数语义、环境变量、退出码与核心行为双端保持一致。
- **Shell 兼容性红线**：
  - 全部 `.sh` 脚本必须兼容 **macOS 默认 Bash 3.2** 以及 **Debian / Fedora Bash 5.x**（禁用 `declare -A`、`${var,,}` 等 Bash 4+ 特性，避免 GNU 专属 `sed -i` 参数差异）。
  - 通过仓库根目录 `.gitattributes` 强制 `*.sh text eol=lf`、`*.ps1 text eol=crlf`。
  - 所有 `.sh` 保持 `100755` 可执行权限，提交前必须通过 `bash -n` 语法校验。
- **脚本纯净要求**：`Weights.ps1` / `weights.sh` 不得硬编码外部已废弃原型项目的本地目录提示。

## 2. 统一入口：`scripts/services.ps1` & `scripts/services.sh`

| 命令 | 行为 |
| --- | --- |
| `deps` | 复用本机 Go/Node/Docker；缺失 `pnpm`/`uv` 自动装入指定工具目录（Win: `D:\Tools`；macOS/Linux: `~/.local/share/score-maker-hub/tools`）；缓存定向 `.cache/`；执行前端 `pnpm install`、后端 `go mod download` |
| `cuda` | 输出本机 `nvidia-smi` 与 Docker 引擎状态 |
| `build`（`-Gpu` / `-CpuOnly` 或 `--gpu` / `--cpu-only`） | 构建 5 容器镜像（省略参数自动探测 GPU 并回退 CPU） |
| `up`（`-Mode` / `--mode`, `-Gpu` / `--gpu`, `-CpuOnly` / `--cpu-only`, `-Build` / `--build`, `-Mock` / `--mock`） | 启动多容器或本地 Mock 开发进程并轮询就绪 |
| `down` | 仅停止 `score-maker-hub` 容器与本地进程 |
| `restart` | `down` 后 `up` |
| `status` | 展示容器状态与前后端 HTTP 健康检查 |
| `logs [service]`（`-Follow` / `--follow`） | 查看容器日志 |
| `weights [model\|all\|status]`（`-Source` / `--source`） | 预下载、校验或查看 `data/models/` 权重状态 |
| `migrate [up\|down\|status\|version]`（`v0.2.0` 新增） | 调用后端 `pressly/goose` v3 迁移 CLI 管理 MySQL / SQLite 表结构版本 |

## 3. 交付文档
- 总入口：`README.md`、`THIRD_PARTY_NOTICES.md`、`LICENSE`
- 各层 README：`frontend/README.md`、`backend/README.md`、`runtimes/README.md`、`runtimes/{band,piano,common}/README.md`、`scripts/README.md`、`docs/README.md`、`openspec/README.md`
- 整体与部署文档：`docs/specs/{README,0-1-0,0-2-0}.md`（版本链规格）、`docs/{ARCHITECTURE,DEPLOYMENT,MODELS,DEVELOPMENT}.md`
- 分模块规格：`openspec/project.md`、`openspec/specs/*/spec.md`
