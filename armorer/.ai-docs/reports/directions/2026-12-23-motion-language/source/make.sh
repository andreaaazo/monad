#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
step=$1
out=$(realpath -m "$2")
cd "$(dirname "$0")"
mkdir -p "${out}"
font=kit/fonts/InterVariable.ttf
together() {
  local pids=() pid
  for route in A B C; do
    "$1" "${route}" &
    pids+=($!)
  done
  for pid in "${pids[@]}"; do wait "${pid}"; done
}
tool() { node kit/tool.mjs "$@"; }
check() {
  tool check --route "$1" >"${out}/$1-check.txt"
  tool check --route "$1" --reduced >"${out}/$1-check-reduced.txt"
  tool key --route "$1" >"${out}/$1-check-key.txt"
}
frames() {
  local at="${out}/$1-${setting}" options=()
  [[ ${setting} == dark* ]] && options+=(--theme dark)
  [[ ${setting} == *reduced ]] && options+=(--reduced)
  tool strip choose fail remove dialog dialog-close note-evidence note-brand "${at}" --route "$1" "${options[@]}" >"${out}/$1-${setting}.log"
  python3 -c 'import json, sys; print(json.dumps({r["act"]: r["ms"] for r in map(json.loads, sys.stdin)}))' <"${out}/$1-${setting}.log" >"${at}/times.json"
}
signature() {
  local at=0,0.1,0.25,0.5,0.75,1
  [[ $1 == B ]] && at=0,0.3,0.6,0.9,1
  [[ $1 == C ]] && at=0,0.13,0.25,0.5,0.75,1
  tool signature "${out}/$1-sig" --route "$1" --at "${at}"
}
stills() {
  tool shot "$1/cover.html" "${out}/$1-cover.png" --w 1200 --h 630
  tool shot "$1/slide.html" "${out}/$1-slide.png" --w 1920 --h 1080
  tool shot "$1/a4.html" "${out}/$1-a4.png" --w 794 --h 1123
  magick "${out}/$1-cover.png" -resize 390x "${out}/$1-cover-390.png"
  magick "${out}/$1-slide.png" -resize 1280x "${out}/$1-slide-1280.png"
}
phone() { for theme in light dark; do tool shot product "${out}/$1-phone-${theme}.png" --route "$1" --theme "${theme}" --w 390 --h 844; done; }
lines() {
  mkdir -p B/stills
  node kit/lines.mjs "${out}"
  for i in 0 1 2 3; do magick "${out}/lines-${i}.png" -crop 805x299+775+655 +repage "B/stills/state-${i}.png"; done
}
boards() {
  local i=1 at
  mkdir -p B/stills C/stills
  for at in 000 060 090 100; do
    magick "${out}/B-sig/signature-${at}.png" -crop 1096x440+150+384 +repage "B/stills/signature-${i}.png"
    i=$((i + 1))
  done
  magick "${out}/B-light/remove-050.png" -crop 549x387+64+236 +repage B/stills/remove-1.png
  magick "${out}/B-light/dialog-100.png" -crop 528x222+456+339 +repage B/stills/dialog.png
  tool strip choose-near "${out}/C-near" --route C --at 0 >"${out}/C-near.log"
  cp "${out}/C-near/choose-near-000.png" C/stills/choose-near.png
  cp "${out}/C-light/note-evidence-000.png" C/stills/note.png
  cp "${out}/C-sig/signature-025.png" C/stills/brand.png
  for at in B C; do
    cp "${out}/${at}-cover.png" "${at}/stills/cover.png"
    cp "${out}/${at}-slide.png" "${at}/stills/slide.png"
  done
}
board() { tool shot "$1/stylescape.html" "${out}/$1-stylescape.png" --w 1920 --h 1080; }
sheets() {
  local act setting
  for act in choose:0,170,640,520 fail:0,170,640,520 remove:0,170,640,520 dialog:400,230,640,350 dialog-close:400,230,640,350 note-evidence:560,300,640,300 note-brand:600,680,640,220; do
    for setting in light dark light-reduced; do
      [[ -d ${out}/A-${setting} ]] || continue
      python3 compare/compare.py "${out}" "${out}/side-${act%%:*}-${setting}.png" "${font}" "${setting}" "${act}"
    done
  done
  python3 compare/signature.py "${out}" "${out}/side-signature.png" "${font}"
}
case ${step} in
  check | signature | stills | phone) together "${step}" ;;
  frames)
    setting=$3
    together frames
    ;;
  lines) lines ;;
  boards)
    boards
    together board
    ;;
  sheets) sheets ;;
  *)
    echo "steps: lines, stills, frames <light|dark|light-reduced|dark-reduced>, signature, phone, boards, sheets, check" >&2; exit 2
    ;;
esac
