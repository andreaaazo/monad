<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the colour foundations, 2026-12-21

- Skill: /sistema-progetta
- Commit: `ec333d4` in the worktree `.claude/worktrees/crit-colour-foundations-3`, on `aa317ea` of the default branch.
- Answers: `.ai-docs/reports/crits/2026-12-21-design-systems-colour-foundations-3.md`, findings 1 to 15, "ready with fixes": these are its fixes, made with no new crit (the user decided). `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md` stays as the photo of the third round.

## Summary

- The fixes of the third crit. The roles and values are unchanged: 30 roles, 261 pairs, 0 failing.
- What changed is what the reader meets: grids and leaders on the pixel grid; text that follows a nested section; audits that see what is drawn; forced colours that keep every mark; a resolver that follows the Resolver on overrides and inputs; the fonts' door completed (ADR 0019).
- Measured: 26 of 26 combinations, the drawn colours of the 8 nested ones included; 829 text runs, 995 graphic pairs and 88 lines as rendered, 0 failing; a fixture of ten seeded faults, each caught; 22 of 22 unit tests. Level: full, with no new crit, since it makes the fixes of a crit "ready with fixes".

## Goals

| Finding | Fix | Seen in |
| --- | --- | --- |
| 1, half-pixel grid and leader | every line on the pixel grid (`Math.round(…) + 0.5`); the audit samples the rendered pixels of each line, 3 points each, and refuses one under Lc 45 | `data-*.png`; `source/out/render-audit.json`, 88 lines; the fixture's off-grid line fails at 28.8 |
| 2, nested text | the generated CSS sets `color` and `background-color` on every `[data-theme]` and `[data-context]`; each nested case renders a paragraph, and its computed colour and ground are compared | `source/out/combinations.json`: 8 nested, drawn colours equal |
| 3, audits that passed faults | opacity of every ancestor composited; the ground read under the element by `elementsFromPoint`, SVG shapes included; an unreadable colour fails; an edge equal to its ground fails; every fill that is not a surface is a graphic; body text declared and measured by Lc 75 and the lookup | `source/pages/audit-fixture.html`: ten faults, each failing |
| 4, the Name field under forced colours | `GrayText` on the hint text alone; the field keeps the edge of a field; the data and brand pages rendered under forced colours too | `forced-colours.png` |
| 5, the resolver | an override beside `$ref` replaces its key shallowly, as Example 12 of the Resolver; an input that is not a string is refused | `source/tools/tests.mjs`, 22 of 22 |
| 6, the fonts' door | the fonts alone in the fourth increment; their SHA-256 and `reuse lint` checked on the user's machine before the push (the user decided, ADR 0019) | "Governance and doors" |
| 7, the node in the dark chart | no marker within 24 px of the node; a 4 px gap; its label restored with C | `data-dark.png` |
| 8, the leader across the Ember apex | an elbow leader, cased in the page colour, rising to a label in the chart's empty corner | `data-*.png` |
| 9, the node under forced colours | the node filled with `Highlight` and ringed in `CanvasText` everywhere, the section rule's node included | `forced-colours.png` |
| 10, the pressed Delete icon | the icons in `CanvasText` under forced colours | `forced-colours.png` |
| 11, read-only | the value in ink, a solid `border.control`, no raised face | `inuse-*.png`, Licence |
| 12, a second node in the strip | the strip points to the live node in words | `inuse-*.png` |
| 13, ADR numbers | the colour ADR is 0018 (fixed by the crit); this report names it so | the register |
| 14, ADR 0015 stale | ADR 0019 supersedes it, with the whole plan | ADR 0019 |
| 15, the Tests table | corrected below | "Tests" |

Asked in this run: the fonts' door, with its checks before the push and its own increment (approved: ADR 0019).

## Non-goals

As in the third round: type roles, space, shape, icons, motion and components; tokens in code before the plan; Display P3; a high-contrast mode of the system's own; nesting inside a Brand section.

## Foundations

- Unchanged: the neutral rule, the grid of hundredths, the 30 roles and their values, the Brand context, the reverse highlight (ADR 0018).
- The generated CSS gains one rule in the context layer, so that a themed or contextual section draws its own ink on its own page:

```css
[data-theme], [data-context] {
  color: var(--color-text-primary);
  background-color: var(--color-surface-page);
}
```

- Forced colours (`forced-colours.png`):
  - the node is filled with `Highlight` and ringed in `CanvasText`, so one choice reads as chosen and not as an empty radio;
  - icons take `CanvasText`, disabled text and hints `GrayText`, a field's edge stays a field's;
  - charts drawn in SVG keep their colours, as forced colours leave SVG fills and strokes alone in Chromium 159.

## Colour

- Roles, values and the matrix: as in the third round (`roles-*.png`, `source/out/matrix.json`): 30 roles, 261 pairs at 18 px, 87 in each view, 0 failing.
- As rendered (`source/out/render-audit.json`):

| Pages | Text runs | Graphic pairs | Lines | Failing |
| --- | --- | --- | --- | --- |
| in use, data and node, each in light, dark and Brand; roles in three views; the Brand cover | 829 | 995 | 88 | 0 |

- The audit refuses, and the fixture proves each refusal:
  - text under the lookup, a run declared non-fluent in another colour, text at a quarter opacity, a colour it cannot read, ink on an ink SVG shape;
  - a half-opacity rule, a mark under an ancestor's opacity, an unlisted pair, an edge equal to its ground, a line off the pixel grid.

## Tokens

- Unchanged files: the five DTCG files, `contrast.json` and its schema.
- The resolver:
  - an override beside `$ref` replaces its key, never merges it ("tools MUST flatten these shallowly");
  - an input that is not a string fails ("Tools MUST throw an error if an input contains a non-string value").

## Patterns and guidelines

- A Brand or theme section inside a page draws its own ink and ground; nothing nests inside a Brand section.
- A read-only value is ink in a solid edge; a disabled control is dashed with no fill; a hint is a placeholder, never a value.
- A chart: lines and rules on the pixel grid; the node clear of markers, with an elbow leader to its label in the chart's empty space.
- The key of a page names the node in words, so that the violet keeps one meaning per view.

## Governance and doors

- Version: 0.x until the first persistent consumer (ADR 0011, ADR 0012).
- The one-way door, the fonts (ADR 0019, replacing ADR 0015):
  1. The list: the 53 files of `.ai-docs/reports/systems/2026-12-20-colour-foundations-3/source/fonts-installed.json`, with their SHA-256 (the user decided).
  2. The licences: `LICENSES/OFL-1.1.txt`, and `LicenseRef-DIN-Next-W1G` and `LicenseRef-Tiempos` as placeholders the owner replaces (the user decided).
  3. The fonts alone in the fourth increment, before the renders.
  4. Before the push, on the user's machine, each file's SHA-256 against the list and `reuse lint`; the push only if both pass; CI repeats both.
  5. The push publishes, and nothing undoes it.
- The better practice, named as the user's decision: commercial licences commonly forbid publication, and a placeholder licence lets the REUSE check pass with no licence recorded.

## Pre-mortem

1. Products nest contexts inside a Brand section. As before: refused by the guideline, and a markup check with the first product.
2. An audit passes a new kind of fault. The fixture grows with each kind found, and a fault seen in a crit enters it before its fix.
3. A product draws a chart in HTML backgrounds, which forced colours blank. The guideline: charts in SVG, as the specimen does.

## Tests

| Test | Level | Where | Confirms | In scratch |
| --- | --- | --- | --- | --- |
| The files against the DTCG schemas, and `contrast.json` against its schema | static | the fast checks, CI | the format | 6 of 6 |
| The resolver: 12 refusals, non-string inputs, the shallow override, the order of resolution, the same roles in every permutation | unit | CI | ADR 0008 | 17 of 17 |
| The brand anchors, the neutral rule, the closed grammar, roles only in the CSS, byte-identical generation | unit | CI | ADRs 0004, 0010, 0013 | 5 of 5 |
| Each contrast rule's pairs at ARC Gold, at 18 px; a role in no rule refused | unit | CI | ADR 0006 | 261, 0 failing |
| 18 root and 8 nested combinations, custom properties and drawn colours | render | CI | the CSS | 26 of 26 |
| Every text run, graphic pair and line as rendered; the fixture of ten faults must fail | render | CI | findings 1, 2 and 3 | 829, 995 and 88, 0 failing; fixture 10 of 10 |
| Forced colours on the four pages, both system schemes | render | CI | findings 4, 9 and 10 | rendered |
| The fonts' SHA-256 against the list, and `reuse lint` | static | the user's machine before the push, then CI | ADR 0019 | for increment 4 |

## Plan

Each increment green and reverted alone; `/progetta` takes one at a time.

1. The token source and its resolver, with the conformance, anchor, rule and grammar tests.
2. The contrast rules, their schema and the pair test.
3. The generated CSS, its layers, its nesting rule, its header and its byte check.
4. The fonts alone, by the plan of "Governance and doors".
5. The pages and their renders in each combination; the audits with their fixture; forced colours; the reference images.
6. Figma Variables, keeping each variable's identity (ADR 0012).

## To decide and sign-offs

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| The fonts' door: checks before the push, the fonts alone | approve | approved: ADR 0019 |

The foundations' values are unchanged and stay signed (ADR 0018).

## Independent critique

- Level: full, as the work it fixes. No subagent ran: this run makes the fixes of a crit "ready with fixes", which asks no new crit (ADR 0016, the review rounds).

## Sources

- The third crit and the third round's report and folder.
- The DTCG Resolver 2025.10 as read on 2026-12-20: Example 12 and "tools MUST flatten these shallowly", and "Tools MUST throw an error if an input contains a non-string value".
- APCA `apca-w3` 0.1.9; Chromium 159.0.8154.58 headless through its DevTools protocol (`source/tools/cdp.mjs`), with ImageMagick 7.1.2-18 reading the screenshots' pixels; Node 22.22.1; Python 3.14.4 with `jsonschema` 4.19.2.

Not verified: forced colours on a real platform theme; the renders on the owner's displays; scale factors above 1, where the pixel grid of the lines differs.
