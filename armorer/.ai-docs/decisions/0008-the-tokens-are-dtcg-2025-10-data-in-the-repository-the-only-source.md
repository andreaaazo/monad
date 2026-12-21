<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0008. The tokens are DTCG 2025.10 data in the repository, the only source, and code and Figma Variables are generated from them

- Status: Superseded by 0024
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- The colour foundations needed a format and a single place for their values. No ADR had set either, and `.ai-docs/topics/design.md` held the question as an open point: `.ai-docs/reports/systems/2026-12-20-colour-foundations.md`.

## Drivers

1. One source, every derived value computed (principles 9 and 12).
2. A schema to check against, and descriptions that become the documentation (principle 3).
3. OKLCH kept at full precision (`.ai-docs/craft.md`, Colour; `.ai-docs/topics/colour.md`).
4. Light, dark and the Brand context expressed as data, not as code.

## Options

| Option | One source | Schema | OKLCH | Themes and contexts |
| --- | --- | --- | --- | --- |
| Status quo: no tokens | none | none | n/a | none |
| DTCG 2025.10 files in the repository (chosen) | yes; code and Figma Variables generated | official JSON Schemas; 5 of 5 files valid (sure, run) | `colorSpace: oklch` components | Resolver module: modifiers `theme` and `context` |
| Plain CSS custom properties | yes for the web only | none | as `oklch()` text | by hand, per platform |
| Figma Variables as the source | yes, in Figma | none in CI | Figma stores sRGB | modes in Figma; CI cannot read them |

## Decision

- Chosen: the DTCG Format, Color and Resolver modules 2025.10, as `.tokens.json` files and one `.resolver.json` in the repository. The source holds OKLCH and no `hex`; every output, Figma Variables included, is generated from it (the user decided).
- Why it wins: one checked source with OKLCH and themes as data. It loses on tooling maturity: the Resolver is new, and no importer was tried.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | one source | no roles | never |
| Plain CSS | schema, themes | no type, no description, the web only | the system shipped to the web alone |
| Figma Variables | one source checked in CI | CI cannot read Figma | Figma became the only place of work |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A tool reads the Resolver otherwise | the generator implements its order, and refuses a permutation that differs from the three views | the completeness test of the report's plan |
| Figma drifts from the repository | Figma Variables generated, never edited | a drift check, chosen with the mechanism (increment 5) |

## Confirmation

- None yet: no token is in code. Once it is, the schema validation and the byte check of the generated files fail when the code leaves this decision.

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`: the strongest objection is that the generator's check of the Resolver is tautological, since it never reads the token files or `armorer.resolver.json` (finding 9, critic B, reproduced). Accepted: the risk mitigation above does not hold until the generator reads the files.

## Consequences

- A validator and a generator, pinned, enter the project with the first increment.

## Revisit when

- DTCG publishes a version that changes the format or the Resolver.
