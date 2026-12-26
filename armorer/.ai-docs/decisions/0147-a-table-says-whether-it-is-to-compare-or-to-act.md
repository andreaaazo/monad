<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0147. A table says whether it is to compare or to act, and both keep their columns in a narrow window

- Status: Accepted
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- ADR 0098: in a narrow window a table is read whole, "with no scroll to the side", and "under 368 px each value stands beside its label". **This ADR wins on those two lines for a table of figures**; its lines on a table of words and on commands stand.
- Findings 3, 4 and 9 of `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-alternatives.md`, two of them blocking: a table to compare is cut and looks whole, and one made of records cannot be compared.
- The design and its renders: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, which makes the fixes of the two crits below.

## Drivers

1. In a narrow window two values of one column are still seen together, from the task.
2. Nothing cut looks whole, from principle 11.
3. The page stays short, from the task.

## Options

| Option | Compared | The cut is seen | Height in 348 px |
| --- | --- | --- | --- |
| Status quo: a value beside its label | no | nothing is cut | 1224 px for 8 rows to act on, 1812 for 4 families of 10 columns |
| The columns stay, the name over its row (chosen) | yes | yes, a line and a sentence | 725 and 313 |
| The columns stay, the names still at the side | yes, one column fewer in sight | yes | 185 for the second |

## Decision

- Chosen: a table says its task, and has no default:
  - **to compare:** it keeps its columns. In a narrow window the name goes over its row and the head is said once; the columns that differ come first; the cut falls between two columns, never inside a figure, while one scrolls too; a line stands there, and a sentence says how many columns follow;
  - **to act:** the name and its action take one line, the values the next, and the head is said once and stays in sight, in a window at least 30 rem high. It never covers what takes the focus. "Sort by" and "Choose all" stand over it. It is never cut;
  - a value beside its name, one for each line, comes only when the columns do not fit: here under 17.75 rem;
  - a number ends where the word of its column ends;
  - **what opens a list has one arrow after its word**, a field and "More" alike, and "Close" a cross before it. The arrow is the sign `expand` of `.ai-docs/topics/icons.md`;
  - a field stands in a form and not in a row of a table, in a narrow window.
- Why it wins: on the three drivers. It loses the whole table in sight; accepted, since the cut is said.
- Details: `.ai-docs/topics/design/space.md`, "Tables".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| A value beside its label, always | drivers 1 and 3 | `choice-act-light.png` and `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/choice-compare-light.png` of the report | test 3 with people found the answer sooner there |
| The names still at the side | one column fewer in 348 px | `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/choice-compare-light.png` | the names were short |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Someone does not scroll to the side | the sentence says how many columns follow | none with people: test 3 is ready |
| A table that takes a grid loses its meaning for a screen reader | each part keeps its role in the markup | none: no screen reader was tried |

## Confirmation

- None in code. Beside the report, `audit.mjs` fails when a cut table shows no line or no sentence, when a name is not said once, when a word of the head leaves its numbers, when a figure is cut, at rest or scrolled, and when a table is wider than its part; each was seen to fail on a planted fault.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, "revise". The strongest finding is 23: at 320 px the cut falls inside a column, and a figure loses its end, against "nothing cut looks whole".
- Corrected on 2026-12-26 by its findings 13, 23, 24 and 28.
- The corrected text was read again on 2026-12-26 by two critics, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/critique.md`: one finding, minor, A9: the sheet that shows the chosen table cut a word of its head, which the page did not.

## Consequences

- No token changes. A component for each of the two is still to be specified.

## Revisit when

- Test 3 with people.
