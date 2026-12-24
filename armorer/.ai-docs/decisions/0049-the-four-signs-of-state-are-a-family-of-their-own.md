<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0049. The four signs of state are a family of their own, on the rules of the set

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The brief asks "one hand": told that four of the 18 icons come from another hand, a critic finds at most one. A reader with no context found all four, with the marks already corrected: `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`, finding 5.
- The same crit found that "!" and "i" close up at scale 1 (finding 4). This ADR wins on criterion 8 of the brief, and on the drawings of `warning` and `info` signed with ADR 0046.

## Drivers

1. The four states are told apart with no colour (the brief, principle 21).
2. The signs keep the character of the route (principle 20).
3. The 18 icons look of one family (the brief).

A constraint of the user: the outlines of the road, and only the error solid (ADR 0045).

## Options

| Option | Told apart | Character | One family |
| --- | --- | --- | --- |
| Status quo: the criterion as written | yes | kept | missed: 4 found of 4 |
| A family of its own, on the rules of the set (chosen) | yes | kept | stroke, ends and corners as the set; the outlines stand out |
| The error in line, the information in a ring or a square | less: at 18 px an octagon beside a circle measures 0.84 to 0.94, limit 0.75 | lost | nearer |
| Only a larger check and "!" | yes | kept | still missed: the octagon and the board are found first |

## Decision

- Chosen (the user decided): criterion 8 becomes "stroke, ends and corners do not tell another hand; the outlines may". In `warning` and `info` the gap between dot and stem goes from 1 to 1.5 of the grid.
- Why it wins: drivers 1 and 2. It loses on driver 3, accepted: a state is not an action, and may be seen as another kind of sign.
- Details: `.ai-docs/topics/icons.md`, "The signs of state".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 3, with no way to meet it | reader C: the solid octagon at 80%, the board at 75% | the route had asked for four outlines alike |
| The error in line, the information in a ring | drivers 1 and 2 | ADR 0042, the measures of the octagon in line | colour could carry the state alone |
| A larger check and "!" | driver 3 all the same | reader C found those two last, at 60 and 50% | the first two were not found |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| At 18 px and scale 1 the "!" opens only in part | the triangle says it, and the sentence | A and C named it at 97% or more |
| The signs drift from the set | they keep its grid, stroke, ends and corners | the test of likeness, in increment 2 of `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md` |

## Confirmation

- None yet: no icon is in the repository. The test of likeness of ADR 0045, at 16, 18 and 20 px.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`. Strongest objection, A3: "The low board is the real outlier." Put to the user with the answers of reader C, and accepted.

## Consequences

- `warning` and `info` are drawn again in `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md`; the worst pair stays 0.66.

## Revisit when

- People who are asked do not name the board as information.
