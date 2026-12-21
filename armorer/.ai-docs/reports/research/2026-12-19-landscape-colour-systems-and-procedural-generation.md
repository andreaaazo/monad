<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of colour systems and procedural generation for Armorer, 2026-12-19

- Skill: /ricerca-analizza
- Commit: `0571be449dd1476dd6f580661c2e21ca4c9693ef` (Monad). Armorer was untracked. The input hashes are below.

## Summary

How much colour generation should Armorer own? Landscape, normal level. The next brief depends on it.

- Preserve the five brand colours explicitly. Material recovered all five six-digit colour codes (HEX) at their exact source tones and none on its integer grid. HEX alone loses precision.
- Reducing colour intensity towards black and white cut samples outside the standard RGB (sRGB) colour range from 139 to 29 out of 297. All 29 came from Signal Violet.
- Start with neutral surfaces and paired roles. Reuse conversion software and test a small set of Armorer rules before funding a standalone editor.

## Questions

| What must we learn? | What changes with the answer? |
| --- | --- |
| Can a generator reproduce the five brand values exactly? | If yes, test reconstruction on updates. Otherwise keep the originals outside the generated scales. |
| Can one rule produce usable shades across hues and displays? | If yes, one rule may suffice. If it fails, find where to limit intensity or adjust individual samples. |
| Can one scale determine interface roles in both themes? | If the relations hold, share them. Where they break, assign the role separately for each theme. |
| Can a supplier's output prove readability and preserve the brand? | If it covers both, evaluate adopting it directly. Otherwise isolate generation from verification and keep ownership of the missing checks. |

## Method

This is desk research and a numerical experiment. There were zero participants or user sessions. The sample covers five public systems from the ten in `docs/references.md`. It favours mature, documented systems with a distinct generation, layering or naming model. Counts describe this sample only. Native desktop, print, assistive technology and independent creators are underrepresented.

I read official pages and released source, then captured public examples at 1100 × 760 CSS pixels, scale 1. I switched Radix from Light to Dark and opened Leonardo's lightness controls. For the other three systems, behaviour comes from documentation. Screenshots show published examples in Chromium, not native runtime tests. No project files were uploaded.

I ran two initial scripts and two cross-checks outside the repository on the five rows in `docs/colour.md:18–22`. Package archives matched their registry SHA-512 integrity values. I repeated both initial runs and the exact-tone cross-check and compared output bytes. These are diagnostic samples, with no approved palette size or pass threshold. No earlier research report or signed Armorer brief was present.

## Evidence

A **scale** is an ordered set of shades. A **stop** is one chosen position along it. An **anchor** is a source colour that must survive generation unchanged. A **token** is a named design value. A **semantic role** identifies what a value does, such as the outline of a focused control. A **theme** assigns values to those roles. **Focus** marks the target of keyboard input. **Selection** marks the chosen item. They may differ.

The screenshots are in the external evidence directory below. Each stem ends in `-2026-12-19.png`. The source IDs refer to the exact pages in Sources.

| System | Stated purpose and language | Seen in the capture | Behaviour and basis |
| --- | --- | --- | --- |
| S1 Adobe Spectrum and Leonardo | Generate scales from key colours and contrast targets. Spectrum explains hue changes through product examples. | `spectrum`, centre. The orange strip carries 36, 30 and 22. `theme`, right. Six gray swatches appear against white. | `theme-detail`, left. Opening Lightness stops revealed numeric inputs, WCAG 2 ratios and status labels. This was the default view tested. |
| S2 Radix Colors | Build a palette by use. Column headings group shades by background, control, border, solid fill and text. | `radix` and `radix-dark`, upper fields and two rows of twelve samples above a search example. | Switching themes kept the accent and gray inputs and changed the background from `FFFFFF` to `111111`. The same twelve positions remained. |
| S3 IBM Carbon | Explain surface depth through numbered layers. | `carbon` and `carbon-detail`, central diagram. Four nested rectangles on each side. | The guide specifies alternating White and Gray 10 in light themes. In the dark example each inner surface is lighter, from Gray 100 to Gray 70. |
| S4 Material 3 | Connect a coloured surface to its content through paired names. | `material`, Figure 5. Two callouts point to the highlighted message and its text. | The Reply example puts on-primary-container content on primary-container. The guide also describes optional wallpaper-derived themes on Android 12 and later. |
| S5 GitHub Primer | Explain how a raw value becomes a functional value and when a component needs a distinct name. | `primer`, lower diagram. Red border and blue outline examples lead to an error field and a focused switch on light and dark surfaces. | The guide reverses the direction of neutral indexing across themes. Functional names can stay the same. Component-specific tokens are reserved for exceptions. |

### Measurement terms

- **Oklab** describes lightness L and two colour axes a and b. **OKLCH** represents those axes by chroma C (distance from gray) and hue H (angle). At zero chroma, hue has no effect. **ΔEOK** is Euclidean distance in Oklab. It estimates colour difference. It cannot establish text readability. [C1]
- A **gamut** is the range of a colour space. sRGB and Display P3 are two target spaces. **Mapping** brings an out-of-range colour into the target gamut. **Clipping** simply limits each channel. **Quantisation** here rounds each sRGB channel to one of 256 values, written as six hexadecimal digits (HEX). [C1, C2]
- **HCT** combines a colour appearance model's hue and chroma with CIE L* lightness, called tone. Its numerical coordinates differ from OKLCH. [T2]
- WCAG 3 refers to the draft W3C Accessibility Guidelines 3.0. The **Advanced Perceptual Contrast Algorithm** (APCA) returns signed lightness contrast (Lc). Dark text on a lighter background is positive and the opposite polarity is negative when contrast is nonzero. The **APCA Readability Criterion** (ARC) relates these measurements to reading conditions. [A2, A3]

## Findings

### F1. An exact mark and a family of shades need separate checks

In Color.js 0.7.1, 5/5 original OKLCH triples fell within sRGB and produced the recorded HEX when rounded once. Converting those bytes back changed 5/5 triples. Void Black had the largest ΔEOK, 0.003745 rounded. This establishes numerical loss only.

For each HEX I supplied an opaque 32-bit colour to Material Color Utilities 0.4.0 `TonalPalette.fromInt`, requested every integer tone 0 through 100 and compared the low 24 bits. Across 505 requests, 0/5 scales contained their own exact input. The closest sample to Signal Violet by ΔEOK was tone 64, `#B083FE`, against `#B184FF`. This tests integer sampling alone. Material does not promise that an integer tone reconstructs its input. [T1, T2, E1]

The critic identified a stronger alternative. For the same opaque inputs, pass the unrounded tone returned by `Hct.fromInt` to the same palette. This reproduced **5/5 HEX values** twice. Signal Violet's source tone was 64.21725761330158. Rounding it to 64 lost the match. The five results without the opacity channel were `B184FF`, `7883B2`, `BF8557`, `030306` and `FEFCFF` in source order. This is a reason to try an existing generator with explicit source values. The HEX inputs still lack the original OKLCH precision. [T2, E4]

### F2. A linear reduction helps, and coarse sampling hides failures

For Signal Violet, Flux Blue and Resonance Ember, keep the original hue. For each L = i/100, i = 1…99, compare fixed C₀ with C₀ × min(L/L₀, (1−L)/(1−L₀)), where L₀ and C₀ are the original values. The second rule reaches the original chroma at its own lightness and falls to zero at both ends. The grid itself omits the anchors. Count a sample once if any unrounded encoded RGB channel falls outside [0,1] before mapping. [T1, E2]

| Family | sRGB fixed → reduced | Display P3 fixed → reduced |
| --- | --- | --- |
| Signal Violet | 61 → 29 | 57 → 4 |
| Flux Blue | 25 → 0 | 24 → 0 |
| Resonance Ember | 53 → 0 | 45 → 0 |
| Total per space and rule | 139 → 29 of 297 | 126 → 4 of 297 |

A second calculation in Python using the CSS matrices and the Color.js P3 matrix reproduced the counts from linear RGB. The reduced violet failed at every sampled L from 0.71 through 0.99 for sRGB and 0.96 through 0.99 for P3. This locates the first region to inspect in pale control fills. [E3]

Sampling only L = 0.1…0.9 in steps of 0.1 missed all four remaining P3 failures. Both grids are finite. Neither proves that an entire curve fits. These counts do not measure display quality or justify shipping P3.

At L = 0.9 and Signal Violet's original C and H, Color.js produced three sRGB results after rounding. Channel clipping gave `#EEC2FF`, method `css` gave `#E5D3FF` and `raytrace` gave `#E3D7FF`. CSS Color 4 permits three mapping algorithms, including a chroma search and ray tracing. Clipping here is a separate control. The three trial outputs are not the three CSS algorithms. [C1, T1, E1]

### F3. Two tinted neutral paths coincide at eight of eleven sampled positions after rounding

For t = 0, 0.1, …, 1 interpolate between Void Black and Paper White. Compare straight lines in Oklab and in OKLCH (hue travels from 273.81° to 314.81°). A gray control uses the same L and zero chroma. All 33 samples fit sRGB. Only the two tinted paths preserve both brand endpoints. [E1]

| Diagnostic | Middle HEX | Minimum–maximum adjacent ΔEOK after rounding to sRGB bytes and converting back |
| --- | --- | --- |
| Gray control | `#717171` | 0.08674–0.09433 |
| Straight Oklab | `#707074` | 0.08758–0.09216 |
| Linear OKLCH | `#717074` | 0.08695–0.09216 |

The two tinted paths matched at 8/11 rounded positions. The straight Oklab path had constant distance before rounding, about 0.08919. Even spacing in a model does not show which background suits a long technical document. No one rated these paths.

### F4. Generate candidate values separately from their uses

Two systems expose the generation controls inspected here (S1, S2). Three document different mechanisms for assigning values to roles or layers (S3–S5). S2 offers pure gray and five tinted alternatives. S5 numbers neutrals 0–13. S2's 12 positions and S5's 14 indices describe different systems. Neither count establishes Armorer's needs.

S3 changes the relationship between adjacent layers. S5 reverses index direction. These are compatible at different levels. Reversing indices alone does not specify whether page, panel and menu should alternate or become progressively lighter. [S2, S3, S5]

### F5. A generator's contrast label needs an independent check

The WCAG 3 Working Draft leaves the text contrast measure open. APCA is Armorer's choice under ADR 0003. ARC Silver accounts for size and weight. Armorer has yet to pin its target. The five brand cards use absolute black and white as references, leaving the actual interface pairs unverified. [A1–A3, P1]

One released library was inspected for this detail. Leonardo 1.1.0 defaults to `wcag2`. In its `wcag3` branch the internal search multiplies APCA's result by −1 when the theme lightness divided by 100 is below 0.5. This is a search convention. The raw signed APCA result must be measured independently for evidence. I did not infer the web editor's version or a defect from the package. [T3, A2]

## Opportunities

The following recommendations are hypotheses for the brief. The user's choices of OKLCH, WCAG 3 and APCA stand. In order, the criteria are preservation of identity (P1), verifiable meaning and readability (P1, F4–F5), and the least new machinery (principle 10). Evidence for the arithmetic is direct. Delivery cost and usability remain estimates.

| Option | Fidelity | Verification | Cost and reason to reconsider |
| --- | --- | --- | --- |
| Keep the five cards and assign colours manually | Exact if transcribed faithfully (F1) | No repeatable pair check in the current module (P1) | Smallest for one static cover. Prefer this if that is the entire scope. |
| Adopt a generator's output directly | Material reproduced 5/5 HEX values at source tones (F1). Retain OKLCH separately. | S1's default statuses use another metric. No end-to-end proof here (F5). | Try this export first. Adopt it directly if it passes precision, role and independent contrast checks. |
| Use an existing colour library with Armorer rules | Preserve original triples separately and test all five fallbacks (F1) | Own the actual pair list and mapping checks (F2–F5) | More initial work than a static proof. Add this only for checks and decisions missing from the export. |
| Build an editor and colour maths in-house | Full control in principle | Requires equivalent reference tests plus independent numerical validation | Largest maintenance surface by scope. Revisit only for a reproduced gap in existing tools. |

**Adopt** paired foreground and background roles (S4), explicit surface depth by theme (S3), purpose labels for steps (S2) and shared semantic names before component exceptions (S5). Use S1 to explore curves. Evaluate Color.js as a numerical reference. The Design Tokens Community Group (DTCG) 2025.10 format supports OKLCH and optional HEX. Its resolver describes how to combine contexts. Test a round trip before choosing either. [D1]

**Improve** the comparison by showing the monados boot benchmark in a cover, a table and a run selector (P1). Preserve the rare signal on the cover. For Evidence, compare medians of 15 s and 7.34 s over three boots, with aligned units. State that the virtual machine reached the disk passphrase prompt and that the boot menu delay was excluded. [P1] In Product, keep a selection marker visible when keyboard focus moves elsewhere. Error text and a retry action must work without colour. Test light and dark per surface. Brand, Evidence and Product describe emphasis, not three additional brightness settings.

**Develop internally only after approval** the rules a library cannot infer from a swatch. Specify immutable inputs, actual roles, exceptions and permitted pairs first. For each output, record its target gamut, mapping method, library version, precision and rounding. Fail the trial on an altered anchor, an unresolved role, an unexpected out-of-range output or two intended distinct states collapsing to the same encoded colour when their distinction relies on that colour. Keep a second cue for every state.

For **gamut handling** (F2), compare a curve that reduces chroma earlier with a search for the highest in-range chroma at each fixed L and H. Keep the exact original as an extra sample. Check every exported shade after mapping and rounding, then inspect adjacent steps in context. Avoid selecting a method by the smallest colour difference alone. The approved method must also preserve hierarchy and the intended relationships between states.

The first proof should compare the two tinted paths on the same content with identical type and spacing. Include the gray control as a diagnostic. For each theme record the actual foreground, composited background, size, weight, state, polarity, criterion and unrounded result. Check focus against both adjacent surfaces. Test the approved platform's increased contrast settings and colour vision simulations. Until the criterion applies and is pinned, label the result unverified. No automated check ships with this research.

## Open questions

- Which neutral path supports reading and selection? Counterbalance the order of the examples. Ask readers to identify the faster run, explain the timing boundary and change the selection by keyboard. Record errors, lost focus and misread units. Include low-vision readers and people who use increased contrast.
- Does P3 improve an actual task? Compare matched renders on managed sRGB and P3 displays, including the reduced sRGB version. Count lost distinctions and inspect the result on hardware.
- Which platform comes first? The `apca-w3` licence limits use to web content. Confirm coverage for each proposed use with the owner before integration. Keep native desktop and print eligibility unresolved. No legal determination or conformance claim is made. [A2]
- Can an existing export satisfy the checks? Try the five anchors, two surfaces, one selected row, a separately focused row and an error. Compare two runs byte for byte and round-trip through the intended editor. Record every manual correction before considering custom tooling.

## To decide

None required to complete the landscape. The recommendations carry no sign-off. The brief owns the audience, first platform and accessibility target. Foundation approval and tool selection remain later work.

## Independent critique

- Level: normal, because a landscape informs the brief.
- Critic: `.claude/agents/critic.md`, Codex role `critic`, fresh context.
- Count: 2 findings: 2 accepted, 0 rejected, 0 to decide, 0 withdrawn. Cost: token usage and exact agent runtime unavailable.
- Trials: repeated both scripts, checked gamut counts with a second calculation and reran the source-tone test twice.

### Brief

Read AGENTS.md and .claude/agents/critic.md first. Apply .ai-docs/principles.md, .ai-docs/README.md, .ai-docs/critique.md, .ai-docs/sources.md and .agents/skills/ricerca-analizza/SKILL.md to the landscape draft in /tmp/armorer-colour-20261219.5M1kN1GF/draft.md. Evidence is beside it in images/, sources/, repo/, trial.mjs, more.mjs and their outputs. Request: “landscape Colour systems and procedural colour generation for Armorer. Analyse colour science, OKLCH, perceptual scales, neutral palettes, gamut mapping, contrast, semantic roles, theme generation and the tooling of leading design systems. Evaluate what Armorer should adopt, improve or develop internally”. Does each insight follow from its evidence, and is any reading presented as an observation? Find what is wrong with evidence anyone can rerun. Read only, no web or WebFetch, no long tests, no files changed. Reply concisely in English in the critic format. The critique section will be inserted after review.

### Reply

- Given the landscape draft, local sources, captures and trials. No parent conversation, prior verdict or live web access.
- Tools available by namespace: `functions`, `clock`, `collaboration`, `mcp__cua_repl`. Used `functions.exec` with `exec_command`, shell, `cat`, `ls`, `sed`, `head`, `tail`, `node` and `cmp`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The comparison gives direct adoption only the integer-grid result. The same generator recovers all five HEX inputs at their own tones. This changes the answer to the first question and removes the implied fidelity penalty for that use. Original OKLCH precision still needs separate preservation. | important | Draft lines 24, 64, 112. In Material 0.4.0, for each opaque input `n`, `TonalPalette.fromInt(n).tone(Hct.fromInt(n).tone)` returned `ffb184ff`, `ff7883b2`, `ffbf8557`, `ff030306`, `fffefcff`. See `palettes/tonal_palette.js:26–37,57–68`. | reproduced | A requirement that only integer tones may be exported, or a failed rerun. |
| 2 | F4 describes S3–S5 as keeping roles legible. Their evidence establishes layering, paired naming and index direction. Legibility is an untested interpretation. | minor | Draft line 95, `carbon.txt:193–211`, `material.txt:1098–1110`, `primer.txt:233–261`. | verified | Readability measurements for those examples or wording limited to role assignment. |

- Runner-up: A supplier palette with explicit source-tone stops recovered 5/5 fallbacks. Test its export and role mappings before funding custom generation.
- Right as it is: Both scripts reproduced byte-for-byte. The gamut counts and neutral comparisons hold.
- Right as it is: Leonardo’s sign convention is accurately scoped to the released search code. No accessibility pass is claimed.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important | E4 reproduced all five exact bytestrings twice. F1, Summary and the options now separate integer sampling from the unrounded source tones. Prefer testing an existing generator before writing one. | held: `.ai-docs/README.md`, “An argued choice”. Test the strongest use of the alternative against the same fidelity criterion. |
| 2 | Accepted, minor | Reread S3 193–211, S4 1098–1110 and S5 233–261. F4 now limits the comparison to assigning roles. | work: Reading performance in these examples is unmeasured. |

### Rebuttal

None. Both findings were accepted.

## Sources

Read on 2026-12-19. Web pages without a numbered release are dated snapshots. Line numbers for HTML refer to the non-empty text fragments extracted with Beautiful Soup and lxml, one stripped string per line. Screenshots are separate evidence. Package paths and line numbers refer to the listed releases.

- P1. Working copy of `README.md:15–72`, `docs/colour.md:18–60`, `docs/references.md`, `.ai-docs/topics/design.md`, `.ai-docs/overview.md`, `.ai-docs/craft.md` (Colour, Contrast), ADRs 0001–0003 and `../monados/docs/benchmarks/boot.md`. SHA-256 of `README.md` is `bc13dcf6d8369338a640b530aeb8f9264ee4015259e29d9e83977dbb4c65ef4b`. SHA-256 of `docs/colour.md` is `ed0404f2bdfea84d789fb7c64efed4cb1f8765ae0e8b518b3fb510d5262bd815`.
- S1. [Spectrum](https://spectrum.adobe.com/page/color-system/) 12–26 and 30–41. [Leonardo](https://leonardocolor.io/) 17–35 and [theme editor](https://leonardocolor.io/theme.html).
- S2. [Radix editor](https://www.radix-ui.com/colors/custom), [steps](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale) 30–57 and [gray families](https://www.radix-ui.com/colors/docs/palette-composition/composing-a-palette) 62–81.
- S3. [Carbon colour overview](https://www.carbondesignsystem.com/building-blocks/foundations/color/overview), updated 2026-09-25, 193–211.
- S4. [Material 3 in Compose](https://developer.android.com/develop/ui/compose/designsystems/material3), updated 2026-12-17, 828–839, 999–1009, 1098–1110 and Figure 5.
- S5. [Primer colour usage](https://primer.style/product/getting-started/foundations/color-usage/), 233–261.
- C1. [CSS Color 4](https://www.w3.org/TR/2026/CRD-css-color-4-20261217/), draft 2026-12-17, 6225–6230, 8541–8556, 10115–10155, 13580–13635, 15208–15290, 15393–15450, 16796–16805.
- C2. [Color.js gamut mapping](https://colorjs.io/docs/gamut-mapping), 35–94. D1. DTCG [Color](https://www.designtokens.org/tr/2025.10/color/) 313–317, 599–607, 1577–1578 and [Resolver](https://www.designtokens.org/tr/2025.10/resolver/) 175–191, reports 2025.10, 2025-10-28.
- A1. [WCAG 3](https://www.w3.org/TR/2026/WD-wcag-3.0-20260910/), Working Draft 2026-09-10, 1770 and 1899.
- A2. [apca-w3 0.1.9](https://registry.npmjs.org/apca-w3/-/apca-w3-0.1.9.tgz), `src/apca-w3.js:85–115`, `LICENSE.md:32–60`. [Upstream licence](https://github.com/Myndex/apca-w3/blob/master/LICENSE.md) 40–61. A3. [ARC](https://readtech.org/ARC/), beta 2023-03-12, 19–20, 540–547.
- T1. [colorjs.io 0.7.1](https://registry.npmjs.org/colorjs.io/-/colorjs.io-0.7.1.tgz), `dist/color.js`, `src/spaces/oklch.js:6–30`, `src/spaces/p3-linear.js:10–20`, `src/deltaE/deltaEOK.js:10–22`, `src/toGamut.js:96–110`.
- T2. [Material Color Utilities](https://github.com/material-foundation/material-color-utilities), README 47–57. [0.4.0 archive](https://registry.npmjs.org/@material/material-color-utilities/-/material-color-utilities-0.4.0.tgz), `hct/hct.js:17–48,81–84`, `palettes/tonal_palette.js:17–37,53–68`.
- T3. [Adobe Leonardo](https://github.com/adobe/leonardo). [1.1.0 archive](https://registry.npmjs.org/@adobe/leonardo-contrast-colors/-/leonardo-contrast-colors-1.1.0.tgz), `lib/theme.js:19–24,246–278`, `lib/utils.js:388–425,468–485`.
- E1, E2, E3, E4. External scratch directory `/tmp/armorer-colour-20261219.5M1kN1GF/` holds `trial.mjs`, `more.mjs`, `verify.py` and `exact.mjs` with corresponding `.txt` outputs. The procedure and inputs appear above in case the temporary files expire. `images/` holds the nine screenshots with same-stem text files beginning with each origin URL. No permanent reference folder has been agreed.
- Tools. Git, shell, curl, Python requests, web search and official pages, Playwright Core 1.64.1 with Chromium 156.0.8078.4, Node 22.22.1, cmp. Project process from `CLAUDE.md`, `.ai-docs/` (principles, sources, agency, crit, critique, codex, README, skills and learning) and `.agents/skills/ricerca-analizza/SKILL.md`.

Unverified here: human perception, signed contrast results, font licensing, live library versions behind the editors, actual token exchange, physical displays and native accessibility. No theme, runtime, library dependency or new token was approved.
