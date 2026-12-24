#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
page=$1
out=$2
size=$3
dpr=$4
prof=$(mktemp -d "${HOME}/snap/chromium/common/shot.XXXX")
trap 'rm -rf -- "${prof}"' EXIT
timeout 50 chromium --headless=new --user-data-dir="${prof}" --disable-gpu --hide-scrollbars --force-device-scale-factor="${dpr}" --window-size="${size}" --virtual-time-budget=4000 --allow-file-access-from-files --screenshot="${prof}/s.png" "file://${page}" >/dev/null 2>&1
cp "${prof}/s.png" "${out}"
magick identify -format '%f %wx%h\n' "${out}"
