<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0164. A line or an edge may have its contrast on one side alone

- Status: Accepted, 2026-12-31, by the manager session on the user's delegation (ADR 0172)
- Date: 2026-12-31
- Area: `design`
- Decided by: nobody yet. ADR 0006 is of the user, so the user decides

## Context

- ADR 0006, decided by the user, asks of every graphical object Lc 45 "against each adjacent colour", with no exception for a line. **This ADR would win on those words, for a line and an edge alone.** The ring of focus, an icon and each other part of a drawing keep them.
- **What is missing: the user's yes.** On 2026-12-31 the user said yes to two exceptions, ADRs 0154 and 0158, and this one was not in the list they answered. Until then ADR 0006 holds whole.
- Lines miss it on one side, each against something that stands on it or under it, and never against its ground: the edge of a layer in front where it crosses ink, 0 outside and 96 inside; the line of a progress bar under the part that is done, 38.3 in light and 42.9 in dark and Brand; the line of zero under a single series, 24.0 in light and 0 in dark; and the grey edge of a filled button against its own ink, 33.9 in light and 41.9 in dark and Brand. Behind a dialog, its outer lines have 30.2 in light, 27.2 in dark and 26.2 in Brand where they cross a filled button under the veil.
- The analysis: findings A1 and B1 of `.ai-docs/reports/reviews/2026-12-30-implementation-line-colours.md`, which gave the question to the user, still open.

## Drivers

1. A line is seen, from principle 21.
2. Nothing is drawn that says nothing, from principle 10 and "The gap over the line, the line over the frame" of ADR 0080.

## Options

| Option | The line is seen | What is drawn |
| --- | --- | --- |
| Lc 45 on both sides, as ADR 0006 asks | yes | a thread of the colour of the page round each layer, and one between a line and what stands on it |
| Lc 45 on one side at least (proposed) | yes: from the side of its ground | the line alone |

## Decision

- Proposed: a line or an edge has Lc 45 against the ground it is drawn on, and may have less where something that stands on it, or that it crosses, touches its other side.
- Why it would win: on 2. It loses nothing on 1: each of those lines has its ground on one side for its whole length.
- **The pairs do not change:** `tokens/contrast.json` still measures each line at 45 on every ground it may be drawn on. What the exception lets go was in no pair.
- **Until the answer nothing drawn changes.** The lines stay as they are; `docs/colour.md`, "Contrast", says that they fall short, and that it is no rule to draw others by.
- With a yes, ADR 0006 names this exception, and that page gives it as a rule. With a no, each of those lines gets its thread, or another colour, in a design of its own.
- Details: `.ai-docs/code/docs/colour.md`, "A line with its contrast on one side".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Lc 45 on both sides | driver 2 | none of the approved drawings has such a thread | people lost the end of a layer over a filled button |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Somebody takes a line faint on both sides for one of these | its pair with its ground stays at 45 | `TestPairsHold` |
| The exception spreads to the ring of focus, whose loss stops a reader at the keyboard | it names a line and an edge alone | the pairs of `color.focus.ring`, at 45; the words, a review reads |

## Confirmation

- `TestThePageOfColorGivesWhatMissesTheLeastContrast` measures again the numbers that `docs/colour.md` gives. No test sees where a product draws a line.

## Critique

- `.ai-docs/reports/reviews/2026-12-31-dim-disabled-edge-and-veil.md`, findings 2 and 6: the public page gave a chart the numbers of a progress bar, and this text asked for "something of its own strength" on the other side, which the bar does not have. Accepted, both mended.

## Consequences

- If accepted, no drawing changes, and no component needs a thread round a layer or under a run.

## Revisit when

- People do not see where a layer ends over a filled button.
