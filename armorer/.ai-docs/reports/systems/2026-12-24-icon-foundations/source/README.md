<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the renders

`signs/` holds the four signs as signed, written by `signs.py`. `icon.css` is the rule of size, line and distance. `icons.json` is the vocabulary. `measures/` holds the output of each check.

To make everything again, a folder that Chromium can read holds:

- `set/`: the 14 icons, from `svgs/core/` of `@atlaskit/icon` 38.5.1;
- `fonts/`: Barlow 1.408, Inter 4.1, Literata 3.103, JetBrains Mono 2.304;
- `armorer.css`: the generated colours, from the commit `99c55f1` of the token outputs, not merged on 2026-12-24.

`run.sh` checks their hashes in `inputs.sha256`, then draws and measures, in about 35 seconds:

```sh
bash run.sh <folder> <python with resvg-py, NumPy, SciPy, Pillow and fontTools>
```

`contrast.go` runs inside the Go module of Armorer, as `cmd/icons/main.go` of a scratch copy: `mise exec -- go run ./cmd/icons`. In Firefox, `out/middle.html` was captured with `--headless --window-size 2200,560 --screenshot out/ff-middle-1.png`, then read with `python src/middle.py ff-`.
