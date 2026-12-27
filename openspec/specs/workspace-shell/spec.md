# Spec: 全局导航壳与视觉排版（`workspace-shell`）

> 返回导航：[openspec/README.md](../../README.md) · 版本链规格：[docs/specs/README.md](../../../docs/specs/README.md)

## Requirements

### 1. 可折叠侧边栏与统一页眉
- 顶级导航入口：**主页**（`/`）、**制作**（`/studio`）、**管理**（`/manage`）、**设置**（`/settings`）。
- 品牌图标为定制 Nord Lead 合成器 + 高音谱号 SVG（`frontend/public/favicon.svg`）。
- **无双重标题**：移除独立全局顶栏，各页面使用居中的 `AppPageHeader` 承载标题、Tab 与右侧快捷按钮。
- **侧边栏底部**：承载后端在线状态点与存储模式、当前主题名、明暗快捷切换按钮与**纯图标收起/展开按钮**。
- 展开宽度 `216px`、收起宽度 `64px`（仅显示图标 + Tooltip），折叠状态持久化至 `localStorage`。

### 2. 双旗舰硬件灵感主题（`nord-stage` / `yamaha-montage`）
- **`nord-stage`（浅色 · Nord Stage 4，红 / 白 / 灰）**：底色 `#D4D8E0`、卡片 `#EAECEF`、次级底 `#DCE0E8`、边框 `#BCC2CE`、正文 `#181A1F`、主色 **Nord Red** `#C8102E`、**红底白字渐变页眉**（`#B5122B → #D41936`）。
- **`yamaha-montage`（深色 · Yamaha Montage M8x，黑 / 蓝 / 白）**：底色 `#0B0D11`、卡片 `#131720`、次级底 `#1A202C`、边框 `#263042`、正文 `#F4F7FB`、主色 **Super Knob Blue** `#2998FF`、**蓝调渐变页眉**（`#0B3B75 → #1D75CC`）。
- 页眉配色统一通过 `--smh-header-*` CSS 变量驱动，切换主题实时生效。
- 支持 `system`（跟随系统）并兼容历史值 `light`/`dark`。

### 3. 字体、排版、国际化联动与全局过渡
- 主字体：**霞鹜文楷（`LXGW WenKai`）**（`@fontsource/lxgw-wenkai` 本地打包）。
- **`sivan/heti`**：`.heti.smh-prose` 仅作用于说明正文容器，不干扰 Naive UI 控件；**`v0.2.0`** 起仅在 `zh-CN` 语言下启用中文排印规则，`en-US` 降级为简洁西文排版。
- **`v0.2.0` i18n 联动**：`<NConfigProvider>` 响应式绑定 Naive UI `locale` 与 `date-locale`，切换语言同步更新 `<html lang>` 与 `document.title`。
- **Wails 桌面壳联动（`v0.2.0`）**：在 Wails 桌面环境中侧边栏底部准确展示 `sqlite` 存储模式，并自动通过原生绑定对接目录选择与打开文件管理器能力。
- 过渡动效：接入 `NLoadingBarProvider` 路由进度条与 `smh-page-fade` 切页过渡，遵守 `prefers-reduced-motion`。
