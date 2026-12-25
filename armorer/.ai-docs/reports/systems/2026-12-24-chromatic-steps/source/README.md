<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How to make the renders and the checks again

Work in a copy outside the working tree: this folder copied there, `repo/` with the whole repository, and `space/` with the folder `source/` of `2026-12-24-space-and-shape-foundations-3`.

1. Copy `probe/main.go` into `repo/armorer/cmd/probe/`. `probe.py` runs it with the Go that `GO` names: it measures with the conversion and the contrast of the project.
2. `python3 rule/rules.py` tries four kinds of rule on the eight signed steps. `python3 rule/families.py` writes `rule/families.json`, the full families that keep them. `python3 rule/pairs.py` measures the pairs that the images show, `python3 rule/apart.py` how far apart four series are, and `python3 rule/brand.py` what a family of the violet and of the ember would be. The steps of both are kept in `rule/families.json` and `rule/brand.json`.
3. Put the fonts in `space/fonts/`, by the names in `space/src/fonts.css`, and run `python3 src/build.py` there. In `space/src/shoot.mjs` name the browser; the pinned one needs `--no-sandbox`. Before `Page.navigate` add `if (job.vision) await send("Emulation.setEmulatedVisionDeficiency", { type: job.vision });`.
4. Write the signs with `signs.py` of `2026-12-24-icon-foundations-2` in `signs/`, and copy `cases.json` of `2026-12-24-data-foundations-3` here.
5. `python3 draw.py` writes the pages. Copy `trials/` in `space/trials/`, then in `space/` run `node src/shoot.mjs trials/<list>.json v/<list>` for `delete`, `use`, `chart` and `families`; make each `v/<list>` first.
6. `python3 sheets.py` writes the labelled sheets, and the list `sheets` renders them.
7. `bash told.sh space/v/delete` says whether each two states of the button differ. `python3 kept.py <folder of the images> <tokens>` compares one pixel of each surface with its token. `python3 -I scan.py <armorer>` holds each literal colour of the signed sources to the roles.
8. For the test: in `repo/armorer/`, `patch -p2` with `plan/1-step-has-a-role.patch`, then `python3 plan/seed.py unused` or `orphan` and `go test ./tokens`. `results/increment.txt` is the same patch with the new description of the report written in both theme files, then in light alone; `go test -skip Browser` leaves out the one test that needs the browser of the project.

`results/` is what the last run of each printed.
