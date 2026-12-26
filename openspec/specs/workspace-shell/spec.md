# Spec: 全局导航壳与视觉排版（`workspace-shell`）

## Requirements

### 1. 可折叠侧边栏
- 包含 4 个顶级导航入口：**主页**（`/`）、**制作**（`/studio`）、**管理**（`/manage`）、**设置**（`/settings`）。
- 提供显式展开/收起按钮：
  - 展开宽度 `220px`：显示图标 + 中文文案。
  - 收起宽度 `64px`：**仅展示图标**，悬停显示 Tooltip。
- 折叠状态持久化至 `localStorage`。

### 2. 明暗双主题（Editorial Music Studio）
- 支持 **浅色（宣纸手稿）** / **深色（深夜录音棚）** / **跟随系统**。
  - 浅色主色：底色 `#FAF8F4`、卡片 `#FFFFFF`、边框 `#E6E0D6`、正文 `#1F1D1A`、靛青 `#2C5E8A`、琥珀 `#C58B2A`。
  - 深色主色：底色 `#141518`、卡片 `#1C1E23`、边框 `#2C3038`、正文 `#EAE6DF`、晴蓝 `#5B9BD5`、暖金 `#E6B34B`。
- 主题即时驱动 Naive UI `NConfigProvider` 与 CSS 自定义属性，并持久化。

### 3. 字体与中文排版（`LXGW WenKai` + `sivan/heti`）
- 全站主字体采用 **霞鹜文楷（`LXGW WenKai`）**，通过 `@fontsource/lxgw-wenkai` 本地打包，保证离线可用。
- 代码、路径、时间戳、BPM、端口等使用等宽字体。
- 引入 `sivan/heti`，将 `.heti` 类**仅作用域化**应用于中文说明段落、模型介绍、引导提示、报告预览与弹窗说明文本，避免破坏 Naive UI 控件对齐。

## Scenarios
- `WHEN` 用户点击侧边栏收起按钮 `THEN` 侧边栏平滑收缩至 64px 仅显示图标，主内容区自适应扩宽，刷新后保持收起。
- `WHEN` 用户切换明暗主题 `THEN` 界面配色、Naive UI 组件与 `.heti` 正文颜色同步更新无闪烁。
