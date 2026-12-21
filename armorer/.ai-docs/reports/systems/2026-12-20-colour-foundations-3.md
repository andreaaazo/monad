<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the colour foundations, 2026-12-20

- Skill: /sistema-progetta
- Commit: `488526915a167c0ee7641b1c96bea971629ef0d9` (Monad). Armorer was untracked.
- Answers: `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations-2.md`, findings 1 to 21. The third round: `.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md` stays as the photo of the second.

## Summary

- The colour foundations of route B, third round: 35 primitives and 30 roles in light, dark and the Brand context, as DTCG 2025.10 files read by a resolver that follows the Resolver or refuses by name.
- Measured where the reader meets them:
  - 261 pairs at the 18 px content minimum, 0 failing;
  - 26 combinations of theme, system scheme, context and nesting, as the Resolver says;
  - 832 text runs and 972 graphic pairs of the rendered pages, 0 failing; a fixture of four seeded faults fails all four.
- Signed by the user on 2026-12-20. Level: full, as before; `/direzione-critica` reads it next.

## Goals

| Finding | How it is met | Seen in |
| --- | --- | --- |
| 1, the fonts' door | the door is planned: the exact list, the licence files, the test and the user's yes ("Governance and doors") | this report; ADR 0015 |
| 2, the dark chart leads to the wrong series | `color.data.series` (its `$root`) carries one series at the route's weight; `series.1` to `.4` run from strongest to faintest in both themes | `data-dark.png`: the subject is the brightest line |
| 3, the dark placeholder | measured at 18 px, it drops to `neutral.77` (Lc −59.7 on a raised face, ΔL 0.18 under the value); a placeholder is a hint ("e.g. Boot time, December") | `inuse-dark.png`, Name |
| 4, the role pages cut | rendered at their full height, 2,602 px | `roles-*.png` |
| 5, an audit keyed on hex | text is judged by its declared use (`data-use`); a run declared non-fluent in another colour fails; every page is audited in Brand too | `source/out/render-audit.json`; the fixture |
| 6, the resolver | follows the Resolver on inputs, inline objects, overrides beside `$ref`, circular sets and names; refuses `$extends` and `$ref` values by name | `source/tools/tests.mjs`, 21 of 21 |
| 7, nesting | supported: a Brand section or a theme section inside a page, verified in 8 nested cases. A theme or context inside a Brand section is not supported (below) | `source/out/combinations.json` |
| 8, pairs as rendered | a graphic audit: borders, outlines, fills, SVG strokes and fills, composited with their opacity, each against its ground and refused when not listed as a graphic pair | `source/out/render-audit.json`, 972 pairs |
| 9, the grid at half opacity | grids at full `border.structure` | `data-*.png` |
| 10, the focus gap | 2 px of the surface, written in the role: outside a control, inside the edge of a row | `inuse-*.png`, Focus row and list |
| 11, the dark node in the chart | a horizontal leader from the node to its label, away from the cluster; the series' own marker at that point omitted | `data-dark.png` |
| 12, the highlight | reverse kept (the user decided): a tint measures Lc 9.2 light and 0 dark against the page, and the highlight is the selection's only cue | the matrix: −104.7 and 95.0 |
| 13, forced colours | the node drawn with an edge, rules and bars as `CanvasText`, disabled text as `GrayText` | `forced-colours.png` |
| 14, the combination labels | each tile labels itself from its computed values | `combinations.png` |
| 15, the leader beside the grid | the leader is now horizontal | `data-*.png` |
| 16, near-aligned edges | the label, the sentence and the note hang from the node's edge | `node-*.png`, middle column |
| 17, no disabled action | a Disabled column | `inuse-*.png` |
| 18, "keeps its ring" | in dark the ground is its ring (the user decided); the sentence is corrected here | "Colour" |
| 19, the grammar test | closed: an ordinal variant, the states `hover` and `pressed` | `source/tools/tests.mjs` |
| 20, generated files | the generator writes their licence header; the migration script is gone | `source/src/generate.mjs` |
| 21, numbers and words | corrected below; route B's values measured on the same rules: 136 pairs, 0 failing, 38 with a role route B lacks; a value that is information is shown read only, in ink | `source/tools/route-on-list.mjs` |

Asked in this run: the highlight (reverse, the user decided); the licence texts of DIN Next W1G and Tiempos (a placeholder the owner replaces, the user decided); the sign-off (signed).

## Non-goals

- Type roles, space, shape, icons, motion and components (the brief). The 2 px of the focus gap is a colour rule; the space token that will hold it waits for the type and space brief.
- Tokens in code, until `/direzione-critica`; Display P3; a high-contrast mode of the system's own (the platform's forced colours are honoured, as the brief asks); the monados shell.
- Nesting a theme or a context inside a Brand section: no view asks for it (principle 10). Products are told so, and a markup check refuses it when products exist.

## Foundations

### Data

- One series: `color.data.series` at the route's weight, light `neutral.41` (82.3), dark `neutral.70` (−49.1).
- Several series: `series.1` to `.4` from strongest to faintest, light 0.41, 0.50, 0.58, 0.66 (82.3 to 50.2), dark 0.86, 0.81, 0.76, 0.70 (−77.9 to −49.1). The subject is `series.1`, and the reader finds it first in each theme (`data-dark.png`).
- The runner-up kept one scale for both uses; it lost because no single order serves a quiet single bar and a strong subject line.

### Text at the content minimum

- Text pairs are measured at 18 px, the minimum ADR 0006 holds until a type brief. 16 px was stricter than any size the system allows, and it forced the dark placeholder to the secondary ink (the agency decided, the user leaving it to the agency).
- Body text by ARC Gold: Lc 75 or more, and the lookup at its size and weight.

### The highlight

- Reverse stays (the user decided). A tint under ink passes the text (85.2), but against the page it measures 9.2 light and 0.0 dark, and the highlight is the selection's only cue: by ADR 0006 a graphical object needs Lc 45.

### Forced colours

- The node carries its ring as an edge, which forced colours keep: one choice keeps its mark (`forced-colours.png`).
- Rules and bars take `CanvasText`; disabled text and placeholders take `GrayText`; the highlight takes the platform's.

### Nesting

- Supported, and verified in 8 cases: a Brand section inside a light, dark or automatic page, and a theme section inside a page of the other theme.
- Not supported: a theme or a context inside a Brand section. The runner-up generated resets for every pair of nested attributes, which no view needs today (principle 10).

### The resolver

- It follows the Resolver where the files can reach it. Inputs are checked against the modifiers with `Object.hasOwn`, inline objects need a `name` and a `type`, overrides beside `$ref` apply, and circular sets and unknown `$` names fail by name.
- Two forms the Format requires and Armorer's files do not use, `$extends` and a `$ref` value, are refused by name rather than dropped.
- The runner-up implemented them; it loses on principle 10, since no file uses them.

## Colour

- Primitives and the neutral rule: as in the second round, unchanged.
- Roles in each view (`roles-light.png`, `roles-dark.png`, `roles-brand.png`):

| Role | Light | Dark | Brand |
| --- | --- | --- | --- |
| `color.surface.page` | neutral.96 `#F3F1F4` | neutral.19 `#121319` | brand.void `#030306` |
| `color.surface.raised` | neutral.99 `#FDFBFE` | neutral.24 `#1E1F26` | as dark |
| `color.surface.pressed` | neutral.93 `#E9E7EB` | neutral.16 `#0C0D12` | as dark |
| `color.surface.highlight` | neutral.20 `#15161C` | neutral.95 `#F0EDF1` | as dark |
| `color.text.primary` | neutral.20 `#15161C` | neutral.95 `#F0EDF1` | as dark |
| `color.text.secondary` | neutral.38 `#41414C` | neutral.86 `#D2D0D5` | as dark |
| `color.text.display` | neutral.38 `#41414C` | neutral.90 `#DFDDE1` | as dark |
| `color.text.disabled` | neutral.52 `#696772` | neutral.77 `#B5B3B9` | as dark |
| `color.text.placeholder` | neutral.52 `#696772` | neutral.77 `#B5B3B9` | as dark |
| `color.text.inverse` | neutral.99 `#FDFBFE` | neutral.19 `#121319` | as dark |
| `color.border.structure` | brand.secondary `#7883B2` | chromatic.274.72 `#9AA3C5` | as dark |
| `color.border.control` | neutral.60 `#817F88` | neutral.70 `#9F9DA5` | as dark |
| `color.border.control.hover` | neutral.20 `#15161C` | neutral.95 `#F0EDF1` | as dark |
| `color.border.control.pressed` | neutral.20 `#15161C` | neutral.95 `#F0EDF1` | as dark |
| `color.mark.node` | brand.primary `#B184FF` | brand.primary `#B184FF` | as dark |
| `color.mark.ring` | neutral.20 `#15161C` | neutral.19 `#121319` | brand.void `#030306` |
| `color.focus.ring` | neutral.20 `#15161C` | neutral.95 `#F0EDF1` | as dark |
| `color.action.primary` | neutral.20 `#15161C` | neutral.95 `#F0EDF1` | as dark |
| `color.action.primary.hover` | neutral.30 `#2C2D36` | neutral.90 `#DFDDE1` | as dark |
| `color.action.primary.pressed` | neutral.38 `#41414C` | neutral.86 `#D2D0D5` | as dark |
| `color.action.destructive.pressed` | chromatic.27.42 `#773731` | chromatic.27.84 `#EABFB9` | as dark |
| `color.state.error` | chromatic.27.47 `#8A423B` | chromatic.27.84 `#EABFB9` | as dark |
| `color.state.warning` | chromatic.80.45 `#67522D` | chromatic.80.84 `#DCC8A6` | as dark |
| `color.state.success` | chromatic.150.45 `#376040` | chromatic.150.84 `#ADD7B5` | as dark |
| `color.state.info` | neutral.20 `#15161C` | neutral.95 `#F0EDF1` | as dark |
| `color.data.series.1` | neutral.41 `#4A4954` | neutral.86 `#D2D0D5` | as dark |
| `color.data.series.2` | neutral.50 `#63626C` | neutral.81 `#C2BFC6` | as dark |
| `color.data.series.3` | neutral.58 `#7B7982` | neutral.76 `#B2B0B6` | as dark |
| `color.data.series.4` | neutral.66 `#939199` | neutral.70 `#9F9DA5` | as dark |
| `color.data.series` | neutral.41 `#4A4954` | neutral.70 `#9F9DA5` | as dark |

- The matrix: 37 rules of `source/tokens/contrast.json` expand to 261 pairs, 87 in each view; 0 failing (`source/out/matrix.json`).
- The thinnest pairs:
  - against Lc 45: the dark node on a selected row, −46.8, and the dark control edge on a raised face, −47.8;
  - by the non-fluent rule: dark placeholder and disabled on a raised face, −59.7, which need 17.5 px at 400 and 16 px at 500;
  - body text: 96.8 light, −96.0 dark, −96.7 Brand; highlighted text −104.7 light and 95.0 dark.
- Under emulated deficiencies of colour vision (`cvd-*.png`): the states meet under protanopia and deuteranopia, and icon and word carry them; the series hold by lightness and marker. The node keeps its place; on paper it keeps its ring, and on dark its ring is the ground.

## Type

- The four families stay mandatory and their roles open. The pages use Inter 4.001 and JetBrains Mono 2.304, content text at 18 px.
- In the repository: all 53 installed files of `source/fonts-installed.json`, commercial ones and the Test Tiempos trial cuts included (the user decided: "All the fonts. Commercial included. Even if its public the people can't use it because they don't have the license. So no worries. All the fonts in the repo.").

## Tokens

- 35 primitives, 30 roles; the grammar of ADR 0013, its test closed.
- The source, by hand: the five DTCG files, `contrast.json` and its schema. Generated: `armorer.css` and the page data, each with its licence header, and the views and the matrix.

```json
"series": {
  "$root": { "$value": "{primitive.neutral.70}", "$description": "A single series: at the weight of the route, quieter than the ink of the result." },
  "1": { "$value": "{primitive.neutral.86}", "$description": "The first series, the subject of the figure: the strongest of the four in each theme. …" }
}
```

The dark file; the light file holds 0.41 for both.

## Patterns and guidelines

- Selection: one choice is the node; several are a check in ink; focus is a ring with its gap (`inuse-*.png`).
- A field: a hint as placeholder, a value that is information shown read only in ink, a disabled field dashed and in `GrayText` under forced colours (`inuse-*.png`).
- A chart: one series in `color.data.series`; several from `series.1`, the subject; grids at full value; the node at the joint, with a horizontal leader to its label (`data-*.png`).
- Contexts: a Brand section may sit in any page; nothing nests inside it.

## Governance and doors

- Version: 0.x until the first persistent consumer (ADR 0011, ADR 0012).
- The roles added, `color.data.series` and the reorder of `series.1` to `.4` in dark, change names and meanings in 0.x with no consumer: a changelog entry.
- The one-way door of this design, the fonts in a public repository (ADR 0015):
  1. The list: the 53 files of `source/fonts-installed.json`, each with its SHA-256 (the user decided).
  2. The licences:
     - `LICENSES/OFL-1.1.txt` for Inter and JetBrains Mono;
     - `LICENSES/LicenseRef-DIN-Next-W1G.txt` and `LICENSES/LicenseRef-Tiempos.txt`, written as placeholders the owner replaces (the user decided);
     - the REUSE annotations under `armorer/fonts/`.
  3. The commit publishes the files, and nothing undoes that: a later removal leaves them in the history, in forks and in mirrors.
  4. The test before the release: each file's SHA-256 against the list, and the REUSE check in CI.
  5. The user's yes: on 2026-12-20, in the words above.
- The better practice, named as the user's decision:
  - most commercial font licences forbid publishing the files, whoever could use them;
  - a placeholder licence lets the REUSE check pass while no licence is recorded, and principle 5 refuses placeholders in what is committed.

## Pre-mortem

1. Four series are not enough for a dashboard. It holds as before: small multiples, one series against the rest, and a categorical hue set only through contribution.
2. Products nest contexts inside a Brand section. It may hold: the guideline refuses it, and a markup check enters with the first product.
3. The fonts' publication draws a takedown. It holds as a risk of the user's decision: the files would leave the repository, while their history stays.

## Tests

| Test | Level | Where | Confirms | In scratch |
| --- | --- | --- | --- | --- |
| The files against the DTCG schemas, and `contrast.json` against its schema (`source/tools/validate.py`) | static | the fast checks, CI | the format | 6 of 6 |
| The resolver's refusals and conformance: 12 negative cases, the input check, an override, the order of resolution, the same roles in every permutation | unit | CI | ADR 0008 | 16 of 16 |
| The brand anchors, the neutral rule, the closed grammar, roles only in the CSS, byte-identical generation | unit | CI | ADRs 0004, 0010, 0013 | 5 of 5 |
| Each contrast rule's pairs at ARC Gold, at 18 px; a role in no rule refused | unit | CI | ADR 0006 | 261, 0 failing |
| 18 root and 8 nested combinations against the Resolver | render | CI | the CSS | 26 of 26 |
| Every text run by its declared use, every graphic pair composited and listed; a fixture of four faults must fail | render | CI | findings 1, 5, 8 | 832 and 972, 0 failing; fixture 4 of 4 |
| Forced colours, both system schemes | render | CI | finding 13 | rendered |
| The fonts' SHA-256 against the list; the REUSE check | static | CI | ADR 0015 | for increment 4 |

Checked by a person: the renders on the owner's displays, and forced colours on a real platform theme.

## Plan

Each increment waits for `/direzione-critica`, and each is green and reverted alone.

1. The token source and its resolver, with the conformance, anchor, rule and grammar tests.
2. The contrast rules, their schema and the pair test.
3. The generated CSS, its header and its byte check.
4. The fonts, their licences and hashes, and the renders:
   - the fonts by the plan of "Governance and doors";
   - the pages, rendered in each combination, nested ones included;
   - the text and graphic audits with their fixture;
   - forced colours, and the reference images.
5. Figma Variables, keeping each variable's identity (ADR 0012).

## To decide and sign-offs

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| The highlight, with the new evidence | reverse | reverse, as signed |
| The licence texts of DIN Next W1G and Tiempos | increment 4 waits for them | "Write a placeholder, i'll replace it in the future." |
| Sign-off of the third round | sign | signed: ADR 0016 |

The answers carried from the crit: all 53 font files (the user decided); text measured at 18 px (the user left it to the agency).

## Independent critique

- Level: full, because roles are added and pairs change in a published token interface, and the fonts are a one-way door (`.ai-docs/critique.md`).

No subagent ran. At the full level `/direzione-critica` reads this design; ADR 0016 is `PENDING` in its Critique.

## Sources

- Figma *Personal Brand → Main*, Color Specification, through the Figma MCP on 2026-12-20.
- The DTCG Format and Resolver 2025.10 as read on 2026-12-20: "Tools MUST throw an error in the case where name or type are missing from an inline object", "the local keys alongside `$ref` MUST be treated as overrides", and the input checks of section 6.1.
- APCA `apca-w3` 0.1.9; ARC Gold as pinned in ADR 0006.
- Chromium 159.0.8154.58 headless through its DevTools protocol (`source/tools/cdp.mjs`): `Emulation.setEmulatedMedia` for `prefers-color-scheme` and `forced-colors`, `Emulation.setEmulatedVisionDeficiency`, computed styles for the audits.
- ImageMagick 7.1.2-18; Node 22.22.1; Python 3.14.4 with `jsonschema` 4.19.2.

Not verified: the renders on the owner's displays; forced colours on a real platform theme (only Chromium's emulation); Display P3; scale factors above 1; the licences of DIN Next W1G and Tiempos for publication (the user's statement stands).
