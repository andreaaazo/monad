<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0018. The colour foundations, third round, are measured where the reader meets them: at 18 px, in every combination and nesting the system supports, and on the pages as rendered

- Status: Accepted
- Supersedes: 0014
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- The crit of the second round asked for a revision (`.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations-2.md`). This ADR replaces ADR 0014 and keeps its neutral rule, grid, roles and reverse highlight: `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`.

## Drivers

1. The reader finds the result first in every theme (criterion 3 of the brief).
2. ARC Gold and Lc 45 as rendered, in every supported combination (ADR 0006).
3. One source read as the DTCG Resolver says, or refused by name (ADR 0008).
4. Nothing speculative (principle 10).

## Options

| Option | Result first | Gold as rendered | Resolver | Speculation |
| --- | --- | --- | --- | --- |
| Status quo: ADR 0014 | no in a dark four-series chart | text only, by hex | forms dropped silently | none |
| The third round (chosen) | yes: a single-series role, and series ordered by contrast | text by declared use and graphics composited: 832 and 972, 0 failing | follows it, or refuses `$extends` and `$ref` values by name | nesting limited to what views need |
| The third round with full nesting and full Format support | yes | yes | all forms | resets and forms no file uses |

## Decision

- Chosen (the user decided):
  - `color.data.series` for one series at the route's weight; `series.1` to `.4` from strongest to faintest in both themes;
  - text pairs measured at 18 px, the content minimum of ADR 0006. Dark placeholder at `neutral.77`; a placeholder is a hint;
  - the highlight stays in reverse: a tint fails Lc 45 against the page, and the highlight is the selection's only cue;
  - focus with a 2 px gap of the surface, outside a control and inside a row;
  - forced colours honoured: the node drawn with an edge, rules and bars in `CanvasText`, disabled text in `GrayText`;
  - nesting supported for a Brand section or a theme section in a page; nothing nests inside a Brand section;
  - the render audits by declared use and with compositing, proven by a fixture of four faults.
- Why it wins: it answers every finding of the crit at the lowest cost. It loses to full support on generality, which no file or view needs yet.
- Details: `.ai-docs/topics/colour.md`, "Foundations of the interface".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | result first, Gold as rendered | the crit, findings 2, 5 and 8 | never |
| Full nesting and Format support | principle 10 | no view nests inside Brand; no file uses `$extends` | a product nests contexts, or a file needs those forms |
| A tint for highlighted text | Lc 45 against the page | 9.2 light, 0.0 dark | the highlight were not a graphical object |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A product nests a context inside a Brand section | the guideline, and a markup check with the first product | that check |
| An audit passes a fault | the fixture of four seeded faults fails each run | the fixture test |

## Confirmation

- None in code yet. The plan's tests confirm it; in scratch all pass.

## Critique

- `.ai-docs/reports/crits/2026-12-21-design-systems-colour-foundations-3.md`: ready with fixes. The strongest objection: the chart grid and the leader sit on half pixels and render at Lc 28.8, while the graphic audit reads their declared colour and passes them (finding 1, critic A, measured by the lead). Accepted, with six other important findings, for `/sistema-progetta` with no new crit (the user decided).

## Consequences

- One role more (30), five neutral steps unchanged, and the plan's increment 4 grows by the audits and forced colours.

## Revisit when

- A view nests contexts inside Brand, or the type brief sets text sizes.
