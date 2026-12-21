#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
screens="$1"
out="$2"
for t in light dark; do
  magick \( "${screens}/route/evidence-${t}.png" -colorspace Gray -resize 50% -gravity north -background white -splice 0x26 -font DejaVu-Sans -pointsize 16 -annotate +0+4 "route B, lightness only" \) \( "${screens}/tent-neutral/evidence-${t}.png" -colorspace Gray -resize 50% -gravity north -background white -splice 0x26 -font DejaVu-Sans -pointsize 16 -annotate +0+4 "foundations, lightness only" \) +append +repage "${out}/lightness-evidence-${t}.png"
done
magick "${out}/lightness-evidence-light.png" "${out}/lightness-evidence-dark.png" -append "${out}/lightness-evidence.png"
