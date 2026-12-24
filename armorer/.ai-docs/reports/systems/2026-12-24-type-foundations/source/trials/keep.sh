#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "$0")/.."
rm -rf kept
mkdir -p kept
for sheet in v/sheets/*.json; do
  name=$(basename "${sheet}" .json)
  size=$(jq -r '.[-1] | "\(.x)x\(.y)"' "${sheet}")
  magick "v/sheets/${name}.png" -crop "${size}+0+0" +repage -strip "kept/${name}.png" &
done
for name in network-light network-dark contributing boot brand cv; do
  shot=(v/keep-?/"${name}.png")
  magick "${shot[0]}" -strip "kept/${name}.png" &
done
wait
