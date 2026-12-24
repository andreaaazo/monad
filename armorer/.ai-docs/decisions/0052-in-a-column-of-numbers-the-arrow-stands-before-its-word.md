<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0052. In a column of numbers the arrow of the order stands before its word

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0045 puts what leads on after its word, the order of a column among them. In a column set to the right the arrow then takes the edge, and the word stands 26 px inside its numbers: `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`, finding 16.
- The four places side by side: `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md`, "The arrow of the order". This ADR wins on that clause of ADR 0045, for these columns only.

## Drivers

1. A word and its numbers end on one edge, so the column is read as one.
2. The arrow is seen to belong to its word.
3. The table keeps its edges, whatever the order.

## Options

| Option | One edge | Whose arrow | Edges of the table |
| --- | --- | --- | --- |
| Status quo: after, on the edge | no, 26 px in | clear | kept |
| After, outside the edge | yes | doubtful: "monados ↓ Times" | crossed |
| After, with a slot in each row | yes | clear | lost, and moves with the order |
| Before the word (chosen) | yes | clear | kept |

## Decision

- Chosen (the user decided): before the word, only where the column is set to the right. Elsewhere the arrow stays after.
- Why it wins: the only one that meets the three drivers. It costs an exception to the rule of the place.
- Details: `.ai-docs/topics/icons.md`, "The place of an icon".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | rendered at 1440 px | numbers were set to the left |
| Outside the edge | drivers 2 and 3 | the same render | a table had one column of numbers, with free space beside it |
| A slot | driver 3 | the same render | every column could be ordered, and always kept its slot |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A product forgets the exception | `icons.json` holds it: `among_numbers` | none, until a table is a component |

## Confirmation

- None yet: no table is in the repository. The reference image of the table, when it is designed.

## Critique

- None ran: it makes a fix of a crit "ready with fixes". Strongest objection, by the author: one more case in a rule that had one.

## Consequences

- The caption still says the order in words.

## Revisit when

- A table is designed as a component.
