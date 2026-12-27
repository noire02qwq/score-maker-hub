# Spec: 设置页、门控、权重下载与使用说明（`settings-gate`）

> 返回导航：[openspec/README.md](../../README.md) · 整体规格：[docs/SPEC.md](../../../docs/SPEC.md)

## Requirements

### 1. 主题设置
- 切换 `nord-stage` / `yamaha-montage` / `system`，带色板预览条。

### 2. Hugging Face Token 与镜像源
- 密文保存/清除 `HF_TOKEN`（后端脱敏返回）及切换 `HF_ENDPOINT`（默认 `https://hf-mirror.com` / 官方）。
- 跨 HF 域重定向保留鉴权头，非 HF CDN 自动剥离。
- 提供外链：获取 Token、**分别同意 Small / Medium / Large 三个独立仓库许可**。
- **门控规则**：未配置 `HF_TOKEN` 时，`MuScriptor` 不可选中。

### 3. 默认输出路径
- 配置默认输出父目录，接入内置安全目录选择器（`/api/v1/fs/dirs`、`/api/v1/fs/mkdir`），展示磁盘可写状态与 Docker 宿主机挂载根。

### 4. 本机 CUDA 联合检测
- 汇总 `nvidia-smi` + 隔离 venv 内 `torch.cuda.is_available()` 联合结果，附驱动 / CUDA Toolkit / Container Toolkit 下载链接。
- 未通过联合校验时，刚需 GPU 的模型/规格（`muscriptor-large`、`aria-amt`）不可用并提示原因。

### 5. 模型权重下载管理
- 展示 7 个权重条目状态、进度（兼容 Zenodo chunked 传输估算）、路径与许可；MuScriptor 国内镜像采用 ModelScope CDN；支持单下、批量与取消。
- 小型 `.json/.txt/.yaml/.yml` 配置文件 > 0 B 即视为有效。

### 6. 详细使用说明（`#user-guide`）
- 页面底部内置详细使用说明（快速上手、五大模型对比与 MusicXML 支持、GPU 显存自适应与串行队列、数据目录与常见问题），支持路由 hash 平滑滚动定位。
