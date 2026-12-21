#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
R=/home/andreaaazo/snap/chromium/common/armorer-routes
cd "${R}/compare"
for v in evidence-light evidence-dark product-light product-dark; do
  magick "${R}/A/${v}.png" "${R}/B/${v}.png" "${R}/C/${v}.png" -resize 50% -background '#777777' -splice 8x0 +append -chop 8x0 "side-${v}.png"
done
for v in brand stylescape; do
  magick "${R}/A/${v}.png" "${R}/B/${v}.png" "${R}/C/${v}.png" -resize 37.5% -background '#777777' -splice 8x0 +append -chop 8x0 "side-${v}.png"
done
ls -1 side-*.png
