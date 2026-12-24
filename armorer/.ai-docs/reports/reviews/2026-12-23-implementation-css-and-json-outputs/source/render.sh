#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# Usage: render.sh OUT_DIR. The signed sheet is on the left of each image, the new on the right.

set -euo pipefail

source=$(cd "${BASH_SOURCE[0]%/*}" && pwd)
root=$(cd "${source}/../../../../.." && pwd)
mkdir -p "${1}/shots"
out=$(cd "${1}" && pwd)
declare -A sheets=(
  [signed]=${root}/.ai-docs/reports/systems/2026-12-21-colour-foundations/source/pages/armorer.css
  [new]=${root}/tokens/generated/armorer.css
)
browser=$(mise -C "${root}" which chrome-headless-shell)

shot() { # file size scale preference address
  local profile
  profile=$(mktemp -d "${out}/profile.XXXX")
  "${browser}" --no-sandbox --user-data-dir="${profile}" --hide-scrollbars --allow-file-access-from-files \
    --window-size="${2}" --force-device-scale-factor="${3}" --blink-settings=preferredColorScheme="${4}" \
    --screenshot="${1}" "${5}" 2>/dev/null
}
rows=(
  "automatic|automatic-light|1|"
  "automatic|automatic-dark|0|"
  "chosen|light-on-a-dark-system|0|&theme=light"
  "chosen|dark-on-a-light-system|1|&theme=dark"
  "brand|brand-on-a-light-system|1|&context=brand"
  "brand|brand-and-light-on-a-dark-system|0|&context=brand&theme=light"
  "sections-in-light|sections-in-light|0|&theme=light&sections=theme-dark&sections=context-brand"
  "sections-in-dark|sections-in-dark|1|&theme=dark&sections=theme-light&sections=context-brand"
  "misuse|light-section-in-brand|1|&context=brand&sections=theme-light"
  "misuse|brand-beside-the-scheme-of-a-product|1|&context=brand&rule=:root{color-scheme:light%20dark}"
)
for scale in 1 2; do
  for row in "${rows[@]}"; do
    IFS='|' read -r image name system choice <<<"${row}"
    height=540
    [[ ${image} == sections-* ]] && height=680
    for sheet in "${!sheets[@]}"; do
      shot "${out}/shots/${name}-${sheet}-${scale}.png" 390,"${height}" "${scale}" "${system}" \
        "file://${source}/page.html?sheet=${sheets[${sheet}]}${choice}" &
    done
  done
  wait
  for image in automatic chosen brand sections-in-light sections-in-dark misuse; do
    query=''
    height=1080
    [[ ${image} == sections-* ]] && height=680
    for row in "${rows[@]}"; do
      IFS='|' read -r of name _ _ <<<"${row}"
      [[ ${of} == "${image}" ]] && query+="&image=${out}/shots/${name}-signed-${scale}.png&image=${out}/shots/${name}-new-${scale}.png"
    done
    shot "${out}/${image}-scale-${scale}.png" "$((780 * scale)),$((height * scale))" 1 1 "file://${source}/pair.html?${query#&}" &
  done
  wait
done
