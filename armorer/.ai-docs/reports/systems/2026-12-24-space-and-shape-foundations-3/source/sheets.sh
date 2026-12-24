#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
readonly WAS="$1" NOW="$2" OUT="$3"
readonly LINE='#777'
mkdir -p "${OUT}"
pair() {
  local name="$1" crop="$2" shot="$3"
  convert "${WAS}/${shot}.png" "${NOW}/${shot}.png" -crop "${crop}" +repage \
    -bordercolor "${LINE}" -border 6 -background "${LINE}" +append -strip "${OUT}/${name}.png"
}
pair menu 520x420+920+470 menu
pair menu-forced 520x420+920+470 menu-forced
pair menu-scrolled 520x520+920+400 menu-scrolled
pair dialog 1440x900+0+0 dialog
pair dialog-forced 1440x900+0+0 dialog-forced
pair cv 794x1123+0+0 cv
pair cover 1200x630+0+0 cover
convert "${WAS}/dialog-390.png" "${NOW}/dialog-390.png" "${WAS}/dialog-200.png" "${NOW}/dialog-200.png" \
  -bordercolor "${LINE}" -border 6 -background "${LINE}" +append -strip "${OUT}/dialog-phone.png"
convert "${WAS}/menu-200-390.png" "${NOW}/menu-200-390.png" "${WAS}/menu-200-320.png" "${NOW}/menu-200-320.png" \
  -bordercolor "${LINE}" -border 6 -background "${LINE}" +append -strip "${OUT}/menu-text-200.png"
convert "${WAS}/settings-390.png" "${NOW}/settings-390.png" -crop 390x900+0+0 +repage \
  -bordercolor "${LINE}" -border 6 -background "${LINE}" +append -strip "${OUT}/settings-390.png"
for shot in product menu-dark dialog-dark distances distances-390; do
  convert "${NOW}/${shot}.png" -strip "${OUT}/${shot}.png"
done
work=$(mktemp -d)
for side in was now; do
  folder="${WAS}"
  if [[ ${side} == now ]]; then folder="${NOW}"; fi
  pdftoppm -r 60 -png "${folder}/print-net.pdf" "${work}/${side}"
  convert "${work}/${side}"-*.png -bordercolor "${LINE}" -border 6 -background "${LINE}" \
    +append "${work}/${side}.png"
done
convert "${work}/was.png" "${work}/now.png" -append -strip "${OUT}/print.png"
rm -r "${work}"
