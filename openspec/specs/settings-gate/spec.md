# Spec: 设置页、门控与模型下载管理（`settings-gate`）

## Requirements

### 1. 主题设置
- 切换 `nord-stage`（浅色 · Nord Stage 4 红白灰）/ `yamaha-montage`（深色 · Yamaha Montage M8x 黑蓝白）/ `system`（跟随系统），并展示对应配色色板预览。

### 2. Hugging Face Token 配置
- 支持保存/清除 `HF_TOKEN`（后端脱敏返回，不明文暴露）及切换 `HF_ENDPOINT`（默认国内友好 `https://hf-mirror.com` / 官方）。
- 提供外部链接：前往获取 Token (`https://huggingface.co/settings/tokens`)、前往同意 MuScriptor 许可 (`https://huggingface.co/MuScriptor/muscriptor-large`)。
- **门控规则**：未配置 `HF_TOKEN` 时，`MuScriptor` 模型在制作页不可选中。

### 3. 默认输出路径
- 配置默认输出父目录（展示磁盘可写状态及 Docker 宿主机映射说明）。

### 4. 本机 CUDA 联合检测
- 主动调用后端汇总 `nvidia-smi` + Python 运行时 `torch.cuda.is_available()` 联合结果，展示 GPU 型号、显存、驱动与 PyTorch CUDA 版本。
- 提供 NVIDIA 驱动与 CUDA Toolkit 下载链接。
- **门控规则**：未通过联合校验时，刚需 GPU 的模型/规格（如 `muscriptor-large`、`aria-amt` GPU 模式）不可用并提示原因。

### 5. 模型权重下载管理（新增）
- 设置页展示全部 7 个权重条目（`muscriptor-small`、`muscriptor-medium`、`muscriptor-large`、`duet`、`transkun-v2`、`bytedance-piano`、`aria-amt-medium-double`）的本地状态（已就绪 / 缺失 / 下载中）、磁盘路径、文件大小与预计体积。
- 支持一键下载单个模型权重、下载全部可用权重、选择下载源（`hf-mirror` / 官方）、取消下载与校验完整性；若缺失 `HF_TOKEN`，MuScriptor 权重按钮锁定并引导前往配置 Token。
- 本机开发时同时提供 `scripts\services.ps1 weights all` 命令一键拉齐所有权重到 `data/models/`。
