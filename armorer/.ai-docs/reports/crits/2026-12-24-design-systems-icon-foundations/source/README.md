<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The renders of the crit of the icon foundations

They stand on the bench of the design: run `source/run.sh` of
`.ai-docs/reports/systems/2026-12-24-icon-foundations/` first, as its `README.md` says,
in a folder that the browser can read. Then, from that folder:

```sh
mkdir rep
cp <this folder>/pages.mjs <this folder>/measure.py rep/
node rep/pages.mjs
node src/shoot.mjs out/crit-jobs.json
python rep/measure.py
```

| File beside the report | Made as | Scale |
| --- | --- | --- |
| `rule-signed-and-fixed.png` | `out/rule.png` | 1 |
| `line-in-a-row.png` | `out/line-in-a-row.png` | 1 |
| `marks-at-scale-1-enlarged.png` | `out/marks-6x.png`: 16 px above, 18 below; as signed on the left, with a gap of 1.5 on the right | 1, enlarged six times |

`measures/crit.txt` is what `measure.py` prints. Chromium 159.0.8154.58, Pillow and NumPy.
