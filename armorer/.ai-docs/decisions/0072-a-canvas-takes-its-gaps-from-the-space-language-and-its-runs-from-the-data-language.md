<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0072. A canvas takes its gaps from the space language and its runs from the data language

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: Claude, approved by user

## Context

- ADR 0065 names seven measures for each canvas, a slide, a cover or an A4 page, and computes the rest. Two measures were computed badly: the gap between two groups of the label was one line, and on a cover half a line, written in the code for the cover alone; a run was three times the tie, a rule of this work alone.
- Since then the space foundations gave four distances, half a line, one, two and four, and the data foundations gave the run its own tokens. Both are in other worktrees, not merged. The crit, `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, finding 15; the design: `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`.
- This ADR wins on the line of ADR 0065 that says "a gap is blank lines, by the space language".

## Drivers

1. One source for each value (principles 9 and 12).
2. A new medium gives values, and no rule (principle 10).
3. The fewest names that become a one-way door (principle 17).

## Options

| Option | One source | A new medium gives values only | New names |
| --- | --- | --- | --- |
| Status quo: half a line, written for the cover | no | no | none |
| The smallest distance of the space language that is not narrower than the white between two lines | yes | yes | none |
| An eighth token, `layout.gap` | two that can disagree | yes | one |

## Decision

- Chosen: the gap between two groups is the smallest of the four distances that is not narrower than the white between two lines of the text, which is the line less the height of its capitals. As seen, two groups then stand at least twice that white apart. It gives 56 px on a slide, 35 on a cover, 25 on A4. The title of an A4 page stands four lines, 100 px, over its first finding.
- The runs, the space between them and the thin lines are the tokens of the data foundations; two groups part by one empty lane. The step and the tie stay those of ADR 0065.
- Why it wins: on all three. The values are the ones already seen and signed.
- Details: `.ai-docs/topics/design/composition.md`, "Canvases".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | `if name == "cover"` in the first round | never |
| An eighth token | drivers 1 and 3 | the value follows from two others | a medium needed a gap that no rule gives |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The space foundations change their distances: their crit says "revise" | the gap follows them; its finding 21 is on slides and covers, whose `page.*` takes the values of a window, which no canvas reads | `check.mjs` measures the gaps on every piece |
| Those tokens ship later | the increments wait for them | the plan of the report |

## Confirmation

- `check.mjs` in the source of the report compares each gap with the tokens; a gap moved by hand is one of its faults. It becomes a unit test with the tokens.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, "ready with fixes". The strongest finding, the nineteenth, accepted: the rule takes a distance by its size, and on a cover it lands on the one that means "the parts of one thing". On a slide half a line is 28 px against 29.8 of white, so a small change of the line would halve the gap. ADR 0077 names the distance, and wins on that line.

## Consequences

- The composition is built after the tokens of the type, of the space and of the data.

## Revisit when

- A new medium whose rule gives a gap that does not look right.
