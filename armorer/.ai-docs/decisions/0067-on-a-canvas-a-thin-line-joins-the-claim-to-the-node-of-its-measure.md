<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0067. On a canvas a thin line joins the claim to the node of its measure

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0064 puts the step of the data on the axis, with "a thin line" that "joins it to the node at the claim". As drawn, the node is 24 px from the proof and 117 to 772 px from the claim, and it reads as a bullet of the last line of proof. Two critics found it apart: `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, finding 4.
- The same crit found that a reason of ADR 0064 does not hold: "the limits and the name have no room" when the step stays in the drawing. On a slide they have it, with a drawing of 1270 px. So the user chose again, on a drawing of each option at its best.
- This ADR wins on those two lines of ADR 0064. The rest of it stands.

## Drivers

1. One piece, met alone, says what its number measures (ADR 0062).
2. The same place: the claim, the axis and the name do not move from one slide to the next (criterion 5 of the brief).
3. The difference is seen at once.
4. Few marks.

## Options

| Option | Number tied to its measure | Same place | Difference seen | Marks |
| --- | --- | --- | --- | --- |
| Status quo: the line starts at the node | no: the node is nearer to the proof | yes | yes, beside the runs | fewest |
| The line starts at the claim | yes, one line | yes | yes, beside the runs | one line more |
| The step in the drawing, the limits at its right | no: nothing joins them, but the claim touches its sentence | no: the claim starts where its width asks | best: where the two groups meet, in a drawing 19% wider | fewest |

## Decision

- Chosen: the line starts at the claim (the user decided). It leaves the end of the claim at its foot, reaches the node, and goes down the axis to the two levels. It stops before a letter that hangs under the baseline. With no node, on "Not clear" and on the second finding of an A4 page, it is not drawn.
- Why it wins: on drivers 1 and 2. It loses on 4, and on 3 to the step in the drawing; accepted.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the distances above, and two critics | every claim filled its column |
| The step in the drawing | drivers 1 and 2 | `tie-now-joined-rival.png` of the crit, third row | the claim had a fixed place, as on a page of the web, where ADR 0064 keeps it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| On a short claim the line is read as a level of the data | the claim takes its unit until it fills its column: "16% too dry" | the second crit: an empty reader did not read it as a level on `slide-trend`, the longest; the words "16% too dry" change (its finding 7) |

## Confirmation

- `check.mjs` in the source of `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`: the line leaves the claim and reaches the node, on every piece that holds and on the A4 page; a line that starts too far, or in the claim, or at another height are three of its faults.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, findings 4 and 23. The strongest objection is critic A's own: the fix adds one more horizontal line. It was tried on three slides and two covers, never on the A4 page.

## Consequences

- The space at the right of a claim is no longer free: a claim that fills its column leaves a short line.

## Revisit when

- A person who is not of the work reads the line as data.
