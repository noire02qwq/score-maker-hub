"""MuseScore 4 独立 CLI 子进程封装（GPL-3.0 隔离边界：仅命令行调用）。"""

from __future__ import annotations

import shutil
import subprocess
from pathlib import Path


def find_musescore() -> str | None:
    for name in ("MuseScore4", "musescore4", "mscore4", "mscore"):
        exe = shutil.which(name)
        if exe:
            return exe
    for cand in (
        r"D:\Tools\MuseScore\bin\MuseScore4.exe",
        r"D:\Program Files\MuseScore 4\bin\MuseScore4.exe",
        r"C:\Program Files\MuseScore 4\bin\MuseScore4.exe",
    ):
        if Path(cand).is_file():
            return cand
    return None


def engrave_musicxml_to_pdf(musicxml_path: str, output_pdf_path: str) -> None:
    exe = find_musescore()
    if not exe:
        raise RuntimeError("未检测到 MuseScore 4 CLI，无法渲染 PDF")
    src = Path(musicxml_path)
    dst = Path(output_pdf_path)
    if not src.is_file():
        raise FileNotFoundError(f"MusicXML 不存在: {src}")
    dst.parent.mkdir(parents=True, exist_ok=True)
    res = subprocess.run([exe, "-o", str(dst), str(src)], capture_output=True, text=True, timeout=180, check=False)
    if res.returncode != 0 or not dst.is_file():
        raise RuntimeError(f"MuseScore 渲染失败: {(res.stderr or res.stdout)[:400]}")
