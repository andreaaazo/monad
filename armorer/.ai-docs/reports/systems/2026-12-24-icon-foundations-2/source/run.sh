#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail

bench="${1:?the folder that holds set, fonts and armorer.css}"
python="${2:?a python with resvg-py, NumPy and Pillow}"
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
signed="${3:-${here}/../../2026-12-24-icon-foundations/source}"

mkdir -p "${bench}/out" "${bench}/src/pages"
cp -R -- "${signed}/." "${bench}/src/"
cp -R -- "${here}/." "${bench}/src/"
cd -- "${bench}"
sha256sum --check --quiet src/inputs.sha256
"${python}" src/signs.py out
for page in build trials pixels jobs; do
  node "src/${page}.mjs"
done

jobs=()
together() {
  "$@" &
  jobs+=("$!")
}
for batch in pictures target-product target-evidence paper checks; do
  together node src/shoot.mjs "out/jobs-${batch}.json"
done
for scale in 1 2; do
  together node src/firefox.mjs out/jobs-firefox.json "${scale}"
done
for job in "${jobs[@]}"; do
  wait "${job}"
done
"${python}" src/montage.py
"${python}" src/report.py >out/target.txt
"${python}" src/pixels.py >out/line.txt
"${python}" src/alike-report.py >out/alike.txt
