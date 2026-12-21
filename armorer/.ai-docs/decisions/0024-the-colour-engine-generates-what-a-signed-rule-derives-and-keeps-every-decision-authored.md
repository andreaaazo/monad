<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0024. The colour engine generates what a signed rule derives, keeps every decision authored in DTCG, checks roles by constraints, and writes their provenance apart

- Status: Accepted
- Supersedes: 0008
- Date: 2026-12-21
- Area: `design`
- Decided by: user

## Context

- ADR 0008 made hand-written DTCG files the only source. The 22 neutral primitives are derived by a signed rule, yet were copied by hand and held by a test, against principles 9 and 12.
- The user asked for a procedural colour engine, preserving the signed values and the immutable anchors, and for ADRs 0008 and 0023 to be re-evaluated: `.ai-docs/reports/research/2026-12-21-landscape-procedural-colour-engine.md`, then `.ai-docs/reports/systems/2026-12-21-colour-engine.md`.
- This ADR wins on one line of ADR 0023: `armorer/tokens/` holds decisions, rules and generated files, each in its own folder. The rest of ADR 0023 stands, its DTCG reader included.

## Drivers

1. The signed palette reproduced exactly (the user's condition).
2. A derived value computed, never copied; generated apart from hand-written (principles 9 and 12).
3. Essential only (principle 10).

## Options

| Option | Exact | Principles 9 and 12 | Essential |
| --- | --- | --- | --- |
| Status quo: everything hand-written | yes | no | yes |
| Decisions authored in DTCG; the neutrals generated from their rule (chosen) | yes: 22 of 22 | yes | one rule file, one generator |
| One specification of Armorer's own, DTCG as output only | yes | yes | a new schema for 75 decisions DTCG already expresses |
| Roles solved from targets | no: a fair solver kept 14 of 50 pins, and missed three hierarchy constraints | yes | a solver |

## Decision

- Chosen (the user decided on 2026-12-21):
  - **Authored, by hand, in DTCG:** the anchors, the chromatic steps, the role pins per theme and context, the resolver document, the contrast rules and the constraints. The neutral rule's parameters sit in a file of their own, with its schema.
  - **Generated:** the neutral primitives, from that rule, for the steps the roles reference, into a committed DTCG file, marked as generated and checked in line; then the resolved permutations, the pair matrix, the provenance, CSS and Figma.
  - **Roles stay authored.** Order, distinct states and every pair on every ground are checks that fail, never corrections.
  - **Provenance** goes in a generated file: each token's kind, source and rule, with its measured properties. No hand-written description carries a measure.
  - **Deferred, not rejected:** generation from seeds, roles from targets, chromatic steps from a rule. Each has a trigger and no abstraction.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | the rule regenerates the 22 neutrals exactly | — |
| A specification of our own | driver 3 | 75 of 97 tokens are decisions DTCG already expresses | most values became rule-derived |
| Roles from targets | driver 1 | 14 of 50 pins kept. All 261 pairs pass, but three of the constraints that the signed values hold do not: `text.primary` over `text.secondary` by ΔLc 9.6 in light and 8.2 in dark, where 10 is asked, and in dark `action.primary` hover and pressed one step of L apart, where 4 are asked (`source/constraints.txt` of the report). Its script was not given those thresholds, so this is the result of this solver, not a limit of every one | pins could not follow a new surface or context |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A generated file edited by hand | it says it is generated, and a check keeps it in line | the check, in the fast checks and CI |
| A constraint blocks a wanted decision | constraints are authored data, each set against the signed value it guards | its test on the signed values |

## Confirmation

- The unit test of the 22 generated neutrals against the signed values, and the check that keeps the generated files in line.

## Critique

- `.ai-docs/reports/systems/2026-12-21-colour-engine.md`: normal level, the visual critic read the comparison. Its strongest objection: the first procedural variant was a strawman. Answered by a target solver with hierarchy and ground constraints: it passes all 261 pairs and keeps 14 of 50 pins. The user decided on its first form, whose script had three faults, corrected since, and confirmed the decision on the corrected one on 2026-12-21, naming the three constraints it still misses, which the report leaves out of its prose. The solver stays a future alternative, under the trigger below.

## Consequences

- `armorer/tokens/` gains `rules/` and `generated/`. The resolver document lists the generated set.
- The descriptions of the primitives lose their measures, with a line in the changelog.

## Revisit when

- A surface or context the pins cannot follow; a second palette accepted by the model of contribution; a family of chromatic steps per hue.
