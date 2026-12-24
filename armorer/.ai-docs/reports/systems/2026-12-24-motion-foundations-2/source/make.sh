#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

set -euo pipefail

if (($# != 2)); then
  echo "usage: FONTS=... ARTWORK=... PLAYWRIGHT=... make.sh build|checks|faults|shots|sheets|contrast <folder>" >&2
  exit 2
fi

step=${1}
script=$(realpath "${0}")
here=$(dirname "${script}")
mkdir -p "${2}"
folder=$(realpath "${2}")
first=${here}/../../2026-12-24-motion-foundations/source
root=$(realpath "${here}/../../../../..")
pids=()

finish() {
  local pid
  for pid in "${pids[@]}"; do wait "${pid}"; done
  pids=()
}

check() {
  local name
  for name in "${@}"; do node "${name}.mjs" "out/${name}" >"out/${name}.txt"; done
}

case ${step} in
  build)
    bash "${first}/make.sh" build "${folder}"
    cp -R "${here}/." "${folder}/"
    cd "${folder}"
    node proto/css.mjs tokens kit/colour.css
    ;;
  checks)
    cd "${folder}"
    check still follow &
    pids+=($!)
    check table place &
    pids+=($!)
    check measure air &
    pids+=($!)
    finish
    tail -qn 1 out/still.txt out/follow.txt out/table.txt out/place.txt out/measure.txt out/air.txt
    node kit/tool.mjs check --route F choose choose-near dialog dialog-close fail read remove restore \
      note-evidence note-evidence-close note-brand note-brand-close >out/kit.txt &
    pids+=($!)
    node double.mjs >out/double.txt &
    pids+=($!)
    finish
    ;;
  faults)
    cd "${folder}"
    python3 faults.py . copies >out/faults.txt
    cat out/faults.txt
    ;;
  shots)
    cd "${folder}"
    for part in acts phone rest; do
      node shots.mjs "${part}" out/shots &
      pids+=($!)
    done
    finish
    node shots.mjs forced out/shots
    ;;
  sheets)
    cd "${folder}"
    mkdir -p out/sheets
    python3 sheets.py out/shots out/sheets
    ;;
  contrast)
    module=${folder}/module
    rm -rf "${module}"
    mkdir -p "${module}"
    cp -R "${root}/go.mod" "${root}/go.sum" "${root}/internal" "${root}/tokens" "${root}/cmd" "${root}/CHANGELOG.md" "${module}/"
    cd "${module}"
    patch --quiet --strip 1 --input "${here}/increment-1.patch"
    go test ./tokens ./internal/... >"${folder}/out/increment-1.txt"
    cat "${folder}/out/increment-1.txt"
    ;;
  *)
    echo "no step named ${step}" >&2
    exit 2
    ;;
esac
