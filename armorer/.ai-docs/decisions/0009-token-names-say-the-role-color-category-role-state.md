<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0009. Token names say the role: `color.<category>.<role>[.<state>]`, over primitives named by brand label, lightness and hue

- Status: Accepted
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- Names are what products build against: a rename is a one-way door once a product uses them (principle 17). The brief asks that names say the role (ADR 0005): `.ai-docs/reports/systems/2026-12-20-colour-foundations.md`.

## Drivers

1. A name says the role, never a hue, a size or a product (ADR 0005, "token names say the role").
2. A new need finds its place with no new rule (generativity, `.ai-docs/crit.md`).
3. Valid DTCG names: no `.`, `{`, `}` or leading `$` in a name.

## Options

| Option | Says the role | Generative | Valid DTCG |
| --- | --- | --- | --- |
| Status quo: route B's `surface/page` | yes | no state part | `/` is a group of nothing in DTCG |
| `color.<category>.<role>[.<state>]` (chosen) | yes | eight categories, a state part, `$root` for the rest value | yes |
| Property, role, emphasis and state, as Atlassian | yes | finer | yes, but four parts for 26 roles |

## Decision

- Chosen (the user decided):
  - roles: `color.<category>.<role>[.<state>]`, with the categories surface, text, border, mark, focus, action, state and data. A role with states keeps its rest value in `$root`;
  - primitives: `primitive.brand.<Figma label>`, `primitive.neutral.<L × 100>` and `primitive.chromatic.<H rounded>.<L × 100>`. Integers stand in names, and the exact values live in `$value`;
  - a name never holds a hue word, a size in pixels or a product.
- Why it wins: it says the role in three parts, with room for a state. It loses on granularity to the four-part grammar, accepted for 26 roles.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | states, DTCG | no state part | never |
| Four parts | simplicity | 26 roles need no emphasis level | roles grew past a few dozen per category |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A name drifts from the grammar | a test matches every name | the grammar test of the report's plan |

## Confirmation

- None yet: no token is in code. Then the grammar test.

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`: the strongest objection is that some names stretch the grammar: an ordinal in `data.series.<n>`, `border.control.hover` serving pressed (finding 19, critic B, minor). Accepted, to settle before 1.0.0.

## Consequences

- CSS names follow: `--color-surface-page`.

## Revisit when

- A category is needed that the eight do not hold.
