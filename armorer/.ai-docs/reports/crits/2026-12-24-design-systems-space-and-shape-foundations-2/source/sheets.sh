#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
readonly WAS="$1" FIX="$2" OUT="$3"
pair() {
  local name="$1" crop="$2" shot="$3"
  convert "${WAS}/${shot}.png" "${FIX}/${shot}.png" -crop "${crop}" +repage \
    -bordercolor '#777' -border 6 +append -strip "${OUT}/${name}.png"
}
pair menu-scrolled 520x520+920+400 up60
pair menu 520x420+920+470 menu
pair menu-forced 520x420+920+470 menuF
pair dialog 1440x900+0+0 dlg1440
pair dialog-forced 1440x900+0+0 dlgF
pair dialog-phone 390x844+0+0 dlg390
pair cv-name 794x260+0+0 cv
convert \( "${WAS}/dist.png" -crop 460x380+980+480 +repage \) \
  \( "${FIX}/dist.png" -crop 460x380+980+536 +repage \) \
  -bordercolor '#777' -border 6 +append -strip "${OUT}/not-this.png"
convert "${WAS}/end390.png" "${FIX}/end390.png" "${WAS}/end320.png" "${FIX}/end320.png" \
  -bordercolor '#777' -border 6 -background '#777' +append -strip "${OUT}/menu-text-200.png"
convert "${WAS}/dist.png" -strip "${OUT}/distances-whole.png"
convert "${WAS}/dist390.png" -strip "${OUT}/distances-390-whole.png"
work=$(mktemp -d)
for side in was fix; do
  folder="${WAS}"
  if [[ ${side} == fix ]]; then folder="${FIX}"; fi
  pdftoppm -r 60 -png "${folder}/print-net.pdf" "${work}/${side}"
  convert "${work}/${side}"-*.png -bordercolor '#777' -border 6 +append "${work}/${side}.png"
done
convert "${work}/was.png" "${work}/fix.png" -append -strip "${OUT}/print.png"
rm -r "${work}"
