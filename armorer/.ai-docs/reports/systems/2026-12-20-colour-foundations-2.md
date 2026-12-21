<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the colour foundations, 2026-12-20

- Skill: /sistema-progetta
- Commit: `488526915a167c0ee7641b1c96bea971629ef0d9` (Monad). Armorer was untracked.
- Answers: `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`, findings 1 to 14 and 16 to 21. Finding 15 stands as the user decided. It replaces `.ai-docs/reports/systems/2026-12-20-colour-foundations.md`, which stays as the photo of the first round.

## Summary

- The revised colour foundations of route B. The token files are now the source, and a resolver that follows the DTCG Resolver reads them; it refuses broken aliases, references and defaults.
- 35 primitives, 29 roles in light, dark and the Brand context. Data stays quieter than the result, and selection, disabled, placeholder and highlighted text each have a value or a rule.
- 242 pairs measured, 0 failing; 18 of 18 combinations of theme, system scheme and context resolve as the Resolver says; 644 text runs of the rendered pages pass ARC Gold. Signed by the user on 2026-12-20.
- Level: full. Roles are added and pairs change in a published token interface. `/direzione-critica` reads it next; the new ADRs are `PENDING`.

## Goals

| Finding of the crit | How it is met | Seen in |
| --- | --- | --- |
| 1, secondary ink at 400 in the sheets | every text of every page measured as rendered: computed colour, ground, size and weight. The same audit finds 21 failures in the first round's sheet | `source/out/render-audit.json`: 644 runs, 0 failing |
| 2, data heavier than the route | `series.1` at the route's weight (light 0.41, dark 0.70); the four series quieter than the result's ink | `lightness-evidence.png`, `data-*.png` |
| 3, Brand lost under a dark system scheme | the CSS orders the Resolver's layers with cascade layers (`@layer armorer.theme, armorer.context`), not by specificity | `combinations.png`; `source/out/combinations.json`, 18 of 18 |
| 4, selection | one choice is the node; several are the raised face with a check in ink; highlighted text is set in reverse; placeholder text has its role | `inuse-*.png` |
| 5, disabled | `text.disabled` at 0.52 light, 0.77 dark, by Gold's non-fluent rule | `inuse-*.png`, the dashed field |
| 6, focus | the focus rule declares the gap of the surface, measured against that surface | `color.focus.ring`, its description; `inuse-*.png`, Focus row |
| 7, large ink | `text.primary` up to 36 px, `text.display` above it (dark now 0.90, −85.8) | the descriptions; the render audit's large rule |
| 8, 16 px | no size in the descriptions; the pages at 18 px; the pairs measured at 16 px, the stricter case | `source/tokens/contrast.json`, its description |
| 9, a resolver check that checked itself | `source/src/resolve.mjs` reads the resolver and the files; a swapped `resolutionOrder` is seen | `source/tools/tests.mjs`, test 13 |
| 10, conformance beyond the schemas | the resolver refuses an alias to a missing token, a default outside its contexts, a missing reference or file, a circular alias, another version, a modifier of one context | `source/tools/tests.mjs`, 7 negative cases |
| 11, a complete pair list | the pairs are data with a schema (`contrast.json`); the check refuses a role that no rule measures | `source/src/check.mjs` |
| 12, the owner of each file | the token files and `contrast.json` are written by hand; the CSS, views and matrix are generated; tests assert literals | the Plan |
| 13, Figma before 1.0.0 | ADR 0012 in the plan: the sync keeps each variable's identity | the Plan, increment 5 |
| 14, reproducible renders | the four families in the repository with their licences (the user decided, ADR 0015); each combination rendered | the Plan, increment 4 |
| 16, the Brand cover | rendered with the wallpaper, outside the repository; dark display at 0.90 | `~/.local/share/armorer/systems/2026-12-20-colour-foundations-2/brand-art-side.png` |
| 17, light pressed | `action.primary.pressed` at 0.38, one step past hover toward the page, as in dark | `inuse-light.png` |
| 18, two nodes on one sheet | selection on `inuse-*.png`, the result on `data-*.png` | both |
| 19, the grammar | amended (the user decided, ADR 0013); `border.control.pressed` added | the grammar test |
| 20, options on different lists | grey, line and tent measured on the same 242 pairs: 0 failing each. Route B's hand values have no value for 5 of the 29 roles, so they cannot be | `source/tools/rules-on-list.mjs` |
| 21, docs drift | `.ai-docs/topics/colour.md` corrected; the ADRs' states written as they are | the docs |

Asked in this run: the amended grammar (approved); the fonts in the repository (the four families, from the owner's installed originals, by the owner's licences and responsibility); Tiempos Text (used despite its metadata, the owner holding the licence); the sign-off (signed).

## Non-goals

- Type roles, space, shape, icons, motion and components: the brief keeps to colour (the user decided). The fonts enter only so that the renders reproduce. Their roles wait for a type brief.
- Tokens in code: the plan waits for `/direzione-critica` (deliverable 4 of the brief).
- Display P3, a high-contrast mode, print and the monados shell (the user decided).

## Foundations

### What stays

- The neutral rule, the grid of hundredths, the Brand context and the cards' rule for brand colours: the user decided (ADR 0010), unchanged.
- `ramp-compare-*.png` now holds the roles fixed and compares pure grey, the line and the tent alone; the trace still shows only in the mid greys.

### Data quieter than the result

- Light `series.1` to `series.4` are 0.41, 0.50, 0.58 and 0.66 (Lc 82.3 to 50.2); dark, 0.70, 0.76, 0.81 and 0.86 (−49.1 to −77.9).
- `series.1` is a single series at the route's weight, so a one-series chart reads as route B did (`lightness-evidence.png`).
- In dark the four series span only ΔL 0.16 above the floor of Lc 45. Their markers and labels carry them: the worst case, four lines crossing, is in `data-dark.png`.

### Selection, highlight, disabled and placeholder

- One choice: the node, on the raised row. Several: the raised face and a check in ink in each row. Focus stays an ink ring (`inuse-*.png`, the two lists).
- Highlighted text, compared three ways:

| Option | Body Gold (Lc 90 at 16 px 400) | Seen against the page | Owned |
| --- | --- | --- | --- |
| The platform's default | not measured; a colour outside the roles | yes | no (criterion 1) |
| A tint, `neutral.90` under ink | fails: Lc 85.2 | faint | yes |
| Reverse, ink under paper (chosen) | passes: light −104.7, dark 95.0 | yes | yes: "written in ink" |

  Reverse is heavy on a long selection. It is accepted, since a selection is the reader's own and brief.
- Disabled labels take 0.52 light and 0.77 dark, measured by Gold's non-fluent rule (the lookup less Lc 20, never under 30). Placeholder text takes 0.50 and 0.86, which pass the same rule at weight 400. The disabled values failed it by half a pixel at 400.

### Focus and size

- The focus ring sits outside the control with a gap of the surface. It is measured against that surface, never against the fill: on the primary action the ring and the fill are one ink (Lc 0.0), and the gap separates them. The gap's width is a space token, waiting for the type and space brief.
- `text.primary` serves text up to 36 px, `text.display` above. The render audit applies Gold's large rule to every run above 36 px.

### The CSS follows the Resolver

- Resolver order becomes cascade order: the theme layer, then the context layer. Brand therefore wins in every system scheme, whatever the specificity.
- `combinations.png` shows the 18 combinations: theme light, dark or automatic, by system scheme, by context. The printed labels follow the page's own hash; the colours follow the attributes.

## Colour

- Brand primitives and chromatic steps: as in the first round, except `chromatic.80.45` and `chromatic.150.45`, which stay.
- Neutrals: 22, by L × 100. Four dropped (13, 63, 84, 91) and five added (50, 58, 66, 76, 81). Each lies on the rule; C is kept to four decimals and H to two:

| | | |
| --- | --- | --- |
| `16` 0.0107 276.50 `#0C0D12` | `19` 0.0118 277.88 `#121319` | `20` 0.0121 278.34 `#15161C` |
| `24` 0.0135 280.18 `#1E1F26` | `30` 0.0155 282.93 `#2C2D36` | `38` 0.0183 286.61 `#41414C` |
| `41` 0.0188 287.99 `#4A4954` | `50` 0.0166 292.13 `#63626C` | `52` 0.0161 293.05 `#696772` |
| `58` 0.0146 295.81 `#7B7982` | `60` 0.0141 296.73 `#817F88` | `66` 0.0126 299.48 `#939199` |
| `70` 0.0117 301.32 `#9F9DA5` | `76` 0.0102 304.08 `#B2B0B6` | `77` 0.0099 304.54 `#B5B3B9` |
| `81` 0.0090 306.38 `#C2BFC6` | `86` 0.0077 308.68 `#D2D0D5` | `90` 0.0068 310.52 `#DFDDE1` |
| `93` 0.0060 311.90 `#E9E7EB` | `95` 0.0055 312.81 `#F0EDF1` | `96` 0.0053 313.27 `#F3F1F4` |
| `99` 0.0046 314.65 `#FDFBFE` |  |  |
Roles, their alias and sRGB value in each view (`roles-light.png`, `roles-dark.png`, `roles-brand.png`):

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
| `color.text.placeholder` | neutral.50 `#63626C` | neutral.86 `#D2D0D5` | as dark |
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
| `color.data.series.1` | neutral.41 `#4A4954` | neutral.70 `#9F9DA5` | as dark |
| `color.data.series.2` | neutral.50 `#63626C` | neutral.76 `#B2B0B6` | as dark |
| `color.data.series.3` | neutral.58 `#7B7982` | neutral.81 `#C2BFC6` | as dark |
| `color.data.series.4` | neutral.66 `#939199` | neutral.86 `#D2D0D5` | as dark |
- The matrix: 34 rules of `source/tokens/contrast.json` expand to 242 pairs, light 82, dark 80, Brand 80; 0 failing (`source/out/matrix.json`). Text is measured at 16 px, stricter than the provisional content minimum of 18 px.
- The thinnest pairs:
  - against Lc 45: the dark control edge and `series.1` on a raised face, −47.8; the node against its ring, 47.9 light and −48.1 dark;
  - by the non-fluent rule: dark disabled on a raised face, −59.7, which needs 16 px at 500.
- Under emulated colour vision deficiency (`cvd-*.png`): the states meet under protanopia and deuteranopia, and icon and word carry them; the series hold by lightness and marker; the node keeps its place and ring.

## Type

- The four families stay mandatory, and their roles open (the user decided). The pages set Inter (the installed variable font, 4.001) and JetBrains Mono 2.304, as the routes did. Content text is at 18 px.
- Installed originals, recorded for the repository (`source/fonts-installed.json`, each file with its version and SHA-256):

| Family | Files | Version | Licence |
| --- | --- | --- | --- |
| DIN Next W1G | 14 distinct (two duplicates of Ultra Light Italic left out) | 1.00 | the owner's, by the user's statement |
| Tiempos Text | 8; their metadata read "Not Licensed for Desktop Use" | 1.006 | the owner's, by the user's statement (the user decided) |
| Inter | 2 variable files | 4.001 | SIL OFL 1.1 |
| JetBrains Mono | 3 from the release archive; not installed | 2.304 | SIL OFL 1.1 |

- The better practice, named as the user's decision: the repository is public. Committing DIN Next W1G and Tiempos Text publishes them to anyone, which most commercial font licences forbid. The user states the licences cover it, and takes the responsibility.

## Tokens

- Tiers: 35 primitives; 29 semantic roles; no component tokens.
- Grammar, amended (the user decided, ADR 0013): `color.<category>.<role>[.<variant>][.<state>]`.
  - A variant may be the ordinal of a set (`data.series.1`).
  - Each state is its own token (`border.control.hover`, `border.control.pressed`).
  - A role that exists in one state only is written with that state (`action.destructive.pressed`).
- The source, written by hand: `primitive.tokens.json`, `theme/light.tokens.json`, `theme/dark.tokens.json`, `context/brand.tokens.json`, `armorer.resolver.json`, and `contrast.json` with `contrast.schema.json`.
- Generated from them, never edited: `armorer.css`, the views and the matrix, byte for byte the same on each run.
- Generation: the resolver resolves each of the six permutations from the files. The CSS holds roles only, in two layers:

```css
@layer armorer.theme, armorer.context;
@layer armorer.theme {
  :root, [data-theme="light"] { --color-surface-page: #F3F1F4; }
  [data-theme="dark"] { --color-surface-page: #121319; }
  @media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { --color-surface-page: #121319; } }
}
@layer armorer.context { [data-context="brand"] { --color-surface-page: #030306; } }
```

One role shown; the generated file holds all 29.

```json
{ "fg": "color.text.disabled", "use": "spot", "on": ["color.surface.page", "color.surface.raised", "color.surface.pressed"], "size": 16, "weight": 500, "why": "Disabled labels, non-fluent text." }
```

## Patterns and guidelines

- Where the node goes (`node-*.png`), unchanged; in dark and Brand the ground is its ring (the user decided).
- Selection: one choice, the node; several, a check in ink; never a node on every row (`inuse-*.png`).
- A field: its placeholder in `text.placeholder`, never its only label; a disabled field dashed, with no fill (`inuse-*.png`).
- Highlighted text in reverse (`inuse-*.png`).
- Charts: one series in `series.1`; up to four with label and marker; past four, small multiples (`data-*.png`).
- Brand: on Void Black, with the artwork (`brand-art-side.png`, outside the repository).

## Governance and doors

- Version: 0.x until the first persistent consumer, code or Figma; then aliases marked `$deprecated` for one major version (ADR 0011, ADR 0012).
- Doors in this revision:
  - the names changed in 0.x with no consumer: `color.text.placeholder`, `color.surface.highlight` and `color.border.control.pressed` added, `color.data.series.<n>` revalued. A changelog entry only.
  - the primitives dropped or added are not published.
- Contribution and health: as in the first round.

## Pre-mortem

1. Four greys do not serve a dashboard. It holds as before: small multiples, one against the rest, and a categorical hue set only through contribution.
2. Reverse highlight is too heavy in long documents. It may hold: a study with people (criterion 6) would show it. The fallback is `neutral.86` under ink at body weight 500, measured before any change.
3. Products set colours on nested elements and fight the layers. It holds in part: the layers are named `armorer.*`, so a product's own unlayered styles win by design. The guideline: a context is set by `data-context`, never by overriding a role.

## Tests

| Test | Level | Where | Confirms | Run in scratch |
| --- | --- | --- | --- | --- |
| The files against the DTCG 2025.10 schemas, and `contrast.json` against its schema | static | the fast checks, CI | the format | 6 of 6 valid |
| The resolver's refusals: 7 negative copies | unit | CI | conformance (finding 10) | 7 of 7 |
| A swapped resolution order is seen | unit | CI | the resolver reads the files (finding 9) | pass |
| The five brand colours equal the cards, as literals | unit | CI | ADR 0004 | pass |
| Each neutral on the rule, its parameters as literals | unit | CI | ADR 0010 | pass |
| Each name by the amended grammar | unit | CI | ADR 0013 | pass |
| The CSS exposes roles only; generated twice, identical | check | the fast checks | generation | pass |
| Each contrast rule's pairs at ARC Gold; a role in no rule refused | unit | CI | the target (ADR 0006) | 242, 0 failing |
| The 18 combinations of theme, system scheme and context: computed values equal the Resolver's | render | CI | the CSS (finding 3) | 18 of 18 |
| Every text run of every page at its computed size and weight | render | CI | finding 1 | 644, 0 failing |
| A reference image of each page in each view | render | CI | what is seen | rendered |

Checked by a person: the renders on the owner's displays, the reverse highlight in a long text, and the Brand cover with artwork.

## Plan

Each increment waits for `/direzione-critica`. Each is green, and reverted alone. The token folder is proposed as `armorer/tokens/`.

1. The token source and its resolver: the five DTCG files, `resolve.mjs` and its conformance, rule, anchor and grammar tests, with a pinned schema validator.
2. The contrast rules: `contrast.json`, its schema, and the pair test with `apca-w3` 0.1.9 pinned.
3. The generated CSS with its layers, and its byte check in the fast checks.
4. The fonts and the renders:
   - the four families under `armorer/fonts/` with their licences and REUSE metadata, `LICENSES/OFL-1.1.txt` for Inter and JetBrains Mono;
   - the pages, rendered by a pinned headless Chromium in each combination;
   - the combination and render audits, and the reference images.
5. Figma Variables generated from the tokens: a mechanism that keeps each variable's identity across renames, with its binding test (ADR 0012).

## To decide and sign-offs

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| The grammar amendment (finding 19) | amend | approved: ADR 0013 |
| Fonts in the repository (finding 14) | Inter and JetBrains Mono, with their OFL licence | "Include them in the repo with their OFL licenses and the required REUSE metadata. DIN Next W1G and Tiempos Text also. I confirm that i Have the licenses and take reponsibility for their usage. Use original font already installed on my system. Record the exact installed versions and file hashes for reproducibility. All four font families are mandatory design constraints. Licensing verification must not block local design exploration or rendering with my installed fonts." ADR 0015 |
| Which Tiempos files | Tiempos Text only | "Even if it's not licensed for desktop use we will use it!!!! No worries i have the licenses." Recorded as Tiempos Text, the family of the brief. The trial files "Test Tiempos" were not named and stay out. |
| Sign-off of the revised foundations | sign | signed: ADR 0014 |

## Independent critique

- Level: full, because roles are added and pairs change in a published token interface (`.ai-docs/critique.md`).

No subagent ran. At the full level `/direzione-critica` reads this design; ADRs 0013, 0014 and 0015 are `PENDING`.

## Sources

- Figma *Personal Brand → Main*, Color Specification, through the Figma MCP on 2026-12-20.
- DTCG Format, Color and Resolver modules 2025.10 and their JSON Schemas, as read on 2026-12-20 for the first round.
- APCA `apca-w3` 0.1.9 with `fontLookupAPCA`; ARC Gold as pinned in ADR 0006.
- Chromium 159.0.8154.58 headless:
  - renders, by `source/tools/render.sh`;
  - through its DevTools protocol (`source/tools/cdp.mjs`), `Emulation.setEmulatedMedia` for the system scheme and `Emulation.setEmulatedVisionDeficiency` for the deficiencies; the computed styles for the combination and render audits.
- ImageMagick 7.1.2-18 (`source/tools/compose.sh`); Node 22.22.1; Python 3.14.4 with `jsonschema` 4.19.2 and fontTools for the font names.
- The fonts as installed on 2026-12-20, listed in `source/fonts-installed.json`.

Not verified: the renders on the owner's displays; Display P3; scale factors above 1; the licences of DIN Next W1G and Tiempos Text for publication in a public repository (the user's statement stands); forced colours and a user's override of text colour.
