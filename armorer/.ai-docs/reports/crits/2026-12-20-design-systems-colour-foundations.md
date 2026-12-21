<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the colour foundations, 2026-12-20

- Skill: /direzione-critica
- Commit: `488526915a167c0ee7641b1c96bea971629ef0d9` (Monad). Armorer was untracked.
- The work: `.ai-docs/reports/systems/2026-12-20-colour-foundations.md`.
- Parts: `2026-12-20-design-systems-colour-foundations/critique.md` holds the two critics' briefs, replies and rebuttal, word for word.

## Verdict

- **Revise.** One blocking finding stands: the specimen sheet sets secondary ink at weight 400, a use that fails ARC Gold and that the pair list never measures. Twelve important findings are open, the gravest the data series made heavier than the route.
- The idea, the route's character and the measured roles hold; the gaps are in selection, in how the CSS follows the Resolver, and in what the tests can prove.
- Level: full. The work adds the first published token interface and its themes, a one-way door of the system (`.ai-docs/critique.md`).

## First look

The lead of this crit is the author of the design, in the same session. Its first look is not independent; the critics' first looks, written before the rationale, are (`critique.md` of the part).

- Lead, written before the critics' replies:
  - What it says: one ink-and-paper system, where colour is a measured role and violet is a single ringed point that marks the one thing that matters.
  - To whom: the people who build Monad's documents and software, and the technical readers of what they build.
  - What makes it different: the Flux Blue hairlines as the only chromatic structure, the ringed node, and greys with a cool trace from Void to Paper.
- Critic A (visual): "a quiet reading system of paper, ink and blue hairline rules, where one violet dot marks the single thing that matters"; for technical readers; "the identity is a rule for where the node goes, not a palette".

## Against the references

- A colour specification: the role page (`roles-*.png`: token, alias, sRGB, a sentence of use) reaches `atlassian-color-roles`. It stays behind on selection: Atlassian names selected, hovered and pressed apart, while here the hover and selected surfaces are one role (finding 4).
- Colour in controls: keeping focus apart from selection reaches `atlassian-color-states`. Light primary pressed stays behind it: it cannot be told from rest (finding 17).
- Colour in evidence: grey context with one reserved highlight is `datawrapper-colors`' level. The foundations stay behind the route: the single series became near ink in light and near white in dark (finding 2, `lightness-evidence.png`).

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds: "ruled in blue, written in ink, marked once" reads from `node-*.png` alone (both critics). |
| Distinctiveness | Holds in Evidence and Product (`node-light.png`). Weak in Brand: `brand-context.png` without artwork could be any dark template (finding 16). |
| Specificity | The swap test holds where the node and the Flux rules appear. It fails on the Brand cover without artwork. |
| Fit | Right for technical readers: quiet states, ink, measured contrast (`inuse-*.png`). |
| Simplicity | Good: one rule, 26 roles. One value serves three text roles, too many for disabled (finding 5). |
| Coherence | Broken where the data series outweigh the result (finding 2). The node's form differs in dark, a variant the user kept (finding 15). |
| Craft | The role page and the guideline sheet are finished. `inuse-*.png` holds text that fails Gold (finding 1), and two nodes with two meanings (finding 18). |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | The generated CSS loses the Brand page under a dark system scheme (finding 3); pages hold no literal colour (critic B, grep 0). |
| Completeness | FAIL | No role or rule for multiple selection, highlighted text or placeholder text (finding 4); the pair list leaves out allowed pairs (finding 11). |
| Generativity | FAIL | Multiple selection, a text highlight or a large result needs a new rule (findings 4 and 7). |
| Accessibility | FAIL | Text in `inuse-*.png` fails Gold (finding 1); focus relies on an unstated offset (finding 6); large `text.primary` exceeds Lc 90 with no binding (finding 7). |
| Behaviour | NOT SEEN | Forced colours and a user's override of text colour need a render with forced colours and a user stylesheet. No component exists. |
| Words | NOT SEEN | No `/copy-scrive` pass on the descriptions; the footer of `inuse-*.png` claims "0 failing" while failing (finding 1). |

## Findings

Who found each: L the lead, A the visual critic, B the system critic (by their numbers in the part).

| # | Finding | Gravity | Kind | Seen in | Evidence | Fix, and its cost to the character | Who |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | The specimen sheet sets `text.secondary` at weight 400 (`.tok` 15 px, `.foot` 16 px), which fails ARC Gold; the pair list never measures that use, and the footer claims "0 failing". | blocking | execution | `inuse-light.png`, `inuse-dark.png`: token labels, footer | Lc 85.4 light and −77.9 dark need 16.5 and 18 px at 400 (`fontLookupAPCA`, rerun) | Secondary only at 500 and above, or ink; the pair list covers every use a render makes, and a test reads the pages' text styles against it. No cost. | B1 |
| 2 | The data series outweigh the result: `series.1` is `neutral.30` in light and `neutral.91` in dark, against the route's 0.42 and 0.70. `ramp-compare-*` changed this role while claiming to compare rules only. | important | composition | `ramp-compare-evidence-dark.png`, columns 1 and 3; `lightness-evidence.png` | In lightness only, the dark bars are the brightest mass beside the result (brief, criterion 3) | `series.1` at the route's weights (light `neutral.41`, dark `neutral.70`), every series quieter than the result's ink; redo `ramp-compare-*` with the roles held. It restores the route. | L1, A3 |
| 3 | The generated CSS loses the Brand context when the system scheme is dark: `:root:not([data-theme="light"])` (0,2,0) beats `[data-context="brand"]` (0,1,0). | important | execution | not in the renders, which use only the light scheme | rerun: `preferredColorScheme=0` gives page `#121319`; `=1` gives `#030306` | Generate the context selector with the higher specificity, or order the layers; render each combination (the checklist line added in this run). No cost. | B2 |
| 4 | Selection has no role or rule for multiple selection, highlighted text (`::selection`) or placeholder text; the hover and selected surfaces are one value. | important | concept | `node-*.png` ("Don't: a node on every row"); `roles-*.png` | brief, deliverable 3, "selection"; `craft.md`, Colour; `FDFBFE:F3F1F4` Lc 0.0 | Multiple selection: `surface.raised` with a ✓ in ink, the node kept for the one current choice; a highlight role (light `neutral.90`, dark `neutral.41`); a placeholder role at Gold's non-fluent rule. No cost. | A4, A5, B6 |
| 5 | Disabled text has no value of its own: `text.disabled` equals `text.secondary` in each view, so a disabled row or menu item reads as enabled. | important | concept | `roles-*.png`, three rows of one value | crit.md: "a state not designed" | Light `neutral.52`, dark `neutral.77`, measured by Gold's non-fluent rule; the dashed edge stays on controls. | A2, L4 |
| 6 | Focus relies on a 2 px offset the system never states: `focus.ring` equals `action.primary` (Lc 0.0) and measures −8.5 to −21.6 against the other fills. | important | execution | `inuse-*.png`, Focus column | rerun: `F0EDF1:DFDDE1` −8.5; `15161C:15161C` 0.0 | Write the offset into the focus rule, and measure the ring against the surface in the gap and against each fill it may surround. | B5 |
| 7 | `text.primary` has no size bound: above 36 px it measures 96.8 on the page, over Gold's cap of 90. | important | concept | no render; `matrix.json` | brief, Accessibility target | The description and the pair list bind `text.primary` to 36 px and less, and `text.display` above. | B7 |
| 8 | Two published descriptions say "16 px at weight 500 or larger", and the sheets set content at 16 px, under ADR 0006's provisional 18 px (the user flagged it). The pairs hold at 18 px. | important | execution | `roles-*.png`, `color.text.secondary`; `inuse-*.png` | `source/tokens/theme/light.tokens.json` line 26; ADR 0006 | Descriptions name no size; render the sheets at 18 px; keep 16 px only as a named stress row. | A1, L2 |
| 9 | The generator's check of the Resolver is tautological: `resolve()` reads its own table, never `armorer.resolver.json`. The report's Goals and ADR 0008's risk mitigation claim otherwise. | important | execution | `source/src/system.mjs` | critic B's own resolver: a swapped `resolutionOrder` changes 25 roles that the generator cannot see | The generator reads the token files and the Resolver; the claims are corrected. | B3 |
| 10 | Schema validation cannot confirm the format: an alias to a missing token, a `default` outside `contexts` and a missing `$ref` all pass the official schemas. | important | execution | the planned test 1 | critic B's negative copies, jsonschema 4.19.2 | Add a conformant resolution check (aliases, defaults, references) beside the schemas. | B4 |
| 11 | The pair list is written by hand and nothing tests that it is complete. It leaves out data on the figure plate, focus against fills, and the node on a raised row. | important | execution | `source/src/pairs.json` | all pass when computed (A9), but none is listed | Each role declares the grounds it may sit on, as data with a schema; a test derives and measures every pair; render a four-series line chart. | B8, A9 |
| 12 | The source is ambiguous: the generator holds values in code and writes the token files, while ADR 0008 makes the files the only source. | important | concept | `source/src/system.mjs` lines 13 to 97 | ADR 0008, Decision | The plan names the owner of each file. Tests assert literals, never `rule.mjs`. | B9 |
| 13 | Figma Variables bound in designs are a consumer before 1.0.0, outside ADR 0011's trigger. | important | concept | the plan, increment 5 | principle 17 | To decide; answered below: ADR 0012. | B10 |
| 14 | The planned reference images cannot be reproduced: fonts are not stored, and one scheme is rendered. | important | execution | the plan, increment 4 | `source/tools/render.sh` | Pin the fonts with their licence, and render each combination. | B11 |
| 15 | The node's form differs in dark and Brand: the ring is the ground, so a bare violet dot shows. | minor | execution | `node-dark.png`, `brand-context.png` | route B as signed | To decide; answered below: kept as the route's variant. | A6 |
| 16 | The Brand cover cannot be judged without artwork, and its title is dimmer than it may be (`neutral.86`, −78.5). | minor | composition | `brand-context.png` | Visual Alignment, Brand | Render it with the wallpaper, outside the repository; dark `text.display` at `neutral.90` (−85.8). | A7 |
| 17 | In light, primary pressed cannot be told from rest: `#06070B` against `#15161C`, Lc 0.0. | minor | execution | `inuse-light.png`, Primary row | rerun: 0.0 | Light `action.primary.pressed` at `neutral.38`, toward the page as dark does. | A8 |
| 18 | The specimen sheet shows two nodes with two meanings (the selected row and the chart's result). | minor | concept | `inuse-*.png` | the node rule | Split selection and result into separate sheets. | L3 |
| 19 | Some names stretch the grammar: an ordinal in `data.series.<n>`, `border.control.hover` serving pressed, `action.destructive.pressed` with no rest value. | minor | execution | the token files | ADR 0009 | The grammar names an ordinal slot and an engaged state, or the names change before 1.0.0. | B12 |
| 20 | ADR 0010 compares the status quo on route B's 92 pairs and the others on the new 188. | minor | execution | ADR 0010, Options | `B/check.txt` | Run route B's values on the 188 pairs. | B13 |
| 21 | Docs drift: the report says the ADRs are `PENDING` (only their Critique was); `colour.md` omits the dark Flux step. | minor | execution | the report, `topics/colour.md` | the ADR files | `colour.md` corrected in this run; the report stays as written. | B14 |

To decide, with the user's answers (2026-12-20):

| # | Question | Recommendation | Answer of the user |
| --- | --- | --- | --- |
| 15 | The node in dark: the route's bare dot, or a light ring? | keep the route | Keep the route: in dark the ground holds the node, a meant variant. |
| 13 | Figma before 1.0.0 | Figma is a consumer | "Treat Figma as a consumer when its variables are first used in persistent production designs or published libraries. Experimental synchronization and validation remain possible during 0.x. The first persistent consumer, whether Figma or code, triggers 1.0.0 and the deprecation policy of ADR 0011. The synchronization mechanism must preserve existing Figma variable IDs across updates and renames. Never delete and recreate variables unnecessarily. Verify binding integrity and provide explicit migrations for breaking changes. Record this refinement in a new ADR." Written as ADR 0012. |
| — | A proposal for the bar (finding 3 escaped because the renders used one system scheme) | add a line to `/sistema-progetta` | Added, changed by the user: one canonical line in "What is seen" of `.claude/skills/revisiona/checklist.md`, referenced from Phase 3 of `/sistema-progetta`, in the user's words: "Render and verify every supported combination of theme, context, platform preferences and explicit user preferences, including automatic mode. Verify that the actual resolved values match the expected design tokens for each combination and that override precedence is respected. Token-level validation alone is insufficient." |

## Character

What must survive the fixes, as both critics and the lead name it:
- the page one step under Paper White;
- every word in ink derived from Void;
- Flux Blue only on structure;
- one violet node at the joint where a rule meets the result, and its guideline (`node-*.png`), the strongest artefact of the set;
- focus as an ink ring, apart from selection;
- quiet states carried by icon and word.

No accepted fix adds chroma. Findings 2 and 17 move values back toward the route; finding 4 adds rules and one role in ink.

The runner-up for the neutral rule, the straight line, has a strong case from both critics. It has no fitted parameter, it passes the same 188 pairs, and the trace of the tent is not seen at the size of use. The tent is the user's decision (ADR 0010), so it is not counted as a defect. The line would win if a study with people (criterion 6) found the trace unseen.

## Independent critique

- Level: full, because the work adds the first published token interface and its themes (`.ai-docs/critique.md`, "The level of a run").
- Critic A: `.claude/agents/critic-visivo.md`, the creative rubric and the craft.
- Critic B: `.claude/agents/critic.md`, the system rubric, the checklist of `/revisiona`, the tokens and the tests.
- Count A: 9 findings: 8 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 166,484 tokens, 5 minutes.
- Count B: 14 findings: 13 accepted, 0 rejected, 1 to decide; one part of B1 withdrawn after the rebuttal. Cost: 132,211 tokens, 9 minutes.
- Briefs, replies and rebuttal: `2026-12-20-design-systems-colour-foundations/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important | `light.tokens.json` line 26 says 16 px; ADR 0006 line 71 says 18 px | held: ADR 0006 |
| A2 | Accepted, important | three roles share `neutral.38` and `neutral.86` | held: `.ai-docs/crit.md`, "a state not designed" |
| A3 | Accepted, important | `lightness-evidence.png`; the route's 0.42 and 0.70 against 0.30 and 0.91 | work: a value changed without naming it |
| A4 | Accepted, important | hover and selected share `surface.raised` | held: the brief, deliverable 3 |
| A5 | Accepted, important | no role for `::selection` in the token files | held: the brief, deliverable 3 |
| A6 | To decide, minor | answered: keep the route | — |
| A7 | Accepted, minor | `brand-context.png` without artwork | — |
| A8 | Accepted, minor | `06070B:15161C` Lc 0.0, rerun | — |
| A9 | Accepted, minor | joined with B8 | — |
| B1 | Accepted, blocking, on `inuse.html`; the `node.html` part withdrawn | rerun: 16.5 px and 18 px needed at 400; `.cap .why` matches no element | held: `.claude/skills/sistema-progetta/SKILL.md`, "every pair of colours in every theme measured" |
| B2 | Accepted, important | rerun with `preferredColorScheme=0`: page `#121319` | bar: the line added to "What is seen" of the checklist, on the user's yes |
| B3 | Accepted, important | `system.mjs` reads only `pairs.json` | work: a self-check that compared the generator with itself |
| B4 | Accepted, important | critic B's negative copies pass the schemas | work: schema validity taken for conformance |
| B5 | Accepted, important | rerun: 0.0, −8.5, −16.7 | held: `.ai-docs/topics/colour.md`, focus "inside and outside edges of the control" |
| B6 | Accepted, important | joined with A4 and A5 | held: the brief, deliverable 3 |
| B7 | Accepted, important | light ink on the page 96.8 | held: ADR 0006, text above 36 px at most Lc 90 |
| B8 | Accepted, important | the missing combinations pass when computed, unlisted | work: a hand-written list with no completeness test |
| B9 | Accepted, important | `system.mjs` lines 13 to 97 write the token files | work: the owner of each file left unnamed |
| B10 | To decide, important | answered: ADR 0012 | — |
| B11 | Accepted, important | fonts not stored; one scheme | held: `.ai-docs/craft.md`, Renders, "the typefaces come from the repo" |
| B12 | Accepted, minor | the token files | — |
| B13 | Accepted, minor | `B/check.txt` reads 92 pairs | — |
| B14 | Accepted, minor | the ADR files read "Status: Accepted" | — |

### Rebuttal

One part of B1, on `node.html`, went back to critic B with its counter-evidence. It was withdrawn (`critique.md` of the part).

## Sources

- The design report and its folder, `.ai-docs/reports/systems/2026-12-20-colour-foundations/`: 16 renders and `source/`, read on 2026-12-20.
- Figma *Personal Brand → Main*, Color Specification, through the Figma MCP on 2026-12-20, before the crit.
- The level references in `~/.local/share/armorer/references/`, seen on 2026-12-19 and named in the brief.
- APCA `apca-w3` 0.1.9 (`fontLookupAPCA`) for every rerun Lc; Chromium 159.0.8154.58 headless with `--blink-settings=preferredColorScheme` for the scheme check; ImageMagick 7.1.2-18 for `lightness-evidence.png` (`source/lightness.sh`).
- The DTCG 2025.10 texts and schemas as read on 2026-12-20 (`.ai-docs/reports/systems/2026-12-20-colour-foundations.md`, Sources).

Not verified: the Brand cover with its artwork; forced colours and a user's override of text colours; the renders on the owner's displays.
