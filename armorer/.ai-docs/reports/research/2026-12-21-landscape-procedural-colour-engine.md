<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of procedural colour engine architecture, 2026-12-21

- Skill: /ricerca-analizza
- Commit: `ce2191a` in the worktree `.claude/worktrees/crit-colour-foundations-3`.
- Builds on:
  - `.ai-docs/reports/research/2026-12-19-landscape-colour-systems-and-procedural-generation.md`, cited as R1 and not repeated;
  - the signed foundations, `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`, whose values are those of ADR 0018;
  - ADRs 0005, 0006, 0008, 0020 and 0023.

## Summary

- **The question:** what should a procedural colour engine for Armorer compute, and what should stay authored, with the immutable Monad preset and the signed foundations as the reference? Landscape, normal level.
- **Authored defaults, computed constraints.** Material and Carbon v12, the two systems read here that compute roles *and* keep a visual hierarchy, start each role from an authored value and compute only the constraints around it: a contrast floor, a distance between two roles, a gamut. Leonardo solves every step for a ratio instead.
- **DTCG as a generated intermediate.** Carbon, moving from hand-written DTCG to an OKLCH specification, generates DTCG and commits it, kept in line by a test. Armorer's ADR 0008, the user's decision, stands until `/sistema-progetta` reopens it, as the user asked.
- **APCA stays Armorer's.** None of the five validates with APCA and the ARC lookup.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| Where does each system put the line between authored and computed values? | The proposal to reopen ADR 0008, which the user asked for in light of principle 9 |
| Can generation keep immutable anchors exact, and what moves them? | Whether a correction may ever touch a brand colour |
| How does a system pick a role's value: authored, solved for contrast, or derived from another role? | Whether Armorer's roles stay pins or become targets with constraints |
| How do light and dark relate? | Whether dark is generated from light |
| Where does DTCG sit? | Whether Armorer reads DTCG or writes it (ADR 0023) |
| Which capabilities now, later, never? | The scope of the next system design |

## Method

- **What was done.** Desk research on five public systems, read at their origin on 2026-12-21:
  - source code at a pinned commit or tag, with `gh api` and `curl` (read only, as the user allowed);
  - one public page of each, captured with Chromium 159 headless at 1440 × 900, scale 1, and looked at.
- **No participant, no trial in this run.** Two numbers come from scripts saved in `source/`: one run the same day before this research, one run by the critic.
- **Not repeated from R1:**
  - Material's exact HEX values at the source tone;
  - the counts of chroma reduction;
  - the two tinted paths of the neutrals;
  - Leonardo's APCA sign;
  - Radix's uses of steps and Carbon's layers (R1, Evidence S2 and S3).
- **Limits:**
  - **Sample:** five systems, with Spectrum and Primer left to R1.
  - **Source, not shipped behaviour:** Material's main branch (`e7dd2e6b54aa`) is ahead of its last npm release (0.4.0), and Carbon's v12 generator is merged but not exported from `@carbon/themes` (`src/index.ts` exports no generator). Both are read as source.
  - **Code search:** GitHub's search covers the default branch only, and hit its rate limit once; its queries were rerun after the reset.
  - **Captures:** the pages of Material and Carbon are captured at their top, and their text was not extracted.

## Evidence

| ID | System | Read at its origin | Seen |
| --- | --- | --- | --- |
| M | Material 3 | `material-foundation/material-color-utilities` at `e7dd2e6b54aa` (2026-12-10). In `typescript/dynamiccolor/`: `dynamic_scheme`, `dynamic_color`, `color_spec_2021`, `_2025`, `_2026`, `contrast_curve`, `tone_delta_pair`, `variant`. Also `scheme/scheme_cmf`, `palettes/tonal_palette`, `blend/blend`, `dislike/dislike_analyzer` | `material-color-roles-2026-12-21.png`: "26 standard color roles organized into six groups" |
| A | Ant Design | `ant-design/ant-design` at tag 6.7.4: `components/theme/themes/{seed,default/index,default/colors,dark/colors,shared/genColorMapToken}.ts`, `util/alias.ts`, `interface/seeds.ts`. `ant-design/ant-design-colors` at `@ant-design/colors@8.0.1`: `src/generate.ts` | `antd-customize-theme-2026-12-21.png`: Seed Token, Map Token, Alias Token, Algorithm |
| R | Radix Colors | `radix-ui/website` at `402e749613ab`: `components/generate-radix-colors.tsx`, `data/colors/docs/overview/custom-palettes.mdx`. `radix-ui/colors` at `dbdb85470547` | `radix-custom-palette-2026-12-21.png`: inputs Accent, Gray, Background; 12 steps by use |
| L | Adobe Leonardo | `adobe/leonardo` at `eb6481da40df`, `packages/contrast-colors` 1.1.0: `README.md`, `lib/{theme,color,utils}.js` | `leonardo-theme-2026-12-21.png`: a gray scale at 1.45:1 to 10.86:1 against white |
| C | IBM Carbon | `carbon-design-system/carbon` at v11.123.0: `packages/themes/src/theme-generator/*.ts`, `packages/themes/tokens/README.md`, `style-dictionary/resolver.js`, `packages/styles/scss/layer/_layer-sets.scss`; pull request #23376 | `carbon-themes-overview-2026-12-21.png`: the Themes page, behind a cookie notice |
| P | Armorer's prototype | `.ai-docs/reports/systems/2026-12-20-colour-foundations/source/src/system.mjs`, lines 95–130 and 312–314 | — |

Kept outside the repository, in `~/.local/share/armorer/references/`, each with its origin:
- the captures;
- the text of pull request #23376 (`carbon-pr-23376-2026-12-21.txt`);
- the commit of `radix-ui/colors`;
- the code searches with their output (`code-search-2026-12-21.txt`).

## Findings

### F1. Roles: an authored value held by computed constraints, in the systems that keep a hierarchy

- **Material** (M):
  - **The spec version:** the default is 2021 (`dynamic_scheme.ts`, `args.specVersion ?? '2021'`). The 2025 spec serves the variants Expressive, Vibrant, Tonal Spot and Neutral, and the 2026 spec only the variant CMF (`maybeFallbackSpecVersion`).
  - **What a role is:** a palette, an authored tone with branches for light and dark, a contrast curve of WCAG 2 ratios at four contrast levels (`ContrastCurve(4.5, 4.5, 7, 11)`), and optionally a tone-delta pair with a constraint of `exact`, `nearer` or `farther`.
  - **How the 2025 calculation resolves it** (`dynamic_color.ts`, `ColorCalculationDelegateImpl2025.getTone`):
    1. It keeps the authored tone while its contrast meets the curve and the contrast level is not negative; otherwise it solves the tone for the curve.
    2. It enforces the pair.
    3. On a phone, it moves a background role out of tones 50 to 64; on a watch, out of 50 to 59.
- **Carbon v12** (C):
  - each token has a rule, `fixed`, `lightness-delta`, `contrast` or `alias`;
  - the primary and secondary text are `fixed`, and only helper text, strong border and placeholder are `contrast` (WCAG 2; `specification.ts`, `tokenRules`).
- **Leonardo** (L): every output step is solved for its own ratio against the background (`theme.js`, `searchColors`).
- **Ant Design** (A): offsets in HSV, and alpha over the text base. There is no contrast in its theme code (no match for "contrast" or "wcag" in the files read).
- **Measured on Armorer** (`source/solve-shared-target.mjs`, `source/outputs.txt`). One target shared by both text roles, the least step that meets Lc 75 on the signed page, gives:
  - in light, `neutral.47` for both, against the signed `neutral.20` (Lc 96.8) and `neutral.38` (Lc 85.4);
  - in dark, `neutral.85` for both, against `neutral.95` and `neutral.86`.

  This tests one shared target only, and shows that it collapses the hierarchy. A target per role with a minimum ΔLc between them was not tried: Open questions.

### F2. Exact anchors survive only where no rule may move them

- **Radix:** step 9 equals the accent input, unless it lies within ΔEOK 0.25 of step 1 (`getStep9Colors`).
- **Ant Design:**
  - the seed is index 5 of the light palette (`generate.ts`, `patterns.push(pColor)`);
  - in dark, each step mixes with the background, so the seed is not kept;
  - a seed equal to a preset takes that preset's hand-tuned palette (`default/index.ts`).
- **Material 2026** (CMF only):
  - `primary` takes the source tone when its chroma exceeds 12, and the contrast curve may then move it;
  - `Blend.harmonize` rotates a colour by up to 15° toward the source hue.
- **Carbon v12:** the brand is `fixed` OKLCH with an authored HEX fallback, may lie outside sRGB, and its token says so (`inSrgbGamut`, `gamutMapped`).
- **Leonardo:** key colours are nodes of interpolation, and outputs sit at ratios. Nothing in its README promises a key in the output (inferred).

### F3. Neutrals: Armorer's signed rule has no equivalent among the five

| System | Hue | Chroma | Source |
| --- | --- | --- | --- |
| Material, CMF | the source's | the source's × 0.2 | `scheme_cmf.ts`, the neutral palette |
| Carbon v12 | one, constant | one, constant | `neutral: { hue, chroma }`; pull request #23376: "One brand hue and a single chroma value drive both light and dark themes; lightness alone does the work of telling them apart" |
| Radix, custom | the input's, constant | scaled from the nearest curated gray | `getScaleFromColor` |
| Ant Design | — | — | text by alpha over `colorTextBase`: 0.88, 0.65, 0.45 and 0.25 in light; 0.85 for the primary text in dark (`dark/colors.ts`). Surfaces by `getSolidColor` steps |
| Leonardo | the key's | — | a gray is one more colour, with its own keys and ratios |
| Armorer, signed | drifts from 273.81° to 314.81° | a tent, peak 0.019 at L 0.40 | ADR 0018; generated by `neutral(s / 100, rule)` (P, line 124) |

### F4. Armorer's chromatic percentages are measurements, not parameters

- **Authored:** the chromatic steps are hue → {L × 100: C}, for example `27: {42: 0.09, 47: 0.1, 84: 0.05}` (P, lines 95–111).
- **Measured:** the descriptions compute `(C / cmax(L, H)) × 100` with `toFixed(0)` (P, line 314).
- **Rebuilding C from the rounded percentage** (`source/chroma-roundtrip.mjs`, run by the critic):
  - it shifts C by 0.0002 to 0.0007;
  - it changes the sRGB HEX of 2 of the 8 steps: `80.84` from `#DCC8A6` to `#DCC8A7`, and `274.72` from `#9AA3C5` to `#9AA3C4`.
- **The percentages do not move together within a hue:** 53, 52 and 57 at H 27. That too says description, not rule.
- **How each system treats chroma:**
  - Material scales a palette's chroma (× 0.5 for secondary, × 0.2 for neutral, at least 50 for error in CMF) and searches tones for a requested chroma (`tonal_palette.ts`);
  - Ant Design steps HSV saturation;
  - Leonardo multiplies OKLCH chroma by its `saturation`;
  - Radix scales the curated chroma by the input's, capped at 1.5 times it;
  - Carbon keeps one chroma, and reduces it only to map into sRGB.

  None generates chroma as a share of the gamut's maximum.

### F5. Gamut and validation: Armorer keeps both

- **Gamut:**
  - Carbon binary-searches the largest in-gamut chroma at constant L and H, and flags each token (`color.ts`, `mapToSrgbGamut`);
  - Radix writes an OKLCH string beside an sRGB HEX;
  - Material works in HCT, whose palettes stay in sRGB.
- **Contrast:**
  - Material, Carbon and Leonardo by default use WCAG 2 ratios. Carbon also measures the HEX fallback, "the ratio browsers without OKLCH support actually render" (`contrast.ts`).
  - Ant Design uses none, and Radix uses APCA once, to pick the text on step 9 (`getTextColor`).
  - None meets ADR 0006 (APCA 0.1.9 at ARC Gold, by size and weight). This holds R1's conclusion with five systems.

### F6. Light and dark: rules per mode, with shared inputs

- **Material:** branches each role's tone on `isDark` (21 times in `color_spec_2026.ts`).
- **Carbon v12:** one specification per mode for its lightnesses, deltas and floors, sharing `neutral`, `brand` and `contrastTargets` across modes (`specification.ts`).
- **Radix:** keeps separate reference scales and easings.
- **Ant Design:** has a dark algorithm of its own.
- **Leonardo:** keeps one set of ratios, against the background lightness the theme sets. That lightness is required, or read from a string background.
- **Armorer's signed values are authored per mode:** secondary text is `neutral.38` in light and `neutral.86` in dark, not a mirror (0.62).

### F7. Inputs: one preset with five anchors is not multi-seed generation

- **Material:**
  - `SchemeCmf` accepts a list of sources but uses the first two: the second sets the tertiary palette's hue and chroma, the tertiary role's tone (`color_spec_2026.ts`, `tertiary`), and with the first the error hue (`getErrorHue`);
  - other inputs are the variant, a contrast level from −1 to 1, the mode, the platform and the spec version.
- **Ant Design:** eight functional seeds and thirteen preset hues, each with a default (`colorPrimary: '#1677ff'`), each generated alone. `colorLink` falls back to `colorInfo` (`genColorMapToken.ts`).
- **Radix:** requires an accent, a gray and a background per appearance.
- **Leonardo:**
  - requires key colours and ratios per colour, and the theme's lightness;
  - `contrast` defaults to 1, `saturation` to 100 and `formula` to `wcag2`.
- **Carbon v12:** ships `defaultSpecification`, with overrides merged field by field.
- **Armorer's five colours are anchors of one preset,** immutable by their cards:
  - harmonizing them would rotate hues;
  - deriving them from one seed would replace four of them.

### F8. Provenance and the status of a rule: only Carbon records them

- Carbon v12 stores on each token its `source`, one of `fixed`, `lightness-delta`, `contrast`, `alias`, `opacity`, `floor` or `interactive-state`, with its target.
- It stores on each rule a status, `confirmed`, `experimental` or `unresolved`, with its reason.
- It keeps apart the rule, `contrast` with its target, and the measured `contrast` of the result (`generate-theme.ts`). That is the same split as F4's, between what generates and what is measured.

### F9. DTCG: Carbon uses it at both ends; the others not at all

- **Carbon v11:**
  - DTCG 2025.10 files are "the source of truth for the package's generated Sass and JavaScript", and are changed by editing "the token in the file of **every** theme" (`tokens/README.md`).
  - A resolver for Style Dictionary supports "only what `tokens/themes.resolver.json` uses … Anything else throws" (`style-dictionary/resolver.js`). That is Armorer's current design (ADRs 0008, 0023).
- **Carbon v12:** `next/themes/{light,dark}/theme.tokens.json` "are generated from the OKLCH specification …, so do not edit them directly"; they are committed, and "a test fails when the files no longer match the specification".
- **The other four:** a search for "designtokens" in their repositories found nothing on 2026-12-21. The same search in Carbon found its files, as a control (`code-search-2026-12-21.txt`).

### F10. Hierarchy is a constraint elsewhere, and a set of pins in Armorer

- **Material:** a tone-delta pair holds two roles apart.
- **Carbon:** contextual tokens per layer (`_layer-sets.scss`).
- **Ant Design:** maps an alias onto a map token (`colorTextPlaceholder: colorTextQuaternary`, `util/alias.ts`).
- **Armorer:** the hierarchy of text and surfaces is held by its signed pins. No constraint states it.

### Per system

| System | Strongest | Weakest | Trade-off | For Armorer |
| --- | --- | --- | --- | --- |
| Material 3 | a role is an authored tone with a contrast floor and a pair constraint; per mode; contrast levels | HCT, not OKLCH; WCAG 2; the source tone moves when contrast fails; `harmonize` rotates hues; taste rules built in (`DislikeAnalyzer`: hue 90–111, chroma above 16, tone below 65); three spec versions | adaptation over exactness | "authored default, computed floor, pair constraint", in OKLCH and APCA, with no rule allowed to move an anchor (F1, F2, F10) |
| Ant Design | seed, map and alias tokens; the algorithm as a swappable function (default, dark, compact); overrides | HSV steps; no contrast; the seed not kept in dark; neutrals by alpha depend on their background | runtime theming and simplicity over perceptual accuracy | the layers' vocabulary (preset, primitives, roles) and generation as a pure function (F7) |
| Radix Colors | 12 curated steps by use; a custom generator in OKLCH that keeps the accent at step 9; P3 and alpha variants | it transfers curated scales rather than applying rules; constant hue; contrast promised "similar" | the taste of curated scales over explainable rules | an anchor at a fixed position of its scale (F2) |
| Adobe Leonardo | contrast as the input; APCA as an option; OKLCH interpolation; theme-wide contrast and saturation | WCAG 2 by default; no promise to keep a key colour; one set of ratios for every mode | guaranteed contrast over authored nuance | target solving only for a role whose decision is a contrast target, with a pair constraint (F1, F6) |
| IBM Carbon | v12: an OKLCH specification generates validated DTCG, committed and tested; rule types, status and provenance; gamut mapping at constant L and H; contrast on the HEX fallback | WCAG 2; a constant neutral; v12 experimental and unexported; tied to Style Dictionary | a calculated system with authored text levels, still in review | the closest model of the architecture: authored specification, generated DTCG, exporters, with Armorer's APCA and neutral rule (F8, F9) |

### Coverage of the request

"—" is none in the code read.

| Focus | Material | Ant Design | Radix | Leonardo | Carbon |
| --- | --- | --- | --- | --- | --- |
| Single, multi, constrained seeds | F7 | F7 | F7 | F7 | F7 |
| Inputs and defaults | F7 | F7 | F7 | F7 | F7 |
| Exact anchors | F2 | F2 | F2 | F2 | F2 |
| OKLCH scales, neutrals | HCT; F3 | HSV; F3 | F3, F4 | F3 | F3 |
| Chroma, gamut | F4, F5 | F4 | F4, F5 | F4 | F4, F5 |
| Contrast: generation, validation | F1, F5 | — | F5 | F1, F5 | F1, F5 |
| Light and dark | F6 | F6 | F6 | F6 | F6 |
| Roles and hierarchy | F1, F10 | F10 | R1 | — | F1, F10 |
| Authored, computed, resolved, exported | F1 | F7 | — | — | F8, F9 |
| DTCG | — | — | — | — | F9 |

## Opportunities

Each from its finding. The order of the criteria:
1. the immutable preset and the signed values;
2. the decisions of the user;
3. principles 9, 10 and 12.

The labels are recommendations for `/sistema-progetta`, which decides.
- **ADRs 0008, 0020 and 0023 are the user's decisions and stand.** The rows that would change ADR 0008 or 0023 read "if reopened": the user asked on 2026-12-21 to re-evaluate ADR 0008 in light of principle 9.
- **R1's first recommendation, trying an existing generator's export, no longer applies:**
  - none validates with APCA (F5);
  - Material moves anchors (F2);
  - Carbon v12 is not exported;
  - Armorer's code is Go (ADR 0020).

| Capability | When | From | Why |
| --- | --- | --- | --- |
| Authored inputs apart from generated values: preset, rule parameters, chromatic decisions and role pins per mode in; primitives, DTCG, CSS and the matrix out | now, if ADR 0008 is reopened | F9, F4 | Carbon v12 does it; principles 9 and 12 |
| Neutrals generated from the signed rule | now, if ADR 0008 is reopened | F3 | the rule exists and is signed |
| Chromatic steps kept authored, as H, L and C | now | F4 | the percentages are rounded descriptions, and rebuilding from them moves 2 of 8 HEX values |
| The gamut checked: a token outside sRGB refused, and the HEX of an in-gamut token computed | now | F2, F5 | signed: refused, never clipped |
| APCA at ARC Gold, independent, on every allowed pair | now | F5 | no system read does it |
| DTCG as a generated, committed intermediate, with its resolver file | now, if ADRs 0008 and 0023 are reopened | F9 | Carbon v12; ADR 0008's format kept |
| The signed values as the reference the engine must reproduce | now | — | the user's condition |
| Provenance of each generated token | later | F8 | audits a regeneration; not needed to reproduce |
| Roles by a target per role, held by a pair constraint (ΔLc) | later, after the trial of Open questions | F1, F10 | the runner-up below |
| The status of a rule (confirmed, experimental) | later | F8 | maps onto the sign-offs |
| Display P3 | later | F5 | the user decided: later |
| Contrast levels | never: the user decided on no high-contrast mode | F1 | `.ai-docs/topics/design.md`, "What is supported" |
| One seed generating the palette | never | F7 | the five colours are immutable, and ADR 0005 has one brand with no product varying a hue |
| Harmonizing anchors | never | F2 | it rotates a hue by up to 15° |
| HSV steps or fixed offsets | never | F1 | not perceptual; Armorer pins OKLCH |
| One target shared by several roles | never | F1 | it collapses the signed hierarchy (measured) |
| Transfer from curated reference scales | never | F3 | Armorer's reference is its own signed scale |

**The runner-up, from the critic: a target per role held by a ΔLc pair.** Give each role its own APCA target, and hold primary over secondary by a minimum ΔLc, as Material holds a tone-delta pair. Validation then becomes the rule of construction, and every surface ADR 0018 supports gets legible text by construction. The signed pins become the fixtures the rule must reproduce. This research did not test it.

## Open questions

- **Does a target per role with a ΔLc reproduce the signed pins, and at what targets?** A trial in scratch, in `/sistema-progetta`, beside the renders of the signed values.
- **Which signed role pins are expressible as rules without changing a value?** The same trial.
- **Carbon v12 is experimental.** Read it again at its first release.

## To decide

None. The findings feed `/sistema-progetta`, which proposes reopening ADR 0008, as the user asked, and asks the user.

## Independent critique

- Level: normal, because a landscape informs the next design (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings: 13 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 129,760 tokens, 5 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/research/2026-12-21-landscape-procedural-colour-engine/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: "Per system" added | the request asks it of each system | `work:` |
| 2 | Accepted: the rows on ADRs 0008 and 0023 read "if reopened"; ADRs 0020 and 0023 cited | ADR 0008, "Decided by: user"; ADR 0023 | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Precedence" |
| 3 | Accepted: contrast levels "never" | `.ai-docs/topics/design.md`: "no high-contrast mode (the user decided)" | `held:` the same "Precedence": never propose a rejected option again |
| 4 | Accepted: the script and its output saved; the claim narrowed to one shared target; the per-role variant moved to Open questions | `source/solve-shared-target.mjs`. The critic found no APCA library on the machine; the run used `apca-w3` 0.1.9 from npm, kept in scratch, as `source/` says | `held:` `.ai-docs/sources.md`: "Every claim names its source" |
| 5 | Accepted: Material's rule restated with its spec versions and platform clamps | `dynamic_color.ts`, `ColorCalculationDelegateImpl2025.getTone`; `dynamic_scheme.ts`, `maybeFallbackSpecVersion` | `work:` |
| 6 | Accepted, corrected: the second source also sets the tertiary role's tone, which the critic's reading left out | `color_spec_2026.ts:616` (`s.sourceColorHcts[1]?.tone`); no use of a third source | `work:` |
| 7 | Accepted: each system's rule of chroma | `scheme_cmf.ts`, `tonal_palette.ts`, `generate.ts`, `color.js` | `work:` |
| 8 | Accepted: measured in F4 | the critic's run, `source/chroma-roundtrip.mjs` | `work:` |
| 9 | Accepted: "Coverage of the request" added | as cited | `work:` |
| 10 | Accepted: the pull request, the commit and the searches saved, with a control | `~/.local/share/armorer/references/` | `work:` |
| 11 | Accepted: corrected | as cited | `work:` |
| 12 | Accepted: reworded | as cited | `work:` |
| 13 | Accepted: R1 cited, the 2026-12-21 report named | `.ai-docs/topics/design.md`, "Engagement" | `work:` |

No `bar:` lesson: no proposal follows.

### Rebuttal

- None: every finding was accepted. Finding 6 is corrected on one detail, with the line that shows it.

## Sources

- R1, the signed foundations and ADRs 0005, 0006, 0008, 0018, 0020 and 0023, at `ce2191a`.
- M, A, R, L and C, at the commits and tags of "Evidence", read on 2026-12-21 with `gh` 2.107.0 and `curl`.
- npm registry, 2026-12-21: `@material/material-color-utilities` 0.4.0, `@radix-ui/colors` 3.0.0, `@adobe/leonardo-contrast-colors` 1.1.0, `@carbon/themes` 11.88.0, `@carbon/colors` 11.64.0.
- The captures: Chromium 159.0.8154.58 headless, 2026-12-21.

Not verified:
- Material's web documentation as text;
- the editors as shipped (Material Theme Builder, Leonardo's app);
- Carbon v12 as released;
- whether Leonardo ever outputs a key exactly;
- a target per role with a ΔLc.
