<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0106. A run is a third of the text thick, and a short step shows what the rule asked

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0036 until 2026-12-24, when it met the default branch.
- ADR 0104 left two things to the foundations: the measures of the marks, and how a drawing answers "why not?" when the runs stand apart by less than their rule asks. The route answers it in words only.
- The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations.md`, "Foundations".

## Drivers

1. The reader can check the claim with their own eyes (ADR 0103).
2. One form on every medium (ADR 0104).
3. Few decisions, from principle 10.

Constraints of the user: a comparison from zero; a loss and "not clear" as loud as a win; a node only on what holds.

## Options

| Option | Checked by eye | One form | Few decisions |
| --- | --- | --- | --- |
| Status quo: six thicknesses, and words alone for "why not?" | "nothing visible says so" (critic) | yes | no |
| Thirds of the text, and a short step (chosen) | "a minimum difference that B would have to pass and does not" (critic, unaided) | yes | one law, one exception |
| Thirds, and a line to pass across the second group | it touches runs and values when the miss is small | yes | one more line |
| Thirds, and a closer look by default | yes, off zero | a second drawing | no |

## Decision

- Chosen: run = a third of the text; the cut between runs and the step = a third of the run; a small run, two thirds of it, in rows and narrow lanes; a drawing 8 lines tall. Where a result misses its rule by size, a thin step leaves the first median, goes as far as the rule asks, and ends in a cap with "10%", with no node (the user decided, and signed the foundations).
- Why it wins: on driver 1 against the words, on 3 against the closer look.
- The exception: on a cover the small run is 8 px, not 12, or ten runs are dots at 390 px. Where a run would be a dot anyway, the drawing refuses.
- On a canvas the short step is not drawn: the step stands on the axis there, and the proof says the miss.
- Details: `.ai-docs/topics/design/data.md`, "Direction" and "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Words alone | driver 1 | the reader without the short step | the claim were always read first |
| A line to pass | driver 1 | `options-why-not.png` of the report, third column | misses were never small |
| A closer look by default | driver 3, and the zero | the same, fourth column | the user let a comparison leave zero |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The short step is taken for a result | a cap, "10%", no node, "Not clear" | one critic, one case: a sign, not a proof |
| A run hides a difference under 3 px | the values are written | the check that no drawing lacks values and grid |

## Confirmation

- The planned tests of the verdict and of the marks: a short step where nothing is apart, or a missing one, fails. Both were seeded in the trial check, and found.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, "revise". The strongest objection, finding 12, accepted: the drawing refuses a run that would be a dot on a canvas only; on a page thirty results are dots at 390 px, and no check says it. Finding 14, accepted: "10%" beside the values reads as one of them. Both fixed in the second round, `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`: a run on a page thins to its lane, never under 2 px, and the cap says "needs 10%".

## Consequences

- The route's 9 px on a slide and 5 in a trend are replaced by 12 and 4.
