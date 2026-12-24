<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The trials of the crit

They run in a scratch copy of the source of the design, made as its own `README.md` says:
the folder `source/` of `.ai-docs/reports/systems/2026-12-23-type-foundations`.

1. Copy `gen.html` to `src/pages/`: a page the design never saw, with proofs of two short
   lines. `python3 src/build.py`, then
   `node src/shoot.mjs <jobs.json> <folder> <port>` and `python3 src/audit.py <folder>`.
   On the design, `gen` fails at 1440 px with text at 200% and at 1024 px, "claim taller than
   its proof".
2. `python3 extensions.py tokens` counts the tokens that lose their `$extensions` when a
   medium or a context replaces them, over the 15 combinations.
3. The check of the words, with a fault put in `out/network.html`, both passed with exit 0:
   the sentence "And it is far better than every other system we tried." added under
   "Cable"; the claim "38 ms" changed to "3 ms".
4. `patch -p0 < fixes.diff` in the scratch copy puts in the fixes tried here: the gap of
   the node, the threshold, the width of a proof and of a value on a narrow window, the
   whole token in each override. Then the token files are written again. They are trials,
   not the design.
5. The two fixes of the commands, tried as an added style on `contributing.html` at 1440 px:

```css
.text li > p + pre { margin-top: 0.5rem }
ol > li:has(> pre) + li { margin-top: 1.75rem }
pre .line:nth-child(5) { padding-left: 18ch; text-indent: -18ch }
```
