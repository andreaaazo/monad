#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Draws the styles of a view in Qt and in the pinned browser, and prints how far they are apart.
# Run it from armorer/ of a copy with the draft: compare.sh <folder to write in>
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
out="$(cd "$1" && pwd)"
export QML_XHR_ALLOW_FILE_READ=1 QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software

while read -r medium scale; do
  name="${medium}-${scale}"
  timeout 60 qml6 "${here}/reader.qml" -- "file://${PWD}" "${medium}" "${scale}" "${out}/${name}.png" 2>&1 \
    | sed -n 's/^qml: Q //p' >"${out}/${name}.qt"
  /usr/bin/python3 -I "${here}/page.py" "${PWD}" "${medium}" "${scale}" >"${out}/${name}.html"
  timeout 60 mise exec -- chrome-headless-shell --no-sandbox --allow-file-access-from-files \
    --force-device-scale-factor=4 --window-size=3000,3000 --virtual-time-budget=4000 \
    --user-data-dir="${out}/profile-${name}" --dump-dom "file://${out}/${name}.html" 2>/dev/null \
    | grep -o '<pre id="said">.*</pre>' | sed 's/<[^>]*>//g' | tr '|' '\n' >"${out}/${name}.browser"
  paste -d ' ' "${out}/${name}.qt" "${out}/${name}.browser" | awk -v name="${name}" '
    function off(a, b) { return a > b ? a - b : b - a }
    { split($0, f, " "); b = NF - 4; if (f[2] != f[b + 1]) exit 1
      w = off(f[3], f[b + 2]); p = 100 * w / f[b + 2]; l = off(f[4], f[b + 3]); h = off(f[5], f[b + 4])
      if (w > mw) mw = w; if (p > mp) mp = p; if (l > ml) ml = l; if (h > mh) { mh = h; at = f[2] } }
    END { printf "%s: %d styles, width %.1f px or %.1f %%, line %.1f px, baseline %.1f px (%s)\n", name, NR, mw, mp, ml, mh, at }'
done <<'VIEWS'
wide 1
wide 1.5
narrow 1
sheet 1
slide 1
cover 1
VIEWS
