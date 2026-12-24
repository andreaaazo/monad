<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0077. The gap between the groups of a canvas is `space.next`, by its name, and a cover takes `space.within`

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: Claude, approved by user

## Context

- ADR 0072 chooses the gap between two groups of the label by size: "the smallest of the four distances that is not narrower than the white between two lines of the text". On a cover that rule lands on `space.within`, which means "the parts of one thing". On a slide half a line is 28 px against 29.8 of white, so a small change of the line would halve the gap. `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, finding 19.
- This ADR wins on that line of ADR 0072. The rest of it holds.

## Drivers

1. A token is chosen by what it means, not by its size (the grammar of the space language).
2. A small change of one value never halves another.
3. The six lines of a cover stay on its floor of 518 px, with the address apart from the name.

## Options

| Option | By meaning | Stable | The cover holds |
| --- | --- | --- | --- |
| Status quo: the smallest that is not narrower than the white | no | no | yes |
| `space.next` everywhere | yes | yes | no: at 70 px the address stands 12 px from the name |
| `space.next`, and `space.within` on a cover as a stated exception (chosen) | yes, but for one medium that says so | yes | yes |

## Decision

- Chosen: the gap is `space.next`, 56 px on a slide and 25 on an A4 page. A cover takes `space.within`, 35 px, and its layout says so by name.
- Why it wins: on drivers 1 and 2. It loses a part of 1 on the cover; accepted, since the other way loses the cover. No value seen changes.
- Details: `.ai-docs/topics/design/composition.md`, "Canvases".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | 28 px against 29.8 | never |
| `space.next` everywhere | driver 3 | the cover drawn at 70 px | a cover had fewer lines, or more height |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A second medium asks for its own exception | an exception is one line of its layout, with its reason | none: a review reads it |

## Confirmation

- `check.mjs` in the source of the report compares each gap with the distance named; a gap moved by hand is one of its faults, caught. It becomes a unit test with the tokens.

## Critique

- No critic has read this decision: the second crit was the last of the design, and the crit of what is built sees it.

## Consequences

- A new medium takes `space.next` with nothing written, or states its exception.

## Revisit when

- The space language gives another name to the distance between two groups.
