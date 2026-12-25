#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
# Says whether each two states of Delete differ, in each mode: 0 pixels means that nothing tells them apart.
set -euo pipefail
cd "$1"
readonly -a STATES=(rest hover pressed focus focus-hover focus-pressed disabled)
for kind in lines reds fault; do
  for mode in light dark forced forced-dark; do
    told=0
    lost=()
    for ((i = 0; i < ${#STATES[@]}; i++)); do
      for ((j = i + 1; j < ${#STATES[@]}; j++)); do
        count=$(magick compare -metric AE "${kind}-${mode}-${STATES[i]}.png" "${kind}-${mode}-${STATES[j]}.png" null: 2>&1 || true)
        if [[ ${count%% *} == 0 ]]; then lost+=("${STATES[i]}/${STATES[j]}"); else told=$((told + 1)); fi
      done
    done
    printf '%-5s %-11s %2d of 21 pairs told apart%s\n' "${kind}" "${mode}" "${told}" "${lost[*]:+; not: ${lost[*]}}"
  done
done
