# Third-Party Notices and License Summary

`score-maker-hub` 本仓库源代码采用 **Apache License 2.0**（自 MIT 收窄选用，以对齐所有参考/集成代码仓库中最严格的宽松开源协议 `Apache-2.0`）。

> **重要声明（非商业权重限制）**：本仓库**不包含、不分发**任何预训练模型权重文件。运行期由用户自行下载或挂载的 **MuScriptor** 与 **DuET** 模型权重均采用 **CC BY-NC 4.0（署名-非商业性使用）** 协议。若你将本工作台与上述权重联合部署或分发，整体使用范围受 **CC BY-NC 4.0** 约束，**仅限非商业用途**。

## 1. 扒谱模型与上游仓库

| 组件 / 模型 | 上游仓库 | 代码许可 | 模型权重许可 | 备注 |
| --- | --- | --- | --- | --- |
| **DuET** | [wei-zeng98/DuET](https://github.com/wei-zeng98/DuET) | MIT | **CC BY-NC 4.0**（非商用） | 权重位于 Hugging Face `Wayne42/DuET` |
| **MuScriptor** | [muscriptor/muscriptor](https://github.com/muscriptor/muscriptor) | MIT | **CC BY-NC 4.0**（非商用，Gated） | 需先在 Hugging Face 页面同意许可并配置 `HF_TOKEN` |
| **Transkun** | [Yujia-Yan/Transkun](https://github.com/Yujia-Yan/Transkun) | MIT | 随包/公开权重（见上游说明） | 音频 → 钢琴演奏 MIDI |
| **ByteDance Piano Transcription** | [bytedance/piano_transcription](https://github.com/bytedance/piano_transcription) | **Apache-2.0** | CC BY 4.0（Zenodo 托管） | 钢琴音符 + 踏板高分辨率转录 |
| **Aria-AMT** | [EleutherAI/aria-amt](https://github.com/EleutherAI/aria-amt) | **Apache-2.0** | 见上游 `loubb/aria-midi` 许可说明 | Seq2Seq 鲁棒钢琴转录 |

## 2. 前端排版、字体、UI 与外部渲染工具

| 组件 | 上游仓库 | 许可 | 集成方式 |
| --- | --- | --- | --- |
| **sivan/heti** | [sivan/heti](https://github.com/sivan/heti) | MIT | pnpm 依赖（仅作用于 `.heti` 中文正文容器） |
| **LXGW WenKai（霞鹜文楷）** | [lxgw/LxgwWenKai](https://github.com/lxgw/LxgwWenKai) | **SIL OFL-1.1** | `@fontsource/lxgw-wenkai` 本地静态资源打包 |
| **Naive UI** | [tusen-ai/naive-ui](https://github.com/tusen-ai/naive-ui) | MIT | Vue 3 组件库 |
| **OpenSheetMusicDisplay** | [opensheetmusicdisplay/opensheetmusicdisplay](https://github.com/opensheetmusicdisplay/opensheetmusicdisplay) | BSD-3-Clause | MusicXML 矢量五线谱渲染 |
| **MuseScore 4** | [musescore/MuseScore](https://github.com/musescore/MuseScore) | **GPL-3.0** | **仅作为独立外部命令行子进程调用**，不静态/动态链接进本仓库代码，不随本仓库源码再分发 |

## 3. 后端与运行时框架

| 组件 | 上游仓库 | 许可 |
| --- | --- | --- |
| **Go Kratos v2** | [go-kratos/kratos](https://github.com/go-kratos/kratos) | MIT |
| **pressly/goose v3** | [pressly/goose](https://github.com/pressly/goose) | MIT |
| **modernc.org/sqlite** | [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | BSD-3-Clause |
| **Wails v2** | [wailsapp/wails](https://github.com/wailsapp/wails) | MIT |
| **vue-i18n** | [intlify/vue-i18n](https://github.com/intlify/vue-i18n) | MIT |
| **uv** | [astral-sh/uv](https://github.com/astral-sh/uv) | Apache-2.0 OR MIT |
| **FFmpeg（LGPL 构建）** | [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) / [FFmpeg](https://ffmpeg.org/) | LGPL-2.1+（独立外部命令行工具随桌面包内置） |
| **Microsoft Edge WebView2 Evergreen Bootstrapper** | [Microsoft](https://developer.microsoft.com/en-us/microsoft-edge/webview2/) | Microsoft Redistributable（仅 Windows 安装器按需唤起） |
| **FastAPI / Uvicorn** | [fastapi/fastapi](https://github.com/fastapi/fastapi) | MIT / BSD-3-Clause |
| **MySQL 8.0** | [mysql/mysql-server](https://github.com/mysql/mysql-server) | GPL-2.0（独立数据库容器运行） |
