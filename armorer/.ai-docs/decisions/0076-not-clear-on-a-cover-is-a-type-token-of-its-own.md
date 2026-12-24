<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0076. "Not clear" on a cover is a type token of its own, `type.claim.unclear`

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0073 puts "Not clear" on a cover at 112 px. The other claims of a cover are 158 px, and no token of the type language holds 112. The design: `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`, "Tokens".

## Drivers

1. One source for each value: a size written in the code of a piece is seen by no other product (principles 9 and 12).
2. The name says what it is for, and no size (the grammar of ADR 0013).
3. The fewest names that become a one-way door (principle 17).

## Options

| Option | One source | The name says its use | New names |
| --- | --- | --- | --- |
| Status quo: 112 px in the code of the cover | no | — | none |
| `type.claim.unclear` (chosen) | yes | yes: the claim, when it is not clear | one |
| `type.verdict` | yes | in part: "36% less" is a verdict too | one |

## Decision

- Chosen: `type.claim.unclear`, in the context cover alone (the user decided). Barlow Medium, 112 px, tracking -1.12 px, line height 1, the ink of a claim, the space between its two words natural.
- On a slide and on an A4 page "Not clear" keeps the size of the other claims, and the token does not exist there.
- Why it wins: on driver 1 against the status quo, on driver 2 against `type.verdict`. It costs one name; accepted.
- Details: `.ai-docs/topics/design/composition.md`, "Canvases".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the cover would hold the only size with no token | the size were computed from others |
| `type.verdict` | driver 2 | every claim of a result gives a verdict | a second verdict with a size of its own came |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A slide asks for a token that only the cover has | the reader of the tokens names the context where it is missing | none yet. A token that points to one its view lacks is refused by increment 1; a direct request, by increment 2, the first code that asks by name (the user decided, 2026-12-24) |
| Once published, the name is a one-way door | it ships in 0.x, before the first consumer | the plan of the report |

## Confirmation

- `check.mjs` in the source of the report compares the size as drawn with the token; "Not clear" at 158 px, and on two rows, are two of its faults, both caught. They become tests with the tokens.

## Critique

- No critic has read this decision: the second crit was the last of the design, and the crit of what is built sees it.

## Consequences

- The type tokens of the cover have one more role, which the type foundations take.

## Revisit when

- The column of a cover is wide enough for "Not clear" at the size of a win.
