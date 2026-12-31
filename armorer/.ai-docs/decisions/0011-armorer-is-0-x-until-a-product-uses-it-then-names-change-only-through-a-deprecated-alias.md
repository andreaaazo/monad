<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0011. Armorer is 0.x until a product uses it; from 1.0.0 a name changes only through a deprecated alias kept for one major version

- Status: Accepted
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- Token names and meanings are a published interface: a rename or a removal is a one-way door for each product built against them (principle 17). No product uses Armorer yet: `.ai-docs/reports/systems/2026-12-20-colour-foundations.md`.

## Drivers

1. A product built on Armorer survives every release (principle 17).
2. Nothing speculative while no product exists (principle 10).

## Options

| Option | Products survive | Cost with no product |
| --- | --- | --- |
| Status quo: no policy | no rule | none |
| 0.x until a product, then deprecation (chosen) | yes, from 1.0.0 | a changelog line per rename |
| 1.0.0 at the first build | yes | an alias and a test per rename, with no one to protect |

## Decision

- Chosen (the user decided):
  - 0.x while no product uses Armorer: a rename needs only its changelog;
  - 1.0.0 with the first product built on it: a new token is a minor version; a changed value with the same meaning is a patch, with its pairs measured again and its renders compared;
  - a rename, a removal or a change of meaning is a major version. The old name stays as an alias marked `$deprecated`, for one major version, with its migration and a test that the alias resolves.
- Why it wins: the protection starts when there is something to protect. It loses nothing for products, which do not exist before 1.0.0.
- Details: `.ai-docs/topics/design.md`, "System". An exception, for five members of a style in the views whose name the Design Tokens format may take: ADRs 0135 and 0172.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | product survival | no rule for a rename | never |
| 1.0.0 at once | principle 10 | no consumer | a product adopted Armorer at its first build |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A product adopts a 0.x version unseen | the first consumer is named in "System" and moves the version to 1.0.0 | the review of that product's change |

## Confirmation

- None yet. From 1.0.0, the test that each deprecated alias resolves.

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`: the strongest objection is that Figma Variables bound in designs are a consumer before 1.0.0 (finding 13, critic B). The user answered with ADR 0012, which wins on what counts as the first consumer.

## Consequences

- The changelog starts with the first increment.

## Revisit when

- The first product builds on Armorer.
