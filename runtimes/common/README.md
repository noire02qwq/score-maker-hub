# runtimes/common · 共享运行时工具库

供 `runtime-band` 与 `runtime-piano` 共同挂载/拷贝的纯工具模块，不含任何业务路由或状态存储。

> 返回上级：[runtimes/README.md](../README.md) · 返回总览：[项目总 README](../../README.md)

## 模块清单

| 文件 | 测试文件 | 说明 |
| --- | --- | --- |
| `cuda_probe.py` | `test_cuda_probe.py` | 宿主机与隔离 venv 内 PyTorch CUDA 联合探测 |
| `gpu_memory.py` | `test_gpu_memory.py` | `expandable_segments:True` 默认配置、显存查询、`bfloat16`/`float16` 选型、切片/批大小自适应与缓存回收 |
| `midi_to_musicxml.py` | `test_midi_to_musicxml.py` | 嫁接自 DuET `readable` 的纯 Python 非推理 MIDI → MusicXML 4.0 转换器（支持 `piano`/`band`、调号估计、音高拼写、符杠、跨小节延音线及**真实游标对齐的非重叠延音踏板**） |
| `proc_runner.py` | `test_proc_runner.py` | 无状态子进程管理、NDJSON 流式转发、默认注入 `PYTORCH_CUDA_ALLOC_CONF` 与进程组终止 |
| `torch_compat.py` | `test_torch_compat.py` | PyTorch 2.6+/2.16+ 兼容垫片（`torch.jit.script` 透传与 `torch.load` `weights_only=False` 回退） |
| `aria_compat.py` | `test_aria_compat.py` | 为 Aria-AMT 提供基于 `ffmpeg` 的音频解码补丁（规避 `torchaudio StreamReader` 兼容问题） |
| `sitecustomize.py` | — | Python 启动钩子，按环境变量自动注入兼容垫片 |
| — | `test_desktop_venv_resolve.py` | 验证 `SMH_VENVS_DIR` 在 Windows / Unix 下的桌面隔离 venv 解析优先级 |

## 运行单元测试

```powershell
# 宿主机（无 mido 的用例自动跳过）
python -m unittest discover -s . -p "test_*.py" -v

# 容器隔离 venv 内验证全部 9 条 MusicXML 与踏板回归测试
docker exec score-maker-hub-runtime-piano-1 /opt/venvs/bytedance/bin/python -m unittest discover -s /app/runtimes/common -p "test_midi_to_musicxml.py" -v
```
