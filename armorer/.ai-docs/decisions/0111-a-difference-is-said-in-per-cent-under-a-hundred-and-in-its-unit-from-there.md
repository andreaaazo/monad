<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0111. A difference is said in per cent under a hundred, and in its unit from there, on every medium

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0041 until 2026-12-24, when it met the default branch.
- One result had three claims: "+227%" on a page and a slide, "×3.3" on a cover, and "−100%" where two fragments of 86,778 remained: `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, findings 6 and 24. The composition of the canvases had already chosen the unit for its own pieces; the user was asked whether pages and tables follow. The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, "One voice".

## Drivers

1. One result, one claim, wherever it is met.
2. A reader does not have to translate it: over a hundred per cent many read "+227%" as 2.27 times.
3. It fits the room of a cover.

## Options

| Option | One claim | Read at once | Fits a cover |
| --- | --- | --- | --- |
| Status quo: per cent on pages, times on covers | no | no | with a second form |
| Per cent while it rounds under 100, from there the unit (chosen) | yes | yes | 4 of 83 real results do not, "86,776" fragments |
| Always the unit | yes | for one who knows the size of the measure | fewer |
| Times from a doubling | yes | yes, but a fall has no such form | yes |

## Decision

- Chosen (the user decided): "−34%", "+896 MiB/s", on every page, table and canvas. The claim is the difference of the two levels as they are written, so a reader who subtracts finds it.
- The direction is a sign on a page and in a table, "−34%", and a word on a canvas, where the claim opens a sentence: "34%", then "less".
- A unit longer than six letters leaves the claim and opens its sentence. A share is said in points.
- A difference that rounds to what the rule asks and does not reach it is written with one decimal more: "+9.9%".
- Why it wins: on drivers 1 and 2. It loses four covers on 3, refused by name; accepted.
- Details: `.ai-docs/topics/design/data.md`, "The contract"; its test: `.ai-docs/code/internal/result.md`, "How the verdict is held".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `before-after-covers.png` of the report | never |
| Always the unit | driver 2 | "−183 MiB/s" alone does not say if it is much | all measures were known |
| Times | driver 1 | a fall to a third is not "×0.3" to a reader | nothing ever fell |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two rows of a table have two forms, "−48%" and "−6.76 MiB" | both levels stand beside them | seen in `table-1440-light.png` |

## Confirmation

- None in the project yet: the test of the claim at 99.4, 99.5 and 100%, with the increment "The contract".

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, 13, from critic A: on a canvas a long unit is lost, "86,776" and then "less", where this ADR says that it opens its sentence. Verified on four slides and four sheets, accepted: a fault of the pieces, not of the decision.

## Consequences

- The published page of the disks says "−100%" where two fragments remain: a note for monados, not changed here.
