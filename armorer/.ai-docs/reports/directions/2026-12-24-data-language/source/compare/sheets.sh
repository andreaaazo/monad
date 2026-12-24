#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
cd "$(dirname "$0")" || exit 1
out=${1:-blind}
mkdir -p "${out}" parts
label() { magick "$2" -background '#6b6b75' -fill white -font ../kit/fonts/InterVariable.ttf -pointsize "${4:-36}" -gravity NorthWest -splice "0x${5:-56}" -annotate +12+6 "$1" "$3"; }
row() {
  name=$1
  size=$2; shift 2
  for r in A B C; do
    magick "raw/${r}-${name}.png" -resize "${size}" "parts/${name}-${r}-s.png"
    label "${r}" "parts/${name}-${r}-s.png" "parts/${name}-${r}.png"
  done
  magick "parts/${name}-A.png" "parts/${name}-B.png" "parts/${name}-C.png" -background '#6b6b75' -gravity North "$@"
}
row cases-light 960x +smush 24 "${out}/cases.png" &
row cases-dark 960x +smush 24 "${out}/cases-dark.png" &
row trend-light 960x +smush 24 "${out}/trend.png" &
row trend-dark 960x +smush 24 "${out}/trend-dark.png" &
row table-light 960x +smush 24 "${out}/table.png" &
row table-dark 960x +smush 24 "${out}/table-dark.png" &
wait
row cases-390 100% +smush 24 "${out}/cases-390.png" &
row cases-320 100% +smush 24 "${out}/cases-320.png" &
row trend-390 100% +smush 24 "${out}/trend-390.png" &
row table-390 100% +smush 24 "${out}/table-390.png" &
row table-320 100% +smush 24 "${out}/table-320.png" &
row a4 100% +smush 24 "${out}/a4.png" &
wait
row a4-grey 100% +smush 24 "${out}/a4-grey.png" &
row slide-1280 100% -smush 24 "${out}/slide.png" &
row cover 100% -smush 24 "${out}/cover.png" &
row cover-390 100% +smush 24 "${out}/cover-390.png" &
row readme-light 100% +smush 24 "${out}/readme.png" &
row readme-dark 100% +smush 24 "${out}/readme-dark.png" &
row stylescape 100% -smush 24 "${out}/stylescape.png" &
wait
rm -rf parts
