#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "$0")/src"
rm -rf ../checks
mkdir -p ../checks ../out
trap 'echo "A check found a fault, see the files of checks/." >&2' ERR
node tokens.mjs
node build.mjs
node guides.mjs
node --test result.test.mjs tokens.test.mjs >../checks/tests.txt

pages() {
  node checks.mjs "${1}" >/dev/null
  python3 -I report.py "../checks/${1}" >"../checks/${1}.txt"
}
canvases() {
  node given.mjs >/dev/null
  for kind in cover sheet slide; do
    python3 ../canvas/pieces.py "${kind}" >"../checks/canvas-every-${kind}.txt" &
  done
  wait
  (cd ../canvas && python3 -m unittest test_pieces 2>&1) >../checks/canvas-tests.txt
  node checks-canvas.mjs >/dev/null
  python3 -I report.py ../checks/canvas-base >../checks/canvas-base.txt
  python3 -I report.py ../checks/canvas-seeds >../checks/canvas-seeds.txt
}
places_and_print() {
  node places.mjs >/dev/null
  for set in base seeds; do python3 -I report.py "../checks/places-${set}"; done >../checks/places.txt
  ../shots.sh jobs/print.json checks/print 9615
  python3 expect.py ../checks/print/expect.json
  python3 -I check_print.py ../checks/print/expect.json ../checks/print/{print,x-head,x-wide,x-row}.pdf >../checks/print.txt
}
started=()
pages base &
started+=("$!")
pages seeds &
started+=("$!")
canvases &
started+=("$!")
places_and_print &
started+=("$!")
for one in "${started[@]}"; do wait "${one}"; done
cat ../checks/print.txt
cat ../checks/canvas-tests.txt
grep -h -E "^# (pass|fail)|faults$|seeds,|MISSED|NOT RUN|results are whole" ../checks/{tests,base,seeds,places,canvas-base,canvas-seeds,canvas-every-cover,canvas-every-sheet,canvas-every-slide}.txt
