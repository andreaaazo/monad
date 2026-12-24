#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -uo pipefail
cd "$(dirname "$0")/.." || exit
one() {
  route=$1 page=$2 w=$3 h=$4 theme=$5
  shift 5
  cd "${route}" || exit
  a=$(timeout 100 node ../kit/tool.mjs audit "${page}.html" "$@" --w "${w}" --h "${h}" --theme "${theme}" 2>&1 | grep -iE "fail|error" | cut -c1-230)
  c=$(timeout 100 node ../kit/check.mjs "${page}.html" --w "${w}" --h "${h}" --theme "${theme}" 2>&1 | grep -E "FAIL|charts,|Error" | cut -c1-160)
  printf '%s\n' "## ${route} ${page} ${w} ${theme}" ${a:+"${a}"} "${c}"
}
export -f one
{
  for r in A B C; do
    for p in cases table trend; do
      for s in "1440 900" "390 844" "320 700"; do
        echo "${r} ${p} ${s} light"
      done
      echo "${r} ${p} 1440 900 dark"
    done
    echo "${r} a4 794 1123 light --fixed --a4"
    echo "${r} slide 1920 1080 light --fixed --factor 0.6667"
    echo "${r} cover 1200 630 dark --fixed --factor 0.325"
    for t in light dark; do
      echo "${r} readme 288 600 ${t} --fixed"
    done
    echo "${r} stylescape 1920 1080 light --fixed"
  done
} | grep -E "${ONLY:-.}" | xargs -P "${JOBS:-6}" -I{} bash -c 'one {}'
