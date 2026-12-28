# Spec: 制作工作台（`studio`）

> 返回导航：[openspec/README.md](../../README.md) · 版本链规格：[docs/specs/README.md](../../../docs/specs/README.md)

## Requirements
- 统一页眉左侧为 3 个 Tab：**配置 / 编写 / 预览**；右侧固定 **新建 / 回主页** 按钮。
- Tab 切换采用方向滑动过渡（`smh-slide-left` / `smh-slide-right`），全页桌面端单屏自适应。
- **工作区加载蒙版**：切换/打开任务时立即清空旧任务并展示半透明毛玻璃蒙版（缩窄 `loading-animation.gif` + 逐字循环「正在加载工作区...」+ 旋转 `<NSpin>`），杜绝旧任务闪现与竞态。

### Tab 1 — 配置
- 5 大模型选择卡片：**DuET** 与 **MuScriptor** 固定置顶并展示绿色「`自带xml`」徽章，**Transkun**、**ByteDance Piano**、**Aria-AMT** 展示橙色「`适配转xml`」徽章（所有模型均保证输出 `score.musicxml`）。
- 实时应用 Token / CUDA 门控与权重提示；运行中任务不锁定模型卡片，点击任意可用模型即可新建下一条任务并排入串行队列。
- 音频上传区（`DuET` 额外支持 `.mid/.midi`），任务名自动取文件名去后缀。Windows 桌面端打开该文件选择框后进程必须保持运行，确认或取消选择都不得闪退。
- 输出目录父路径支持内置安全目录选择器；Docker/Web 模式禁用「打开系统资源管理器」按钮。

### Tab 2 — 编写
- 按所选模型渲染专属参数表单（全部参数附 `?` 悬停帮助提示）。
- **MuScriptor** 采用**左右双栏自适应布局**：左侧紧凑表单，右侧「执行状态」+ **单个** `ResizeObserver` 自适应实时音符块轨 Canvas。
- 提供「开始运行」按钮，加入全局严格串行队列，离开本页仍后台运行。

### Tab 3 — 预览
- 左侧：递归**产物文件树**；顶部：**导出成果 ZIP** 按钮。
- 右侧：切换文件淡入淡出过渡，全面预览 `.mid/.midi`（播放 + `ResizeObserver` 钢琴卷帘 + 单音试听）、`.pdf`、`.musicxml/.xml`（OSMD 矢量五线谱 + 内部滚动）、音频、`.json/.csv/.txt`（`flex-height`）。
