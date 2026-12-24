<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The trials and the faults of the crit

Each runs in a scratch copy of the `source/` of the design, once its fonts are placed and its pages built. `shots.sh` is the shot tool of that source.

| File | What it does | How it runs |
| --- | --- | --- |
| `trials.patch` | value over its line, names on the covers, thinner runs, the words of the zero of the pairs, no node on the sheet | `patch -p0`, then the build of the source |
| `trend-step.mjs` | the ice claimed from all its years, with the step | `node trend-step.mjs`, then `./shots.sh jobs/tt.json shots 9395` |
| `forced-colours.mjs` | the cases and the table painted in forced colours | `node forced-colours.mjs`, Chromium with `--force-high-contrast` |
| `edge-words.mjs` | the words on uneven counts, no direction, and a cover "Not clear" at 112 px | `node edge-words.mjs`, then `./shots.sh jobs/nc.json shots 9396` |
| `edge-values.mjs`, `edge-data.mjs` | critic B: the values and the drawings of edge data | `node`, one level above the copy of the source, named `k` |
| `seeded-words.mjs` | critic B: sixteen faults in what is written | from `k`, `node ../seeded-words.mjs`, then `./shots.sh jobs/x.json xs 9441` |
