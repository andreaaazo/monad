#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
python3 make.py
shot() { node ../kit/tool.mjs shot "$1.html" "out/$2.png" --w "$3" --h "$4" "${@:5}" >/dev/null; }
for n in 1 2 3; do shot "slide-${n}" "slide-${n}" 1920 1080 & done
wait
for n in 2 3; do shot "slide-${n}" "slide-${n}-dark" 1920 1080 --theme dark & done
shot cover cover 1200 630 &
shot brand brand 2048 1152 &
wait
node ../kit/tool.mjs pdf page.html out/page.pdf >/dev/null
pdftoppm -r 144 -png -singlefile out/page.pdf out/page
convert out/cover.png -resize 390x out/cover-390.png
montage out/slide-1.png out/slide-2.png out/slide-3.png -resize 1280x -geometry +0+0 -tile 3x1 out/slides-1280.png
if [[ -f stylescape.html ]]; then shot stylescape stylescape 1920 1080; fi
