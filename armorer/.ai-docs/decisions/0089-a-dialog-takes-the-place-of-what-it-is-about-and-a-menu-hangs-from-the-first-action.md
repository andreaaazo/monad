<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0089. A dialog takes the place of what it is about, and a menu hangs from the row of the first action

- Status: Superseded by 0143
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

ADR 0084 says what a cover looks like and that the groups it would cut go blank, not where it opens. Centred, the dialog erased the title and every run of the page, and the menu erased "Compare the run": findings 6 and 7 of `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`. The analysis: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2.md`, "What covers".

## Drivers

1. Attention goes to the current task and the next available action, from the design characteristics of `README.md`.
2. Each page hangs on one seam (ADR 0082).
3. What people expect of a dialog.

## Options

| Option | What disappears at 1440 × 900 | Text on the seam | Expected |
| --- | --- | --- | --- |
| Status quo: the dialog centred, the menu at its button | title, five runs, "Add a run"; with the menu "Compare the run", "Copy the result", "Unit of time" | yes | yes |
| The dialog in the place of the list, the menu at the row of actions (chosen) | five runs, "Add a run"; with the menu nothing under the row, "Unit of time" over it | yes | less |
| The dialog at the side of the page | nothing | no | yes |

## Decision

- Chosen (the user decided, told what disappears): a dialog opens at the top of the group it is about, on the seam, and in the middle of the window when that place is too short; a menu opens under the row that holds the first action, or over it, and never blanks that action.
- Why it wins: on driver 1, and level on 2. It loses on 3; accepted.
- Details: `.ai-docs/topics/design/space.md`, "What covers".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Centred | driver 1 | `dialog.png` of the report, left | the dialog were about nothing on the page |
| At the side | driver 2 | reading starts at a second place; not drawn | the page had to be read while deciding |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The menu leaves the window, or covers the first action | six places tried in order by the browser | 18 placements at 390 and 1440 px, 0 failed |
| "Copy the result" is found less, as an entry of the menu | none in the foundations: the component decides | none: a hope |

## Confirmation

- None in the project yet. Once a menu is built, a browser test that it stays in the window and that the first action is in sight.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`, at the full level. Its strongest finding, 1: a scroll with the menu open erases the first action. ADR 0091 answers it, and wins on the lines of this one on what disappears, on the width of the dialog and on the side a menu takes.

## Consequences

- The dialog is 568 px wide, the measure and a line at each side, where it was 480.
- With the dialog open, nobody can read the runs, the chosen one included.

## Revisit when

- A product opens a dialog that is about nothing on its page.
