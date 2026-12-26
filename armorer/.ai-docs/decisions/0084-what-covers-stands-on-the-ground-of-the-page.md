<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0084. What covers stands on the ground of the page, told by a 2 px edge and by blank space, and the page behind a dialog takes the ink of what is disabled

- Status: Superseded by 0143
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

No colour role was defined for the ground of a menu or a dialog, nor for the page behind a dialog, and ADR 0080 leaves out shadows. The analysis: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`, "What covers".

## Drivers

1. What is on top is told in light, dark and forced colours, from the brief.
2. A published meaning is not changed without need, from principle 17.
3. Nothing speculative, from principle 10: no role that no other need asks for.

## Options

| Option | Told in forced colours | Signed meanings | New roles |
| --- | --- | --- | --- |
| Status quo: no ground defined | no | kept | 0 |
| The ground of the page (chosen) | yes, by the edge | one grows wider: `color.text.disabled` | 0 |
| The raised ground | yes, by the edge | broken: raised is "never under body text"; and `color.text.disabled` grows wider | 0 |
| A ground of its own | yes, by the edge | kept | 2 or more, with their pairs |

## Decision

- Chosen (the user decided): `color.surface.page` under what covers, with an edge of `edge.active` in `color.border.control`; the groups it would cut go blank whole; behind a dialog the text takes `color.text.disabled` and the edges are dashed. That role now says "does not answer now".
- Why it wins: it needs no new role, and fields and buttons still stand out on it. It loses to the raised ground on how much it lifts in light; accepted.
- Details: `.ai-docs/topics/design/space.md`, "What covers".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The raised ground | driver 2 | `choice-cover.png` of the report; its description in the tokens | its meaning were opened again |
| A ground of its own | driver 3 | the edge alone tells the cover in the three modes | a cover had to stand over another cover |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The page behind a dialog cannot be read: Lc 61 to 70, where text to be read needs 75 | what must be read while deciding does not use a dialog | `source/trials/contrast.txt` of the report |
| A screen reader loses a blanked group | it goes blank by opacity, and stays in the accessibility tree | the tree was read; a trial with a screen reader is still to do |
| A page does not mark its groups, or runs no script | the cover keeps its edge and ground, and may cut a word | seen in a render with no script |

## Confirmation

- None in the project yet. Once a menu is built, a browser test that it stays in the window and that each group near it is blank, resized too.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`, verdict "revise". The strongest finding, A1, accepted: a group blanked by opacity alone still takes focus and clicks while nobody can see it. The ground and the edge hold; blanked groups must not answer, and the menu closes when the focus leaves it.

## Consequences

- The description of `color.text.disabled` changes when the tokens of space enter, with a line in the changelog.
- A page that opens a cover marks its groups.

## Revisit when

- A product opens a cover over another cover.
