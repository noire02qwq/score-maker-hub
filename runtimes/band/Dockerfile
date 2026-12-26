FROM python:3.12-slim

ARG PIP_INDEX_URL=https://pypi.tuna.tsinghua.edu.cn/simple
ARG TORCH_INDEX=https://download.pytorch.org/whl/cu128

ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    UV_LINK_MODE=copy \
    UV_CACHE_DIR=/tmp/uv-cache \
    PIP_INDEX_URL=${PIP_INDEX_URL} \
    HF_HOME=/data/hf

RUN apt-get update && apt-get install -y --no-install-recommends \
        curl \
        ffmpeg \
        libsndfile1 \
    && rm -rf /var/lib/apt/lists/* \
    && pip install --no-cache-dir uv

WORKDIR /app
COPY runtimes/common /app/runtimes/common
COPY runtimes/band /app/runtimes/band

WORKDIR /app/runtimes/band
RUN uv venv /opt/venv \
    && . /opt/venv/bin/activate \
    && uv pip install --index-url "${PIP_INDEX_URL}" "fastapi>=0.115,<1" "uvicorn[standard]>=0.34,<1" \
    && rm -rf /tmp/uv-cache

ENV PATH="/opt/venv/bin:${PATH}" \
    RUNTIME_PORT=8201 \
    TORCH_INDEX=${TORCH_INDEX}

EXPOSE 8201
CMD ["python", "runner.py"]
