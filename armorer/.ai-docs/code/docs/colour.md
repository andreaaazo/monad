<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/colour.md

A part of `.ai-docs/code/docs.md`.

## What it holds

One row of colour in the inventory is not out yet, C38, in "Open points", and C14 never will be: a ground
may help to tell a state, as the raised one of what is chosen (ADR 0142), and never tells it alone, S20,
which is in `docs/space.md`. The plan gave C14 to the user, by ADR 0080: that ADR does not hold it.

## The tests

`docs/docs_test.go` holds of it, beside its names and its links:

- The table of the brand: the roles named where a colour stands are every role that takes it, in
  every view. The ring beside the node is the one exception, by its words.
- The names that end in `$root` are those of the tokens and those of `contrast.json`, both ways. A role
  has that ending where others stand under it, and only in the files of `tokens/`: `docs/program.md` sends
  here for which ones.
- The edges of "Lines and edges" are named by their use, as the edges of `docs/space.md` are.
- Lc 45 is the `nontext` of `contrast.json`, Lc 30 and 40 are its `dim`, for the one role that has it
  there, and the Lc 30 behind a dialog is the literal of the test of the veil. The five numbers of the
  lines that miss the 45 on one side are measured again in every view. The rule that they follow, and that
  the ring of focus does not, no test reads.

## A line with its contrast on one side

A line is seen when one side tells it, so a line or an edge may have less than Lc 45 where something that
stands on it, or that it crosses, touches it (ADRs 0164 and 0172). The other way costs a thread of the
colour of the page round each layer, and one between a line and what stands on it. `docs/colour.md` names
three. All those of today, measured on 2026-12-30:

- the edge of a layer in front where it crosses ink, 0 outside and 96 inside;
- the line of zero under a single series, 24.0 in light and 0 in dark and Brand;
- the line of a progress bar under the part that is done, 38.3 in light and 42.9 in dark and Brand;
- the grey edge of a filled button against its own ink, 33.9 in light and 41.9 in dark and Brand;
- the outer lines of a dialog over a filled button under the veil, 30.2 in light, 27.2 in dark and 26.2 in
  Brand.

## Open points

- **C38, "equal series take a hue only beside their marker and their name",** waits for the roles of ADR
  0131: today no role gives a series a hue, and who read the rule would invent one. Decided on 2026-12-25
  by the session `manager-sessioni-claude`, delegated by the user.
