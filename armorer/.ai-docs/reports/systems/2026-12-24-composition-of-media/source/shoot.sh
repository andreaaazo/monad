#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
export NODE_NO_WARNINGS=1

shot() {
  local piece=${1%:dark} out=${1/:/-}
  local options=(--w "$2" --h "$3")
  if [[ $1 == *:dark ]]; then options+=(--theme dark); fi
  node lib/tool.mjs shot "${piece}.html" "out/${out}.png" "${options[@]}" >/dev/null || echo "missed $1"
}

busy=0
for name in "$@"; do
  case "${name}" in
    cover*) shot "${name}" 1200 630 & ;;
    sheet*) shot "${name}" 794 1123 & ;;
    slide*) shot "${name}" 1920 1080 & ;;
    *) shot "${name}" 2048 1152 & ;;
  esac
  busy=$((busy + 1))
  if ((busy % 3 == 0)); then wait; fi
done
wait
