#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
cd "$(dirname "$0")" || exit 1
shot() { node ../kit/tool.mjs shot "$@" >/dev/null 2>&1 || echo "failed $1 $2"; }
for r in A B C; do
  (
    shot ../"${r}"/cases.html raw/"${r}"-cases-light.png --w 1440 --h 900 --full
    shot ../"${r}"/cases.html raw/"${r}"-cases-dark.png --w 1440 --h 900 --full --theme dark
    shot ../"${r}"/cases.html raw/"${r}"-cases-390.png --w 390 --h 844 --full
    shot ../"${r}"/cases.html raw/"${r}"-cases-320.png --w 320 --h 700 --full
    shot ../"${r}"/trend.html raw/"${r}"-trend-light.png --w 1440 --h 900 --full
    shot ../"${r}"/trend.html raw/"${r}"-trend-dark.png --w 1440 --h 900 --full --theme dark
  ) &
  (
    shot ../"${r}"/trend.html raw/"${r}"-trend-390.png --w 390 --h 844 --full
    shot ../"${r}"/table.html raw/"${r}"-table-light.png --w 1440 --h 900 --full
    shot ../"${r}"/table.html raw/"${r}"-table-dark.png --w 1440 --h 900 --full --theme dark
    shot ../"${r}"/table.html raw/"${r}"-table-390.png --w 390 --h 844 --full
    shot ../"${r}"/table.html raw/"${r}"-table-320.png --w 320 --h 700 --full
    shot ../"${r}"/a4.html raw/"${r}"-a4.png --w 794 --h 1123
    shot ../"${r}"/slide.html raw/"${r}"-slide.png --w 1920 --h 1080
    shot ../"${r}"/cover.html raw/"${r}"-cover.png --w 1200 --h 630
    shot ../"${r}"/readme.html raw/"${r}"-readme-light.png --w 288 --h 200 --full
    shot ../"${r}"/readme.html raw/"${r}"-readme-dark.png --w 288 --h 200 --full --theme dark
    shot ../"${r}"/stylescape.html raw/"${r}"-stylescape.png --w 1920 --h 1080
    magick raw/"${r}"-a4.png -colorspace Gray raw/"${r}"-a4-grey.png
    magick raw/"${r}"-slide.png -resize 1280x raw/"${r}"-slide-1280.png
    magick raw/"${r}"-cover.png -resize 390x raw/"${r}"-cover-390.png
  ) &
done
wait
