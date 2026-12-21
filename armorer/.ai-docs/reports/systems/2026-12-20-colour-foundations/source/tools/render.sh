#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
html="$1"
png="$2"
size="${3:-1440,900}"
timeout 120 chromium --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=1 --window-size="${size}" --virtual-time-budget=8000 --allow-file-access-from-files --screenshot="${png}" "file://${html}" >/dev/null 2>&1
magick identify -format '%f %wx%h\n' "${png}"
