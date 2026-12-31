<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0123. What the format lacks has one closed schema, and the faces and their weights are primitives

- Status: Accepted. Its members are confirmed, 2026-12-31, by the manager session on the user's delegation, and what a version promises holds their names and the address of their schema (ADR 0172)
- Date: 2026-12-24
- Area: `tokens`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- DTCG 2025.10 has no member for the ink, the figures, the ligatures, the trim and the balance of a text. The signed styles hold them in `$extensions`, under `io.github.andreaaazo.armorer`, and the official schema leaves that map open.
- 14 styles in five media write their family 59 times.
- The analysis: `.ai-docs/reports/designs/2026-12-24-type-tokens.md`, Choices 3 and 4.

## Drivers

1. No silent value (principle 11): a member written wrong is refused.
2. One source (principle 9).
3. The least to build (principle 10).

## Options

| Option | No silent value | One source | Least to build |
| --- | --- | --- | --- |
| Status quo: an open map, a face written in each style | no: `figure` for `figures` passes | no | nothing |
| A closed schema of the object, laid on each token by a test; faces and weights as primitives (chosen) | yes, at the test | yes | 43 lines of schema |
| A schema of a whole token file | yes, in the editor too | two schemas for one file | more (inferred) |
| Checks in Go alone | yes, at the test | the words live in the code | about as much (inferred) |

## Decision

- Chosen: `tokens/extensions.schema.json` closes the object, and its descriptions are the doc of each member. A work that adds a member adds it there, with its words.
- The faces are `primitive.family.*` and the weights `primitive.weight.*`, in `primitive.tokens.json`. A style names them, and never writes a face or a weight.
- Why it wins: on the second and the third driver. It loses to the schema of a whole file on one point: the editor does not mark the mistake.
- Details: `.ai-docs/reports/designs/2026-12-24-type-tokens.md` until the increment, then `.ai-docs/code/tokens.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the official schema takes any member there | never |
| A schema of a whole file | driver 3 | a token file names the official schema, and a test asks for it | people outside this repository wrote tokens |
| Checks in Go | driver 2 | inferred | the shape could not be said in a schema |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A keyword of the schema is lost | each refusal differs from an accepted token in one part | 23 faults seeded, 23 caught |
| A face that the project does not ship | the faces are compared with the list of the fonts, both ways | `TestFacesAreTheOnesOfTheProject` |

## Confirmation

- `TestExtensionsSchemaRefusesEachFault`, `TestExtensionsSchemaDescribesEveryMember`, `TestFacesAreTheOnesOfTheProject` and `TestStylesAliasTheirFaceAndTheirWeight`, with the increment that brings them.

## Critique

- `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`: no finding on this decision. Its critics read the closed schema and the primitives, and found both right: an unknown member, an empty part and another key are refused, and no style writes a face as a value. The strongest finding of the review is on ADR 0122.

## Consequences

- `media`, of the space and of the data, enters the same schema.
- The five members are a one-way door from 1.0.0. The user confirms them before.

## Revisit when

- DTCG gives a member to one of the five.
