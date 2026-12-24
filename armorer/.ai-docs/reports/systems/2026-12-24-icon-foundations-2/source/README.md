<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the renders

This folder holds what changed. `run.sh` lays it over the source of the design it corrects, `../../2026-12-24-icon-foundations/source`.

- `icon.css`: the rule. `print.css`: one ink for the states on paper. `signs.py`: the four signs. `icons.json`: the vocabulary.
- `target.js`: the check of the target on a page. `trials.mjs` writes the page of seeded faults that proves it.
- `pixels.mjs` and `pixels.py`: the line, in drawn pixels. `sweep.js`: the tie at each width. `row.js`: the header at each width. `alike.js`: the likeness, drawn by the browser.
- `measures/`: the output of each check.

The folder of the bench holds `set/`, `fonts/` and `armorer.css`, whose origins and hashes are in the README of the other source and in `inputs.sha256`. Here `armorer.css` is that of the commit `f2fa873` of the token outputs. It must be a folder that the browsers may read. It takes about 20 seconds, with Chromium and Firefox:

```sh
bash run.sh <folder> <python with NumPy and Pillow>
```

`contrast.go` runs inside the Go module of Armorer, as `cmd/icons/main.go` of a scratch copy: `mise exec -- go run ./cmd/icons`.
