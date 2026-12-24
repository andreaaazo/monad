#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
o=compare/out
w=$(mktemp -d)
trap 'rm -rf "${w}"' EXIT
node compare/sheets.mjs
node kit/tool.mjs shot compare/blind.html "${o}/blind.png" --w 420 --h 200
cut() {
  i=0
  for r in A B C; do
    i=$((i + 1))
    magick "${r}/out/$1.png" -crop "$2" +repage "${w}/${i}.png"
    width=$(identify -format %w "${w}/${i}.png")
    magick -background "$4" -fill "$5" -font kit/fonts/InterVariable.ttf -pointsize 24 label:"  ${r}" -gravity west -extent "${width}x40" "${w}/l${i}.png"
    magick "${w}/l${i}.png" "${w}/${i}.png" -append "${w}/s${i}.png"
  done
  magick "${w}/s1.png" "${w}/s2.png" "${w}/s3.png" -background "$4" +append "${o}/$3.png"
}
cut product-light 648x722+52+324 side-list-light "#F3F1F4" "#15161C"
cut product-dark 648x722+52+324 side-list-dark "#121319" "#F0EDF1"
cut a4-ink 384x410+362+210 side-paper "#F3F1F4" "#15161C"
cut slide 1180x540+76+390 side-slide "#F3F1F4" "#15161C"
cut product-phone 390x1420+0+0 side-phone "#F3F1F4" "#15161C"
cut evidence-light 560x190+616+590 side-note "#F3F1F4" "#15161C"
i=0
for r in A B C; do
  i=$((i + 1))
  magick "${r}/out/product-light.png" -blur 0x4 -crop 648x722+52+324 +repage "${w}/q${i}.png"
done
magick "${w}/q1.png" "${w}/q2.png" "${w}/q3.png" +append "${o}/side-squint.png"
magick "${o}/side-slide.png" -resize 66.6667% "${o}/side-slide.png"
