<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0012. The first persistent consumer, Figma or code, moves Armorer to 1.0.0, and the sync to Figma keeps each variable's identity across updates and renames

- Status: Accepted
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- ADR 0011 starts the deprecation policy at "the first product built on it". The crit of
  the colour foundations found that Figma Variables, generated from the tokens by the
  plan's increment 5, are bound in Figma designs before any product exists. A rename at
  0.x would then break those bindings with only a changelog (finding 13 of
  `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`). This ADR
  wins on that line of ADR 0011: what counts as the first consumer.

## Drivers

1. Whatever is built on Armorer survives every release, in code and in Figma (principle 17).
2. Nothing protected before something depends on it (principle 10).

## Options

| Option | Survival | Cost before a consumer |
| --- | --- | --- |
| Status quo: ADR 0011, a product only | a Figma binding breaks at a 0.x rename | none |
| The first persistent consumer, Figma or code (chosen) | yes, from the first persistent use | experimental syncs stay free |
| Figma's first sync of any kind | yes | every trial sync freezes the names |

## Decision

- Chosen (the user decided):
  - Figma is a consumer once its variables are first used in persistent production designs or in published libraries. Experimental synchronization and validation stay possible during 0.x.
  - The first persistent consumer, Figma or code, moves Armorer to 1.0.0 and starts the deprecation policy of ADR 0011.
  - The synchronization keeps each existing Figma variable's identity across updates and renames, and never deletes and recreates a variable without need. It verifies that the bindings hold, and gives an explicit migration for each breaking change.
- Why it wins: it protects the first real dependency, whichever tool holds it. It loses nothing on trials.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | survival of Figma bindings | the plan's increment 5 | Figma were never synchronized |
| Any first sync | principle 10 | trials would freeze names | trials were never needed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A sync recreates variables and loses bindings | the mechanism keeps variable identity by rule | a test of increment 5: a rename keeps the variable's identity and its bindings |
| A persistent use in Figma goes unnoticed | the owner names the first persistent consumer in "System" | the review of increment 5 |

## Confirmation

- None yet: no sync exists. Then the identity and binding test of increment 5.

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`: the system critic's finding that Figma is a consumer before 1.0.0 (finding 13), answered here by the user.

## Consequences

- Increment 5 needs a mechanism that can keep variable identity; one that cannot is rejected.

## Revisit when

- The first persistent consumer appears.
