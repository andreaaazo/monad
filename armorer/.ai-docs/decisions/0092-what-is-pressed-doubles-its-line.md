<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0092. What is pressed doubles its line

- Status: Superseded by 0142
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

In the second round of the space foundations a pressed button changed its ground and nothing else, and a pressed entry of a menu looked as one under the pointer: findings 7 and 20 of `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`. `.ai-docs/topics/design.md` says that a state is never told by a ground alone.

## Drivers

1. A press is seen without colour: in forced colours, and by who does not tell two greys apart.
2. Nothing moves and no size changes while one presses.
3. One rule for a button, an entry, a ring, a box and a row, with the tokens that exist.

## Options

| Option | Driver it loses on |
| --- | --- |
| The line doubles: two lines of `edge.active`, `edge.gap` between them (chosen) | none |
| The ground alone changes | 1 |
| The line moves inside by 2 px | 3: an entry of a menu has a single bar |
| The control turns over, its ink for its ground | 3: an ordinary button pressed looks as the first button at rest |

## Decision

- Chosen (the user decided, told its cost): at rest `edge.rest`, under the pointer `edge.active`, pressed two lines of `edge.active` with `edge.gap` between them. The first button, which is filled, draws them inside its edge, in the ink of its words.
- Why it wins: it is the only one of the four that holds on every driver, seen on five controls in light, dark and forced colours.
- Details: "What is pressed" of `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The ground alone | driver 1 | in forced colours no pixel changes from the pointer to the press, on a button, an entry and a ring | the system had no forced colours to honour |
| The line moves inside | driver 3 | tried on the entry: the bar stays the one of the pointer | there were no menu |
| The control turns over | driver 3 | tried: two buttons side by side change their rank | there were no first button |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A ring pressed, two thin circles, is taken for a ring chosen, one thick circle | it lasts as long as the press | `states-light.png` of the report, fourth row |

## Confirmation

- None in the project yet. In the report, a check compares each control at rest, under the pointer and pressed by its edges alone, with five planted faults. Once a control is built, the same in a browser test.

## Critique

- PENDING.

## Consequences

- No new token: the descriptions of `edge.active` and `edge.gap` say it.
- A link has no edge: its form under the pointer and pressed is for its component.

## Revisit when

- A control has no room for 6 px of lines inside its edge.
