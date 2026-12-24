<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0061. The line that passes has a colour role of its own, and the line that stays is structure

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0042, then 0047, until 2026-12-24, when it met the default branch: the design and the review of the change mark role call it 0047, and the other reports of the motion 0042.
- By ADR 0058 a line that passes is ink, and a line that stays beside an open answer or round a dialog takes the colour of structure. The signed roles had none for the first, and the words of `color.border.structure` said "Evidence structure only: section rules, chart grids and axes, the frame of a cover", which leaves out the second: `.ai-docs/reports/systems/2026-12-24-motion-foundations.md`.

## Drivers

1. A role says one use, so that changing one does not change another, from principle 9.
2. No name without a need, from principle 10.

## Options

| Option | One use for each role | No name without a need |
| --- | --- | --- |
| Status quo: the ink of the text for the line that passes | no: changing the text changes the motion | yes |
| One role added, one widened (chosen) | yes, and structure holds what stays still | yes |
| Two roles added | yes, the most | no: the second copies the values of structure |

## Decision

- Chosen (the user decided on 2026-12-24):
  - `color.mark.change`, new: `neutral.20` in light, `neutral.95` in dark and in Brand;
  - `color.border.structure` keeps its values, and its words become "Structure: section rules, chart grids and axes, the frame of a cover, and the lines that stay beside an open answer or round a dialog". Its words live in `tokens/theme/`, and no ADR held them.
- Why it wins: it loses to two roles on driver 1 by little, since nothing asks the lines that stay to change alone.
- Details: `.ai-docs/topics/design/motion.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | a role of text on a thing that is no text | never |
| Two roles added | driver 2 | the same value in each view | the lines at rest had to be told from the rules of a table |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A line is too faint on a surface | at least Lc 45, on page, raised and pressed | 36 pairs measured in the report, the lowest 50.71: the line that stays, on pressed, in light. Each is a rule of `tokens/contrast.json` from the increment that brings the role; until then none holds the line that passes, nor the line that stays on pressed |

## Confirmation

- The two signed tables of `tokens/`, of the roles and of the pairs, from the increment that `.ai-docs/reports/designs/2026-12-24-change-mark-role.md` designs. No test holds the words of a role: the review compares them with this ADR.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`: ready with fixes. No finding against the role or its contrast, run again: 36 pairs, the lowest at Lc 50.71. The strongest on this decision: `design.md` still kept Flux Blue to rules and grids (finding 18), corrected.

## Consequences

- One-way door: a name and a wider meaning. Splitting the role later is an addition.

## Revisit when

- The first crit takes the lines at rest for the rules of a table.
