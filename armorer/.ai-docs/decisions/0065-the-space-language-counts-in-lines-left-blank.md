<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0065. The space language counts in lines left blank: half a line ties, one says the next, two another thing, four another subject

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The signed brief (ADR 0063) asked three routes of space and shape, explored apart and judged by a visual critic: `.ai-docs/reports/directions/2026-12-24-space-and-shape.md`. The three share the colours (ADR 0018), the type and its rule (ADR 0032), the targets of ADR 0062 and the same words.

## Drivers

1. The proposition of the brief: what belongs together is seen before it is read.
2. Specific, from principle 20: an idea seen in the render without its explanation.
3. The brief: few lines of alignment, and the same rule in every medium.
4. The cost to build as a system, from principle 10.

Constraints: twice around a group (ADR 0064); no shadow, one density, corners free with a reason (ADR 0063).

## Options

| Option | What a distance says | Idea seen without its explanation | Lines of alignment in Evidence, in one view | Cost |
| --- | --- | --- | --- | --- |
| Status quo: no route | nothing | no | not set | each artefact chooses its own spaces |
| A · A gap is a line left blank (chosen) | the same thing, the next, another thing, another subject | yes (critic) | 2 | one value of line for each medium, four names, two scripts of about 50 lines, a seam placed on each page |
| B · Near or far, and nothing between | it goes with this, or it does not | yes, and the most recognisable (critic) | 2 | two values for each medium, widths chosen by hand for each claim |
| C · The gap narrows where it matters | what belongs, and what comes first | no (critic, before it was drawn again) | 4 | five values for each medium, a script of about 70 lines, a role for the page that recedes |

## Decision

- Chosen: A (the user decided on 2026-12-24).
- Why it wins: its idea is seen without its explanation, as the one of B is; it holds in six media with one seam; and it takes its unit from the type already signed, so type and space have one measure. First in the ranking of the lead, who explored C, and of the visual critic. It loses to B on recognition with the name covered, and to C on a comparison set on one line; accepted.
- Details: `.ai-docs/topics/design/space.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | the signed pages of the type set two claims nearer to each other than to their proof | never |
| B | drivers 1 and 4 | the small text is met before its claim, no distance says "a little less related", Evidence is 368 px longer | being recognised weighed more than reading in order |
| C | driver 2 | the critic saw "a tidy page with rounded corners"; in the pixels of the artwork the rule is weak, rank correlation −0.16 | the brand page and the tool weighed more than the page that proves |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It is the quietest of the three, near the sketch of the type route | the square, the seam and the whole or blank group are kept together | the swap test at the first crit of the foundations |
| The unit shows almost nothing against a step of 4 px at the size of use | the foundations measure it again and say what it is worth (criterion 8 of the brief) | their render of the two side by side |
| A group blanked under a menu leaves the page for a screen reader too | the foundations design what a cover hides, and for whom | a trial with a screen reader |
| The seam falls in a different place on each page | a rule for its place, and for windows between 390 and 1440 px | renders at each width |

## Confirmation

- None automated yet: the tokens of space do not exist. Once they do, a test that each space is one of the set, and the check of the groups of ADR 0064 on each render.

## Critique

- `.ai-docs/reports/directions/2026-12-24-space-and-shape.md`, "Independent critique": 23 findings, all accepted. The critic ranked A, B, C before the corrections, and did not see the corrected routes.

## Consequences

- The space takes its unit from the line of its medium: the scale and its names are for the foundations, which may change the numbers and not the rule.
- It measures distances and never heights: a control of 44 px or a line of Literata does not wait for a row. "Everything stands on the line" stays rejected (ADR 0063).
- What covers needs a script that knows its groups, and an ink for the page out of reach, which today is the one of what is disabled.

## Revisit when

- The study of the brief shows that readers tie a claim to the wrong proof.
- A medium comes whose text has no steady line.
