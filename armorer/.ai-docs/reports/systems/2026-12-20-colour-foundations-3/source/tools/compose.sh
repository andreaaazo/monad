#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "$0")/.."
for s in evidence-light evidence-dark product-light product-dark; do
  magick \( screens/grey/"${s}".png -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "pure grey, C 0 (control)" \) \( screens/line/"${s}".png -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "straight line, Void to Paper" \) \( screens/tent/"${s}".png -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "tent, peak 0.019 at L 0.40 (signed)" \) +append +repage renders/ramp-compare-"${s}".png
done
for t in light dark; do
  magick \( screens/route/evidence-"${t}".png -colorspace Gray -resize 50% -gravity north -background white -splice 0x26 -font DejaVu-Sans -pointsize 16 -annotate +0+4 "route B, lightness only" \) \( screens/tent/evidence-"${t}".png -colorspace Gray -resize 50% -gravity north -background white -splice 0x26 -font DejaVu-Sans -pointsize 16 -annotate +0+4 "revised foundations, lightness only" \) +append +repage work/lightness-"${t}".png
done
magick work/lightness-light.png work/lightness-dark.png -append renders/lightness-evidence.png
rows=()
for c in evidence product brand; do
  cells=()
  for s in light dark auto; do for sc in light dark; do
    magick work/combos/"${s}"-"${sc}"-"${c}".png -resize 25% -gravity north -background white -splice 0x24 -font DejaVu-Sans -pointsize 14 -annotate +0+4 "theme ${s}, system ${sc}, ${c}" work/combos/t-"${s}"-"${sc}"-"${c}".png
    cells+=("work/combos/t-${s}-${sc}-${c}.png")
  done; done
  magick "${cells[@]}" +append work/combos/row-"${c}".png
  rows+=("work/combos/row-${c}.png")
done
magick "${rows[@]}" -append +repage renders/combinations.png
for v in light dark; do
  r=()
  for t in none protanopia deuteranopia tritanopia achromatopsia; do
    magick \( work/cvd/inuse-"${v}"-"${t}".png -crop 440x162+72+138 +repage \) \( work/cvd/data-"${v}"-"${t}".png -crop 600x500+700+140 +repage -resize 50% \) \( work/cvd/inuse-"${v}"-"${t}".png -crop 340x200+1028+330 +repage \) +append -gravity northwest -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -fill black -annotate +4+4 "${t}" +repage work/cvd/row-"${v}"-"${t}".png
    r+=("work/cvd/row-${v}-${t}.png")
  done
  magick "${r[@]}" -append +repage renders/cvd-"${v}".png
done
