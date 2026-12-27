"""无状态子进程执行器：每次推理拉起独立 venv 子进程，结束/取消时彻底释放显存。"""

from __future__ import annotations

import json
import os
import signal
import subprocess
import threading
from typing import Iterator


class SubprocessManager:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._procs: dict[str, subprocess.Popen[str]] = {}

    def stream_ndjson(
        self,
        task_id: str,
        cmd: list[str],
        payload: dict,
        env: dict[str, str] | None = None,
    ) -> Iterator[str]:
        merged_env = os.environ.copy()
        if env:
            merged_env.update(env)
        merged_env["PYTHONUNBUFFERED"] = "1"
        merged_env.setdefault("PYTORCH_CUDA_ALLOC_CONF", "expandable_segments:True")

        popen_kwargs: dict = {
            "stdin": subprocess.PIPE,
            "stdout": subprocess.PIPE,
            "stderr": subprocess.STDOUT,
            "text": True,
            "encoding": "utf-8",
            "errors": "replace",
            "bufsize": 1,
            "env": merged_env,
        }
        if os.name == "posix":
            popen_kwargs["start_new_session"] = True

        proc = subprocess.Popen(cmd, **popen_kwargs)
        with self._lock:
            self._procs[task_id] = proc

        try:
            if proc.stdin is not None:
                proc.stdin.write(json.dumps(payload, ensure_ascii=False))
                proc.stdin.close()

            assert proc.stdout is not None
            for raw_line in proc.stdout:
                line = raw_line.strip()
                if not line:
                    continue
                if line.startswith("{") and line.endswith("}"):
                    yield line + "\n"

            code = proc.wait()
            if code != 0:
                yield json.dumps(
                    {"type": "error", "error": f"worker exited with code {code}"},
                    ensure_ascii=False,
                ) + "\n"
        finally:
            with self._lock:
                if self._procs.get(task_id) is proc:
                    del self._procs[task_id]

    def cancel(self, task_id: str) -> bool:
        with self._lock:
            proc = self._procs.get(task_id)
        if proc is None or proc.poll() is not None:
            return False
        try:
            if os.name == "posix":
                os.killpg(os.getpgid(proc.pid), signal.SIGTERM)
            else:
                proc.terminate()
            try:
                proc.wait(timeout=3)
            except subprocess.TimeoutExpired:
                if os.name == "posix":
                    os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
                else:
                    proc.kill()
        except OSError:
            return False
        return True
