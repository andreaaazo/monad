#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail

bench="${1:?the folder that holds set, fonts and armorer.css}"
python="${2:?a python with resvg-py, NumPy, SciPy, Pillow and fontTools}"
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

mkdir -p "${bench}/out" "${bench}/src/pages"
if [[ ${here} != "${bench}/src" ]]; then
  cp -R -- "${here}/." "${bench}/src/"
fi
cd -- "${bench}"
sha256sum --check --quiet src/inputs.sha256
"${python}" src/signs.py out
for page in build compare forms four signs-page middle line grow jobs; do
  node "src/${page}.mjs"
done

jobs=()
together() {
  "$@" &
  jobs+=("$!")
}
finish() {
  local job
  for job in "${jobs[@]}"; do
    wait "${job}"
  done
  jobs=()
}
measure() {
  local name="${1}"
  shift
  "${python}" "src/${name}.py" "$@" >"out/${name}.txt"
}

for batch in pictures checks pixels; do
  together node src/shoot.mjs "out/jobs-${batch}.json"
done
together measure stems fonts
together measure alike out/versions.json
together measure all18 5
finish
together measure middle
together measure grow
together measure checks
finish
