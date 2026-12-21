<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Brief of the colour language of Armorer, 2026-12-19

- Skill: /strategia-definisci
- Commit: `a2a46b1ffd4af509d01af228ab2890716d2468ba` (Monad). Armorer was untracked.

## Summary

- Problem: Monad's five colours describe an identity, but nothing yet tells a page, a chart or a control which colour to use, so every new artefact would choose alone and the violet would wear out.
- Proposition: a technical reader finds what matters first, and trusts it, because Monad's colour never points anywhere else.
- Idea: **Hold the field, light the crest.**
- Level: normal: every later skill builds on a brief, and no shipped platform changes.
- Signed off by the user on 2026-12-19.

## The request

As the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md`, after the research question "How should Armorer translate Controlled Performance into a distinctive and scalable colour language across the Monad ecosystem, preserving brand recognition, visual hierarchy, perceptual consistency and functional clarity?"

The problem behind it: the Figma file *Personal Brand → Main* fixes five immutable colours with their meanings, uses and refusals (Color Specification `579:1150`) and an art direction (Visual Alignment `596:3077`, Visual Exploration `707:37`). It names no role for text, surface, focus, selection, state or data (`.ai-docs/topics/colour.md`). Without them each touchpoint (Strategic Foundations `596:198`: portfolio, CV, GitHub and documentation, social media, decks, wallpapers and software interfaces) would invent its colours. It serves the readers of Monad's work and whoever builds a Monad artefact. If it succeeds, any artefact takes its colours from one set of roles, and the violet keeps its rank.

| Part of the request | Verdict | Evidence |
| --- | --- | --- |
| A colour language distinct across the ecosystem | Holds. | No role exists; six kinds of touchpoint (`596:198`). |
| Restraint as the key | Holds, as rank and dose rather than amount. | In the two selected wallpapers every chromatic pixel has the violet's hue, while pixels within ΔEOK 0.08 of Signal Violet are 0.3–0.5% of the image (`.ai-docs/topics/design.md`; the critic's `crest.py`). |
| Chromatic neutrals | Open, for the routes. | The cards make Void and Paper the endpoints from which "future dark/light neutrals and semantic tokens may be derived"; the amount of tint is not set. |
| Brand and functional colours apart | Settled by the file. | Each chromatic card refuses "functional meanings such as error, warning, success or information". |
| Strategy before implementation | Holds. | Trials and implementation are deferred (`.ai-docs/topics/design.md`). |

The research report is a photo of its date: its dials came from an old transcription, it read the colour dial as an amount, and two of its inputs came from `../assets/`, now excluded (`.ai-docs/topics/design.md`). Each fact used here was read again in the Figma file on 2026-12-19.

Questions asked, with the answers of the user:

| Question | Answer |
| --- | --- |
| What is the brief of? | The colour language only. |
| ARC level? | Gold, at the latest drafts: "even if it's still in beta, we are bleeding-edge". |
| Which Brand dials hold? | Visual Alignment; the Brand Book is old, and `../assets/` is not read. |
| What is supported from the start? | sRGB and English; no high-contrast mode, "unnecessary"; Display P3 later. |
| Name of `brand.accent`? | Resonance Ember. |
| Success criteria? | "You are the design agency": proposed below, signed with the brief. |

## Audience and insight

People, by Strategic Foundations (Audience):

- Technical leads, engineering and hiring managers, product decision-makers: "Looking for evidence of technical depth, ownership, judgment, execution and the ability to lead complex initiatives."
- Founders and deep-tech teams: "Looking for someone capable of working across disciplines, handling ambiguity, and delivering complex systems."
- Developers, researchers and technical communities: "Looking for useful knowledge, transparent reasoning, authentic technical work, and well-documented decisions."
- Whoever builds a Monad artefact: today the owner, who alone approves the work (`.ai-docs/topics/design.md`); assumed, the agents of the harness too.

Tasks and context, assumed from the touchpoints: judging a result in a case study or a benchmark; scanning a CV or a portfolio in minutes; reading documentation on GitHub; seeing a cover, a deck or a wallpaper.

Insight, **assumed**: this audience reads colour as data. In the tools they use every day each hue is assigned a meaning: the palettes ported across their editors and terminals map every hue to syntax, git changes and states (landscape, L8–L10 and F4), and their platforms warn against one colour with two meanings (landscape, L4). So any colour in a Monad artefact will be read as a meaning, and a violet spread for mood is read as a signal that points nowhere. The work must therefore give each colour one role, and the violet one meaning per view. No person was asked; the study that would test it, a first-impression and task test with technical readers, is deferred by the user.

## Positioning

- For: technical readers who judge work by its evidence.
- Frame of reference: the visual languages of engineering-led brands and technical publications they read.
- Point of difference: colour that behaves like a measurement: one owned hue, ranked; full intensity only to mark what matters; nothing for mood outside artwork.
- Reason to believe: the five values already rank themselves, Signal Violet at 100% of the sRGB chroma its lightness and hue allow, Ember 60%, Flux Blue 35% (`.ai-docs/topics/colour.md`); in the selected artwork the violet's hue carries the whole field of lines, and near-full violet stays under 0.5% of it.

Competitors on two axes, as seen on 2026-12-19 (images in `~/.local/share/armorer/references/`):

| System | Hues carrying identity | Colour outside artwork | Image |
| --- | --- | --- | --- |
| Catppuccin | many: the whole pastel palette | mood and meaning; one hue for several meanings | `catppuccin-home-2026-12-19.png` |
| Financial Times | one ground: paper | links and states | `ft-home-2026-12-19.png` |
| Vercel Geist | none: grey by default | meaning only, ten hue scales | `geist-colors-2026-12-19.png` |
| Linear | none: near-black | small icons, no fills | `linear-home-2026-12-19.png` |
| Monad, proposed | one: Signal Violet, the hue of the artwork's lines and the mark elsewhere | meaning only, one meaning for the violet per view | Figma `707:37` |

Monad leaves both the many-hue identity of the palettes and the hue-less neutrality of Geist and Linear: one owned hue, spent by rank.

## Platform of the brand

Purpose (Strategic Foundations): "I build because I enjoy turning difficult ideas into working systems that people genuinely use."

Personality, the five traits of Strategic Foundations, each with the excess it avoids and what it asks of colour:

- **Ambitious, not status-seeking**: "driven by difficult goals and measurable performance, not status". Full intensity only where something was achieved.
- **Precise, not inflexible**: attentive to details and assumptions "without becoming inflexible". Each colour has a role; the dose adapts by context.
- **Curious, not trend-driven**: explores unfamiliar territory; "trend-driven at the expense of long-term credibility" is refused. No colour of the season.
- **Serious, not closed**: "composed and credible without being rigid, closed or inflexible". A calm field that still carries the brand's hue.
- **Confident, not boastful**: conviction "without exaggeration, self-congratulation or arrogance". One meaning for the violet, never two competing.

Principles of the voice, as they bind colour (Strategic Foundations, Principles): "Precision Before Spectacle"; "Frontier Without Hype"; "Luxury Through Restraint … Reserve the strongest accent for the detail that deserves the most attention"; "Motion With Meaning"; "Evidence Over Decoration … Keep abstract imagery distinct from charts and diagrams". Refused (What The Brand Shouldn't Be): cyberpunk or gaming-coded, "neon outlines on every surface, decorative HUDs and unrelated light effects", hype, sterile corporate, decoration without purpose.

## Architecture of the brand

One brand over all: Monad is the shared identity, and Armorer is the name of its system across the brand, documentation, website and software (the user decided, `.ai-docs/topics/design.md`). Products and modules live under Monad and share the whole colour language: they vary their content and name, never a hue (decided by the agency at the user's request, signed with the brief). The language varies on two axes only: the context (Brand, Evidence, Product, by the dials of Visual Alignment) and the appearance (light, dark). Token names say the role, never a product or a hue.

## The idea

**Hold the field, light the crest.**

- Fact: the selected art direction shapes "both the monogram and the open field" with parallel lines and says "Reserve Signal Violet (#B184FF) for the crests" (`596:3077`, Light); its lines carry the violet's hue at low lightness and its crests reach near-full violet in under 0.5% of the image. The five values rank themselves at 100%, 60% and 35% of their available chroma.
- Reading: Controlled Performance in colour is energy concentrated where it is earned; the control is everything held around it.
- Form, as direction: a field held by neutrals and structure, and a crest that marks the one thing that matters: the origin in Brand, the result in Evidence, the place of action or focus in Product. Outside artwork the crest is a mark at full violet (a node, a marker, a rule) beside what matters, never its text: full violet reaches Lc −48.8 on Void and 51.6 on Paper, under the Lc 75 of body text at ARC Gold. The text of the result takes the strongest neutral step.
- What the routes vary: how much of the hue the field carries, the ground of each context, the shape of the crest, the place of Flux Blue and Ember, the step of the violet used where a mark must also be read.
- Alternatives it beat: colour as atmosphere, the palette as identity (Catppuccin): it loses on "Evidence Over Decoration" and spreads the violet. Hue-less minimalism with an accent anyone could own (Geist, Linear): it fails the swap test. Full violet as text or fill: it fails ARC Gold.
- The comparison that decided: F2 of the landscape, the measure of the selected wallpapers, and the APCA values above.

## Principles of the product

1. **One meaning for the violet over violet for every emphasis.** Settles: links, buttons and highlights all want the violet. In a view the violet marks one meaning, the origin, the result or where you are, however many marks carry it.
2. **A mark over a fill or a text in violet.** Settles: a primary button filled violet, a violet heading. Outside artwork full violet marks; surfaces and text take the neutral steps that pass Gold.
3. **The signal above the states over states as loud as the signal.** Settles: an error that wants the most saturated red. State colours stay below the violet's share of its sRGB maximum, and win by shape, icon, words and position, which principle 21 asks anyway (the user decided).
4. **One set of roles dosed by context over a palette per context.** Settles: Evidence asking for its own chart palette. Data colours are roles of the same system; the dials set how many hues appear and how dark the ground is.
5. **A field with a trace of the hue over neutral grey.** Settles: pure greys, simpler and common (Geist). The neutrals carry the brand's hue, as `.ai-docs/craft.md` asks; the routes decide how much.

## Accessibility target

- WCAG 3, Editor's Draft of 9 December 2026, pinned by its date (the user decided); on 2026-12-19 it held the same colour requirements as the Working Draft of 10 September 2026. Requirements are reported one by one, never a level of conformance (`.ai-docs/craft.md`).
- Contrast by APCA (the user decided): `apca-w3` 0.1.9, the latest release on 2026-12-19.
- ARC Gold (the user decided), Public Beta Draft of 12 March 2023; its unpublished draft on GitHub was identical that day. By its "Visual Readability Contrast" page: all text in scope, disabled and placeholder text and logos included; font size and weight by lookup tables, the fonts of fluent text qualified by its Font Weight Test; body text under Lc 75 raised by at least Lc 15; text larger than 36 px at most Lc 90, in both appearances; sub-fluent text and logos never under Lc 45; non-fluent and incidental never under Lc 30.
- Gold asks two of five exchange rules. Two are colour rules: "more than one color scheme, at least light and dark mode, with control for user selection (persistent), and default of automatic following OS"; and "Light mode body-text content using the Paper Reading Experience design guidelines", whose guide asks a background behind text darker than the brightest element of the page. The colour language provides both (the user decided).
- WCAG 3 colour requirements: Text contrast sufficient, minimum and enhanced: APCA at ARC Gold. Hue not relied on: no meaning by hue alone; artistic expression excepted, so artwork is out. Graphical object contrast sufficient and Focus indicator contrast sufficient: no value in the draft; set at APCA Lc 45 against each adjacent colour, the Gold floor of sub-fluent text and logos, until ARC's non-text tests leave Research (the user decided). Text color adjustable: users and their tools can override text colours; with no high-contrast mode (the user decided), the system must not block an override.
- Consequences for colour: Paper on Void measures Lc −106.3 and Void on Paper 104.6, so text above 36 px needs a dimmer step in both appearances; Flux Blue and Ember measure −37.2 and −43.5 on absolute black (their cards), under the Lc 45 floor, so neither is a text or logo colour on dark grounds.
- No high-contrast mode is the user's decision; the better practice is to honour a platform's high-contrast or forced-colours mode (`.ai-docs/craft.md`).
- The licence of `apca-w3` names web content: the user stated on 2026-12-19 that it covers the other uses too, and keeps APCA as the pinned method in any case (the user decided). The better practice is a written reading of the licence for PDFs, decks and software before any check built on it ships; user's decision.

## Success criteria

Proposed by the agency at the user's request; checked at every `/direzione-critica` of colour work and at the sign-off of `/sistema-progetta`.

1. **No colour outside the roles**: in the source of each render, every colour value resolves to a role.
2. **One meaning for the violet**: in each Evidence or Product view, the full-violet role marks one meaning, counted on the roles in the source. Artwork, which keeps several crests, is out.
3. **The result first**: in each Evidence render, the result's text takes the strongest neutral step of the view, the violet mark sits beside it, and in the render reduced to lightness only the result is still found first.
4. **Gold holds**: every text pair, every graphical object and the focus indicator pass the pinned values, measured at the strictest use each pair may serve with the four fixed families; definitive once a type brief qualifies the fonts.
5. **No role per context**: the renders of one route in Brand, Evidence and Product use one set of roles; the count of roles used in one context only is 0.
6. Later, when the user allows studies with people: a page with the mark covered still reads as Monad.

## Level references

Kept in `~/.local/share/armorer/references/` (the user decided), each with a `.txt` of origin, date and SHA-256; seen at capture size on 2026-12-19.

| Medium | Ordinary | Good | Excellent | Where the jump lies |
| --- | --- | --- | --- | --- |
| A colour specification | `tailwind-colors`: 22 hues by 11 steps, a catalogue with no roles | `geist-colors`: every step has a purpose | `atlassian-color-roles`: roles named and described, with emphasis levels | from hues, to steps with purposes, to roles with rules |
| Colour in evidence | `owid-life-expectancy`: six series in six hues at equal weight | `datawrapper-colors`: grey context, highlight reserved | `distill-momentum`: a neutral field of contour lines, one orange meaning that runs through path, start and controls | from equal hues, to grey with a highlight, to one meaning carried through the figure |
| Colour in a brand composition | `catppuccin-home`: a gradient headline and four buttons in four hues | `linear-home`: near-black, colour only in small icons | missing: no external image of this level was found; one is found before the first crit of a brand composition | from many hues, to restraint without an owned hue, to an owned hue that holds field and crest |
| Colour in controls: focus, selection, state | `bootstrap-buttons-variants`: eight saturated fills, a hue per meaning | `github-primer`: error border and focus outline as separate roles, light and dark | `atlassian-color-states`: selected and focused kept distinct, selection paired with a cue beyond colour | from a hue per meaning, to roles per state, to rules for states shown together |

## Mandatories

- The five colours, immutable, at their OKLCH values (Figma cards; the user decided); `brand.accent` named Resonance Ember (the user decided).
- The meanings, uses and refusals of each card; glow and gradients only in artwork (`707:79`); the dials of Visual Alignment per context (the user decided).
- OKLCH; WCAG 3, APCA and ARC Gold as above (ADR 0003; the user decided).
- The Figma file read first; `../assets/` and the old Brand Book never used (ADR 0004; the user decided).
- Desk research only; no trial or implementation before the routes (the user decided).

What is supported:

| What | Values |
| --- | --- |
| Platforms | none pinned: the language is platform-agnostic; the renders of the crits are pages in Chromium 159 |
| Themes and modes | contexts Brand, Evidence, Product; Brand dark (dial 7); Evidence and Product in light and dark, chosen by the user, remembered, following the system by default (Gold, first exchange rule); Evidence designed light first (dial 2); Product first appearance TBD (Figma); in light mode the reading surface darker than the brightest element (second exchange rule); no high-contrast mode (the user decided) |
| Densities | not set by the colour language |
| Scale factors | renders at 1 |
| Window classes | not set by the colour language |
| Locales | English |
| Gamut | sRGB; Display P3 later (the user decided) |

## Deliverables and sign-offs

1. This brief: signed by the user.
2. `/direzione-esplora`: three chromatic routes, each from its own lever and explored apart, each shown as a stylescape and as applications at the size of use in Brand, Evidence and Product, in the appearances above. The user chooses one: ADR.
3. `/sistema-progetta`: the colour foundations of the chosen route: neutral ramps from Void and Paper, roles for text, surface, border, focus, selection, states and data, in OKLCH with sRGB fallbacks, every pair measured at ARC Gold. Signed by the user: ADR.
4. `/direzione-critica` at the full level on the foundations, before any build.

Not in the brief: the identity, the name, components, experiences, release.

## Non-goals

- The monados shell and any one application (the user decided).
- Type, space, shape and motion: the colour language only (the user decided); the four families stay fixed.
- Print and physical materials: the language is for screens in sRGB; CV and decks are screen documents in the Evidence and Brand contexts.
- A new mark; Display P3 now; a high-contrast mode; studies with people; tokens in code (the user's decisions).

## To decide

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| WCAG 3: Working Draft of 2026-09-10 or Editor's Draft of 2026-12-09? | Editor's Draft | Editor's Draft 2026-12-09 |
| Gold's two exchange rules | both colour rules | both colour rules |
| Value for the focus indicator and graphical objects | Lc 45 against each adjacent colour | Lc 45 against each adjacent colour |
| State colours below the violet, or as loud? | below | below |
| May a product have its own colour? | no | "I don't know, you should know it": decided by the agency, no product colour |
| The licence of `apca-w3` for uses beyond the web | the user checks it before a check ships | "It covers the rest too; even if it did not, we go on: APCA stays the pinned method" |
| Sign-off of the brief | sign | at first "I don't know, I think you"; asked again, since the author cannot sign its own work: "Yes, I sign it" |

Proposal of `.ai-docs/skills/learning.md`, from the lesson of finding 1:

| Proposal | Where | Fault it would have caught | Answer of the user |
| --- | --- | --- | --- |
| "- One contract: the idea, each principle and each success criterion are checked against the accessibility target and the mandatories before the critic; a form the target forbids is not asked." | `.claude/skills/strategia-definisci/SKILL.md`, "Role and bar" | The draft's idea asked full violet on the result's text, which ARC Gold forbids (finding 1). | Added. |

## Independent critique

- Level: normal, because a brief is built on by every later skill and changes no shipped platform.
- Critic: `.claude/agents/critic.md`.
- Count: 15 findings: 15 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 113,166 tokens, 4 minutes.

### Brief

Read first: /home/andreaaazo/Dev/monad/armorer/CLAUDE.md and /home/andreaaazo/Dev/monad/armorer/.claude/agents/critic.md. Then the bar, each file whole: /home/andreaaazo/Dev/monad/armorer/.ai-docs/principles.md, .ai-docs/agency.md, .ai-docs/crit.md, .ai-docs/critique.md, .ai-docs/craft.md (Colour, Contrast, Data), and the ADRs in force of the area `design`: .ai-docs/decisions/0003-the-design-work-follows-a-design-agency.md and .ai-docs/decisions/0004-the-figma-file-main-defines-the-brand-and-is-read-first.md; also .claude/skills/strategia-definisci/SKILL.md, README.md, .ai-docs/topics/design.md and .ai-docs/topics/colour.md (all under /home/andreaaazo/Dev/monad/armorer/).

The work: a draft creative brief at /home/andreaaazo/.cache/armorer-research/2026-12-19-brief/draft.md. Its sections "To decide" and "Independent critique" are empty on purpose.

The request as the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md`. During the run the user answered: the brief covers the colour language only; ARC level Gold, pinned at the latest drafts "even if it's still in beta, we are bleeding-edge"; the Brand Book is old and `../assets/` must not be read; supported: sRGB, English, no high-contrast mode ("unnecessary"), Display P3 later; `brand.accent` is named Resonance Ember; on the success criteria: "I don't know, you know that, you are the design agency".

Evidence you may read (never `../assets/`, by the user's rule):
- The Figma file is not reachable by you; its frames as read today are in /home/andreaaazo/.cache/armorer-research/figma-main-2026-12-19/: strategic-foundations-tile-*.png, visual-alignment-tile-*.png, sd-monogram.png, sd-openfield.png, sd-notes-*.png, color-cards-tile-*.png (Color Specification cards), and artwork_colour.py with the hex dumps (the measure of the wallpapers). Ignore the bb-*.png and brand-book-colour.png files except to confirm that they are the old Brand Book the user excluded.
- Accessibility sources: /home/andreaaazo/.cache/armorer-research/2026-12-19-brief/sources/ (wcag3.txt, arc.txt, arc-tests-visual-readability-contrast.txt).
- Level references and competitor captures: /home/andreaaazo/.local/share/armorer/references/*-2026-12-19.png with their .txt (look at the ones the draft names).
- The landscape report and its evidence: /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md and /home/andreaaazo/.cache/armorer-research/2026-12-19-landscape-chromatic-direction/.

The question: does the brief hold? Is the insight true and not obvious, the proposition single, each principle a real trade-off, each success criterion observable, the idea an idea and not a style, each level reference seen and placed right, and does the brief ask what was asked, no less and no more, within the user's decisions? Find what is wrong. Each finding with evidence anyone can rerun (a command and its output, or a file and its line).

By words: no WebFetch, no long test, nothing written in /home/andreaaazo/Dev/monad or in the references folder; scratch only under /home/andreaaazo/.cache/armorer-research/critic-brief-2026-12-19/. Reply concisely in English in the format of your agent file.

### Reply

- Given: the draft brief `/home/andreaaazo/.cache/armorer-research/2026-12-19-brief/draft.md`, with "To decide" and "Independent critique" empty; the request and the user's answers as relayed; the bar; the Figma captures; the WCAG 3 and ARC sources; the references; and the landscape report. Not given: the Figma file live, the user's own words beyond the relay, and `../assets/` (excluded, not read). The brief carried no author verdict to ignore.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. My scripts are in `/home/andreaaazo/.cache/armorer-research/critic-brief-2026-12-19/`: `apca.py` (it reproduces the card values −48.8, 53.0 and −106.3) and `crest.py`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The idea contradicts its own accessibility principle and success criterion.** The idea puts "one crest per view at full violet: … the result in Evidence, the place of action in Product" (draft:102). Full Signal Violet reaches only about Lc 49–57 against every ground in the system. ARC Gold body text needs Lc 75 or more (+15 below 75). So the result cannot be the highest-contrast element, as criterion 3 (draft:131) asks, because body text in Paper or Void outranks it. Principle 5 (draft:112) also forbids full violet as text. A full-violet button can carry only large or bold labels. Every route would be judged against requirements that contradict each other. | important | `python3 -I .../critic-brief-2026-12-19/apca.py B184FF:030306 B184FF:FEFCFF 030306:B184FF FEFCFF:B184FF` prints Lc −48.8, 51.6, 51.0, −56.7. `030306:FEFCFF` prints 104.6. ARC Gold: `sources/arc-tests-visual-readability-contrast.txt:122`. | reproduced | A reading where the crest is a non-text mark beside the result, written into the idea and into criterion 3. |
| 2 | **Success criterion 2 fails the approved art direction and the brief's own "excellent" reference.** It allows "at most one element" at Signal Violet's full intensity, "counted on the pixels". The selected wallpapers of `707:37` show many separate near-violet regions, and Figma itself says "Reserve Signal Violet for the crests", plural. Distill, named as excellent (draft:143), shows its orange on the start marker, the path and two slider thumbs: four elements. The criterion also defines neither "element" nor a pixel threshold. | important | `python3 -I crest.py sd-openfield.hex.txt sd-monogram.hex.txt` (run in `figma-main-2026-12-19/`): openfield ΔE<0.05 gives 89 regions, 2 of at least 20 px; monogram gives 69 regions, 4 of at least 20 px. `visual-alignment-tile-0.png`, "Light" line. `distill-momentum-2026-12-19.png`. | reproduced | A definition of "element" under which the wallpaper and Distill count as one. |
| 3 | **Light and dark are written as decided by the user, and they clash with the dials the brief makes mandatory.** The user's relayed answers on what is supported do not include light and dark. Visual Alignment sets Light–Dark at Brand 7, Evidence 2 and Product TBD. The brief keeps "the dials of Visual Alignment per context (the user decided)" (draft:150), and principle 4 says the dials set "how dark the ground is". Yet it asks every route in Brand, Evidence and Product, light and dark, "each complete" (draft:160, 170). It never says what a light Brand or a dark Evidence is. | important | draft:42, 111, 150, 160 and 170; `visual-alignment-tile-2.png` (Light–Dark row: B 7, E 2, P TBD); README "The default appearance for Product is open". | verified (clash); inferred (attribution) | The user's own words choosing light and dark for every context. |
| 4 | **The accessibility target leaves out three colour requirements of the pinned WCAG 3 draft.** These are "Graphical object contrast sufficient" (charts, markers, state icons; its "contrast ratio test" has no value), "Text color adjustable" (it bears on the "no high-contrast mode" decision) and "Hue not relied on". Draft:120 lists only text contrast and focus. Evidence charts and selection are in scope (deliverable 3), so non-text pairs have no value to meet, and criterion 4 tests text and focus only. | important | `sources/wcag3.txt:1617-1633`, `:1839-1845`, `:2231-2236` | verified | A line of the pinned draft placing these outside colour. |
| 5 | **"Pinned at the latest drafts" is not what was pinned.** The brief pins the WCAG 3 Working Draft of 2026-09-10 although an Editor's Draft of 2026-12-09 exists. It pins ARC's 2023 published draft although ARC names a "Current unpublished draft version: A11yReadTech.github.io/ARC/". That draft was not read, despite "bleeding-edge". | important | `sources/arc.txt:129-131`; `.ai-docs/craft.md` "Contrast" (Editor's Draft of 9 December 2026); draft:116, 118 | verified (versions exist); inferred (the user meant them) | The user confirming that "latest" meant the latest published drafts; or the github.io ARC being identical. |
| 6 | **The exchange rules are misread.** The brief says Gold's second rule is "outside colour" (draft:119). One option is a colour rule: "Light mode body-text content using the Paper Reading Experience design guidelines". The brief also drops "persistent" from the first rule. | important | `sources/arc-tests-visual-readability-contrast.txt:134-140` | verified | none |
| 7 | **Criterion 4 cannot be checked inside this brief's scope.** ARC Gold values depend on font size and weight lookups, and require a font weight test for non-standard fonts (DIN Next, Tiempos). Type roles and sizes are a non-goal (draft:179), so no unit test can pass or fail a text pair at the sign-off of `/sistema-progetta`. | important | `arc-tests-...txt:113-124`, `:745-746`; draft:132, 179 | verified | A named set of reference sizes and weights the colour sign-off tests at. |
| 8 | **Two of the five product principles are mandatories, not trade-offs.** Principle 3 is settled by the cards ("Settled by the file", draft:30). Principle 5 is principle 21. Principle 2 restates `707:79` and the card refusal "General-purpose decoration". Nobody may take the other side of any of them. Meanwhile the real dispute the landscape handed over stays unanswered: whether state colours may reach the violet's intensity (Opportunity 3). | important | draft:30, 109-112; `.ai-docs/principles.md` 21; landscape report :160 | verified | A party in the project allowed to choose the other side of principles 3 or 5. |
| 9 | **The insight is the brand's own principle restated, and its evidence is mis-cited.** "Technical readers discount what looks decorated" is "Evidence Over Decoration" (`596:198`) turned around: obvious and circular. Its research cites are F3 (accent vs error intensity) and F6 (what systems do). Neither speaks of readers. | important | draft:57; landscape :110, :140; `strategic-foundations-tile-2.png` | verified | A finding of the landscape about how readers respond. |
| 10 | **The idea and the success criteria fix one form ahead of the routes.** Full violet, one crest per view, Ember once and Flux Blue in the field are form choices. A route that "departs" or "reframes" (`agency.md`, Routes) fails criteria 2 and 3 by construction, so the three routes collapse into one. | important | draft:102, 130-131, 170; `.ai-docs/agency.md` "Routes" | inferred | A route that departs from the crest and still passes criteria 1–5. |
| 11 | **The "excellent" level for brand composition is the client's own direction `707:37`.** Work that copies it reaches excellent by definition, so the bar is circular (`crit.md`, level references). It should be an external image or marked missing. | important | draft:144 | verified | none |
| 12 | **Criterion 1 cannot be counted on pixels.** Anti-aliasing makes thousands of colours in a flat UI. It is countable only on the source (tokens). | minor | `identify -format "%k" linear-home-2026-12-19.png` prints 6351 | reproduced | The method written as a check on the source. |
| 13 | **Some wording misreads the cards or the measure.** (a) "Signal Violet, as field in artwork" (draft:74): the card refuses "Large default colour fields", and the field is the violet hue at low lightness. (b) "Full violet stays under 3%" (draft:100): the measure is pixels above L 0.5. Near-Signal-Violet pixels are 0.3–0.5%. (c) The cap of Lc 90 above 36 px applies in light mode too, Void on Paper being Lc 104.6; the brief names dark grounds only. (d) "Every pair will be measured" is a promise, not a reason to believe. | minor | `color-cards-tile-0.png` "Not Used For"; `crest.py`: 459/147456 and 718/147456 px; `apca.py 030306:FEFCFF`; draft:64 | reproduced | none |
| 14 | **Two scope gaps.** (a) CV, decks and print touchpoints (`596:198`; the Void card mentions print proofing) are neither supported nor listed as non-goals. (b) "No product gets its own colour" (draft:94) is a new decision of the architecture, not marked as the user's and not asked. | minor | `strategic-foundations-tile-2.png` Touchpoints; draft:94, 155-165 | verified | The user's answer covering either point. |
| 15 | **The proposition describes the colour, not what readers think, feel or do** (skill, "One proposition"). It also repeats the idea. | minor | draft:15 against `strategia-definisci/SKILL.md:38-39` | verified | none |

- Runner-up: a brief that sets the problem as rank and dose (Signal Violet outranks every colour in chroma), without a full-violet crest in Evidence and Product. The violet stays full in artwork and the mark. In information and controls it appears only as a non-text marker or a darker or lighter step that passes Gold. This is not Geist's generic accent: the hue stays owned, and the neutrals keep a trace of it. It wins on the very points where the chosen idea breaks: Gold for text (finding 1), the card's refusal of functional meaning, criterion 3, and room for three real routes. Draft:103 dismisses only its weakest form, "a generic accent", by the swap test, without a measure.
- Right as it is:
  - The ARC Gold numbers quoted (Lc 75 +15, 36 px at most Lc 90, floors of 45 and 30) match `arc-tests...txt:119-133`.
  - The card values and the chroma shares (100%, 60%, 35%) hold; `apca.py` reproduces the card Lc values.
  - The quotes of personality, voice principles, audience and touchpoints match the Strategic Foundations captures.
  - The Visual Alignment quotes ("Reserve Signal Violet … for the crests", the Usage line) match `visual-alignment-tile-0.png`.
  - The SHA-256 of every named reference matches its `.txt`.
  - The references named for control states (Atlassian, Primer, Bootstrap) are placed right; `atlassian-color-states` shows the distinct-selection rule.
  - `../assets/` and the Brand Book are not used. The non-goals match the user's relayed decisions. The APCA licence is kept as "To decide".
  - Normal is the right level for this run.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important | `apca.py` reran: −48.8, 51.6, 51.0, −56.7 and 104.6; ARC test page line 122. The crest is now a mark beside what matters, never its text, and criterion 3 asks the result's text at the strongest neutral step. | bar: `.claude/skills/strategia-definisci/SKILL.md`, "One contract", added on the user's yes; this finding is its case. |
| 2 | Accepted, important | `crest.py` reran: 89 and 69 near-violet regions. Criterion 2 now counts one meaning of the violet on the roles in the source, with artwork out. | work: a count defined without its unit. |
| 3 | Accepted, important | The user's answer named sRGB, English, no high-contrast mode and P3 later, not light and dark. The themes now follow the dials, and light and dark for Evidence and Product come from Gold's first exchange rule, which the user then chose. | work: a premise of my question taken as the user's answer. |
| 4 | Accepted, important | `wcag3.txt` 1617–1633, 1839–1845, 2231–2236 read. The three requirements are in the target; the user set graphical objects and the focus indicator at Lc 45. | held: `.claude/skills/strategia-definisci/SKILL.md`, "a value for each requirement of WCAG 3 it leaves to be determined". |
| 5 | Accepted, important | The Editor's Draft is dated 9 December 2026; the ARC draft on GitHub read the same as the published one. The user pinned the Editor's Draft. | work: "latest" read as the latest published. |
| 6 | Accepted, important | ARC test page 134–140. The second rule is a colour rule, "persistent" is kept, and the user chose both colour rules. | work: a source misread. |
| 7 | Accepted, important | ARC test page 113–124. Criterion 4 is measured at the strictest use with the four families, definitive once a type brief qualifies the fonts. | held: `.claude/skills/strategia-definisci/SKILL.md`, "Observable success". |
| 8 | Accepted, important | Principles 3 and 5 of the draft moved to the target and the mandatories. The new principles 2, 3 and 5 each have a losing side; principle 3 settles the dispute the landscape handed over, and the user chose it. | held: `.claude/skills/strategia-definisci/SKILL.md`, "Principles that decide". |
| 9 | Accepted, important | The insight now says the audience reads colour as data, from the role tables of L8–L10, F4 and L4 of the landscape; it stays assumed. | held: `.ai-docs/agency.md`, "Insight and idea". |
| 10 | Accepted, important | The idea now gives a direction, with what the routes vary; no criterion fixes the crest's form. | held: `.ai-docs/agency.md`, "Routes". |
| 11 | Accepted, important | The excellent brand composition is marked missing, to be found before the first crit of a brand composition. | held: `.ai-docs/crit.md`, "The level references". |
| 12 | Accepted, minor | Criterion 1 counts on the source. | — |
| 13 | Accepted, minor | The four wordings are corrected. | — |
| 14 | Accepted, minor | Print is a non-goal; the product colour was asked, and the user left it to the agency. | — |
| 15 | Accepted, minor | The proposition now says what readers do. | — |

### Rebuttal

None: every finding was accepted.

## Sources

Read on 2026-12-19.

- Figma *Personal Brand → Main*, through the Figma MCP: Strategic Foundations `596:198`, Visual Alignment `596:3077` (`707:68`, `707:79`), Visual Exploration `707:37`, Color Specification `579:1150`. The Brand Book frame `660:1436` was read and set aside as old (the user decided).
- `README.md`, `.ai-docs/topics/design.md`, `.ai-docs/topics/colour.md`, `.ai-docs/craft.md`, `.ai-docs/crit.md`, `.ai-docs/agency.md`, `.ai-docs/principles.md`, ADRs 0003 and 0004.
- `.ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md`, each fact read again as above.
- WCAG 3: Working Draft https://www.w3.org/TR/2026/WD-wcag-3.0-20260910/ and Editor's Draft https://w3c.github.io/wcag3/guidelines/ (9 December 2026): Text contrast sufficient, Hue not relied on, Graphical object contrast sufficient, Text color adjustable, Focus indicator contrast sufficient.
- `apca-w3` on https://registry.npmjs.org/apca-w3: latest 0.1.9, published 2022-07-04.
- ARC: https://readtech.org/ARC/ and https://a11yreadtech.github.io/ARC/ (Public Beta Draft, 12 March 2023), Gold; https://readtech.org/ARC/tests/visual-readability-contrast/ (Conformance Minimums, Exchange Rules); https://readtech.org/ARC/guides/paper-reading-experience/.
- APCA values of the brand pairs: the critic's `apca.py` in `~/.cache/armorer-research/critic-brief-2026-12-19/`, which reproduces the values of the cards (−48.8, 53.0, −106.3).
- Level references and competitors: the captures named above, with their `.txt`.
- Tools: Figma MCP, curl 8.18.0, Python 3.14.4 with Beautiful Soup 4.14.3, Chromium 159.0.8154.58 headless, ImageMagick.

Not verified: any reading of the audience by people; the contrast of pairs on the grounds the routes will choose; ARC's minimum content font size, 18 px on its main page and 16 px on its test page; whether `apca.py` matches `apca-w3` beyond the card values.
