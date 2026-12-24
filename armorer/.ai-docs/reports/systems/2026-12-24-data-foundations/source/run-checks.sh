#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
rm -rf "${1}"
for i in 0 1 2 3 4 5 6; do
  ./shots.sh "jobs/c${i}.json" "${1}" "937${i}" &
done
wait
python3 -I src/report.py "${1}"
