#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

set -euo pipefail
for name in "$@"; do rm -rf "v/${name}"; done
mkdir -p v
one() {
  local name=$1 port=$2
  node src/shoot.mjs "jobs/${name}.json" "v/${name}" "${port}" >"v/${name}.log" 2>&1
}
port=9391
for name in "$@"; do
  one "${name}" "${port}" &
  port=$((port + 1))
done
wait
for name in "$@"; do cat "v/${name}.log"; done
