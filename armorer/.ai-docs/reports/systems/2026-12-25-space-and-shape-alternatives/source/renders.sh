#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

set -euo pipefail

if (($# != 3)); then
  printf 'usage: renders.sh <headless Chrome> <folder of a copy made by build.sh> <destination>\n' >&2
  exit 2
fi

program=$1
copy=$(cd "$2" && pwd)
destination=$3
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
base=file://${copy}/armorer/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases/source/cases/
work=$(mktemp -d)
trap 'rm -rf "${work}"' EXIT

sheet() {
  local name=$1 address=$2 size=$3 across=$4
  shift 4
  local -a shots=() panes=()
  local pane title query flags
  for pane in "$@"; do
    title=${pane%%=*}
    query=${pane#*=}
    flags=
    if [[ ${query} == *'|'* ]]; then
      flags="|${query#*|}"
      query=${query%%|*}
    fi
    shots+=("${name}-${#panes[@]}|${address}&motion=reduced&${query}|${size}${flags}")
    panes+=(-label "${title}" "${work}/${name}-${#panes[@]}.png")
  done
  node "${here}/shoot.mjs" "${program}" "${base}" "${work}" "${shots[@]}"
  montage -background '#8b8a90' -fill '#000000' \
    -pointsize 24 "${panes[@]}" -tile "${across}x" -geometry '+12+12' -define png:exclude-chunks=date,time -define png:compression-level=9 \
    "${destination}/${name}.png"
  printf 'SPDX-FileCopyrightText: 2026 Andrea Zorzi\n\nSPDX-License-Identifier: AGPL-3.0-or-later\n' \
    >"${destination}/${name}.png.license"
}

whole=(A=all=a B=all=b C=all=c)
dark=('A=all=a|dark' 'B=all=b|dark' 'C=all=c|dark')
forced=('A=all=a|forced' 'B=all=b|forced' 'C=all=c|forced')
larger=('A=all=a|larger' 'B=all=b|larger' 'C=all=c|larger')
menu='form.html?view=full&open=find-disk,found-more'

mkdir -p "${destination}"
for case in landing article benchmark dashboard settings desktop; do
  sheet "${case}" "${case}.html?view=full" '1440|900' 3 "${whole[@]}"
done
sheet form 'form.html?view=errors' '1440|900' 3 "${whole[@]}"
sheet dialog-four-ways "${menu}" '1440|900' 2 "${whole[@]}" 'D: C, with another dialog=all=c&elevation=d'
sheet dialog-four-ways-dark "${menu}" '1440|900' 2 "${dark[@]}" 'D: C, with another dialog=all=c&elevation=d|dark'
sheet dialog-larger-text "${menu}" '1280|800' 3 "${larger[@]}"
sheet dialog-forced "${menu}" '1440|900' 3 "${forced[@]}"
sheet windows-dark 'desktop.html?view=full&open=ramp,compare,compare-more' '1440|900' 3 "${dark[@]}"
sheet states 'controls.html?view=full' '1440|1700' 3 "${whole[@]}"
sheet states-dark 'controls.html?view=full' '1440|1700' 3 "${dark[@]}"
sheet states-forced 'controls.html?view=full' '1440|1700' 3 "${forced[@]}"
sheet lines-and-grounds 'dashboard.html?view=full&force=hover:segment,focus:field,hover+pressed:first' '1440|700' 2 \
  C=all=c 'C, with the lines of A=all=c&edges=a' 'C, with the grounds of A=all=c&roles=a' 'C, with both=all=c&edges=a&roles=a'
sheet dashboard-narrow 'dashboard.html?view=full&open=run-more' '390|844' 3 "${whole[@]}"
sheet article-narrow 'article.html?view=full' '390|844' 3 "${whole[@]}"
sheet dashboard-widest 'dashboard.html?view=full' '2560|1440' 3 "${whole[@]}"
sheet mixed-settings 'settings.html?view=full' '1440|900' 1 'B, with the corners, edges, elevation and roles of A=all=b&corners=a&edges=a&elevation=a&roles=a'
sheet mixed-desktop 'desktop.html?view=full' '1440|900' 1 'B, with the corners, edges, elevation and roles of A=all=b&corners=a&edges=a&elevation=a&roles=a'
sheet jump-before 'landing.html?view=full' '1199|800' 1 'C, in a window of 1199 px=all=c'
sheet jump-after 'landing.html?view=full' '1200|800' 1 'C, in a window of 1200 px=all=c'
mix='all=b&corners=a&edges=a&elevation=a&roles=a'
sheet mixed-dialog "${menu}" '1440|900' 2 "B, with the corners, edges, elevation and roles of A=${mix}" "The same, dark=${mix}|dark"
sheet dashboard-narrow-table 'dashboard.html?view=full' '390|844' 4 'A=all=a#runs' 'B=all=b#runs' 'C=all=c#runs' "B, with four variables of A=${mix}#runs"
sheet dashboard-tablet-dark 'dashboard.html?view=full' '768|1024' 4 "${dark[@]}" "B, with four variables of A=${mix}|dark"
