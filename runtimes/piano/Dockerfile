# syntax=docker/dockerfile:1.7
FROM python:3.11-slim

ARG DEVICE=cpu
ARG PIP_INDEX_URL=https://pypi.tuna.tsinghua.edu.cn/simple
ARG TORCH_INDEX=""

ENV DEVICE=${DEVICE} \
    TORCH_INDEX=${TORCH_INDEX} \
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
        gcc \
        g++ \
        git \
        libsndfile1 \
        python3-dev \
    && rm -rf /var/lib/apt/lists/* \
    && pip install --no-cache-dir --index-url "${PIP_INDEX_URL}" uv

WORKDIR /app/runtimes/piano
# 薄执行壳 venv
RUN --mount=type=cache,target=/root/.cache/uv \
    uv venv /opt/venv \
    && uv pip install --python /opt/venv/bin/python \
        --index-url "${PIP_INDEX_URL}" \
        "fastapi>=0.115,<1" "uvicorn[standard]>=0.34,<1"

# 隔离 venv 1: DuET + Transkun V2
RUN --mount=type=cache,target=/root/.cache/uv \
    set -eux; \
    if [ -n "${TORCH_INDEX}" ]; then \
      EFFECTIVE_TORCH_INDEX="${TORCH_INDEX}"; \
    elif [ "${DEVICE}" = "cuda" ]; then \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cu126"; \
    else \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cpu"; \
    fi; \
    uv venv /opt/venvs/duet-transkun; \
    uv pip install --python /opt/venvs/duet-transkun/bin/python \
        --index-url "${EFFECTIVE_TORCH_INDEX}" \
        --extra-index-url "${PIP_INDEX_URL}" \
        --index-strategy unsafe-best-match \
        "torch>=2.5,<3" "torchaudio>=2.5,<3"; \
    uv pip install --python /opt/venvs/duet-transkun/bin/python \
        --index-url "${PIP_INDEX_URL}" \
        --extra-index-url "${EFFECTIVE_TORCH_INDEX}" \
        --index-strategy unsafe-best-match \
        "transkun==2.0.1" "mido>=1.3,<2" "safetensors>=0.4,<1" \
        "huggingface-hub>=0.25,<2" "pandas>=2,<4" "scipy>=1.11,<2" \
        "numpy>=1.26,<3" "git+https://github.com/wei-zeng98/DuET.git"; \
    /opt/venvs/duet-transkun/bin/python -c "import torch; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda" \
      || uv pip install --python /opt/venvs/duet-transkun/bin/python --reinstall --no-deps --index-url "${EFFECTIVE_TORCH_INDEX}" "torch>=2.5,<3" "torchaudio>=2.5,<3"; \
    /opt/venvs/duet-transkun/bin/python -c "import torch, transkun; from duet import DuET; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda, f'torch={torch.__version__} cuda={torch.version.cuda} want={want_cuda}'; print('duet-transkun OK:', torch.__version__, 'cuda=', torch.version.cuda)"

# 隔离 venv 2: ByteDance Piano（必须 numpy<2.0）
RUN --mount=type=cache,target=/root/.cache/uv \
    set -eux; \
    if [ -n "${TORCH_INDEX}" ]; then \
      EFFECTIVE_TORCH_INDEX="${TORCH_INDEX}"; \
    elif [ "${DEVICE}" = "cuda" ]; then \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cu126"; \
    else \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cpu"; \
    fi; \
    uv venv /opt/venvs/bytedance; \
    uv pip install --python /opt/venvs/bytedance/bin/python \
        --index-url "${EFFECTIVE_TORCH_INDEX}" \
        --extra-index-url "${PIP_INDEX_URL}" \
        --index-strategy unsafe-best-match \
        "numpy<2.0" "torch>=2.5,<3"; \
    uv pip install --python /opt/venvs/bytedance/bin/python \
        --index-url "${PIP_INDEX_URL}" \
        --extra-index-url "${EFFECTIVE_TORCH_INDEX}" \
        --index-strategy unsafe-best-match \
        "numpy<2.0" "librosa>=0.10,<0.11" "torchlibrosa>=0.1.0" \
        "piano-transcription-inference>=0.0.6" "mido>=1.3,<2" "soundfile>=0.12"; \
    /opt/venvs/bytedance/bin/python -c "import torch; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda" \
      || uv pip install --python /opt/venvs/bytedance/bin/python --reinstall --no-deps --index-url "${EFFECTIVE_TORCH_INDEX}" "torch>=2.5,<3"; \
    /opt/venvs/bytedance/bin/python -c "import numpy, torch, piano_transcription_inference; assert int(numpy.__version__.split('.')[0]) < 2, f'numpy={numpy.__version__}'; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda, f'torch={torch.__version__} cuda={torch.version.cuda} want={want_cuda}'; print('bytedance OK:', torch.__version__, 'cuda=', torch.version.cuda, 'numpy=', numpy.__version__)"

# 隔离 venv 3: Aria-AMT（EleutherAI）
RUN --mount=type=cache,target=/root/.cache/uv \
    set -eux; \
    if [ -n "${TORCH_INDEX}" ]; then \
      EFFECTIVE_TORCH_INDEX="${TORCH_INDEX}"; \
    elif [ "${DEVICE}" = "cuda" ]; then \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cu126"; \
    else \
      EFFECTIVE_TORCH_INDEX="https://download.pytorch.org/whl/cpu"; \
    fi; \
    uv venv /opt/venvs/aria; \
    uv pip install --python /opt/venvs/aria/bin/python \
        --index-url "${EFFECTIVE_TORCH_INDEX}" \
        --extra-index-url "${PIP_INDEX_URL}" \
        --index-strategy unsafe-best-match \
        "torch>=2.5,<3" "torchaudio>=2.5,<3"; \
    uv pip install --python /opt/venvs/aria/bin/python \
        --index-url "${PIP_INDEX_URL}" \
        --extra-index-url "${EFFECTIVE_TORCH_INDEX}" \
        --index-strategy unsafe-best-match \
        "safetensors>=0.4,<1" "mido>=1.3,<2" "numpy>=1.26,<3" \
        "git+https://github.com/EleutherAI/aria-amt.git"; \
    /opt/venvs/aria/bin/python -c "import torch; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda" \
      || uv pip install --python /opt/venvs/aria/bin/python --reinstall --no-deps --index-url "${EFFECTIVE_TORCH_INDEX}" "torch>=2.5,<3" "torchaudio>=2.5,<3"; \
    /opt/venvs/aria/bin/python -c "import torch; want_cuda='${DEVICE}'=='cuda'; assert (torch.version.cuda is not None)==want_cuda, f'torch={torch.__version__} cuda={torch.version.cuda} want={want_cuda}'; print('aria OK:', torch.__version__, 'cuda=', torch.version.cuda)"; \
    /opt/venvs/aria/bin/aria-amt --help >/dev/null

COPY runtimes/common /app/runtimes/common
COPY runtimes/piano /app/runtimes/piano

ENV PATH="/opt/venv/bin:${PATH}" \
    PYTHONPATH="/app/runtimes/common" \
    RUNTIME_PORT=8202

EXPOSE 8202
CMD ["python", "runner.py"]
