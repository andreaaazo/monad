<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Space and shape: the layers and the page that compares them

Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.

Work in progress on 2026-12-25: nothing here is judged or signed.

| File | What it does |
| --- | --- |
| `index.html`, `index.js`, `index.css` | the page that puts the solutions side by side: whole, one variable at a time, or the lines and the grounds of one solution alone and together |
| `cases.js`, `roles.js`, `measures.js` | what the page reads: the cases and their states; the roles of colour each solution uses where they may differ; the measures, written by `measure.mjs` |
| `layers.js` | loads the six layers by query (`?all=a`, `?all=c&corners=b`, `theme`, `motion`) or by a message of the page, and keeps the panes at the same content |
| `covers.js` | places what covers, and blanks the groups it touches where the elevation layer asks for it, but never the row of the action that opened it; what is taller than its room scrolls, with the action of an open menu in sight |
| `solutions/common.css` | how the parts are assembled, the same for every solution: it reads the distances, the edges and the ground of the layers |
| `solutions/<letter>/<layer>.css` | one variable of one solution: `grid`, `space`, `corners`, `edges`, `elevation`, and `roles`, the grounds that take another role of the palette, apart from the lines; `d` has the elevation alone, a second way to set a dialog apart |
| `build.sh` | copies the page, the cases and the fonts to a folder, with the icon set if it is given |
| `browser.mjs`, `shoot.mjs` | drive a headless Chrome and write one image a page |
| `renders.sh` | writes the images kept beside the report: `./renders.sh <headless Chrome> <folder written by build.sh> <destination>` |
| `probe.js`, `jumps.mjs`, `measure.mjs` | the measures of the layout: `node measure.mjs <headless Chrome> <address of the cases> <measures.js>` |
| `apart.mjs`, `apart-1440.txt`, `apart-768.txt`, `apart-390.txt` | what one variable alone changes in the sums of the seven cases: `node apart.mjs <headless Chrome> <address of the cases> <width> <height>` |
| `rules.js`, `check-rules.mjs`, `../rules.txt` | what the text of each solution asks, written by hand and apart from the pages; whether the pages draw it, at four widths, light, dark and in forced colours; the answer, on these pages and on the ones before them: `node check-rules.mjs <headless Chrome> <address of the cases> <letters> <still, covers>` |
| `prove.mjs`, `../proof.txt` | fifteen faults seeded in each solution, and what the measures said of each: `node prove.mjs <headless Chrome> <address of the cases>` |

The cases stand in `../../../ux/2026-12-25-space-and-shape-cases/source/`. Without the icon set a button of an icon alone shows its word.

Which letter is the solution of today is said in the report alone.
