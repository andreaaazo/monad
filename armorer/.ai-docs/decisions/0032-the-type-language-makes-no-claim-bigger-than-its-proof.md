<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0032. The type language makes no claim bigger than its proof: a claim is as tall as the lines that prove it, and stands beside them

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- The signed brief (ADR 0030) asked three typographic routes, explored apart and judged by a visual critic: `.ai-docs/reports/directions/2026-12-23-type-language.md`. The three share the faces (ADR 0029), the sizes and values of ADR 0031 and the colour foundations (ADR 0018), on the same words.

## Drivers

1. The proposition of the brief: the proof is as easy to read as the claim.
2. Its idea: nothing sinks, and one thing rises in each view.
3. Specific, from principle 20: an idea seen in the render without its explanation.
4. The cost to build as a system, from principle 10.

Constraints of the user: the four faces, the minimum sizes, and the owner's artwork respected.

## Options

| Option | Proof as easy as the claim | One thing rises: jump in Evidence, Brand | Idea seen without its explanation | Cost |
| --- | --- | --- | --- | --- |
| Status quo: no route | no rule beyond the minimum sizes | not set | no | none |
| A · Two lines, one size: ours and the other | under the claim, at 18 px | 6.2, 7.8 | only after its idea was named again (critic, before the fix: no) | a riser with optical corrections, an editorial rule |
| B · Every claim has its proof on the same line | on its baseline, joined by a hairline | 2.9, 6.2 | yes, and the most recognisable (critic) | about 120 lines of CSS, each heading written as a claim |
| C · No claim is bigger than its proof (chosen) | beside it, at the same height | 7.7, 7.7 | yes (critic) | one component, a formula with three steps, a script of about 40 lines |

## Decision

- Chosen: C (the user decided on 2026-12-23).
- Why it wins: its rule is one line that anyone can check by eye, it raises one thing the most on a page that proves, and it ties every large size to a proof. First in the ranking of the lead, who explored it, and of the visual critic. It loses to B on recognition with the name covered; accepted.
- Details: `.ai-docs/topics/design/type.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | each artefact would choose its own sizes | never |
| A | driver 3 | it lives on comparisons: in Brand and in the CV the pair is a form only | most pages of Monad compared two systems |
| B | driver 2 | the smallest jump in Evidence, and a slide more than half empty | recognition with the name covered weighed more than one thing that rises |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| On a phone the claim stands over its lines, and the equal height is not seen | `/sistema-progetta` designs the narrow view as a case of its own | its sign-off, on renders at 390 and 320 px |
| A large figure is a known form | never a figure without its lines beside it, and never more than four | the swap test at the first crit of the foundations |
| A writer adds lines to grow a claim | three steps only, and names and tasks at a fixed one | a check that refuses a claim with no proof |
| Long prose leaves the left half empty | the foundations design a page of prose | its render |

## Confirmation

- None automated yet: the tokens of the type do not exist. Once they do, a test that each large size is a step of the formula, and the criteria of the brief on each render.

## Critique

- `.ai-docs/reports/directions/2026-12-23-type-language.md`, "Independent critique": 23 findings, all accepted. The critic ranked C, B, A before the corrections, and did not see the corrected routes.

## Consequences

- The space takes its unit from the line of the text, 28 px, since the height of a claim is counted in lines.
- A result is written with its unit, sample, conditions and limits as the lines of its claim: there are no notes apart.
- The node of the colour route (ADR 0007) closes a claim with a measured proof, or marks the current choice, never after a name.

## Revisit when

- The task test of the brief shows that readers miss the comparison or the limits.
- The render at 390 px, designed again, does not carry the idea.
