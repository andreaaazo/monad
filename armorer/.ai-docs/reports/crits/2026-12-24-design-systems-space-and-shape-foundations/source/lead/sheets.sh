#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
out=$1
mkdir -p tries g fd now
node src/shoot.mjs jobs.json . 9461
side() { convert "${@:2}" -background '#888888' +smush 20 -strip "${out}/$1.png"; }
side evidence tries/res-now.png g/ev-fix.png
side product-results \( tries/run-now.png -crop 700x500+220+280 +repage \) \( tries/run-line.png -crop 700x500+220+280 +repage \)
side cv tries/cv-now.png tries/cv-cut.png
side dialog-text-200 now/dialog-390-200.png now/dialog-320-200.png \( fd/dialog-390-200.png fd/dialog-320-200.png -background '#888888' +smush 20 \)
side dialog-place tries/dlg-now.png tries/dlg-place-light.png
side menu \( g/pr-1100.png -crop 520x560+920+540 +repage \) \( g/menu-1100.png -crop 520x560+920+540 +repage \)
side forced-colours \( g/fc-now.png -crop 700x640+740+420 +repage \) \( g/fc-fix.png -crop 700x640+740+420 +repage \)
side claims-1024 \( g/n1024.png -crop 1024x480+0+0 +repage \) \( g/n1024-fix.png -crop 1024x480+0+0 +repage \)
side list-items \( g/li-now.png -crop 390x700+0+4240 +repage \) \( g/li-fix.png -crop 390x700+0+4240 +repage \)
convert \( tries/bar-ev-now.png -crop 1440x420+0+0 +repage \) \( tries/bar-pr-now.png -crop 1440x420+0+0 +repage \) -background '#888888' -smush 16 left.png
convert \( tries/bar-ev-one.png -crop 1440x420+0+0 +repage \) \( tries/bar-pr-one.png -crop 1440x420+0+0 +repage \) -background '#888888' -smush 16 right.png
side top-bar left.png right.png
pdftoppm -r 96 -f 2 -l 3 -png final/evidence-print.pdf sheet
convert sheet-*2.png sheet-*3.png +append -strip "${out}/print-headings.png"
side new-screen now/settings-1440.png now/settings-390.png
side first-button-forced \( now/fc-rest.png -crop 560x200+900+860 +repage \) \( fd/fc-rest.png -crop 560x200+900+860 +repage \)
