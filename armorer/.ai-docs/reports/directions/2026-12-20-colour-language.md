<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Routes for the colour language of Armorer, 2026-12-20

- Skill: /direzione-esplora
- Commit: `488526915a167c0ee7641b1c96bea971629ef0d9` (Monad). Armorer was untracked.

## Summary

- A · Engineered Field: "One light, dimmed by rank": every role takes Signal Violet's hue at a measured share of its sRGB maximum chroma; the crest is a lit line.
- B · Paper and hairline: "Ruled in blue, written in ink, marked once": paper one step under Paper White, structure in Flux Blue hairlines, ink text, one violet node where a rule meets the result.
- C · Instrument: "Every colour is a reading": a grey lightness scale, violet as the needle.
- The user chose B on 2026-12-20. Level: normal: the routes explore and the user chooses; no product is shipped.

## The brief

- Brief: `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, signed on 2026-12-19. Proposition: a technical reader finds what matters first, and trusts it, because Monad's colour never points anywhere else. Idea: hold the field, light the crest. Read whole, with ADRs 0003 to 0006.
- The Figma file was read first (ADR 0004): Brand Foundations, Color Specification but for its old Brand Book, and, as the user asked, every image of Visual Exploration. The page holds three explorations; Controlled Performance, the selected one, groups 8 references under "Source references" (`707:62`): composition, colour composition, performance evidence, typography, editorial, material, texture, motion behaviour. Seen: almost all achromatic (black, warm paper, greys, brushed metal, silver line fields); one chromatic hue per piece at most (violet in the stationery, an orange-red accent in the report spreads); emphasis often by lightness (white words beside grey ones in the typography reference).
- Conventions of the category, from the landscape of 2026-12-19 (`.ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md`), seen as images: product systems keep neutrals near grey and spend one strong accent (Geist, Linear); palettes sold as an identity tint every surface and reuse hues across meanings (Catppuccin, Rosé Pine, Nord); data publications go grey first with one reserved highlight (Datawrapper); states take their own hues (libadwaita, FT).

## Territories

| Route | Lever | Truth it starts from, with its evidence | Ground it excludes |
| --- | --- | --- | --- |
| A · Engineered Field, extends | the brand's making | the selected art direction (`596:3077`, `707:37`): lines on Void Black, Signal Violet for the crests; measured, every chromatic pixel of the wallpapers at H 296–304 | achromatic or warm neutrals; Flux Blue as the main structure; a light paper page as the start |
| B · Paper and hairline, departs | the users | the audience judges by evidence (`596:198`); ARC's Paper Reading Experience; the references composition, editorial and performance evidence: light paper, strict grids, black type, one accent | the dark violet field and depth; structure in the violet's hue; atmosphere; an instrument metaphor |
| C · Instrument, reframes | a word: "performance", read as measured performance | Strategic Foundations, "measurable performance", "verifiable and performant systems"; the references material and typography (emphasis by lightness) | the tinted field of A; the editorial paper of B |

## Exploration

Each territory was explored apart (`.ai-docs/agency.md`, Routes): A and B by two subagents in their own folders, C by the lead, before reading their returns. Wide sheets beside this report.

- A (`A-wide.png`): 12 versions of how much of the violet's hue the field carries and how lines draw structure, on one layout. Kept I: grounds at Void Black's own share (13.5%), text and data at 6%, lines at 40% (the artwork's share), crest at 100%. Fell: 0% and 4% read grey, 8% loses Void's tint, 13.5% everywhere turns data violet-grey, 20% and 30% spend the violet on mood, the artwork as ground loses the crest, a flat chroma turns the light page lavender, lines without hue leave the artwork, lines at full chroma make two lights, bright lines outshout the data.
- B (`B-wide.png`): 18 versions in three passes on the Evidence page: the paper, the hairlines, the node. Kept P5 (L 0.962 in Paper White's own hue), section rules, and N6 (the ringed node at the joint where the 100% bar meets its rule). Fell: Paper White as page (breaks the Paper Reading Experience), L 0.975 (no raised face), L 0.950 and 0.935 (grey canvas; the bare node under Lc 45), tints (lavender, blue-grey), a drawn column grid (cuts the words), a ledger rule per line, crosses alone, neutral rules (any document's: swap test), a margin node (points at text, not evidence), three nodes (no longer one point).
- C (`C-wide.png`): 8 versions of the lightness ladder and its trace. Kept a trace fading from C 0.011 to 0.004 on 11 equal steps (ΔL 0.08). Fell: 6 steps (secondary text lost), a constant trace of 0.010 (the light end turns lavender), traces at or under 0.006 (invisible), a trace in one half only (a seam).

## Routes

### A · Engineered Field

- Idea and chain: "One light, dimmed by rank." Measured on the wallpapers, each band of lightness lies within 0.004 C of the OKLab segment from Void Black to Signal Violet; reading: depth is made by dimming one light, never by adding a colour; form: four ranks of share at H 298.81 (text and data 6%, grounds 13.5%, lines 40%, crest 100%); states leave the hue at 50%; focus a neutral ring; the crest a lit line (the result's rule, the 100% line, the current row's gutter). After the crit the lines moved to H 273.81 at the same 40% (`A-lines-hue-compare.png`): the crest reads sharper, and the violet card refuses "repeated low-priority or supporting elements".
- Applications: `A-evidence-light.png`, `A-evidence-dark.png`, `A-product-light.png`, `A-product-dark.png`; cover and stylescape outside the repo (see Sources).
- Palette: 20 roles per theme, one hue, five shares; Signal Violet 100%, states 50%. APCA: 131 pairs, 0 failing at ARC Gold (`source/A/check.txt`); the crest Lc 47.1 on the light page, −48.5 on the dark.
- Risk: light mode close to ordinary; the signature rests on lines no contrast rule protects (grouping by space binds); dark states pastel. Cost: low: one hue, five shares, a table of steps.

### B · Paper and hairline (chosen)

- Idea and chain: "Ruled in blue, written in ink, marked once." The reader judges evidence; the brand must not stand between reader and result, so it shrinks to one point the structure places. A bare violet node keeps Lc 45 only on paper at L 0.962 or lighter (45.3), and touching the grey bar it falls to −34.9: hence the ink ring and the 2 px paper gap.
- Applications: `B-evidence-light.png`, `B-evidence-dark.png`, `B-product-light.png`, `B-product-dark.png`; cover and stylescape outside the repo.
- Palette, OKLCH and hex, light and dark; neutral hues follow H = 273.81 + 41 (L − 0.1015) / 0.8919, from Void Black to Paper White:

| Role | Light | Dark |
| --- | --- | --- |
| surface/page | 0.962 0.007 313.4 `#F4F1F6` | 0.19 0.012 277.9 `#121319` |
| surface/raised | 0.9934 0.0045 314.81 `#FEFCFF` | 0.235 0.013 279.9 `#1D1D24` |
| surface/void, covers only | 0.1015 0.0087 273.81 `#030306` | same |
| text/primary, focus/ring, action/primary | 0.20 0.014 278.3 `#14151C` | 0.95 0.004 312.8 `#EFEEF0` |
| text/secondary, display, disabled | 0.38 0.019 286.6 `#41414C` | 0.86 0.007 308.7 `#D2D0D4` |
| border/hairline, structure only | 0.6196 0.072 273.81 `#7883B2` (Flux Blue) | 0.72 0.05 273.81 `#9AA3C5` |
| border/control | 0.60 0.014 296.7 `#817F88` | 0.70 0.010 301.3 `#9F9DA4` |
| mark/node | 0.7096 0.1769 298.81 `#B184FF` | same |
| action/destructive, pressed only | 0.42 0.09 27 `#773731` | 0.84 0.05 27 `#EABFB9` |
| state/error, warning, success | 0.47 0.10 27; 0.49 0.06 80; 0.47 0.07 150 | 0.84 0.05 27; 0.84 0.05 85; 0.84 0.065 150 |
| data/series-1 | 0.42 0.019 288.5 `#4C4C57` | 0.70 0.010 301.3 `#9F9DA4` |

- APCA: 92 pairs, 0 failing at ARC Gold (`source/B/check.txt`); thinnest: the node against its ring, Lc 47.9 light and 48.1 dark, capped near 49 by the immutable violet. States at 0.28–0.59 of their maximum, under the violet's 1.00. Resonance Ember has no role outside artwork.
- Type: Inter 4.1 and JetBrains Mono 2.304, nothing under 15 px. Shape, space, icons and motion are outside the colour brief; icons drawn as simple strokes with a word beside each state. Voice sample: "Signal Violet uses 100% of the chroma sRGB allows at its lightness and hue."
- Risk: thin character without the node and the rules; the joint exists only where a rule meets the result, so other views need a fallback place for the node; disabled text is aliased to secondary, so the dashed edge and the word carry the state; Paper White as raised face and inverse sits beside its card's refusal of an "automatic background or foreground token". Cost: about 23 roles per theme from one hue rule (`build.mjs` already generates them); the node is a three-layer component that needs its ground declared; 1 px hairlines need pixel care at other scale factors (only 1× rendered); charts with several series need a categorical set not yet designed.

### C · Instrument

- Idea and chain: "Every colour is a reading: the scale is grey, the peak is violet." Neutrals on an equal-lightness ladder (L = 0.14 + 0.08 k, C = 0.012 − 0.008 L, H 299); Flux Blue steps draw the scale; the violet needle sits on a dial face (Paper White in light, the raised step in dark), since on the light reading surface it reaches only Lc 40.9.
- Applications: `C-evidence-*.png`, `C-product-*.png`; cover outside the repo. APCA: 48 pairs, 0 failing (`source/C/check.txt`).
- Risk: it reads as a generic developer tool (the crit's finding 3); the swap test fails. Cost: lowest: a formula, two Flux steps, four states.

## Side by side

`side-evidence-light.png`, `side-evidence-dark.png`, `side-product-light.png`, `side-product-dark.png`: A, B and C on the same content, at half size. B's Evidence is found first and reads as the brand's own: the node pins the 100% joint and the sentence continues from it. A is the most coherent across cover, page and controls, but its light pages sit close to an ordinary product. C's needle is the clearest numeric reading and the least specific page.

## Recommendation

- Ship B. It meets the proposition where the audience judges (Evidence), gives Flux Blue a real job, and keeps the violet a single, placed point. The lead explored C.
- Ranking: the lead B, A, C; the visual critic B, A, C.
- Strongest case for A: the only route where cover, page and controls are visibly one system with the selected artwork; the strongest cover; the richest dark Product. Strongest case for C: the simplest system and the clearest reading of a number.

## The choice

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| Which route? | B | B · Paper and hairline |
| Renders that contain the owner's artwork, in a public repository? | outside the repository | outside the repository: covers and stylescapes stay in `~/.local/share/armorer/routes/2026-12-20-colour-language/` |
| Criterion 5 of the brief, read literally, fails in all three routes | read "defined", not "used" | no role is defined for one context only; a role may be missing where its element is missing |

No proposal of `.ai-docs/skills/learning.md`: every lesson below is `held:` or `work:`.

## Independent critique

- Level: normal: the routes explore and the user chooses.
- Critic: `.claude/agents/critic-visivo.md`.
- Count: 13 findings: 13 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 161,947 tokens, 5 minutes.

### Brief

Read first: /home/andreaaazo/Dev/monad/armorer/CLAUDE.md and /home/andreaaazo/Dev/monad/armorer/.claude/agents/critic-visivo.md (where CLAUDE.md asks to read the Figma file first: the lead read it today; its frames are given as images below; do not call the Figma MCP).

FIRST LOOK, before any other file: look at the renders of three chromatic routes, A, B and C, for the colour language of Armorer (the design system of the Monad brand), at their size of use, and write your three lines for each (what it says, to whom, what makes it different). Renders, all in /home/andreaaazo/snap/chromium/common/armorer-routes/:
- Each route X in A/, B/, C/: stylescape.png (1920x1080, a board), brand.png (1920x1080, a cover, dark), evidence-light.png and evidence-dark.png (1440x900, a technical results page), product-light.png and product-dark.png (1440x900, controls in their states), wide.png (the wide sheet of the route's deciding choice).
- Side by side, same content, reduced: compare/side-*.png.
Size of use: covers at 1920x1080 on a desktop display; pages at 1440x900 on a laptop at scale 1.

THEN the bar, each file whole: /home/andreaaazo/Dev/monad/armorer/.ai-docs/crit.md, .ai-docs/craft.md (Colour, Contrast, Data), .ai-docs/agency.md, principles 19, 20 and 21 of .ai-docs/principles.md, the signed brief .ai-docs/reports/briefs/2026-12-19-colour-language.md, and its level references in /home/andreaaazo/.local/share/armorer/references/ (the files the brief names). The owner's art direction and references: /home/andreaaazo/snap/chromium/common/armorer-routes/kit/refs/ (figma-visual-alignment.png, figma-color-cards.png, figma-strategic-foundations.png, and the eight cp-*.png references of Controlled Performance) and kit/artwork/ (the selected wallpapers). The shared content and constraints: kit/KIT.md. Each route's palette.json, pairs.json and check.txt are in its folder; kit/check.mjs reruns the contrast checks (node kit/check.mjs X/pairs.json).

ONLY AFTER your first look is written: the lead's rationale, /home/andreaaazo/snap/chromium/common/armorer-routes/compare/rationale.md.

The question: rank the three routes, by the creative rubric of crit.md (idea, distinctiveness, specificity by the swap test, fit, simplicity, coherence, craft), against the signed brief and its level references, at the size of use and in both appearances. Find what is wrong in each: every finding with its gravity by crit.md, its kind, its render and place, the evidence, the fix. Say what gives each route its character, so a fix does not remove it. Never a vague wish.

By words: no WebFetch, no long test, nothing written under /home/andreaaazo/Dev/monad or in the route folders; scratch only under /home/andreaaazo/.cache/armorer-research/critic-visivo-routes/. Reply concisely in English in the format of your agent file, with the ranking.

### Reply

- **What I was given:** the renders of routes A, B and C (stylescape, brand, evidence light and dark, product light and dark, wide) and `compare/side-*`; the bar (`crit.md`, `craft.md`, `agency.md`, principles 19 to 21, the signed brief); the level references; the owner refs in `kit/refs/`; `KIT.md`; each route's `pairs.json`; and, after my first look, `compare/rationale.md`. Not given: the Figma file live (refs only), `.ai-docs/topics/design.md` (not read), and a verdict from the author. The rationale says the lead explored C itself. I ignored that and ranked by the renders.
- **Tools:** Read, Bash and SubagentHandback. WebSearch was available and not used. The agent file lists Grep and Glob, but this run did not have them. Scratch work is in `/home/andreaaazo/.cache/armorer-research/critic-visivo-routes/`: `lk.mjs` (APCA plus the Gold font lookup, using kit `apca-w3` 0.1.9) and 1:1 crops.
- **First look** (three lines per route, written before the rationale):
  - **A**:
    - What it says: one violet light runs through everything, and only the crest is at full strength.
    - To whom: engineers reading evidence.
    - What makes it different: the full-bleed artwork cover, and the hue carried in every surface and line.
  - **B**:
    - What it says: a paper page ruled in Flux Blue hairlines, set in ink, with one violet node where a rule meets the result.
    - To whom: readers of technical documents.
    - What makes it different: blue structure lines and a single ringed violet point.
  - **C**:
    - What it says: a grey lightness scale read like an instrument, with a violet peak.
    - To whom: the same audience.
    - What makes it different: a gauge, a big numeric readout, violet focus rings, and black boxes behind the cover type.

**Ranking: 1. B (Paper and hairline), 2. A (Engineered Field), 3. C (Instrument).**

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Idea | strong, measured from the artwork | strong, can be repeated | weak: it is the "grey plus accent" the brief rejected |
| Distinctiveness | Brand best; light UI near-ordinary | Evidence and Product best | generic developer tool |
| Swap test | holds in dark, weak in light | holds: three brand colours each in its card role | fails |
| Fit (dials: Evidence light first, Brand dark at 7) | best Brand | best Evidence | the gauge on the cover is a HUD the brand refuses |
| Simplicity | five shares, all used | simple | simple |
| Coherence | best across contexts | Brand cover is its weakest part | split between gauge and readout |
| Craft | clean, with one Paper Reading Experience doubt | clean | two Gold failures |

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **C: disabled text fails ARC Gold.** It is checked as "spot" text (Lc 30). The brief puts disabled text inside Gold's size lookup. A user cannot read the disabled labels. Fix: give disabled labels a step that passes the lookup at 16 px 500 (A uses Lc 77–83, B uses 78–86), and show disabled by a dashed edge and no fill. | blocking | execution | C/product-light and C/product-dark: row "focus/ring · disabled", the disabled column of buttons | `node lk.mjs 87858A:0A080D 87858A:EBEAEE` gives Lc −37.4 (needs 60 px at 500) and 52.0 (needs 26 px at 500). The text is 16 px. Brief, Accessibility target: "disabled and placeholder text included". | measured | An ARC reading that leaves disabled text outside the lookup at Gold |
| 2 | **C: in the appearance switch, selection is shown by a fill alone.** That fill is invisible, and the only violet ring sits on another segment ("System"). The reader takes System as chosen, but `.on` is Light. Fix: put the ✓ glyph and an ink edge inside the selected segment, as C's own rows do. Keep the violet ring for focus only. | blocking | execution | C/product-light and C/product-dark, Appearance switch | `C/product-light.html:43-44`: `.on` is a background, `.fo` is the ring. Selected fill DEDDE1 against the page EBEAEE gives Lc 0.0; against FEFCFF, 15.9. Both are under Lc 45. 1:1 crops `c-switch-*.png`. | measured | none |
| 3 | **C: the idea is the alternative the brief rejected.** The brief rejected "hue-less minimalism with an accent anyone could own". C's line is "the scale is grey; the peak is violet". Change the violet to any hue and the Product and Evidence pages hold the same, so the swap test fails. The wide sheet's 8 versions are identical at size, so the deciding choice (the trace) cannot be seen. Fix: give the ladder a visible form in every view, for example a lightness rule in the margin keyed to each surface step, with a visible trace. Or drop the route. | important | concept | C/wide (all 8 panels); compare/side-product-light (right) | The ladder is C = 0.012 − 0.008 L. The board says "the scale is grey". The wide panels differ only by 0.004–0.012 C. | seen | The user picking out C's page with the mark covered (criterion 6) |
| 4 | **C: the cover's lightness gauge is a decorative HUD.** It measures nothing on the cover, and the brand refuses "decorative HUDs". Black knockout plates cut the field behind the title, and the subtitle plate has a different width. Fix: remove the gauge. Set the title in a Void region of the artwork with no plates, or crop the field so a dark area holds the text. | important | composition | C/brand: right gauge, lower-left plates | Strategic Foundations, What The Brand Shouldn't Be (as quoted in the brief). Seen at 1920 and reduced. | seen | none |
| 5 | **C: in light, the crest needs a Paper White chip.** Next to "100%" it reads as a text caret or a stray white box. Dark has no chip, so the mark changes form between appearances. Fix: a reading surface where the violet itself reaches Lc 45 (B's F4F1F6 gives 45.3), or ring the mark in ink as B does. | important | execution | C/evidence-light beside "100%"; C/stylescape lower panel | `lk.mjs B184FF:EBEAEE` gives Lc 40.9; `B184FF:F4F1F6` gives 45.3. Pixel 306,212 is FEFCFF. | measured | none |
| 6 | **A: structure lines carry Signal Violet's hue (40% share).** The violet card refuses "structural flows and connections assigned to Flux Blue" and "repeated low-priority or supporting elements". The brief's insight warns that violet spread "points nowhere". In dark, the purple grid sits next to the violet 100% line and blurs the crest. Fix: draw the lines at the hue of Void and Flux Blue (273.81) at the same 40% share, and compare side by side with the current version. | important | concept | A/evidence-dark chart grid; A/product-dark row rules | border/hairline is 0.320 0.069 298.8 (dark) and 0.860 0.032 298.8 (light), from the A stylescape. Crop `a-ev-dark-crest.png`. | inferred (a reading of the card) | The owner reading the card's refusal as about full Signal Violet only |
| 7 | **A: in light, the figure and the table sit on Paper White (FEFCFF), the brightest element of the page.** Gold's Paper Reading Experience rule asks the reading surface to be darker than the brightest element. The same holds for the light Product list. Fix: data and text on the page step (F5F5F6), with the panel drawn by a hairline. | important | execution | A/evidence-light figure panel; A/product-light list | Pixel 300,500 is FEFCFF and the page is F5F5F6. `KIT.md`: "Paper White … never the reading surface". | measured (pixels); inferred (whether table text counts as body) | A reading of the guide that limits it to body paragraphs |
| 8 | **B: destructive buttons are filled with the error colour at rest.** In Product they are the largest chromatic mass and outweigh the violet nodes. Brief principle 3 says states win "by shape, icon, words and position". Delete also has the same weight as the primary button. Fix: at rest, an ink outline with a state/error edge and an icon; fill only on pressed or inside a confirmation. | important | composition | B/product-light and B/product-dark, Destructive row; B/stylescape components | `color.py`: 0.47 0.10 27 has share 0.52; 0.84 0.05 27 has share 0.57. That is under the violet in chroma, but it covers areas of about 70×40 px, five times. | seen | none |
| 9 | **B: Flux Blue becomes the border of every rule and table.** That comes close to its card's "replacement for the neutral … colour systems" (a risk the author also names). Fix: keep Flux Blue for Evidence structure (grids, axes, section rules) and give row and control edges to B's own neutral `border/control` (#63626C). Or ask the user to rule on it. | important | concept | B/product-* row rules; B/stylescape | `check.mjs`: hairline #7883B2 on F4F1F6, Lc 56.7. The Flux Blue card, Not Used For. | inferred | The owner reading row rules as "technical structures" (Used For) |
| 10 | **B: the Brand ground is carbon (#121319), not Void.** The artwork's black (#030306) shows as a letterboxed plate. Visual Alignment says "Start with Void Black", and Brand mode is "violet lines on black". Fix: Void ground, with the frame drawn only by the hairline. | minor | composition | B/brand, around the plate | Pixels 30,30 = 121319 and 900,150 = 030306. | measured | The plate meant as the idea, kept beside a Void version |
| 11 | **A: hovered and selected rows have the same fill.** Selection rests on a 3 px violet gutter outside the panel edge. Fix: add an ink edge or a ✓ inside the row. | minor | execution | A/product-light and A/product-dark rows | `lk.mjs EAE9EC:EFEEF1` gives Lc 0.0. Crop `a-prod-bar.png`. | measured | none |
| 12 | **C: numeric columns are left-aligned, so decimals do not line up** (298.81 / 58.81). Fix: right-align with tabular figures. | minor | execution | C/evidence-* table, column H | `craft.md`, Data and Type | seen | none |
| 13 | **C: the icons are swapped against the norm.** Error is a triangle and warning a circled "!", and the triangle is also on Delete. Fix: error as a circle or octagon, warning as a triangle. | minor | execution | C/product-*, States | Primer and Atlassian references; A's set | seen | none |

**Character** (what must survive the fixes):

- **A:** one violet hue dosed by measured shares taken from the artwork. The full-bleed field on the cover. The crest as a lit line (the result's rule, the 100% line, the row gutter).
- **B:** the paper one step under Paper White, ink text, and the Flux Blue grid. A single ringed violet node at a joint, where the sentence continues from it. Selection as a node and focus as an ink ring.
- **C:** the equal-lightness ladder, the big numeric readout, and the mono labels set like an instrument.

**Runner-up (A):** A is the only route where the cover, the page and the controls are visibly one system with the selected artwork, and it extends what the owner approved. Its Brand moment is the strongest of the three at 1920. Its wide sheet is the best exploration of the three (12 versions, each with its reason). If Product's appearance (TBD) settles on dark, A's dark Product is the richest. A also stays clear of B's risk with Flux Blue's card. If finding 6 is fixed by moving the lines toward hue 273.81, A loses most of its main weakness.

**Right as it is** (points I tried to break and could not):

- `check.mjs` rerun gives A 134/0, B 92/0 and C 44/0 failing. Besides C's disabled text and switch (findings 1 and 2), I found no other pair failing.
- No route puts the violet on text or uses it as a fill.
- In A and B, focus (a neutral ring) is kept apart from selection (a violet mark), at the level of `atlassian-color-states`.
- B's dark node has a gap ring, so the violet never touches the grey bar (crop `b-ev-dark-node.png`).
- State colours stay under the violet's share: A 50%, B 52–57%, C 60%.
- In all three Evidence pages the result sentence is the strongest or largest text, so it is found first.
- All three dark themes are designed: surfaces rise with elevation, and none is an inversion.
- The states carry an icon and a word in every route.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking | The kit's check gave disabled text a flat floor of 30; corrected to the lookup with Lc 20 off, never under 30 (ARC Gold, Non-Fluent and Incidental). C's disabled text now n78 dark, n54 light, with a dashed edge; 48 pairs pass. | work: a tool written for this run misread ARC. |
| 2 | Accepted, blocking | `C-product-*.png`: the chosen segment carries ✓ and an ink edge; the ring stays on focus. | work: a state shown by a fill alone. |
| 3 | Accepted, important, kept as the route's risk | The swap test fails as the critic shows; the test that settles it is criterion 6 of the brief, a page with the mark covered, deferred with the studies with people. The route was not chosen. | held: `.ai-docs/crit.md`, the swap test. |
| 4 | Accepted, important | C's cover now has no gauge and no plates; the title sits in the quiet upper left of the Monogram wallpaper, checked against the brightest artwork under it (Lc −67.2). | held: `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, "decorative HUDs" refused. |
| 5 | Accepted, important | The chip became the instrument's dial face, Paper White in light and the raised step in dark, behind the scale; the needle passes on both (51.6, −47.4). | work: a mark that changed form between appearances. |
| 6 | Accepted, important | `A-lines-hue-compare.png`: at H 273.81 the crest stands apart by hue as well as lightness; A keeps 273.81. | work: a reading of the violet card. |
| 7 | Accepted, important | A's figure, table and list now sit on the page step; Paper White fills controls only; 131 pairs pass. | held: `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, the second exchange rule. |
| 8 | Accepted, important | `B-product-*.png`: Delete at rest is an ink button with an error edge and icon; filled only when pressed. | held: `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, principle 3. |
| 9 | Accepted, important | B's Flux Blue now draws only section rules, chart grids and axes and the cover frame; rows and controls take `border/control`. | work: a reading of the Flux Blue card. |
| 10 | Accepted, minor | B's cover now sits on Void Black. | — |
| 11 | Accepted, minor | A's selected rows carry ✓ inside the row. | — |
| 12 | Accepted, minor | C's numeric columns are right-aligned. | — |
| 13 | Accepted, minor | C's error is an octagon, warning a triangle. | — |

### Rebuttal

None: every finding was accepted.

## Sources

- Figma *Personal Brand → Main*, through the Figma MCP on 2026-12-19 and 2026-12-20: Brand Foundations `580:3077`, Color Specification `579:1150`, Visual Exploration `596:4455` with its titles `596:4462`, `597:4500`, `597:4503` and the 8 references of Controlled Performance (`617:1318`, `617:1327`, `618:1344`, `606:59`, `616:1283`, `618:1352`, `617:1308`, `618:1356`): third-party images of unknown licence, seen as references only, never placed in a render or in this repository.
- Typefaces used in every render: Inter 4.1 (`rsms/inter` release v4.1, `Inter-4.1.zip`, SHA-256 `9883fdd4a49d4fb66bd8177ba6625ef9a64aa45899767dde3d36aa425756b11e`) and JetBrains Mono 2.304 (`JetBrains/JetBrainsMono` release v2.304, `JetBrainsMono-2.304.zip`, SHA-256 `6f6376c6ed2960ea8a963cd7387ec9d76e3f629125bc33d1fdcd7eb7012f7bbf`), both SIL Open Font License 1.1, licence files read in the archives; not stored here, since the repository holds no OFL licence text. To re-render, place their `web/` and `webfonts/` files in `source/kit/fonts/`.
- Not used: DIN Next W1G (its Linotype copyright forbids reproduction without written approval; the owner's licence was not verified) and Tiempos Text (the installed files read "Not Licensed for Desktop Use").
- Images: the two selected wallpapers of `707:37`, the owner's art direction, used only in the covers and stylescapes, which stay outside the repository with their sources in `~/.local/share/armorer/routes/2026-12-20-colour-language/` (the user decided).
- APCA: `apca-w3` 0.1.9 and `colorparsley` 0.1.8 from the npm registry, integrity equal to the registry's (`apca-w3` `sha512-Zrf6AeBeQjNe/fxK7U1jCo5zfdjDl6T4/kdw5Xlky3G7u+EJTZkyItjMYQGtwf9pkftsINxcYyOpuLkzKf1ITQ==`, `colorparsley` `sha512-rObESTTTE6G5qO5WFwFxWPggpw4KfpxnLC6Ssl8bITBnNVRhDsyCeTRAUxWQNVTx2pRknKlO2nddYTxjkdNFaw==`); `kit/check.mjs` applies ARC Gold by the package's own lookup table (reference font Barlow).
- Level references and competitor images: `~/.local/share/armorer/references/`, named in the brief.
- Renders: HTML pages in `source/`, rendered by `source/kit/render.sh` (Chromium 159.0.8154.58 headless, scale 1); side by side by `source/compare/compose.sh` (ImageMagick); measures by Python 3.14.4 and Node 22.

Not verified: the renders on the owner's displays; Display P3; the states under simulations of colour vision deficiency; the scale factors above 1; the licences of DIN Next W1G and Tiempos Text for embedding.
