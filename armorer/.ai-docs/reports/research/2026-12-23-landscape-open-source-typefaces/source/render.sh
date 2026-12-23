#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
if (($# != 3)); then
  printf 'usage: render.sh <page.html> <image.png> <width,height>\n' >&2
  exit 64
fi
profile=$(mktemp -d -- "$(dirname -- "$1")/profile.XXXX")
trap 'rm -rf -- "${profile}"' EXIT
timeout 60 chromium --headless=new --user-data-dir="${profile}" --disable-gpu --hide-scrollbars --force-device-scale-factor=1 --window-size="$3" --virtual-time-budget=8000 --allow-file-access-from-files --screenshot="$2" "file://$1" >/dev/null 2>&1
magick identify -format '%f %wx%h\n' "$2"
