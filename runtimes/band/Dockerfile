# syntax=docker/dockerfile:1.7
FROM python:3.12-slim

ARG DEVICE=cpu
ARG PIP_INDEX_URL=https://pypi.tuna.tsinghua.edu.cn/simple
ARG TORCH_INDEX=""

ENV DEVICE=${DEVICE} \
    PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    UV_LINK_MODE=copy \
    UV_CACHE_DIR=/root/.cache/uv \
    PIP_INDEX_URL=${PIP_INDEX_URL} \
    HF_HOME=/data/hf

RUN set -eux; \
    for f in /etc/apt/sources.list /etc/apt/sources.list.d/*; do \
      [ -f "$f" ] && sed -i 's|deb.debian.org|mirrors.tuna.tsinghua.edu.cn|g; s|security.debian.org|mirrors.tuna.tsinghua.edu.cn|g' "$f" || true; \
    done; \
    apt-get update && apt-get install -y --no-install-recommends \
        curl \
        ffmpeg \
        git \
        libsndfile1 \
    && rm -rf /var/lib/apt/lists/* \
    && pip install --no-cache-dir --index-url "${PIP_INDEX_URL}" uv

WORKDIR /app/runtimes/band
RUN --mount=type=cache,target=/root/.cache/uv \
    set -eux; \
    if [ -n "${TORCH_INDEX}" ]; then \
      EFFECTIVE_TORCH_INDEX="${TORCH_INDEX}"; \
    elif [ "${DEVICE}" = "cuda" ]; then \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cu126"; \
    else \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cpu"; \
    fi; \
    uv venv /opt/venv; \
    uv pip install --python /opt/venv/bin/python \
        --index-url "${PIP_INDEX_URL}" \
        "fastapi>=0.115,<1" "uvicorn[standard]>=0.34,<1"; \
    uv pip install --python /opt/venv/bin/python \
        --index-url "${EFFECTIVE_TORCH_INDEX}" \
        --extra-index-url "${PIP_INDEX_URL}" \
        --index-strategy unsafe-best-match \
        "torch>=2.5,<3" "torchaudio>=2.5,<3"; \
    uv pip install --python /opt/venv/bin/python \
        --index-url "${PIP_INDEX_URL}" \
        --extra-index-url "${EFFECTIVE_TORCH_INDEX}" \
        --index-strategy unsafe-best-match \
        "muscriptor==0.4.0"; \
    /opt/venv/bin/python -c "import torch; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda, f'mismatch torch={torch.__version__} cuda={torch.version.cuda} want={want_cuda}'" \
      || uv pip install --python /opt/venv/bin/python --reinstall --no-deps --index-url "${EFFECTIVE_TORCH_INDEX}" "torch>=2.5,<3" "torchaudio>=2.5,<3"; \
    /opt/venv/bin/python -c "import torch, muscriptor; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda, f'torch={torch.__version__} cuda={torch.version.cuda} want={want_cuda}'; print('band OK:', torch.__version__, 'cuda=', torch.version.cuda)"

COPY runtimes/common /app/runtimes/common
COPY runtimes/band /app/runtimes/band

ENV PATH="/opt/venv/bin:${PATH}" \
    PYTHONPATH="/app/runtimes/common" \
    RUNTIME_PORT=8201 \
    TORCH_INDEX=${TORCH_INDEX}

EXPOSE 8201
CMD ["python", "runner.py"]
