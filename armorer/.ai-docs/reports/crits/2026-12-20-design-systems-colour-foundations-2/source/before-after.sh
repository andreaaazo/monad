#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
first="$1"
second="$2"
out="$3"
for p in inuse-light inuse-dark node-light; do
  magick \( "${first}/renders/${p}.png" -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "first round" \) \( "${second}/renders/${p}.png" -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "revision" \) +append +repage "${out}/before-after-${p}.png"
done
magick \( "${first}/screens/tent-neutral/evidence-dark.png" -colorspace Gray -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "first round, lightness only" \) \( "${second}/screens/tent/evidence-dark.png" -colorspace Gray -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "revision, lightness only" \) +append +repage "${out}/before-after-evidence-dark-lightness.png"
magick "${second}/work/roles-light-tall.png" -crop 1440x700+0+1500 +repage "${out}/roles-light-beyond-1800.png"
