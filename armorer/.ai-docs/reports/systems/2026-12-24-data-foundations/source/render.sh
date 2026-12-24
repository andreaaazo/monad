#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p out shots
(cd fonts && sha256sum --quiet -c ../fonts.sha256)
python3 -I src/tokens.py src/tokens src/measures.css
for page in build guides canvas explore checks seed; do node "src/${page}.mjs"; done
for i in 0 1 2 3 4; do
  ./shots.sh "jobs/render-${i}.json" shots "936${i}" &
done
./shots.sh jobs/tree.json shots 9366 &
wait
./shots.sh jobs/s0.json seeds 9367 &
./run-checks.sh checks
wait
python3 -I src/seeded.py
