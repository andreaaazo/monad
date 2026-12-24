#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
# The three routes side by side, on the same content and at the same size.
set -euo pipefail
routes=(A B C)
bg='#808080'
for r in "${routes[@]}"; do
  montage ../"${r}"/out/slide-{1,2,3}.png -resize 1280x -geometry +0+0 -tile 3x1 "../${r}/out/slides-1280.png"
done
row() { # name, resize, border
  local files=()
  for r in "${routes[@]}"; do files+=(-label "${r}" "../${r}/out/$1.png"); done
  montage "${files[@]}" -resize "$2" -background "${bg}" -fill white -pointsize 22 -geometry +12+12 -tile "$3" "side-$1.png"
}
row cover 1200x 1x3
row cover-390 390x 3x1
row slides-1280 2400x 1x3
row slide-2 1280x 1x3
row slide-3 1280x 1x3
row slide-2-dark 900x 3x1
row slide-3-dark 900x 3x1
row page 794x 3x1
row brand 1000x 1x3
row field-wide 1000x 1x3
row field-phone 390x 3x1
row stylescape 1400x 1x3
# Words out of reach: a sheet per route, with pieces of three other brands.
ref=~/.local/share/armorer/references
for r in "${routes[@]}"; do
  o=../${r}/out
  montage "${ref}/type-deck-figma-2026-12-23.png" "${o}/cover.png" "${ref}/type-resolution-page-2026-12-23.png" \
    "${o}/brand.png" "${ref}/type-cover-cloudflare-2026-12-23.png" "${o}/slide-3.png" \
    "${o}/page.png" "${ref}/type-deck-evans-2026-12-23.png" "${ref}/modal-home-2026-12-23.png" \
    "${ref}/type-cover-vercel-workflow-2026-12-23.png" "${o}/slide-2.png" "${ref}/type-nature-page-2026-12-23.png" \
    -resize 480x420 -background "${bg}" -geometry 480x420+12+12 -tile 4x3 miff:- \
    | convert - -blur 0x5 "covered-${r}.png"
done
