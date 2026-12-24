<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0097. The tokens of the type are named by role, with one value for each medium

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0037 until 2026-12-24, when it met the default branch.
- The roles of ADR 0096 become tokens in DTCG 2025.10 (ADR 0024). From 1.0.0 their names are a one-way door (ADR 0011). One role has other values on a phone, on A4, on a slide and on a cover, and the format has no place for digits, trim or ligatures. The analysis: `.ai-docs/reports/systems/2026-12-23-type-foundations.md`, "Tokens".

## Drivers

1. The least to choose, and no size to pick by eye (ADR 0094).
2. One source for a role (principle 9).
3. No silent fallback (principle 11): a canvas never takes a size of the screen unseen.

## Options

| Option | No size to pick | One source | No silent fallback |
| --- | --- | --- | --- |
| Status quo: no tokens | no | no | no |
| `type.<role>`, `claim` by the lines of its proof, a modifier `medium` (chosen) | yes | yes | yes: a sheet, a slide and a cover value every role |
| `type.claim.small`, `medium`, `large` | no: the size comes before the words | yes | yes |
| A size scale of its own beside the roles | no: a size can be used with no role | no: two names for one value | yes |
| A second resolver document for the type | yes | no: `context` declared twice | yes |

## Decision

- Chosen (the user decided): `type.<role>`, and `type.claim.2`, `.3`, `.4`, where the number is the lines of the proof. A name never holds a size, a face, a weight or a product.
- `medium` is a third modifier of the one resolver document, after `context`: `wide`, the default, `narrow`, `sheet`, `slide`, `cover`.
- Each role is one `typography` token. Families and weights are primitives; sizes are not, on purpose. Windows are in `rem`, canvases in `px`.
- What the format cannot hold stands in the same token, in `$extensions`, under one key with a schema of ours.
- Why it wins: it is the only one that meets the three drivers. It loses on habit: whoever knows other systems looks for small and large.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | all | sizes are written by hand on each page | never |
| Claims by size | driver 1 | ADR 0094 fixes the words before the size | claims had no proof to count |
| A size scale | drivers 1 and 2 | `reports/research/2026-12-23-landscape-type-foundations.md` | components needed a size with no text role |
| A second resolver document | driver 2 | the title depends on `context` and on `medium` | the type had no context |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A name proves wrong after 1.0.0 | an alias with `$deprecated` for one major version | the reader has to read `$deprecated` before 1.0.0; until then a hope |
| Another tool drops `$extensions` | the five standard members alone give the right size and line | the prototype takes the official schemas |
| `narrow` forgets a role that changes | the values of each combination are signed | a unit test of the 15 combinations, planned; the prototype has 195 values and 0 faults |

## Confirmation

- None automated yet: the reader of the tokens refuses these types today (ADR 0023). The first increment of the plan makes it read them.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`: ready with fixes. Its strongest finding: a value for a medium replaces the whole token, and four of the five media lost figures, trim and ligatures (finding 4). The names and the media stand.

## Consequences

- The reader takes four new types and keeps `$extensions` whole, as ADR 0023 foresaw.
- A new role or a new medium is an addition; a new medium values every role.

## Revisit when

- The DTCG format gains a place for figures, trim or a letter spacing in em.
