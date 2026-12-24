#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
# Builds, judges and renders the trend on six ranges of days: trials/ranges.sh <new folder>
set -euo pipefail
export NODE_NO_WARNINGS=1
work=$(pwd)
python3 trials/ranges.py "$1"
judge() {
  cd "$1"
  node "${work}/check.mjs" views >judged.txt 2>&1 || true
  sed "s|^|${1##*/}: |" judged.txt
  node "${work}/shoot.mjs" slide-trend@0.6
}
for one in "$1"/*/; do
  if [[ -f ${one}slide-trend.html ]]; then judge "${one%/}" & fi
done
wait
