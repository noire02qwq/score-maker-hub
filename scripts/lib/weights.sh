#!/usr/bin/env bash
# 模型权重目录查看与一键预下载（全部写入 data/models/，已 .gitignore）

weight_file_size() {
  local path="$1"
  if [ ! -f "${path}" ]; then
    echo "0"
    return
  fi
  wc -c < "${path}" | tr -d '[:space:]'
}

_print_weight_status_row() {
  local id="$1"
  local sub_dir="$2"
  local est_mb="$3"
  shift 3
  local models_root="${SMH_REPO_ROOT}/data/models"
  local dir="${models_root}/${sub_dir}"
  local total_files=0
  local ok_files=0
  local total_bytes=0
  local fname
  for fname in "$@"; do
    total_files=$((total_files + 1))
    local fsize
    fsize="$(weight_file_size "${dir}/${fname}")"
    if [ "${fsize}" -gt 1024 ]; then
      ok_files=$((ok_files + 1))
      total_bytes=$((total_bytes + fsize))
    fi
  done
  local status="[MISS ]"
  if [ "${ok_files}" -eq "${total_files}" ]; then
    status="[READY]"
  fi
  local mb
  mb="$(awk "BEGIN { printf \"%.1f\", ${total_bytes} / 1048576 }")"
  printf "  %s %-26s %6s MB / ~%4s MB\n" "${status}" "${id}" "${mb}" "${est_mb}"
}

show_weights_status() {
  echo "模型权重根目录: ${SMH_REPO_ROOT}/data/models"
  _print_weight_status_row "muscriptor-small" "muscriptor/small" "400" "model.safetensors"
  _print_weight_status_row "muscriptor-medium" "muscriptor/medium" "1200" "model.safetensors"
  _print_weight_status_row "muscriptor-large" "muscriptor/large" "5500" "model.safetensors"
  _print_weight_status_row "duet" "duet" "450" "config.json" "model.safetensors"
  _print_weight_status_row "bytedance-piano" "bytedance-piano" "172" "note_F1=0.9677_pedal_F1=0.9186.pth"
  _print_weight_status_row "aria-amt-medium-double" "aria-amt" "1400" "piano-medium-double-1.0.safetensors"
  echo "  [BUILT] transkun-v2                (随包内置/可选自定义权重)"
}

_download_one_file() {
  local id="$1"
  local sub_dir="$2"
  local fname="$3"
  local url="$4"
  local req_token="$5"
  local dir="${SMH_REPO_ROOT}/data/models/${sub_dir}"
  local dst="${dir}/${fname}"
  mkdir -p "${dir}"

  local fsize
  fsize="$(weight_file_size "${dst}")"
  if [ "${fsize}" -gt 1024 ]; then
    echo "已存在跳过: ${id}/${fname}"
    return 0
  fi

  if [ "${req_token}" -eq 1 ] && [ -z "${HF_TOKEN:-}" ]; then
    echo "警告：跳过 ${id}，未在 .env 中配置 HF_TOKEN（MuScriptor 为 gated 模型）。" >&2
    return 0
  fi

  echo "下载 ${id}/${fname} <- ${url}"
  if [ "${req_token}" -eq 1 ] && [ -n "${HF_TOKEN:-}" ]; then
    curl -H "Authorization: Bearer ${HF_TOKEN}" -L --fail --retry 3 -C - -o "${dst}" "${url}"
  else
    curl -L --fail --retry 3 -C - -o "${dst}" "${url}"
  fi
}

download_weights() {
  local target="${1:-all}"
  local source="${2:-hf-mirror}"
  import_project_env

  local hf_base="https://hf-mirror.com"
  if [ "${source}" = "hf" ]; then
    hf_base="https://huggingface.co"
  fi

  case "${target}" in
    all)
      _download_one_file "muscriptor-small" "muscriptor/small" "model.safetensors" "${hf_base}/MuScriptor/muscriptor-small/resolve/main/model.safetensors" 1
      _download_one_file "muscriptor-medium" "muscriptor/medium" "model.safetensors" "${hf_base}/MuScriptor/muscriptor-medium/resolve/main/model.safetensors" 1
      _download_one_file "muscriptor-large" "muscriptor/large" "model.safetensors" "${hf_base}/MuScriptor/muscriptor-large/resolve/main/model.safetensors" 1
      _download_one_file "duet" "duet" "config.json" "${hf_base}/Wayne42/DuET/resolve/main/config.json" 0
      _download_one_file "duet" "duet" "model.safetensors" "${hf_base}/Wayne42/DuET/resolve/main/model.safetensors" 0
      _download_one_file "bytedance-piano" "bytedance-piano" "note_F1=0.9677_pedal_F1=0.9186.pth" "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1" 0
      _download_one_file "aria-amt-medium-double" "aria-amt" "piano-medium-double-1.0.safetensors" "${hf_base}/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true" 0
      ;;
    muscriptor-small)
      _download_one_file "muscriptor-small" "muscriptor/small" "model.safetensors" "${hf_base}/MuScriptor/muscriptor-small/resolve/main/model.safetensors" 1
      ;;
    muscriptor-medium)
      _download_one_file "muscriptor-medium" "muscriptor/medium" "model.safetensors" "${hf_base}/MuScriptor/muscriptor-medium/resolve/main/model.safetensors" 1
      ;;
    muscriptor-large)
      _download_one_file "muscriptor-large" "muscriptor/large" "model.safetensors" "${hf_base}/MuScriptor/muscriptor-large/resolve/main/model.safetensors" 1
      ;;
    duet)
      _download_one_file "duet" "duet" "config.json" "${hf_base}/Wayne42/DuET/resolve/main/config.json" 0
      _download_one_file "duet" "duet" "model.safetensors" "${hf_base}/Wayne42/DuET/resolve/main/model.safetensors" 0
      ;;
    bytedance-piano)
      _download_one_file "bytedance-piano" "bytedance-piano" "note_F1=0.9677_pedal_F1=0.9186.pth" "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1" 0
      ;;
    aria-amt-medium-double)
      _download_one_file "aria-amt-medium-double" "aria-amt" "piano-medium-double-1.0.safetensors" "${hf_base}/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true" 0
      ;;
    *)
      echo "错误：未知权重 ID: ${target}（可用: all, status, muscriptor-small, muscriptor-medium, muscriptor-large, duet, bytedance-piano, aria-amt-medium-double）" >&2
      return 1
      ;;
  esac
  show_weights_status
}
