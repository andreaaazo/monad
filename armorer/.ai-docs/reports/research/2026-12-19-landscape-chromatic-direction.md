<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of the chromatic direction of Armorer, 2026-12-19

- Skill: /ricerca-analizza
- Commit: `a721a69d218fc431ecf72427ab5bd3454ac15caf` (Monad). Armorer was untracked.

## Summary

How do comparable systems turn an identity into a colour language that holds across all their applications, and what does that tell the Armorer brief? Landscape, normal level. It informs the brief and decides nothing. It covers the universal foundations only: Armorer is the system of the whole Monad ecosystem, and the monados shell, a future application, is left out (`.ai-docs/topics/design.md`, the user decided).

- The brand already ranks its colours by intensity. Signal Violet is on the sRGB boundary for its lightness and hue; Ember uses 60% of the chroma available to it, Flux Blue 35% (F1).
- Neutrals split the sample. Palettes sold as an identity tint their dark neutrals at chroma 0.023–0.042; product and platform systems at 0.008 or less. The Monad book neutrals sit at 0.008–0.017, within 14° of the violet hue (F2).
- Accent and error colours sit at comparable intensity in the sample; no rule puts one clearly above the other. With the violet already at the edge, the brief must say whether state colours match it, and principle 21 already requires shape, icon and words for every state (F3).

## Questions

| What must the brief learn? | What changes with the answer? |
| --- | --- |
| Q1. How much colour does the system spend, and where? | The restraint principle of the brief, and the lever each route pulls. |
| Q2. Do neutrals carry the brand or only agree with it, on dark and on light grounds? | The neutral family of `/sistema-progetta`, and whether a route can rest on a tinted field. |
| Q3. How intense may state colours be beside the signal? | The chroma of the state colours, and the order in which a view with an error is read. |
| Q4. Where do brand colours stop and functional colours start (focus, selection, states)? | The role map: which roles may use a brand colour and which must not. |
| Q5. How does one language stay the same across Brand, Evidence and Product? | The token architecture: one set of roles with values per context, or a palette per context. |

## Method

Desk research only (the user decided). No participants, no sessions, no trial or implementation of Armorer. The numbers convert values the systems publish, and the five brand values.

- Scope: the universal foundations. Shells, and any one application of Armorer, are out (`.ai-docs/topics/design.md`). Captures of Hyprland desktops made early in this run were deleted when the user restated the scope, and nothing in this report rests on them.
- The sample has eleven sources: brands with one signal (L1–L3), platform design systems (L4–L5), product design systems (L6–L7), palette systems ported to many applications (L8–L10), and one method for charts (L11). I chose them for a documented colour model or a visible restraint. Counts describe this sample only.
- The five systems of the earlier landscape of 2026-12-19 (Spectrum, Radix, Carbon, Material, Primer) are not repeated. Its findings on generation, gamut and tinted neutral paths stand.
- Sources were read at their origin: pages by curl 8.18.0 and Beautiful Soup 4.14.3 with lxml on Python 3.14.4; pages built by script by Chromium 159.0.8154.58 headless (`--dump-dom`); repositories by the GitHub CLI 2.107.0 at a pinned commit; npm packages from the registry tarball, its SHA-512 checked against the registry. Web search found where a source lives and stands for none.
- Ten captures by Chromium headless at scale 1, saved with their origin outside the working tree, each looked at whole.
- Values were converted to OKLCH with the CSS Color 4 matrices in short Python scripts outside the repository. Each script ran twice with the same bytes. The largest chroma a gamut holds at a fixed L and H was found by bisection on the linear channels.
- Brand inputs: the repository docs (P1), the brand book and its source (P2), and the brand sections of the owner's material transcribed on 2026-12-12 (P3).

Limits:

- Captures show marketing and documentation pages, not products in use. Focus, selection and states were read in documentation, not seen.
- Values are published tokens, not measured on a display. Contrast was not computed: its method and version are not pinned (`.ai-docs/topics/design.md`).
- No person rated anything. What people recognise as Monad is unknown.
- No technical publication is sampled: FT is a newspaper and L11 a method for charts. Print, documentation sites and native toolkits other than GNOME are missing. The sample leans to English-language software and dark themes.
- Intensity depends on the measure. Raw chroma favours hues whose gamut is wide; the share of the sRGB maximum at a colour's own lightness and hue corrects for that. F3 gives both.

## Evidence

**Terms.** *Chroma* (C in OKLCH) is the distance from grey; *lightness* (L) runs from black (0) to white (1); *hue* (H) is the angle of the colour. *Intensity* here is chroma, given raw or as a *share of the sRGB maximum*: the chroma divided by the largest chroma sRGB holds at the same L and H. A *neutral* is a surface or text colour meant to read as grey; a *chromatic neutral* has a small, deliberate chroma. A *role* names what a colour does (page background, error text, focus ring); a *token* stores the value of a role. The *accent* points at the important or the active. A *state colour* marks error, warning, success or information. *Focus* marks the target of the keyboard; *selection* marks what is chosen. The *gamut* is the range of colours a display space holds: sRGB the common one, Display P3 a wider one. ΔEOK is the distance in Oklab, an estimate of colour difference.

Captures are in `~/.local/share/armorer/references/`, each `<name>-2026-12-19.png` with a `.txt` of its origin URL, date, SHA-256 and capture size.

| Code | System | What it says of colour | Seen in the capture |
| --- | --- | --- | --- |
| L1 | Teenage Engineering | No colour text read. | `teenage-engineering-home`: a seasonal advent page; black header, light grey tiles in relief. The only saturated element is the yellow triangle of the cookie control. |
| L2 | Nothing | No colour text read. | `nothing-home`: a grey photograph under a store dialog. Yellow fills the dialog's primary button and the bar at the top; small red marks sit in the photograph. |
| L3 | Financial Times, Origami `o3-foundation` 3.14.0 | Five brands (`core`, `internal`, `professional`, `sustainable-views`, `whitelabel`) draw on one set of use-case tokens: 43 names in all, 25 present in all five. The page ground is paper `#fff1e5` in `core` and `professional`, white in the other three. Link text is teal in three brands, slate in `professional`, grey `#757575` in `whitelabel`. Error is crimson (`#cc0000`; `#b30000` in `internal`), a palette colour apart from the brand's claret `#990f3d`. The double focus ring is white inside and a dark neutral outside in all five brands (`#4d4845`, `#4d4d4d` or `#000000`); the single outline is warm grey `#807973` in three brands, black in `whitelabel` and teal `#0d7680` in `internal`. | `ft-home`: the home page was refused by a security check; the refusal page is set on the paper ground, with a teal link. |
| L4 | Apple HIG, Color | "Avoid using the same color to mean different things." Reserve colour on Liquid Glass "for elements that truly benefit from emphasis, such as status indicators or primary actions". With colourful content, "prefer a monochromatic appearance for toolbars"; with monochromatic content, the brand colour as accent "can be an effective way" to reflect identity. On macOS the accent people choose replaces the app's, except a sidebar icon whose fixed colour carries meaning. Keyboard focus, selected content and unemphasized selection are separate system colours, with increased-contrast variants. | `apple-hig-color`: documentation page; its hero image did not load. |
| L5 | GNOME HIG and libadwaita 1.10 | The accent marks a widget "important, interactive, or currently active. Try to avoid using it on large surfaces, or on too many items on the same view." It is one of nine colours the person chooses. "The suggested action and destructive action styles give buttons a strong color which conveys meaning", and "Each view should only ever include a single button using either the suggested or destructive styles." Destructive, success, warning and error have their own variables. A high-contrast mode is followed by the variables. | Not captured. Values read from the 1.10 variables page. |
| L6 | Linear | 2024: themes come from three inputs, "base color, accent color, and contrast", in LCH, instead of 98 variables; contrast also yields high-contrast themes. A "more neutral and timeless appearance" came from "limiting how much chrome (blue in our case) was used". 2026: the default themes moved from "a cool, blue-ish hue" toward "a warmer gray that still feels crisp, but less saturated". | `linear-home`: near-black page; primary buttons light grey. Colour appears in small icons (teal, yellow, orange), one of them on a small teal tile; no large chromatic fill. |
| L7 | Vercel Geist | Ten scales of ten steps, each step with a purpose: 1–3 component backgrounds, 4–6 borders, 7–8 high-contrast backgrounds, 9–10 text and icons. "Gray … for text, icons, fills, borders, and dividers by default." Background 2 "used sparingly". P3 colours where supported. | `geist-colors`: the documentation chrome is grey; colour only in the specimens. |
| L8 | Catppuccin | The style guide maps functions to colours: active border Lavender, inactive border Overlay 0, selection Overlay 2 at 20–30% opacity, errors Red, warnings Yellow, success Green. In code, Red also marks symbols and builtins. | `catppuccin-home`: a headline in an orange-to-violet gradient and four buttons in four hues. |
| L9 | Rosé Pine | Neutral roles carry structure and selection: selection is `highlightMed` behind `text`. Each accent carries several uses, such as `love` for terminal red, builtins, errors and git deletions. | `rosepine-palette`: warm off-white page, violet-grey text, a large blurred orange-pink glow at the top right, accents in two small labels. |
| L10 | Nord | Four groups by role. Frost is "the heart palette" for primary UI; Aurora renders error, warning and success states; nord0 is never used for syntax, so it never collides with the background. | `nord-home`: light page; the primary button is filled with Frost, the secondary outlined. |
| L11 | Datawrapper, "What to consider when choosing colors for data visualization" (2018-05-29) | "Consider the color grey as the most important color in Data Vis." Highlight colours are "reserved for your most important data points". Grey "with a hint of color" is warmer. Colours of a first chart are "taken" for the rest of an article. More than seven colours call for another chart type. | `datawrapper-colors`: every example marked "better" is grey. |

Brand inputs:

- P1: `README.md` (contexts Brand, Evidence, Product), `.ai-docs/topics/colour.md` (the five values; where the palette stops), `.ai-docs/topics/design.md` (scope and decisions of 2026-12-19), `.ai-docs/craft.md` (Colour).
- P2: the brand book. `02.6.1_accent.png` reads "Colour has one job" and "Violet marks the origin and the branch. The node and the separator. Nothing else takes colour: not the wordmark, not the module name." `00.0_system.png` lists eight neutrals, seven distinct values, marked "Specimen · book only, not brand rules"; `00_system.vectorcraft` holds the same values.
- P3: the brand sections (lines 5–58) of the owner's material transcribed on 2026-12-12, a local file git ignores. Per colour, a use and a refusal: Signal Violet for "Rare focal signals and highest-emphasis moments" and "Nodes, impulses, origins", never decoration, large fields, glow or the functional meanings error, warning, success and information; Flux Blue never a focal signal, a functional meaning, a substitute for neutrals or the default chart series; Ember never an automatic interface token or a functional meaning; Void and Paper the endpoints from which neutrals derive. Five principles, among them "Luxury through restraint" and "Evidence over decoration". The dials of each context from 1 to 7: Light–Dark 6, 2, 2; Monochrome–Chromatic 4, 2, 3; Quiet–Energetic 5, 2, 3 for Brand, Evidence and Product. The Figma originals (Visual Alignment `596:3077`, Brand Book usage `712:189`) were not read in this run.

## Findings

### F1. The brand already spends its intensity in one place

Signal Violet has C 0.176902 at L 0.7096 and H 298.81. The largest chroma sRGB holds there is 0.176902, and the violet's linear blue channel is exactly 1.0: it is on the boundary. Ember uses 0.0946 of 0.1577 available (60%), Flux Blue 0.0720 of 0.2058 (35%). In Display P3 the boundary at the violet's L and H is 0.1926: the violet uses 92% of it. [P1, E2]

Reading: the three chromatic colours are not three accents of equal weight. One is as intense as the screen allows at its lightness; the other two are held back. Controlled Performance already has a colour form in the five values: full intensity once, restraint around it. It matches "Colour has one job" [P2] and the violet's refusals of large fields and glow [P3].

Consequence: at its own lightness the violet cannot gain chroma in sRGB. A darker step can (the sRGB maximum at H 299 is 0.255 at L 0.6), and so can a wider gamut. [E2]

### F2. Neutrals divide the sample in two, and the brand book sits between

| System and values | Neutral 1 L C H | Neutral 2 L C H | Accent L C H | Error L C H | Accent share of sRGB maximum | Error share of sRGB maximum | Neutral 1 C ÷ accent C | Hue gap, neutral 1 to accent |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Monad: Void, book panel, Signal Violet (P1, P2) | 0.102 0.0087 274 | 0.181 0.0122 285 | 0.710 0.1769 299 | — | 1.00 | — | 0.05 | 25° |
| Catppuccin Mocha: base, surface0, Lavender, Red (L8) | 0.243 0.0304 284 | 0.324 0.0319 282 | 0.817 0.0910 277 | 0.756 0.1297 3 | 0.98 | 0.83 | 0.33 | 7° |
| Rosé Pine: base, overlay, iris, love (L9) | 0.213 0.0255 291 | 0.271 0.0423 289 | 0.776 0.0945 305 | 0.698 0.1565 4 | 0.66 | 0.76 | 0.27 | 14° |
| Nord: nord0, nord1, nord8, nord11 (L10) | 0.324 0.0229 264 | 0.379 0.0290 266 | 0.775 0.0622 217 | 0.606 0.1206 15 | 0.45 | 0.50 | 0.37 | 47° |
| libadwaita 1.10 dark: window, view, blue, destructive (L5) | 0.254 0.0075 286 | 0.232 0.0057 286 | 0.614 0.1643 255 | 0.520 0.1956 25 | 0.80 | 0.93 | 0.05 | 31° |
| libadwaita 1.10 dark with the red accent (L5) | 0.254 0.0075 286 | 0.232 0.0057 286 | 0.603 0.2173 22 | 0.520 0.1956 25 | 0.90 | 0.93 | 0.03 | 96° |
| Geist: background-100 dark, gray-100 dark, blue-700, red-700, first definitions (L7) | 0.145 0 — | 0.218 0 — | 0.576 0.2321 258 | 0.626 0.2234 23 | 1.08 | 0.88 | 0.00 | — |
| Linear, sampled from the capture (L6) | 0.139 0.0029 246 | 0.186 0.0026 248 | — | — | — | — | — | — |
| FT core: paper, FT pink, claret, crimson (L3) | 0.966 0.0220 63 | 0.888 0.0647 57 | 0.443 0.1682 10 | 0.531 0.2178 29 | 0.95 | 1.00 | 0.13 | 53° |

Hue is undefined where C is 0. Geist's blue-700 is a P3 colour, hence a share above 1; its red-700 is assumed to be its error step, which the sources read do not state. Linear publishes no values; its row samples two pixels of the capture and is the weakest evidence here. [E1]

- The three palettes sold as an identity (L8–L10) tint their dark neutrals at C 0.023–0.042, a quarter to a third of their accent chroma, and keep their accents soft (C 0.062–0.095). The field itself carries the identity.
- The product and platform systems (L5–L7) keep neutrals at C 0.0075 or less, or at 0. Linear moved twice toward less tint (L6).
- FT carries its identity in a light chromatic neutral, paper at C 0.022, in two of its five brands (L3). Paper White has C 0.00448, a fifth of FT's paper. [P1, E1]
- The Monad book neutrals measure C 0.0083–0.0167 at H 285.1–301.3, all within 13.7° of the violet hue (P2, computed from their HEX values). Void sits at H 274, the hue of Flux Blue. The book marks them "not brand rules".
- The dials lean Evidence and Product to the light side (Light–Dark 2 for both, P3), so the light neutrals matter as much as the dark ones. The appearance of Product is open (`README.md`).

Reading: there are two ways to use a chromatic neutral. As identity, the tint is strong enough to be named (FT paper, Nord's "arctic, north-bluish" ground). As agreement, it is a trace that makes greys and the accent belong together unnoticed (the Monad book, libadwaita). The craft bar already takes the second: "Neutrals carry a trace of the brand hue, so that greys and colours belong together" (`.ai-docs/craft.md`, Colour). A route that bets on identity overrides that line knowingly.

### F3. Accent and error sit at comparable intensity; none of the sampled rules ranks one above the other

Seven pairs from six systems (libadwaita counted with its default blue and with the red accent a person may choose):

- Raw chroma: the error is above the accent in five pairs (Catppuccin, Rosé Pine, Nord, libadwaita blue, FT) and below in two (libadwaita red, Geist).
- Share of the sRGB maximum: above in five (Rosé Pine, Nord, libadwaita blue, libadwaita red, FT), below in two (Catppuccin, Geist).
- GNOME gives the suggested style, which is the accent, and the destructive style the same "strong color", and allows one of either per view (L5). Apple reserves colour for "status indicators or primary actions" (L4). Both treat the accent and the state as peers. [E1, L4, L5]

Signal Violet's share is 1.00: no colour can exceed it on that measure. In raw chroma a red can: the sRGB maximum at H 25 is 0.243 at L 0.6. [E2]

Reading: the sample gives no rule that the error must outrank the accent; most pairs keep them close. Principle 21 settles one half of the question: a state never rests on colour alone, so shape, icon and words are required whatever the chroma. The open half is whether state colours also reach the violet's intensity, as most pairs here do, or stay below it, so that the violet remains the most intense colour in any view.

### F4. Systems keep brand and function apart by role

- Five systems name state roles apart from the accent: libadwaita, Catppuccin, Rosé Pine, Nord and FT (L3, L5, L8–L10). Apple and Geist name their colours by hue; their state roles were not read.
- Two platform systems let the person choose the accent; the role keeps its meaning when the hue changes (L4, L5). With the red accent, libadwaita's accent sits at ΔEOK 0.032 from its light destructive colour, against 0.357 for the default blue (E2). The pages read state no rule against that pairing.
- Two palette systems reuse one hue for several meanings: Catppuccin Red for errors, symbols and builtins; Rosé Pine `love` for errors, builtins and deletions (L8, L9). Apple advises against it (L4). The immersive palettes are strict about structure (neutral roles, separate state roles, nord0 kept out of syntax) and loose about hue.
- Focus and selection are kept apart without a second accent in four systems. Catppuccin and Rosé Pine put selection on a neutral; FT's double focus ring is white and a dark neutral in all five brands, while its single outline uses the brand teal in one brand; Apple names focus, selection and unemphasized selection as three roles (L3, L4, L8, L9).
- P3 refuses the violet the functional meanings error, warning, success and information, and refuses the "focal signal" to Flux Blue. Focus is not among the violet's refusals.

Reading: the brand leaves the violet available for focus, and reserves the focal signal to it. The sample shows the other way too: focus drawn with no brand hue (FT's ring). Either keeps focus, selection and error apart when shown together, as `README.md` asks for Product, provided selection rests on a neutral and lightness.

### F5. The same roles with values per context keep a family together

- FT runs five brands from one set of use-case tokens, most names shared (25 of 43 in all five): the ground and the link colour change, the structure of focus does not (L3).
- Linear derives every theme, the high-contrast ones included, from three inputs (L6). Geist gives each step of every scale the same purpose (L7).
- Datawrapper keeps a colour "taken" across a whole article (L11).

Reading: Armorer's three contexts already have dials (P3). The pattern of the sample is one set of roles whose values change by context, rather than a palette per context. FT is the closest case: its brands change the ground and the link, keep most names, and keep the focus ring's structure.

### F6. Evidence works in grey with one reserved highlight

Datawrapper puts grey first, reserves the highlight for the most important points and limits categories to about seven (L11). The brand refuses Flux Blue as the default chart series and any functional meaning to the three chromatic colours, and sets Evidence at 2 on Monochrome–Chromatic (P3).

Reading: the brand rules already push charts toward grey. They do not say which colour marks the one result a reader must find. The violet's "highest-emphasis moments" could include it; its refusal of functional meanings could exclude it.

### F7. Three systems make contrast an input or a mode

Linear generates high-contrast themes from its contrast input (L6). GNOME has a high-contrast mode that its variables follow (L5). Apple lists increased-contrast values for its system colours (L4). Geist has two high-contrast background steps inside its scales, not a mode (L7). The other sources read show no contrast mode.

### F8. The two brand captures show one saturated hue, too little to promote

TE's capture shows one saturated element, a cookie control on a seasonal page; Nothing's shows yellow on the primary button of a dialog and on a bar (L1, L2). One capture each, with no colour rule read in writing. Noted, not promoted: the evidence for a single signal in this report is Monad's own values (F1).

## Opportunities

Hypotheses for the brief, each from a finding. None is signed; the brief decides.

1. Write restraint as a ranking of intensity, not as an amount of colour. The violet keeps the full intensity it already has; every other colour states the share it may use. (F1, F3)
2. Decide whether neutrals are identity or agreement, on dark and on light grounds. The craft bar already chooses agreement; a route that bets on identity says it overrides that line. The book neutrals are a starting point, not a rule. (F2)
3. States carry shape, icon and words in any case (principle 21). Decide whether their colours also reach the violet's intensity, as most sampled pairs do, or stay below it so that the violet stays the most intense colour in every view. (F3)
4. Focus: the violet, which P3 leaves available and reserves the focal signal to, or a ring with no brand hue, as FT draws. Selection on a neutral and on lightness, as Catppuccin and Rosé Pine do, so that focus, selection and error stay apart when shown together. (F4)
5. One set of roles across Brand, Evidence and Product, the dials of each context setting the dose: the ground, how many roles may carry chroma, and how much. (F5)
6. For Evidence, grey first and one reserved highlight, with the brief naming which colour marks the result. (F6)
7. Make contrast an input of the system with a stronger mode, as three sampled systems do, so that it never becomes a separate palette. (F7)

## Open questions

- What do people recognise as Monad without the mark: the violet, the dark field, the tinted grey or the type? Only a study with people answers it; participant studies are deferred (`.ai-docs/topics/design.md`).
- How much tint reads as identity, and how much as a cast, on the displays the owner uses? Renders of the same content at several chroma levels, compared side by side, by the routes of `/direzione-esplora`.
- Does the violet keep its rank in Display P3, where it has 8% more room? The renders of the routes in both gamuts.
- How do technical publications use colour for results, units and conditions? A landscape of documentation sites and publications of measurements.
- Does the owner count focus as the violet's focal signal? P3 does not refuse it; `/strategia-definisci` can ask.
- The Figma pages `712:189` and `596:3077` were not read; reading them would confirm P3.

## To decide

None for the landscape: each opportunity goes to the brief, which the owner signs.

Proposals of "The proposal" of `.ai-docs/skills/learning.md`, from two faults the user found in this skill on 2026-12-19:

| Proposal | Where | Fault it would have caught | Answer of the user |
| --- | --- | --- | --- |
| "- What the user deferred or put out of scope (`.ai-docs/topics/design.md`, the ADRs): the run leaves it out even when the arguments name it, and says so in Method." | `.claude/skills/ricerca-analizza/SKILL.md`, Phase 2 | This landscape began from the desktop shell, which the user had deferred; the user stopped it mid-run. | Added changed, in the user's words: "Respect the scope and deferred decisions recorded in `.ai-docs/topics/design.md` and the applicable ADRs, unless the user explicitly changes them." The user also restated the scope: Armorer is a universal, platform-agnostic system for the whole Monad ecosystem, and the monados shell, a future consumer, is excluded from the current research, strategy, requirements and design decisions. |
| "- Before any other step, write one line to the user saying what the mode delivers (plan: a study with people that the user runs; synthesis: insights from the user's notes; evaluate: findings on renders of an interface; landscape: desk research on products as they ship), so that a wrong mode is stopped before any work." | `.claude/skills/ricerca-analizza/SKILL.md`, Phase 1 | The `plan` run of the same day asked about participants before the user learnt that a plan is a study with people; the user said it was not what they asked. | Added. |

## Independent critique

- Level: normal, because a landscape informs the brief.
- Critic: `.claude/agents/critic.md`.
- Count: 14 findings, 9 split in two: 14 accepted (9a among them), 1 rejected (9b), 0 to decide; 1 withdrawn after the rebuttal (9b). Cost: 103,404 tokens, 4 minutes.

### Brief

Read first: /home/andreaaazo/Dev/monad/armorer/CLAUDE.md and /home/andreaaazo/Dev/monad/armorer/.claude/agents/critic.md. Then the bar, each file whole: /home/andreaaazo/Dev/monad/armorer/.ai-docs/principles.md, .ai-docs/README.md, .ai-docs/sources.md, .ai-docs/critique.md, .ai-docs/agency.md, .ai-docs/crit.md, .ai-docs/craft.md (sections Colour, Contrast, Data), and .claude/skills/ricerca-analizza/SKILL.md (all under /home/andreaaazo/Dev/monad/armorer/). Also read README.md, .ai-docs/topics/colour.md, .ai-docs/topics/design.md and the earlier report .ai-docs/reports/research/2026-12-19-landscape-colour-systems-and-procedural-generation.md.

The work: a draft research report in landscape mode, at /home/andreaaazo/.cache/armorer-research/2026-12-19-landscape-chromatic-direction/draft.md. Its sections "Independent critique" is empty on purpose.

The request as the user gave it: "landscape The chromatic direction of Armorer: how brands, operating systems, desktop shells and technical publications with a restrained colour language turn an identity into colour. Cover the role of restraint and of a single signal, chromatic neutrals, saturation and contrast, the relationship between brand and functional colours (focus, selection, states), and consistency across Brand, Evidence and Product, including how immersive themes keep colour meaning strict. No trials, no implementation." During the run the user added, in Italian: the shell has nothing to do with it now; the design of the design system comes first; the shell is one of many applications of the design system; do not research what is not yet its time.

Evidence, all outside the repository:
- Extracted text of each source and the downloaded package and repository files: /home/andreaaazo/.cache/armorer-research/2026-12-19-landscape-chromatic-direction/sources/ (e.g. nng files are unrelated leftovers only if present; the ones cited are apple-hig-color.txt and apple-hig-color-json.html, gnome-hig-*.txt, adw-1.10-css-variables.txt, linear-redesign.txt, linear-refresh-md.txt, geist-colors.txt and geist-*.css, nord-colors.txt, rosepine-palette.txt, rosepine-readme.md, catppuccin-style-guide.md, catppuccin-palette.json, datawrapper-colors.txt, pkg-o3/package/).
- Scripts and outputs: /home/andreaaazo/.cache/armorer-research/2026-12-19-landscape-chromatic-direction/src/oklch.py, analysis/landscape_oklch.py (run: python3 -I analysis/landscape_oklch.py "$PWD/src" from that folder), analysis/checks.py (same way), analysis/checks.txt, analysis/landscape_oklch.md.
- Captures with origin files: /home/andreaaazo/.local/share/armorer/references/*-2026-12-19.png and .txt (the ones cited: linear-home, nothing-home, teenage-engineering-home, ft-home, geist-colors, nord-home, catppuccin-home, rosepine-palette, datawrapper-colors, apple-hig-color). Look at them with Read.
- Brand inputs: /home/andreaaazo/Dev/monad/assets/brand-book/export/02_logo/png/02.6.1_accent.png, /home/andreaaazo/Dev/monad/assets/brand-book/export/00_system/png/00.0_system.png, /home/andreaaazo/Dev/monad/assets/brand-book/source/00_system.vectorcraft, /home/andreaaazo/Dev/monad/assets/work/context/client/2026-12-12_brand.md.

The question: does each finding follow from its evidence, and is any reading presented as an observation? Does the draft do what was asked, no less and no more, including the user's correction on scope? Find what is wrong. Each finding with evidence anyone can rerun (a command and its output, or a file and its line).

By words: no WebFetch, no long test, nothing written in the working tree /home/andreaaazo/Dev/monad or in the references folder; scratch files only under /home/andreaaazo/.cache/armorer-research/critic-2026-12-19/ if you need any. Reply concisely in English in the format of your agent file.

### Reply

- I was given the draft landscape report, its evidence folder, the captures, the brand inputs, the bar files and the request with the user's scope correction. I was not given the author's verdict or confidence, and none is assumed here. I reran both scripts and checked the sources myself. Scratch files are only in `/home/andreaaazo/.cache/armorer-research/critic-2026-12-19/` (`share.py` and the `*.names` lists).
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **F3's "5 of 5" pattern (a headline of the Summary, and the basis of Opportunity 3) depends on how the systems and the measure were picked.** (a) F1 measures intensity as the share of sRGB chroma used. On that measure, Catppuccin's accent is more intense than its error: Lavender uses 0.98, Red 0.83. That makes Catppuccin a case like Monad, not a counter-example. (b) Geist's red-700 (C 0.2234 or 0.2524) sits level with blue-700 (0.2321 or 0.2508), and both come from the same CSS file the draft cites for blue-700. Yet Geist is left out of the count because "their state roles were not read". (c) In libadwaita the result holds only for the default blue accent. The red accent the person can pick has C 0.217, which beats the dark destructive colour at 0.196. | important | `python3 -I /home/andreaaazo/.cache/armorer-research/critic-2026-12-19/share.py "$PWD/src"` (run from the research folder) prints `Catppuccin accent C0.091 share 0.98 \| error C0.130 share 0.83` and `adw red accent C0.217 share 0.90 \| error C0.196 share 0.93`. `grep -o -E -- '--ds-(blue\|red)-700:oklch[^;]*' sources/geist-302n1wf8vgy84.css` gives `.2321/.2508` for blue and `.2234/.2524` for red. | reproduced | A Geist source naming red-700 as something other than its error or danger colour, plus a reason why raw chroma (not share of gamut) is the right measure across hues. |
| 2 | **F3 cites three sources for "the important or the dangerous takes the strong colour", but they do not support "error outranks accent".** GNOME's "strong color which conveys meaning" covers the suggested style (the accent) and the destructive style equally. The same page allows one of either per view. Apple's "status indicators or primary actions" and Datawrapper's reserved highlight are statements about the accent, not about error. If anything, all three support putting the accent on a par with error. | important | `sources/gnome-hig-buttons.txt:111`: "The suggested action and destructive action styles give buttons a strong color which conveys meaning." | verified | A line in these sources that ranks danger above the accent. |
| 3 | **F7's universal claim is contradicted by the sample.** "No sampled system ships a single contrast level only" is false on the evidence. Nord, Rosé Pine, Catppuccin, FT and Datawrapper show no contrast mode in the sources read. Geist's "high contrast backgrounds" are steps 7–8 of its scales, not a mode. F7 holds for 3 systems (Linear, GNOME, Apple). Opportunity 7 rests on the overgeneralised version. | important | `grep -c -i contrast sources/catppuccin-style-guide.md sources/rosepine-palette.txt` gives 0 and 0. The "contrast" lines in `sources/rosepine-readme.md:150-157` are role descriptions. `sources/geist-colors.txt:92-93` reads "Colors 7-8: High Contrast Backgrounds … for high contrast UI component backgrounds". | verified | A source page showing a contrast mode for Nord, Rosé Pine, Catppuccin or FT. |
| 4 | **The FT tokens contradict the draft's FT claims, and FT is the draft's "closest case" for F4, F5 and Opportunities 4–5.** (a) Focus is not "black and white whatever the brand". The outer ring is `#4d4845` in core and professional, `#4d4d4d` in internal, and `#000` only in sustainable-views and whitelabel. The default single outline in `internal` is the brand teal `#0d7680`. The "black" comes from README prose, not from the tokens. (b) The five brands do not share one set of use-case names. There are 43 distinct names, of which only 25 appear in all five; for example internal uses `error-foreground` where the others use `error-text` and `error`. (c) "Error is crimson, apart from claret #990f3d" has no support: no use-case token points at claret. The exception is internal, whose crimson is `#b30000`. | important | `grep -n -E 'focus-use-case-(ring-outer\|outline-color):' sources/pkg-o3/package/css/*.css`, and `grep -n 'error' sources/pkg-o3/package/css/internal.css` (lines 135–136). `grep -n -i claret …/css/*.css \| grep -v 'palette-claret[-:]'` returns nothing. The name lists are in `critic-2026-12-19/*.names` (43 distinct, 25 shared by all five). | verified | An o3 token that maps error to claret, or a published doc stating the README's black/white ring overrides the per-brand tokens. |
| 5 | **The request is only partly covered.** (a) "The role of restraint and of a single signal" in brands: L1 (Teenage Engineering) and L2 (Nothing) are listed but no finding cites them. The only "single signal" evidence is Monad's own values (F1). The TE capture is a seasonal advent page whose one saturated mark is the cookie widget, which says nothing about the brand. (b) "Technical publications": none is sampled. FT is a newspaper and Datawrapper is a 2018 blog method. The Limits admit this only in part. (c) "Immersive themes keep colour meaning strict": the sample shows the reverse (Red and `love` each carry several meanings, F4), but the draft never states this as the answer to that part of the request. | important | Draft lines 76–139 cite only L3–L11. The capture `teenage-engineering-home-2026-12-19.png` shows "WELCOME TO OUR ADVENT CALENDAR". `sources/rosepine-readme.md:163`: "`love` \| terminal red, builtins, errors, git delete". | verified | A finding that draws on L1/L2, or a technical publication in the sources. |
| 6 | **The scope correction conflicts with a recorded user decision, and the draft does not flag it.** `.ai-docs/topics/design.md:22-23` still says the desktop shell on Hyprland "comes first (the user decided)", and line 28 says "The shell has room to choose functional colours". The draft states the shell is out of scope (line 14) but neither names nor fixes the doc. CLAUDE.md requires a doc proven wrong to be fixed in the same turn. | important | `.ai-docs/topics/design.md:22-28`, compared with draft line 14. | verified | An updated design.md in the run. |
| 7 | **F3's reading and Opportunity 3 present a choice that principle 21 already settles.** They set "states outrank the violet in chroma" against "outrank it by position, shape, icon and words" as alternatives. Principle 21 ("Colour … never carr[ies] a meaning alone") and craft.md ("a state also has a shape, an icon or a word") make the non-colour cues mandatory either way. The open question is only whether chroma *also* outranks the violet. | important | `.ai-docs/principles.md:268`, `.ai-docs/craft.md` Colour section, draft lines 112 and 147. | verified | none |
| 8 | **F1's consequence is wrong as stated.** It says a stronger violet state "cannot gain chroma in sRGB" and that steps "can only change lightness or lose chroma". But darker violets hold more chroma: at L 0.6 the maximum is 0.255, against 0.177 at the violet's own L. A darker hover or pressed step can gain chroma. | important | `analysis/checks.txt`: "max sRGB chroma at H 299 … L0.6: 0.255 … L0.7: 0.184". | reproduced | none |
| 9 | **The P3 brand material answers a question the draft leaves open.** F4 says it "is not written" whether focus counts as a function. P3 defines the functional meanings refused to the violet as "(errore, avviso, successo, informazione)", with no focus among them. It also refuses "segnale focale" (focal signal) to Flux Blue, which reserves that role for the violet. The client adds that the system is used "almost only by keyboard". This weakens Opportunity 4's "no brand hue" option and the open question for `/strategia-definisci`. | important | `../assets/work/context/client/2026-12-12_brand.md:18, 20, 65` | verified | A Figma source (`712:189`) that adds focus to the refused meanings. |
| 10 | **The dark-neutral comparison leaves out the lightness dial.** F2 and Q2 compare only dark neutrals, and P3 quotes three of the dials but omits Light–Dark: Brand 6, Evidence 2, Product 2. On that scale Evidence and Product lean light, so the light-neutral question (Paper at C 0.0045 against FT paper at C 0.022) is barely treated. | minor | `2026-12-12_brand.md:49` | verified | A reading of the 1–7 scale where 1 means dark. |
| 11 | **Opportunity 2 omits that the craft bar already takes a side.** It offers "identity or agreement" as open, but `.ai-docs/craft.md` (Colour) says "Neutrals carry a trace of the brand hue, so that greys and colours belong together", which is the agreement option. The draft should name that line so the brief overrides it knowingly. | minor | `.ai-docs/craft.md`, Colour section | verified | none |
| 12 | **Some numbers cannot be rerun from the cited evidence.** The book-neutral range "C 0.008–0.017 at H 285–301", FT crimson (0.531 0.2178 29) and Geist blue-700 are not in E1/E2. `landscape_oklch.py` has no FT error column and no crimson. I recomputed the values and they are correct. The gap is that E1's hash covers a table that differs from the draft's F2 table. | minor | `analysis/landscape_oklch.md`, FT row, Error column "—". My recompute: book HEX values from `00_system.vectorcraft` give C 0.0083–0.0167 and H 285.1–301.3. | reproduced | none |
| 13 | **Some observations go beyond what the captures and sources show.** (a) Rosé Pine: "accents only in two small labels", but the capture has a large orange-pink blurred gradient at the top right. (b) Linear: "none as a fill", but a teal-filled icon tile sits beside "Trip summary". (c) F4's "the system does not stop the collision" is a reading placed among the observations, with no source checked. (d) "Saturation" is used in the Summary and never defined, while the draft measures chroma share. | minor | `rosepine-palette-2026-12-19.png` (top right), `linear-home-2026-12-19.png` (around 505,735), draft lines 16 and 117 | verified | none |
| 14 | **The commit header and an earlier-report citation are off.** The commit line names `74344ed`, but HEAD is `a721a69`, committed 15:07, after the 15:03 captures. The claim "In Display P3 the violet has room (earlier landscape, F2)" is not what that F2 computes: it counts curve failures, not the maximum P3 chroma at L 0.71. | minor | `git rev-parse HEAD` gives `a721a69…`. Earlier report, lines 68–83. | verified | The run recording that it read the tree before 15:07. |

- **Runner-up:** violet as the focus colour, the option the draft leans away from by holding up FT's neutral focus. Its case is stronger than the draft shows:
  - P3 lists the meanings the violet must not carry as error, warning, success and information. Focus is not among them.
  - P3 reserves the "focal signal" for the violet by refusing it to Flux Blue.
  - The owner says the system is used almost only by keyboard, so where-you-are is the most frequent emphasis.
  - FT, the counter-model, itself uses a brand hue for focus (the teal outline in `internal`).
  - On the share measure, Catppuccin's accent is also at the gamut edge. Keeping the accent at the edge, with states marked by shape and words as principle 21 already requires, has a precedent in the sample.
- **Right as it is:**
  - E1 and E2 rerun byte-identical (`8c88692c…`, `72d99c8b…`).
  - Signal Violet sits on the sRGB boundary (blue channel 1.0, share 1.000). Ember 0.600 and Flux 0.350 are correct.
  - Every F2 table value I recomputed matches.
  - The book neutrals are seven distinct values (`#C9C7CF` appears twice) and are marked "book only, not brand rules" (`00.0_system.png`).
  - The Linear quotes are exact: "three: base color, accent color, and contrast" (`linear-redesign.txt:94`), "limiting how much chrome" (line 142), "warmer gray … less saturated" (`linear-refresh-md.txt:50`).
  - The libadwaita accent text (`adw-1.10-css-variables.txt:155-157`), Apple's increased-contrast variants (`apple-hig-color.txt:14`), Datawrapper's grey, "taken" and seven-colour lines (`datawrapper-colors.txt:32-40`), Rosé Pine's `love` roles and the Nord capture are all accurate.
  - The ΔEOK values in F4 reproduce.
  - The draft stays desk-only with no Armorer trial, says the Linear row is the weakest evidence, and keeps the shell out of the findings. Its only scope miss is #6.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important | The critic's `share.py` and the Geist stylesheet reproduce. `analysis/landscape_oklch.py` now prints both measures and the two extra rows; F3 counts five above and two below on each measure, and Geist's red-700 is marked as assumed. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "how many did and how many did not". |
| 2 | Accepted, important | `gnome-hig-buttons.txt:111` gives the suggested and destructive styles the same "strong color". F3 now reads the sources as treating accent and state as peers. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading". |
| 3 | Accepted, important | `grep -c -i contrast` gives 0 for the Catppuccin guide and the Rosé Pine page. F7 now names three systems and says Geist's steps are not a mode; Opportunity 7 cites three. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "how many did and how many did not". |
| 4 | Accepted, important | `grep` of `focus-use-case-ring-outer` and `outline-color` in the five stylesheets returns `#4d4845`, `#4d4d4d`, `#000000`, `#807973` and `#0d7680`; the names count 43 and 25; internal crimson is `#b30000`. L3, F4 and F5 now state the tokens. | held: `.ai-docs/principles.md`, 15: the declaration in the pinned source, here the tokens, over the prose of its README. |
| 5 | Accepted, important | F8 now notes L1 and L2 as too weak to promote; Limits and Open questions name the missing technical publications; F4 answers the immersive-theme part: strict about structure, loose about hue. | held: `.ai-docs/critique.md`, "does it do what was asked, no less and no more". |
| 6 | Accepted, important | `.ai-docs/topics/design.md` was rewritten at 15:16:39 by another hand: it now records the shell as a future application excluded from the current research. The report cites it; it was left as it is. | held: `CLAUDE.md`, a doc proven wrong is fixed in the turn. |
| 7 | Accepted, important | `.ai-docs/principles.md` 21 and `.ai-docs/craft.md` Colour. F3 and Opportunity 3 now leave open only whether state colours also reach the violet's intensity. | held: `.ai-docs/principles.md`, 21. |
| 8 | Accepted, important | `analysis/checks.txt`: 0.255 at L 0.6. F1 now limits the claim to the violet's own lightness, and adds the P3 boundary 0.1926 computed with the CSS Color 4 matrices. | work: a limit computed at one lightness was stated for all. |
| 9a | Accepted, important | `2026-12-12_brand.md:17–20`. F4 and Opportunity 4 now say P3 leaves the violet available for focus and reserves the focal signal to it. | work: the brand material was read too narrowly. |
| 9b | Rejected, withdrawn | Line 65 describes the owner's operating system, one application, which the user put out of scope; the critic withdrew it. | — |
| 10 | Accepted, minor | F2 now gives the Light–Dark dial and compares Paper White with FT paper. | — |
| 11 | Accepted, minor | F2 and Opportunity 2 now quote the craft line. | — |
| 12 | Accepted, minor | `landscape_oklch.py` now prints every value in the F2 table and the book range; its output hash is given in Sources. | — |
| 13 | Accepted, minor | Both captures show what the critic says; the L6 and L9 rows, F4 and the terms are corrected. | — |
| 14 | Accepted, minor | `git rev-parse HEAD` gives `a721a69…`; the header now names it. The P3 claim now rests on its own computation (E2). | — |

### Rebuttal

Sent to the critic:

> Rebuttal, one finding only. Your finding 9 is split: 9a (P3 lists the refused functional meanings as error, warning, success and information, without focus, and refuses "segnale focale" to Flux Blue, `2026-12-12_brand.md:17-20`) is accepted and the draft will say so. 9b, the use of line 65 ("si usa solo quasi tastiera") to strengthen the case for the violet as focus, is rejected. Counter-evidence: line 65 sits under "Parole del cliente sul sistema" and its sentence is about the owner's custom operating system ("Fa parte del mio personal brand il mio sistema operativo custom", same line), i.e. one application. During this run the user put that application out of scope: "la shell non c'entra assolutamente nulla! il design del design system viene prima. La shell e una delle tante applicazioni del design system." A fact of how one application is used cannot weigh a choice of the system in this report. Withdraw 9b, or keep it with new evidence that the keyboard statement covers the system as a whole. Reply in two lines.

Reply:

> I withdraw 9b. `2026-12-12_brand.md:65` describes how the owner uses his custom operating system, which is one application and now out of scope. Nothing in P3 extends it to the system as a whole: line 57 defines Product mode without any input method. The keyboard point also comes out of the runner-up's case.
> 9a stands as you accepted it (lines 18 and 20), and so does my FT point that `internal` draws focus with the brand teal `#0d7680` (`internal.css:194`).

## Sources

Read on 2026-12-19.

- P1. Working copy of `README.md`, `.ai-docs/topics/colour.md`, `.ai-docs/topics/design.md` (as rewritten at 15:16:39), `.ai-docs/craft.md`, `.ai-docs/principles.md`, `.ai-docs/reports/research/2026-12-19-landscape-colour-systems-and-procedural-generation.md`.
- P2. `../assets/brand-book/export/02_logo/png/02.6.0_colour.png`, `02.6.1_accent.png`, `../assets/brand-book/export/00_system/png/00.0_system.png`, and `../assets/brand-book/source/00_system.vectorcraft` (VectorCraft 0.17.0).
- P3. `../assets/work/context/client/2026-12-12_brand.md`, lines 5–58, local and ignored by git, transcribed on 2026-12-12. Its lines on the operating system were not used.
- L1. https://teenage.engineering/ (capture only). L2. https://nothing.tech/ (capture only).
- L3. `@financial-times/o3-foundation` 3.14.0, published 2026-03-31, tarball SHA-512 equal to the registry's `bNuBYJRJ…qc0Y8Q==`: `README.md:28–60, 250–258`; `css/core.css:75, 176–177, 240–244`; `css/internal.css:135–136, 190–194`; `css/professional.css:251–255`; `css/sustainable-views.css:188–192`; `css/whitelabel.css:104–108`. https://www.ft.com/ (capture).
- L4. https://developer.apple.com/design/human-interface-guidelines/color, read through its page data `https://developer.apple.com/tutorials/data/design/human-interface-guidelines/color.json`; last change listed 2025-12-16. Sections Best practices, Liquid Glass color, macOS, App accent colors, tvOS, Specifications.
- L5. https://developer.gnome.org/hig/guidelines/ui-styling.html; https://developer.gnome.org/hig/patterns/controls/buttons.html, lines 111 and 116 of its text; https://gnome.pages.gitlab.gnome.org/libadwaita/doc/1.10/css-variables.html, Library Version 1.10.0: Accent, Destructive, Success, Warning, Error, Window, View and High contrast.
- L6. https://linear.app/now/how-we-redesigned-the-linear-ui (2024-03-28, part II), lines 90–97 and 142; https://linear.app/now/behind-the-latest-design-refresh.md ("A calmer interface for a product in motion", 2026-03-12), line 50. https://linear.app/ (capture).
- L7. https://vercel.com/geist/colors and its stylesheets `295m-rd5-ix5b.css`, `3nce7rxojt4c9.css`, `302n1wf8vgy84.css` as served on 2026-12-19.
- L8. `catppuccin/catppuccin` at `d09787dd98ca6fba08af5ef2ae94a7e09f17daca`, `docs/style-guide.md`; `catppuccin/palette` at `07d02aa110ef9eb7e7427afca5c73ba9cf7f8ebd`, `palette.json`. https://catppuccin.com/ (capture).
- L9. `rose-pine/palette` at `92af52b465ab6e47437aca223c9b8d3009a2023b`, `README.md`, section Roles; https://rosepinetheme.com/palette/ (page and capture).
- L10. https://www.nordtheme.com/docs/colors-and-palettes; https://www.nordtheme.com/ (capture).
- L11. https://www.datawrapper.de/blog/colors, Lisa Charlotte Muth, 2018-05-29, lines 30–52 of its text.
- C1. CSS Color 4, https://www.w3.org/TR/2026/CRD-css-color-4-20261217/, functions `XYZ_to_lin_P3` and `OKLab_to_XYZ`, for the P3 boundary.
- E1. `analysis/landscape_oklch.py`, output `analysis/landscape_oklch.md`, SHA-256 `56408ccb…51444c43` on two runs. E2. `analysis/checks.py`, output `analysis/checks.txt`, SHA-256 `269e9021…a9ea0e` on two runs. Both in `~/.cache/armorer-research/2026-12-19-landscape-chromatic-direction/`, with the extracted text of each source in `sources/`.
- Tools: git, curl 8.18.0, Python 3.14.4 with Beautiful Soup 4.14.3 and lxml, Chromium 159.0.8154.58 (snap) headless, GitHub CLI 2.107.0, OpenSSL for SHA-512, ImageMagick for crops and pixel samples, web search to find pages.

Not verified: how any system looks or behaves in use, beyond its captures; values on a real display; the contrast of any pair; the Figma originals behind P3; Geist's use of red-700 for errors; the colour rules of Nothing and Teenage Engineering, found in no writing.
