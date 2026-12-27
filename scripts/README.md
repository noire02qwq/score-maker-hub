# Scripts · 一键依赖、构建、迁移、起停与打包脚本

本目录同时提供 **Windows PowerShell (`*.ps1`)** 与 **macOS / Linux Bash (`*.sh`)** 双端同步运维脚本。

> 返回总览：[项目总 README](../README.md) · 部署指南：[docs/DEPLOYMENT.md](../docs/DEPLOYMENT.md) · 规格说明：[openspec/specs/ops-scripts/spec.md](../openspec/specs/ops-scripts/spec.md)

## 双端同步规范（强制）

- 任何新增或修改 `.ps1` 的变更，必须在同一分支同步维护等价的 `.sh`（反之亦然）。
- 所有 `.sh` 兼容 **macOS 默认 Bash 3.2** 与 **Debian / Fedora Bash 5.x**，通过 `.gitattributes` 强制 `LF` 换行，保持 `100755` 可执行权限并通过 `bash -n`。

## 目录结构

```text
scripts/
├── services.ps1 / services.sh                # 统一运维入口
├── lib/
│   ├── Common.ps1 / common.sh                # 路径解析、.env 加载、.cache/ 隔离、端口与 HTTP 探活
│   ├── Pnpm.ps1 / pnpm.sh                    # pnpm 定位与用户目录安装
│   ├── Uv.ps1 / uv.sh                        # uv 定位与用户目录安装
│   ├── Cuda.ps1 / cuda.sh                    # nvidia-smi 探测与 Docker GPU 透传校验
│   ├── Docker.ps1 / docker.sh                # 固定项目名 score-maker-hub Compose 封装
│   └── Weights.ps1 / weights.sh              # 权重状态检测与一键预下载至 data/models/
└── package/
    ├── build-desktop.ps1 / build-desktop.sh      # 构建 Wails v2 桌面包与 smh-setup 引导器
    └── build-installer.ps1 / build-installer.sh  # 打包 Win NSIS / macOS .pkg / Linux .deb & .rpm
```

## 常用命令速查

| 命令 | PowerShell | macOS / Linux Bash |
| --- | --- | --- |
| 安装依赖 | `scripts\services.ps1 deps` | `./scripts/services.sh deps` |
| CUDA 探测 | `scripts\services.ps1 cuda` | `./scripts/services.sh cuda` |
| 构建镜像 | `scripts\services.ps1 build [-Gpu \| -CpuOnly]` | `./scripts/services.sh build [--gpu \| --cpu-only]` |
| 启动服务 | `scripts\services.ps1 up [-Mode ...] [-Gpu] [-Mock]` | `./scripts/services.sh up [--mode ...] [--gpu] [--mock]` |
| 停止服务 | `scripts\services.ps1 down` | `./scripts/services.sh down` |
| 查看状态 | `scripts\services.ps1 status` | `./scripts/services.sh status` |
| 查看日志 | `scripts\services.ps1 logs [service] [-Follow]` | `./scripts/services.sh logs [service] [-f]` |
| 权重管理 | `scripts\services.ps1 weights [status\|all\|<id>]` | `./scripts/services.sh weights [status\|all\|<id>]` |
| 数据库迁移 | `scripts\services.ps1 migrate [up\|down\|status\|version] [-Mode mysql\|sqlite]` | `./scripts/services.sh migrate [up\|down\|status\|version] [--mode mysql\|sqlite]` |
| 打包桌面端 | `scripts\package\build-installer.ps1 -Version 0.2.0` | `./scripts/package/build-installer.sh --version 0.2.0` |
