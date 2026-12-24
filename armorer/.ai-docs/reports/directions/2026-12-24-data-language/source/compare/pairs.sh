#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
cd "$(dirname "$0")" || exit 1
js=$(cat pairs.mjs)
one() {
  local found
  found=$(node ../kit/tool.mjs eval "../${1}/${2}.html" "${js}" --w "${3}" --h "${4}" --theme "${5}" 2>/dev/null | grep '^{' || true)
  printf '%s %s-%s %s\n' "${1}" "${2}" "${5}" "${found}" >"pairs-${1}-${2}-${5}.part"
}
for r in A B C; do
  (
    one "${r}" cases 1440 900 light
    one "${r}" cases 1440 900 dark
    one "${r}" trend 1440 900 light
    one "${r}" trend 1440 900 dark
    one "${r}" table 1440 900 light
    one "${r}" table 1440 900 dark
    one "${r}" a4 794 1123 light
    one "${r}" slide 1920 1080 light
    one "${r}" cover 1200 630 dark
    one "${r}" readme 288 352 light
    one "${r}" readme 288 352 dark
  ) &
done
wait
cat pairs-*.part >pairs.txt
rm -f pairs-*.part
node lc.mjs >lc.txt
