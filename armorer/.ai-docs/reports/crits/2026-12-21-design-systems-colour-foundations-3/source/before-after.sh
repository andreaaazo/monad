#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
second="$1"
third="$2"
out="$3"
ba() {
  magick \( "$1" -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "second round" \) \( "$2" -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "third round" \) +append +repage "$3"
}
for p in inuse-light inuse-dark data-light data-dark node-light; do
  ba "${second}/renders/${p}.png" "${third}/renders/${p}.png" "${out}/ba-${p}.png"
done
ba "${out}/forced-before-inuse.png" "${third}/work/forced/inuse-light.png" "${out}/ba-forced-inuse.png"
ba "${out}/forced-before-node.png" "${third}/work/forced/node-light.png" "${out}/ba-forced-node.png"
magick \( "${second}/renders/roles-light.png" -crop 1440x500+0+1300 +repage -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "second round, bottom of the render" \) \( "${third}/renders/roles-light.png" -crop 1440x700+0+1900 +repage -resize 50% -gravity north -background white -splice 0x28 -font DejaVu-Sans -pointsize 18 -annotate +0+4 "third round, bottom of the render" \) +append +repage "${out}/ba-roles-light.png"
magick \( "${second}/renders/combinations.png" -resize 50% -gravity north -background white -splice 0x26 -font DejaVu-Sans -pointsize 16 -annotate +0+4 "second round" \) \( "${third}/renders/combinations.png" -resize 50% -gravity north -background white -splice 0x26 -font DejaVu-Sans -pointsize 16 -annotate +0+4 "third round" \) -append +repage "${out}/ba-combinations.png"
