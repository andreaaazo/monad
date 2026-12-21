#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "$0")/.."
for s in evidence-light evidence-dark product-light product-dark; do
  magick \( screens/route/"${s}".png -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "route B, as chosen" \) \( screens/line-neutral/"${s}".png -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "straight line, Void to Paper" \) \( screens/tent-neutral/"${s}".png -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "tent, peak 0.019 at L 0.40" \) +append +repage renders/ramp-compare-"${s}".png
done
magick \( screens/tent-neutral/product-light.png +gravity -crop 640x420+760+80 +repage -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 16 -annotate +0+5 "neutral.99 #FDFBFE (recommended)" \) \( screens/tent-paper/product-light.png +gravity -crop 640x420+760+80 +repage -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 16 -annotate +0+5 "Paper White #FEFCFF" \) +gravity +append +repage renders/paper-white-roles.png
for v in light dark; do
  rows=()
  for t in none protanopia deuteranopia tritanopia achromatopsia; do
    magick \( work/cvd/"${v}"-"${t}".png -crop 456x148+88+148 +repage \) \( work/cvd/"${v}"-"${t}".png -crop 280x264+1080+140 +repage \) +append -gravity northwest -background white -splice 0x30 -font DejaVu-Sans -pointsize 18 -fill black -annotate +4+5 "${t}" +repage work/cvd/row-"${v}"-"${t}".png
    rows+=("work/cvd/row-${v}-${t}.png")
  done
  magick "${rows[@]}" -append +repage renders/cvd-"${v}".png
done
