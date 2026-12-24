#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
# Audits the text of every piece at its size of use, three browsers at a time.
set -euo pipefail
export NODE_NO_WARNINGS=1
mkdir -p out/audit

audit() {
  local out=$1
  shift
  node lib/tool.mjs audit "$@" >"out/audit/${out}.txt" 2>&1 || true
}

busy=0
turn() {
  audit "$@" &
  busy=$((busy + 1))
  if ((busy % 4 == 0)); then wait; fi
}

for piece in *.html; do
  name=${piece%.html}
  case "${name}" in
    cover* | real-cover*) turn "${name}" "${piece}" --w 1200 --h 630 --fixed --factor 0.325 ;;
    *sheet*) turn "${name}" "${piece}" --w 794 --h 1123 --fixed --a4 ;;
    slide-open) turn "${name}" "${piece}" --w 1920 --h 1080 --fixed --factor 0.6667 ;;
    brand-wide) turn "${name}" "${piece}" --w 2048 --h 1152 --fixed --factor 0.7 ;;
    brand* | trial*) ;;
    *)
      for theme in light dark; do
        turn "${name}-${theme}" "${piece}" --w 1920 --h 1080 --fixed --factor 0.6667 --theme "${theme}"
      done
      ;;
  esac
done
wait
cat out/audit/*.txt
