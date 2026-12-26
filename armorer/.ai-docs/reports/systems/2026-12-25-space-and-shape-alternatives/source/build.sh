#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

set -euo pipefail

if (($# < 1 || $# > 3)); then
  printf 'usage: build.sh <destination> [<icon set> [<folder of the cases>]]\n' >&2
  exit 2
fi

destination=$1
icons=${2:-}
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
reports=$(cd "${here}/../../.." && pwd)
armorer=$(cd "${reports}/../.." && pwd)
cases=${3:-${reports}/ux/2026-12-25-space-and-shape-cases/source}
solutions=$(basename "$(dirname "${here}")")

inside=${destination}/armorer
mkdir -p "${inside}/fonts" \
  "${inside}/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases" \
  "${inside}/.ai-docs/reports/systems/${solutions}"
rsync --archive --delete "${armorer}/fonts/" "${inside}/fonts/"
rsync --archive --delete "${cases}/" \
  "${inside}/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases/source/"
rsync --archive --delete --exclude out "${here}/" \
  "${inside}/.ai-docs/reports/systems/${solutions}/source/"
if [[ -n ${icons} ]]; then
  cp "${icons}" \
    "${inside}/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases/source/fixed/set.js"
fi
