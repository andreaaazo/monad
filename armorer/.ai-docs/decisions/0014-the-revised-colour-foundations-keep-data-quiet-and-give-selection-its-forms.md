<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0014. The revised colour foundations keep data quieter than the result, give selection, disabled, placeholder and highlighted text their forms, and are proven on every combination

- Status: Superseded by 0018
- Supersedes: 0010
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- The crit of the first foundations asked for a revision (`.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`). This ADR replaces ADR 0010 and keeps its neutral rule, its grid, its Brand context and its rule for brand colours: `.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md`.

## Drivers

1. ARC Gold on every text as rendered, not only on a list (ADR 0006, principle 21).
2. The route's hierarchy: the result found first (criterion 3 of the brief; ADR 0007).
3. Selection and states, as deliverable 3 of the brief asks.
4. One source: the token files, read by a conformant resolver (ADR 0008).

## Options

| Option | Gold as rendered | Result first | Selection | One source |
| --- | --- | --- | --- | --- |
| Status quo: ADR 0010 | fails in the sheets (21 runs) | no: data near the ink | node only | values in code |
| The revision (chosen) | 644 runs, 0 failing; 242 pairs, 0 failing | yes (`lightness-evidence.png`) | node, check, reverse highlight, placeholder | files, conformant resolver |

## Decision

- Chosen (the user decided), over ADR 0010:
  - data series at the route's weight: light 0.41, 0.50, 0.58, 0.66; dark 0.70, 0.76, 0.81, 0.86;
  - `text.disabled` at 0.52 and 0.77; a new `text.placeholder` at 0.50 and 0.86;
  - a new `surface.highlight`: highlighted text in reverse, ink under paper;
  - several selected rows: the raised face with a check in ink. The node stays for the one current choice;
  - focus with a gap of the surface, measured against that surface;
  - `text.primary` up to 36 px, `text.display` above (dark now 0.90). Light `action.primary.pressed` at 0.38;
  - the CSS in two cascade layers, theme then context, so that it matches the Resolver in each of 18 combinations;
  - the contrast rules as data with a schema, so that no role goes unmeasured.
- Why it wins: it meets every finding the crit raised. It costs three roles and five neutral steps.
- Details: `.ai-docs/topics/colour.md`, "Foundations of the interface".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Gold as rendered, result first | the crit, findings 1 and 2 | never |
| A tint for highlighted text (`neutral.90`) | body Gold | Lc 85.2 under ink | Gold's body rule did not cover a selection |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Reverse highlight heavy in long text | a measured fallback (`neutral.86` under ink at 500) | a study with people, criterion 6 |
| Four dark series close in lightness | marker and label on every series | `data-dark.png` |

## Confirmation

- None in code yet. The plan's resolver, contrast, combination and render tests confirm it (run in scratch: all pass).

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations-2.md`: verdict revise. The strongest objection is that in dark the four-series chart leads to the wrong series, since `series.1` is the faintest (finding 2, critic A); with it, a CSS that diverges from the Resolver in nested subtrees (finding 7, critic B, reproduced). Both accepted, for `/sistema-progetta`; the highlight moves to a tint and text is measured at 18 px (the user left both to the agency).

## Consequences

- The plan's five increments wait for that crit.

## Revisit when

- The crit of this revision finds it does not hold; the type brief sets the roles of the four families.
