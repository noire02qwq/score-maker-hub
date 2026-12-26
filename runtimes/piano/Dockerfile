ARG DEVICE=cpu

FROM python:3.11-slim AS base-cpu
ENV DEVICE=cpu

FROM pytorch/pytorch:2.5.1-cuda12.4-cudnn9-runtime AS base-cuda
ENV DEVICE=cuda

FROM base-${DEVICE} AS final
ARG PIP_INDEX_URL=https://pypi.tuna.tsinghua.edu.cn/simple

ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    UV_LINK_MODE=copy \
    UV_CACHE_DIR=/tmp/uv-cache \
    PIP_INDEX_URL=${PIP_INDEX_URL} \
    HF_HOME=/data/hf

RUN apt-get update && apt-get install -y --no-install-recommends \
        curl \
        ffmpeg \
        gcc \
        libsndfile1 \
    && rm -rf /var/lib/apt/lists/* \
    && pip install --no-cache-dir uv

WORKDIR /app
COPY runtimes/common /app/runtimes/common
COPY runtimes/piano /app/runtimes/piano

# M0 仅构建薄执行壳 venv；M3 按需求启用各模型隔离 venv (/opt/venvs/{duet-transkun,bytedance,aria})
WORKDIR /app/runtimes/piano
RUN uv venv /opt/venv \
    && . /opt/venv/bin/activate \
    && uv pip install --index-url "${PIP_INDEX_URL}" "fastapi>=0.115,<1" "uvicorn[standard]>=0.34,<1" \
    && rm -rf /tmp/uv-cache

ENV PATH="/opt/venv/bin:${PATH}" \
    RUNTIME_PORT=8202

EXPOSE 8202
CMD ["python", "runner.py"]
