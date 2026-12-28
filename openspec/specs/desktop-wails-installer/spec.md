# Spec: Wails v2 桌面打包与跨平台安装器（`desktop-wails-installer`，`v0.2.0`）

> 返回导航：[openspec/README.md](../../README.md) · 版本规格：[docs/specs/0-2-0.md](../../../docs/specs/0-2-0.md) · [版本链索引](../../../docs/specs/README.md)

## 1. 目标

用户在一台**全新的电脑**上只需下载**一个安装包**，即可完成必要依赖（**不含 CUDA**）检测与自动补装，并开箱使用完整的 **Score Maker Hub** 桌面应用，无需手动安装 Docker、MySQL、Node、Go 或 Python。

- **Windows**：支持**自定义安装目录**（`<InstallDir>`），内置 `uv`、LGPL `ffmpeg`、WebView2 Evergreen 引导器与 `runtimes/`。
- **macOS / Linux**：macOS 提供原生 `.dmg`（拖拽至 `/Applications/`），Linux 提供标准 `.deb` / `.rpm`（默认安装至 `/opt/score-maker-hub/`）；用户数据与可写 Python 虚拟环境落入各自平台标准用户目录，避免运行时或修复环境时要求 root/sudo。

## 2. 桌面应用架构（`desktop/`）

- **外壳**：**Wails v2**（Go + 系统原生 WebView），内嵌 `frontend/dist`。
- **Windows 文件框焦点**：制作页 `<input type="file">` 与 `SelectDirectory` 原生对话框会禁用宿主窗口。桌面端必须在窗口禁用期间忽略 WebView `MoveFocus` 失败，禁止因此 `os.Exit`；GUI 模式将致命栈写入 `<DataRoot>/logs/desktop.log`。
- **后端**：在 `wails.Run` 之前幂等启动进程内 Go Kratos HTTP/SSE 服务，**仅绑定 `127.0.0.1:<port>`**，存储模式默认为 `sqlite`（`modernc.org/sqlite` + `pressly/goose` v3 自动迁移），并在 `AssetServer.Handler` 挂载 `/api/*` 反向代理作为同源兜底。
- **Wails 原生绑定方法**（与 `frontend/src/api/client.ts` 已对接，前端启动时通过 `await initApiBase()` 异步等待 `GetApiBase()` Promise）：
  - `GetApiBase() string`：返回进程内后端回环地址（如 `http://127.0.0.1:24000`）。
  - `SelectDirectory(defaultPath string) (string, error)`：唤起系统原生目录选择框。
  - `OpenInFileManager(path string) error`：在 Windows 资源管理器 / macOS Finder / Linux `xdg-open` 中打开目标目录。
  - `GetDesktopInfo() DesktopInfo`：返回安装目录、数据目录、OS/架构、运行时状态与版本号。
- **受管本地 Python 运行时**：
  - 桌面端按配置拉起本地 `runtime-band` 与 `runtime-piano` 两个 Python 进程（监听 `127.0.0.1`），等待 `/internal/health` 就绪。
  - 应用退出时向两个子进程发送优雅终止信号并清理进程组，确保零孤儿进程与显存完全释放。
  - `runtimes/piano/runner.py` 与 `runtimes/band/runner.py` 扩展支持环境变量 **`SMH_VENVS_DIR`**（优先解析 `<InstallDir>/runtime-env/venvs/<name>`）。

## 3. 三平台目录布局

### 3.1 Windows（支持自定义 `<InstallDir>`，全自包含）

```text
<InstallDir>/
├── bin/
│   ├── ScoreMakerHub.exe           # Wails 桌面主程序
│   └── smh-setup.exe               # 共享环境检测/补装/修复引导器
├── runtimes/                       # 薄运行时适配器与公共非推理制谱模块
├── runtime-env/
│   ├── python/                     # uv 管理的 Python 3.12 / 3.11
│   └── venvs/                      # band / piano-host / duet-transkun / bytedance / aria
├── tools/                          # 静态 ffmpeg / 便携 git 等自带工具（按需）
├── data/
│   ├── score_maker_hub.db          # SQLite WAL 主库（Goose 托管）
│   ├── uploads/                    # 上传音频
│   ├── outputs/                    # 扒谱输出（默认父目录，可在设置修改）
│   └── models/                     # 按需下载的模型权重（不随包分发）
├── config.yaml                     # 安装器生成的路径与端口配置
└── uninstall.exe                   # 卸载程序（默认询问是否保留 data/）
```

### 3.2 macOS（系统默认安装）

- **程序包**：`/Applications/ScoreMakerHub.app`（内含桌面主程序、`smh-setup`、`runtimes/`）。
- **用户可写数据与运行时**：`~/Library/Application Support/ScoreMakerHub/`
  - `runtime-env/{python,venvs}`、`tools/`（如静态 `ffmpeg`）、`data/{score_maker_hub.db,uploads,outputs,models}`、`config.yaml`。

### 3.3 Linux Debian/Ubuntu & Fedora（系统默认安装）

- **程序包**：`/opt/score-maker-hub/`（主程序、`smh-setup`、`runtimes/`），并注册 `/usr/bin/score-maker-hub` 与 `/usr/share/applications/score-maker-hub.desktop`。
- **用户可写数据与运行时**：`$XDG_DATA_HOME/score-maker-hub/`（默认 `~/.local/share/score-maker-hub/`）
  - `runtime-env/{python,venvs}`、`tools/`（可选静态回退）、`data/{score_maker_hub.db,uploads,outputs,models}`、`config.yaml`。

## 4. 共享安装引导器：`smh-setup`（`installer/bootstrapper/`）

使用 Go 编写的跨平台无外部依赖 CLI/JSON 进度引导器，供 Win / macOS / Linux 所有安装器及桌面设置页「环境诊断与修复」共同调用：
- OS / 发行版检测（含解析 Linux `/etc/os-release` 区分 `debian`/`ubuntu` 与 `fedora`/`rhel`）。
- 依赖检查与补装（支持断点续装、重试、镜像源选择：`cn` 国内镜像 / `global` 国际官方）。
- **只读 GPU 探测**：仅调用 `nvidia-smi` 检测是否已有可用的 NVIDIA 驱动，决定为 Python venv 拉取 `cu126` 还是 `cpu` 版 PyTorch wheel；**绝不修改显卡驱动或安装 CUDA**。
- 输出结构化 JSON 进度流供 GUI 安装向导与 Wails 诊断面板消费。

## 5. 多平台原生安装包矩阵

| 平台 | 架构 | 主交付物 | 安装方式与系统集成 |
| --- | --- | --- | --- |
| **Windows** | `amd64` | `ScoreMakerHub-Setup-<ver>-windows-amd64.exe`（NSIS GUI） | **支持浏览自定义程序安装目录**（`<InstallDir>`）与**独立自定义 Python/依赖目录**（`<RuntimeEnvDir>`）；`smh-setup` 强制将 `UV_PYTHON_INSTALL_DIR`、`UV_PYTHON_BIN_DIR`、`UV_CACHE_DIR`、`PIP_CACHE_DIR`、`TMP`/`TEMP` 隔离至 `<RuntimeEnvDir>` 并自动将 `<RuntimeEnvDir>/bin`、`tools/uv`、`tools/ffmpeg` 注册到用户 `PATH`（卸载自动移除） |
| **macOS** | `arm64` / `amd64` | `ScoreMakerHub-<ver>-macos-<arch>.dmg`（`hdiutil` UDZO） | 拖拽至 `/Applications/ScoreMakerHub.app`；内置 `uv`（及可选 `ffmpeg`）；数据落入 `~/Library/Application Support/ScoreMakerHub/` |
| **Linux (Debian/Ubuntu)** | `amd64` / `arm64` | `score-maker-hub_<ver>_<arch>.deb`（`nfpm`） | **系统默认安装**至 `/opt/score-maker-hub/` + `.desktop` + `/usr/bin/score-maker-hub`；内置 `uv` 与 LGPL `ffmpeg`（`amd64`）；支持 `build-linux-docker.{ps1,sh}` 本地构建 |
| **Linux (Fedora/RHEL)** | `amd64` / `arm64` | `score-maker-hub-<ver>.<arch>.rpm`（`nfpm`） | **系统默认安装**至 `/opt/score-maker-hub/` + `.desktop` + `/usr/bin/score-maker-hub`；内置 `uv` 与 LGPL `ffmpeg`（`amd64`）；支持 `build-linux-docker.{ps1,sh}` 本地构建 |

## 6. 非 CUDA 依赖检测与补装矩阵

| 依赖 | Windows | macOS | Debian / Ubuntu | Fedora / RHEL |
| --- | --- | --- | --- | --- |
| **WebView 运行时** | WebView2 Runtime（缺失则拉起 Evergreen 引导器） | 内置 WKWebView | `.deb` `Depends`：`libwebkit2gtk-4.1-0 \| libwebkit2gtk-4.0-37`, `libgtk-3-0` | `.rpm` `Requires`：`webkit2gtk4.1`, `gtk3` |
| **C++ 运行库** | VC++ Redistributable（检查 `vcruntime140.dll`） | — | — | — |
| **`ffmpeg`** | 静态版至 `<InstallDir>/tools/ffmpeg` | 静态版至 `~/Library/Application Support/ScoreMakerHub/tools/ffmpeg` 或系统 `ffmpeg` | `.deb` `Depends`：`ffmpeg`（静态回退） | `.rpm` `Requires`：`ffmpeg-free`（静态回退） |
| **`libsndfile`** | 随工具/wheel 内置 | 随工具/wheel 内置 | `.deb` `Depends`：`libsndfile1` | `.rpm` `Requires`：`libsndfile` |
| **`git`（可选）** | `DuET` / `Aria-AMT` 通过 GitHub zipball 安装，不强制依赖 | 同左 | `.deb` `Depends`：`git`（可选） | `.rpm` `Requires`：`git`（可选） |
| **Python 隔离 venv** | 内置 `uv` 安装 Py3.12 / Py3.11 并建 5 个 venv（`bytedance` 强制 `numpy<2.0`） | 同左（落入用户可写目录，免 root） | 同左（落入用户可写目录，免 root） | 同左（落入用户可写目录，免 root） |
| **CUDA / NVIDIA 驱动 / cuDNN** | **严格排除，永不安装**（仅只读探测选 wheel） | 排除（Apple Silicon 走 MPS） | **严格排除，永不安装** | **严格排除，永不安装** |
| **MuseScore 4（可选）** | GPL-3.0，不随包分发，仅检测提示 | 同左 | 同左 | 同左 |
| **模型权重** | 不随包分发，设置页按需下载 | 同左 | 同左 | 同左 |

## 7. 桌面端设置页「环境诊断与修复」

仅在 `isWailsDesktop() === true` 时显示：
- 展示 `ffmpeg`、`git`、WebView 与 5 个 Python venv 的检测状态及安装路径；
- 提供「重新检测」与「修复/补装缺失依赖」按钮（调用 `smh-setup` 支持断点续装）；
- 当用户后续自行安装 NVIDIA 驱动后，支持手动切换 PyTorch 后端（`CPU ↔ CUDA cu126`）。

## 8. 验收与测试标准

- `smh-setup` 单元测试：模拟 `os-release`（Debian 12 / Ubuntu 24.04 / Fedora 40）、路径生成、缺失依赖判定与只读 GPU 探测逻辑。
- Wails 桌面启动与退出冒烟：SQLite 自动迁移、回环 API 可达、`SelectDirectory` / `OpenInFileManager` 可用、退出后无残留 Python 子进程。
- Windows 桌面端打开音频上传文件框或目录选择框后，进程保持运行；`go-webview2` 焦点修补由 `TestFocusNilControllerDoesNotPanicOrExit` 覆盖。
- 各平台构建验证：打包脚本同时具备 `.ps1` 与 `.sh` 双端版本；Windows 安装器支持自定义非默认目录（含中文/空格路径回归）；macOS `.pkg` 默认安装至 `/Applications` 可正常启动；Debian `.deb`（`apt install`）与 Fedora `.rpm`（`dnf install`）默认安装并自动拉起依赖补装。
