#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

set -euo pipefail

if (($# != 2)); then
  echo "usage: FONTS=... ARTWORK=... PLAYWRIGHT=... make.sh build|acts|trials|proofs|sheets <folder>" >&2
  exit 2
fi

step=${1}
script=$(realpath "${0}")
here=$(dirname "${script}")
mkdir -p "${2}"
folder=$(realpath "${2}")
work=${here}/../../../systems/2026-12-24-motion-foundations/source/make.sh
moments=0,0.07,0.14,0.28,0.5,1
pids=()

strip() {
  local lab=${1} out=${2}
  shift 2
  cd "${folder}/${lab}"
  node kit/tool.mjs strip "${@}" >"${folder}/${out}.log"
}

run() {
  local lab=${1} file=${2}
  shift 2
  echo "${lab}, ${file}"
  cd "${folder}/${lab}"
  node "${file}" "${@}"
}

case ${step} in
  build)
    bash "${work}" build "${folder}/lab"
    cp "${here}"/*.mjs "${folder}/lab/"
    for trial in removal-seam removal-wide no-rule; do
      rm -rf "${folder:?}/${trial}"
      cp -R "${folder}/lab" "${folder}/${trial}"
      patch --quiet --strip 1 --directory "${folder}/${trial}" --input "${here}/${trial}.patch"
    done
    for trial in rest broken; do
      rm -rf "${folder:?}/${trial}"
      cp -R "${folder}/lab" "${folder}/${trial}"
      python3 "${here}/${trial}.py" "${folder}/${trial}/tokens/motion"
      cd "${folder}/${trial}"
      node proto/css.mjs tokens kit/colour.css
    done
    ;;
  acts)
    acts=(choose fail remove restore dialog note-evidence note-brand note-brand-close)
    strip lab light "${acts[@]}" "${folder}/light" --route F --at "${moments}" &
    pids+=($!)
    strip lab dark "${acts[@]}" "${folder}/dark" --route F --at "${moments}" --theme dark &
    pids+=($!)
    strip lab reduced "${acts[@]}" "${folder}/reduced" --route F --at "${moments}" --reduced &
    pids+=($!)
    for pid in "${pids[@]}"; do wait "${pid}"; done
    ;;
  trials)
    strip removal-seam seam remove "${folder}/seam" --route F --at "${moments}" &
    pids+=($!)
    strip removal-wide wide remove "${folder}/wide" --route F --at "${moments}" &
    pids+=($!)
    strip removal-wide wide-dark remove "${folder}/wide-dark" --route F --at "${moments}" --theme dark &
    pids+=($!)
    for pid in "${pids[@]}"; do wait "${pid}"; done
    run lab rest-trials.mjs "${folder}/rest-5"
    run rest rest-trials.mjs "${folder}/rest-4"
    ;;
  proofs)
    run lab literal.mjs
    run lab setting.mjs
    run lab removal-phone.mjs "${folder}/removal-phone.png"
    run lab probe.mjs
    run no-rule travel.mjs
    run broken combos.mjs tokens
    run broken literal.mjs
    run broken kit/tool.mjs check choose dialog note-evidence --route F --reduced
    ;;
  sheets)
    python3 "${here}/sheets.py" "${folder}" "${here}/.."
    cp "${folder}/removal-phone.png" "${here}/../"
    ;;
  *)
    echo "no step named ${step}" >&2
    exit 2
    ;;
esac
