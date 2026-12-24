#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
# The text pairs of every final page, then their contrast.
set -euo pipefail
J="$(sed 's#^//.*##' pairs.mjs)"
: >pairs.txt
p() { # route, page, width, height, more
  local found
  found=$(cd "../${1}" && node ../kit/tool.mjs eval "${2}.html" "${J}" --w "${3}" --h "${4}" "${@:5}" | sed 's/^"//; s/"$//; s/\\"/"/g')
  printf '%s %s %s\n' "${1}" "${2}" "${found}" >>pairs.txt
}
for r in A B C; do
  p "${r}" cover 1200 630
  for n in 1 2 3; do p "${r}" "slide-${n}" 1920 1080; done
  for n in 2 3; do p "${r}" "slide-${n}" 1920 1080 --theme dark; done
  p "${r}" page 794 1123
  p "${r}" brand 2048 1152
  p "${r}" stylescape 1920 1080
done
node lc.mjs >lc.txt
