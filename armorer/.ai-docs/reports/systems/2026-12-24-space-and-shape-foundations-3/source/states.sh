#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
readonly FROM="$1" OUT="$2"
readonly LINE='#777'
work=$(mktemp -d)
for mode in light dark forced; do
  rows=()
  for part in btn first item ring tick row; do
    shots=()
    for state in rest hover pressed focus; do
      shot="${FROM}/${mode}/${part}-${state}.png"
      if [[ ! -e ${shot} ]]; then shot="${FROM}/${mode}/${part}-on-${state}.png"; fi
      shots+=("${shot}")
    done
    convert "${shots[@]}" -bordercolor "${LINE}" -border 6 -background "${LINE}" \
      +append "${work}/${part}.png"
    rows+=("${work}/${part}.png")
  done
  convert "${rows[@]}" -background "${LINE}" -append -strip "${OUT}/states-${mode}.png"
done
rm -r "${work}"
