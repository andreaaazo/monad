<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/results.md

A part of `.ai-docs/code/docs.md`.

## What it holds

**`docs/results.md` has the rules of a drawing and of a claim, and since 2026-12-30 those of the data
too:** "A result as data" left `README.md` for its section "Write it as data", which says only what
joins several members of the contract, since each member is described in the schema. The rules whose
home is a page of a result, by their names in the inventory: in `docs/results.md` D1 to D4, D6 to D8,
D10 to D21, D24 to D30, K10, K15, K18, K23, K24, K29, R8, R24 and W2; in `docs/slide.md` K1, K3 to K9,
K14, K17, K19, K22, K28 and K30; in `docs/cover.md` K2, K11, K13, K16, K25, K26 and K27; in
`docs/sheet.md` K12. D5 let a trend leave zero, and is gone (the user decided, ADR 0168): "Start at zero"
holds for a trend as for a comparison.

## The tests

What it takes from the contract is held by `results/text_test.go` (`.ai-docs/code/results.md`), and the
result that it shows by `docs/slide_test.go` (`.ai-docs/code/docs/slide.md`).

**What no test holds, and a review reads:** which form a result takes, from how many runs on a value is
written alone, and all that "Write it as data" says beside its lists of words.
