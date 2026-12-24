#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "${work}"' EXIT
seed() {
  local name=$1 page=$2 from=$3 to=$4 said fault
  rm -rf "${work}/out"
  cp -R out "${work}/out"
  python3 - "${work}/out/${page}.html" "${from}" "${to}" <<'PY'
import sys
from pathlib import Path

page, before, after = sys.argv[1:]
text = Path(page).read_text()
if before not in text:
    raise SystemExit(f"nothing to change: {before}")
Path(page).write_text(text.replace(before, after, 1))
PY
  if said=$(python3 src/copycheck.py "${work}/out"); then
    echo "TAKEN ${name}"
    return 1
  fi
  fault=$(grep -m1 FAULT <<<"${said}")
  echo "refused ${name}:${fault:0:150}"
}
seed "an added sentence, copied page" network "</p></div></section>" "</p><p>And it is far better than every other system we tried.</p></div></section>"
seed "an added sentence, written page" boot "</p></div></section>" "</p><p>And it is far better than every other system we tried.</p></div></section>"
seed "a removed word" contributing " only: one pull request" ": one pull request"
seed "a changed word" network "worst" "best"
seed "a changed value" network ">38 ms" ">3 ms"
seed "a changed sample" slide-network "Median of 3" "Median of 30"
seed "a claim with the values swapped" cover ">15 s" ">7.34 s"
seed "a value changed on a cover" cover ">15 s" ">19 s"
seed "conditions taken away" slide-limits ", on a line with 20&nbsp;ms of delay" ""
