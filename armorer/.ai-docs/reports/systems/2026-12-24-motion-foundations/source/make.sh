#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
step=${1:?steps: build, check, shots, sheets, contrast, signature}
out=$(realpath -m "${2:?a folder outside the working tree}")
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "${here}/../../../../.." && pwd)
kit=${root}/.ai-docs/reports/directions/2026-12-23-motion-language/source/kit
together() {
  local pids=() pid
  for name in "$@"; do
    node "${name}.mjs" "out/${name}" &
    pids+=($!)
  done
  for pid in "${pids[@]}"; do wait "${pid}"; done
}
build() {
  mkdir -p "${out}/out"
  cp -R "${kit}" "${root}/tokens" "${out}/"
  cp -R "${here}/." "${out}/"
  mkdir -p "${out}/kit/fonts"
  cp "${FONTS:?the folder of the fonts that kit/fonts.sha256 names}"/* "${out}/kit/fonts/"
  if [[ -n ${ARTWORK:-} ]]; then cp -R "${ARTWORK}" "${out}/kit/artwork"; fi
  cd "${out}"
  node proto/css.mjs tokens kit/colour.css
}
check() {
  local first=(choose choose-near dialog dialog-close fail) second=(note-evidence note-evidence-close read remove restore)
  cd "${out}"
  if [[ -d kit/artwork ]]; then
    first+=(note-brand)
    second+=(note-brand-close)
  else
    echo "without ARTWORK the page of Brand has no data: its two acts are left out" >&2
  fi
  local pids=() pid
  node kit/tool.mjs check --route F "${first[@]}" >out/check-1.txt &
  pids+=($!)
  node kit/tool.mjs check --route F "${second[@]}" >out/check-2.txt &
  pids+=($!)
  node kit/tool.mjs check --route F "${first[@]}" "${second[@]}" --reduced >out/check-reduced.txt &
  pids+=($!)
  for pid in "${pids[@]}"; do wait "${pid}"; done
  cat out/check-1.txt out/check-2.txt >out/check.txt
  node combos.mjs tokens >out/combinations.txt &
  pids=($!)
  node double.mjs >out/double.txt &
  pids+=($!)
  for pid in "${pids[@]}"; do wait "${pid}"; done
}
contrast() {
  local module=${out}/module
  mkdir -p "${module}/cmd"
  cp -R "${root}/go.mod" "${root}/go.sum" "${root}/internal" "${module}/"
  cp -R "${out}/tokens" "${module}/tokens"
  cp -R "${here}/contrast" "${module}/cmd/contrast"
  cd "${module}"
  node cmd/contrast/colour-only.mjs tokens
  go run ./cmd/contrast tokens >"${out}/out/contrast.txt"
}
case ${step} in
  build | check | contrast) "${step}" ;;
  shots)
    cd "${out}"
    together time phone
    together reach new rest
    ;;
  sheets)
    cd "${out}"
    mkdir -p out/sheets
    python3 sheets.py out out/sheets
    ;;
  signature)
    cp -R "${root}/.ai-docs/reports/directions/2026-12-23-motion-language/source/A" "${out}/"
    cd "${out}"
    [[ -d kit/artwork ]] || {
      echo "build it with ARTWORK, the folder of the artwork of the owner, which is not in the repository" >&2; exit 1
    }
    node signature.mjs >out/signature.txt
    ;;
  *)
    echo "steps: build, check, shots, sheets, contrast, signature" >&2
    exit 2
    ;;
esac
