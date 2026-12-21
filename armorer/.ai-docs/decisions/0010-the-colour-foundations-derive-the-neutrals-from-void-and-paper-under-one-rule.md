<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0010. The colour foundations derive the neutrals from Void Black and Paper White under one rule, and give 26 roles in light, dark and the Brand context

- Status: Superseded by 0014
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- The brief asks for the colour foundations of the chosen route, signed by the user (deliverable 3; ADR 0005, ADR 0007). ADR 0007 left two points to this sign-off: Paper White's roles and the categorical set. Report: `.ai-docs/reports/systems/2026-12-20-colour-foundations.md`.

## Drivers

1. A trace of the brand's hue over neutral grey (principle 5 of the brief, principle 20).
2. One rule, every value derived (principle 9).
3. Fidelity to route B (ADR 0007), and the cards' uses and refusals (ADR 0004).
4. ARC Gold at Lc 45 for objects (ADR 0006).

## Options

| Option | Trace | One rule | Fidelity | Gold |
| --- | --- | --- | --- | --- |
| Status quo: route B's hand values | kept | none: 15 values, shares 0.05 to 0.28 | itself | 92 pairs pass |
| Straight line from Void to Paper | lost in the mid greys (C 0.0074 at L 0.38) | one | mid greys near pure grey | 188 pairs pass |
| Tent: through Void, a peak of C 0.019 at L 0.40, and Paper (chosen) | kept (C 0.0183 at L 0.38) | one | within C 0.0031 of every hand value | 188 pairs pass |

## Decision

- Chosen (the user decided):
  - the neutral rule: H = 273.81 + 41 × (L − 0.1015) / 0.8919; C straight from (0.1015, 0.0087) to (0.40, 0.019), then to (0.9934, 0.00448);
  - steps on a grid of hundredths, only where a role uses one: 21 neutrals;
  - 26 roles in the themes light and dark. The Brand context is dark, with the page and the node's ring on Void Black, and defines no role of its own;
  - a brand colour is aliased only where its card names the use. The light raised face and the inverse text take `neutral.99`, not Paper White;
  - four grey data series, each with a label and a marker;
  - states under the violet's share, with an icon and a word;
  - one node per view, for one meaning.
- The sign-off, in the user's words: "Record the sign-off as approval of the colour architecture, neutral generation rules, semantic roles and colour relationships. The 188 passing contrast pairs establish colour-level verification. Full ARC Gold validation remains pending font qualification and the typography brief. Respect ADR 0006's provisional 18px minimum for content text and flag the current 16px specimens for the independent critique. Proceed to the full /direzione-critica before any implementation."
- Why it wins: the trace and the route under one rule. It loses to the line on simplicity by one parameter, accepted for the trace.
- Details: `.ai-docs/topics/colour.md`, "Foundations of the interface".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | one rule | 15 hand values that contradict each other | never as a system |
| Straight line | the trace | `ramp-sheet.png` of the report | readers did not see the trace (criterion 6) |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Four greys do not serve a dashboard | small multiples, or one series against the rest; a hue set only through contribution | the crit of a real chart |
| Violet spreads to links and navigation | the guideline, and a count of `mark.node` per rendered view | criterion 2, at each crit |
| Content text at 16 px, under the provisional 18 px | the pairs hold at 18 px (larger text needs less contrast); the size waits for the type brief | `/direzione-critica` and the type brief |

## Confirmation

- None yet: no token is in code. Then the rule, gamut, completeness and contrast tests of the report's plan.

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`: verdict revise. The strongest objections: the specimen sheet sets secondary ink at weight 400, failing ARC Gold (finding 1, blocking); and the data series outweigh the result, against the route (finding 2). Both accepted, for `/sistema-progetta`. The straight line, the runner-up both critics argued, stays rejected by the user's decision.

## Consequences

- The plan's five increments wait for that crit and for the user.

## Revisit when

- The crit finds the foundations do not hold; the type brief changes a size that a pair serves.
