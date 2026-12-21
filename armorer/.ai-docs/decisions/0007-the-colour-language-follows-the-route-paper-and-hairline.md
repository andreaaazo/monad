<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0007. The colour language follows the route Paper and hairline: paper under Paper White, structure in Flux Blue hairlines, ink text, one ringed violet node at the joint

- Status: Accepted
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- The signed brief (ADR 0005) asked three chromatic routes, explored apart and judged by
  a visual critic: `.ai-docs/reports/directions/2026-12-20-colour-language.md`. All
  three pass ARC Gold by APCA 0.1.9 (ADR 0006) on the same content.

## Drivers

1. The proposition of the brief: a technical reader finds what matters first.
2. Specific, from principle 20: the swap test of `.ai-docs/crit.md`.
3. The meanings and refusals of the five colour cards (ADR 0004).
4. The cost to build as a system, from principle 10.

Constraints of the user: the brief and its accessibility target (ADR 0005, ADR 0006).

## Options

| Option | Result found first | Swap test | Cards kept | Cost |
| --- | --- | --- | --- | --- |
| Status quo: no route | no roles (sure) | n/a | n/a | none |
| A · Engineered Field: one hue at measured shares, the crest a lit line | yes, by a lit rule beside the result | holds in dark, weak in light (critic) | yes, once the lines moved to hue 273.81 | low: one hue, five shares |
| B · Paper and hairline (chosen) | yes, the node pins the 100% joint and the sentence continues from it | holds: each brand colour in its card's role (critic) | yes, once Flux Blue drew structure only and Delete lost its fill | about 23 roles from one hue rule; a three-layer node |
| C · Instrument: a grey ladder, violet as the needle | yes, by a large readout | fails (critic) | yes | lowest |

## Decision

- Chosen: B (the user decided on 2026-12-20).
- Why it wins: the strongest on the proposition and on specificity, first in the
  ranking of the lead and of the visual critic. It loses to A on coherence with the
  cover: its Brand moment is its weakest part; accepted.
- Details: `.ai-docs/topics/design.md`, "Direction".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | result found first | no roles | never |
| A | specificity in light | the critic: "light UI near-ordinary" | the Product appearance settled on dark, and covers weighed more than pages |
| C | specificity | the critic: "the grey plus accent the brief rejected" | a test with the mark covered proved it recognisable |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Thin character in Product without the node and the rules | the node and the Flux Blue grid kept in every view that has a structure | the crit of `/direzione-critica` on the foundations |
| The joint exists only where a rule meets the result | `/sistema-progetta` designs the node's place in views with no chart | its sign-off |
| Paper White as raised face and inverse, beside its card's refusal of an automatic token | `/sistema-progetta` names those roles and the user signs them | its sign-off |
| Charts with several series need a categorical set | designed by `/sistema-progetta` with ink tints and shapes | its sign-off |

## Confirmation

- None automated yet: tokens do not exist. Once they do, the contrast tests of ADR 0006
  and the renders compared with this route's.

## Critique

- `.ai-docs/reports/directions/2026-12-20-colour-language.md`, "Independent critique":
  13 findings, all accepted; for B, Delete filled at rest and Flux Blue on every rule,
  both fixed before the choice.

## Consequences

- `/sistema-progetta` designs the colour foundations of route B.

## Revisit when

- The crit of the foundations finds the route does not hold; the user changes the brief.
