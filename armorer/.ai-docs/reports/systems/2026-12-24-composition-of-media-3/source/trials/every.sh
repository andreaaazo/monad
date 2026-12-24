#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
# Builds and judges a whole page of every real result, in four parts at once: trials/every.sh <new folder>
set -euo pipefail
export NODE_NO_WARNINGS=1
work=$(pwd)
out=$1
mkdir -p "${out}"
part() {
  python3 trials/every.py "${out}/$1" "$1" 4 >"${out}/$1.built" 2>&1 || true
  cd "${out}/$1"
  node "${work}/check.mjs" views >"../$1.judged" 2>&1 || true
}
for one in 0 1 2 3; do part "${one}" & done
wait
grep -h '^REFUSED' "${out}"/*.built || true
awk -F', ' '/^[a-z]+ (built|refused) /{ for (i = 1; i <= NF; i++) { n = split($i, w, " "); sum[w[1] " " w[2]] += w[n] } } END { for (k in sum) print k, sum[k] }' "${out}"/*.built | sort
grep -h '^FAIL\|views' "${out}"/*.judged
