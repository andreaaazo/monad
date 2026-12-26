<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0091. What covers blanks only the rows it touches, and a menu never leaves its window

- Status: Superseded by 0143
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

ADR 0089 says where a dialog and a menu open, and what disappears at 1440 × 900 as they open. Three faults show later or elsewhere: a scroll with the menu open erased the first action, at 200% of text the menu left the window, and on a phone the dialog left nothing of the page. They are findings 1, 2 and 3 of `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`, where the analysis is. This ADR wins on the lines of ADR 0089 on what disappears, on the width of the dialog and on the side a menu takes; its places stand.

## Drivers

1. The first action stays in sight, and every entry can be reached, from ADR 0089 and the accessibility target.
2. What covers is seen to cover a page, from ADR 0084.
3. The least that moves while one reads.

## Options

| Question | Option | Driver it loses on |
| --- | --- | --- |
| A scroll with the menu open | what is blank is counted again once the menu stands (chosen) | none |
| | the menu closes at a scroll | 3 |
| The menu at 200% | it opens on the side with more room, never taller than it, and scrolls inside (chosen) | 3, a little: the page brings its row to the foot of the window when it does not fit |
| | its entries stand in the flow of the page | 3: everything under it moves |
| What a dialog blanks | the rows it touches (chosen) | none |
| | the whole list | 2, on a phone |

## Decision

- Chosen (the user decided, told each cost): what covers blanks each row or group within its distance, whole, and counts them again after a scroll and a resize; a menu takes the side of its row with more room, is never taller than that room and scrolls inside; a dialog is as wide as the list it stands for.
- Why it wins: on drivers 1 and 2, each option tried beside the design but the two rejected for the menu.
- Details: `.ai-docs/topics/design/space.md`, "What covers".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The menu closes at a scroll | driver 3 | not tried: one who scrolls by mistake opens it again | the menu could not follow its row |
| Entries in the flow of the page | driver 3 | not tried; it also undoes the place ADR 0089 signed | a menu held more than a window at 100% of text |
| The dialog blanks the whole list | driver 2 | `dialog-phone.png` of the report, left | the rows left under it were taken for live |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The inner scroll goes back to the start at a layout, in Chromium 159 | the first place tried is the one with more room | real keys at 390 and 320 px, 200%: the last entry whole in the window |
| At 320 × 568 and 200%, a scroll leaves 58 px of menu | none: opening it brings its row to the foot of the window | the trial of the report |

## Confirmation

- None in the project yet. Once a menu and a dialog are built, a browser test that scrolls with the menu open, reads what is blank, and brings each entry into the window at 200%.

## Critique

- The three findings are of the critics of `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`, the strongest being its finding 1. The fixes chosen here were tried by its lead, and no critic has read them: the crit of what is built does.

## Consequences

- The dialog is 540 px wide, and not 568, so an error of the length of the one drawn takes two lines.
- At 1440 px, with the first action in the middle of the window, the menu opens over it and blanks "Unit of time", where it would fit under.

## Revisit when

- A menu holds more entries than a window shows at 100% of text.
