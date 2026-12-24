#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
readonly SHARE=16
port="${PORT:-9511}"
for list in "$@"; do
  rm -rf "v/${list}"
  mkdir -p "v/${list}" "v/shares"
  shares=$(python3 -c '
import json, sys
jobs = json.load(open(f"trials/{sys.argv[1]}.json"))
size = int(sys.argv[2])
for at in range(0, len(jobs), size):
    path = f"v/shares/{sys.argv[1]}-{at}.json"
    json.dump(jobs[at : at + size], open(path, "w"))
    print(path)
' "${list}" "${SHARE}")
  for share in ${shares}; do
    node src/shoot.mjs "${share}" "v/${list}" "${port}" &
    port=$((port + 1))
  done
done
wait
for list in "$@"; do
  mode=()
  if [[ ${list} == spacing ]]; then mode=(reader); fi
  echo "== ${list}"
  python3 src/judge.py "v/${list}" "${mode[@]}" || true
done
