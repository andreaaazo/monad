#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
r=$1
o=$1/out
t=(node kit/tool.mjs)
node kit/build.mjs "${r}"
"${t[@]}" shot "${r}/signs.html" "${o}/signs.png" --w 1440 --h 560 &
"${t[@]}" shot "${r}/product.html" "${o}/product-light.png" --w 1440 --h 900 --full &
"${t[@]}" shot "${r}/product.html" "${o}/product-dark.png" --w 1440 --h 900 --full --theme dark &
"${t[@]}" shot "${r}/product.html" "${o}/product-phone.png" --w 390 --h 844 --full &
wait
"${t[@]}" shot "${r}/evidence.html" "${o}/evidence-light.png" --w 1440 --h 900 --full &
"${t[@]}" shot "${r}/evidence.html" "${o}/evidence-dark.png" --w 1440 --h 900 --full --theme dark &
"${t[@]}" shot "${r}/evidence.html" "${o}/evidence-phone.png" --w 390 --h 844 --full &
"${t[@]}" shot "${r}/a4.html" "${o}/a4.png" --w 794 --h 1123 &
wait
"${t[@]}" shot "${r}/slide.html" "${o}/slide.png" --w 1920 --h 1080 &
"${t[@]}" shot "${r}/stylescape.html" "${o}/stylescape.png" --w 1920 --h 1080 &
"${t[@]}" pdf "${r}/a4.html" "${o}/a4.pdf" &
"${t[@]}" shot "${r}/a4-ink.html" "${o}/a4-ink.png" --w 794 --h 1123 &
wait
magick "${o}/a4.png" -colorspace Gray "${o}/a4-grey.png"
