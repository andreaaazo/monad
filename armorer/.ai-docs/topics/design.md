<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design

Armorer starts with the work in Personal Brand → Main, by the method of ADR 0003.
"Engagement" says what is signed, with the ADRs and the report of each. Icons are in
`.ai-docs/topics/icons.md`. Its parts, in `design/`: `type.md`, `motion.md`, `space.md`,
`data.md` for charts and tables, and `composition.md` for covers, slides, A4 and brand works. New
ones follow
`.ai-docs/templates/design.md`.

## Inputs to the brief

The scope the owner confirmed on 2026-12-19, for the brief signed the same day:

- Monad is the shared identity. Armorer is the name of the system across Monad's visual
  products, including the brand, documentation, website and software (the user decided).
- Define the shared foundations across Monad before applying them to any product (the user
  decided). The colour research and strategy depend on no platform, toolkit or product.
- The monados shell is a future application of Armorer. Exclude it from the current
  research question, reference selection, requirements, examples and evaluation criteria
  (the user decided). The benchmark in `README.md` is also a possible later application.
- Retain the Monad mark, Controlled Performance, the five original colours in
  `.ai-docs/topics/colour.md`, and four families, all under an open licence: Barlow,
  Inter, Literata and JetBrains Mono (the user decided, ADRs 0028 and 0029). Their roles,
  sizes and weights are in `.ai-docs/topics/design/type.md`.
- The owner alone approves the work and set no fixed deadline. Keep external reference
  images and origins in `~/.local/share/armorer/references/` (the user decided).
- Use desk research only (the user decided): no interview or other study with people
  unless the owner asks. Label assumptions about users apart from observed evidence.
- The owner deferred product trials and implementation choices.

## What is supported

From the mandatories of the briefs of colour (ADRs 0005, 0006), type (0030, 0031), icons, motion, space, composition, data.

| What | Values |
| --- | --- |
| Platforms the project ships to, each at its pinned version | web pages and software interfaces in a browser, checked in the browser that `mise.toml` pins; PDF in A4, on screen and printed; slides of 1920 × 1080; covers of 1200 × 630 (the user decided on the media). Only pages and interfaces in a browser move, at 60 Hz or more; reduced motion follows the setting of the system. GitHub sets a README in its own faces: there only the order and the images carry the language |
| Themes and modes | contexts Brand, Evidence, Product; Brand dark; Evidence and Product in light and dark: the reader's explicit choice, remembered (`docs/web.md`, "Colours"), then the preference of the system, which no browser changes (ADR 0037), then light, a technical fallback only (the user decided, ADR 0025); Evidence designed light first; Product's first appearance to be tested; no high-contrast mode (the user decided). In the tokens: the modifier `theme`, light or dark, and the modifier `context`, evidence, product or brand, evidence by default (ADR 0025), of the DTCG Resolver, and the modifier `medium`, wide, narrow, sheet, slide or cover, wide by default (ADRs 0053 and 0122); another, `motion`, full or reduced, is designed and not built (ADR 0060); Brand is dark on Void Black in both themes (ADR 0010); the platform's forced colours are honoured, and a Brand or theme section may sit inside a page (ADR 0018); on paper a chosen dark prints in light and Brand keeps its black (the user decided, ADR 0040), and the four states take the ink of the text (the user decided, ADRs 0048 and 0050) |
| Densities | one; a row is 44 px high when it is pressed or holds a control, 36 when it is only read, `space.read-row` (ADR 0144; the manager session, on the user's explicit delegation); the token is built, and no component |
| Scale factors | 1 and 2 |
| Window classes | 320 px, the floor; 390, a phone; 1440, a computer. A part changes form by the room it gets (ADR 0145), decided and not built: today at widths in rem, `window.*` |
| Locales, and the longest among them | English |
| Gamut | sRGB; Display P3 later (the user decided); a token outside sRGB is refused, never clipped (`.ai-docs/reports/systems/2026-12-21-colour-engine.md`, Choice F) |

## Engagement

| Gate | Asked by | Signed on | ADR | Report |
| --- | --- | --- | --- | --- |
| The brief, colour | `/strategia-definisci` | 2026-12-19 | 0005, 0006 | `.ai-docs/reports/briefs/2026-12-19-colour-language.md` |
| The brief, type | `/strategia-definisci` | 2026-12-23 | 0029, 0030, 0031, 0079 | `.ai-docs/reports/briefs/2026-12-23-type-language.md` |
| The brief, type foundations | `/strategia-definisci` | 2026-12-23 | 0094, 0095 | `.ai-docs/reports/briefs/2026-12-23-type-foundations.md` |
| The brief, icons | `/strategia-definisci` | 2026-12-23 | 0042, 0043, 0044 | `.ai-docs/reports/briefs/2026-12-23-icons.md` |
| The brief, motion | `/strategia-definisci` | 2026-12-23 | 0055, 0056, 0057 | `.ai-docs/reports/briefs/2026-12-23-motion-language.md` |
| The brief, space and shape | `/strategia-definisci` | 2026-12-23 | 0080, 0081 | `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md` |
| The brief, composition | `/strategia-definisci` | 2026-12-23 | 0062 | `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md` |
| The brief, data | `/strategia-definisci` | 2026-12-23 | 0103 | `.ai-docs/reports/briefs/2026-12-23-data-language.md` |
| The route, colour | `/direzione-esplora` | 2026-12-20 | 0007 | `.ai-docs/reports/directions/2026-12-20-colour-language.md` |
| The route, type | `/direzione-esplora` | 2026-12-23 | 0032 | `.ai-docs/reports/directions/2026-12-23-type-language.md` |
| The route, icons | `/direzione-esplora` | 2026-12-23 | 0045 | `.ai-docs/reports/directions/2026-12-23-icons.md` |
| The route, motion | `/direzione-esplora` | 2026-12-24 | 0058 | `.ai-docs/reports/directions/2026-12-23-motion-language.md` |
| The route, space and shape | `/direzione-esplora` | 2026-12-24 | 0082 | `.ai-docs/reports/directions/2026-12-24-space-and-shape.md` |
| The route, composition | `/direzione-esplora` | 2026-12-23 | 0063 | `.ai-docs/reports/directions/2026-12-23-composition-of-media.md` |
| The route, data | `/direzione-esplora` | 2026-12-24 | 0104 | `.ai-docs/reports/directions/2026-12-24-data-language.md` |
| The identity | `/brand-disegna` | not in the brief | | |
| The name | `/copy-scrive` | not in the brief | | |
| The foundations of the system | `/sistema-progetta` | 2026-12-20, colour, third round; its fixes 2026-12-21 | 0008, 0009, 0011, 0012, 0013, 0018, 0028 | `.ai-docs/reports/systems/2026-12-21-colour-foundations.md` |
| The full palette and the hues of equal series | `/sistema-progetta` | the user asked for the richer palette and left the choice on 2026-12-25; the manager session chose the ten families that day, on their delegation; the user confirmed the rule for the hues of equal series on 2026-12-31 (ADR 0170), and its costs wait for a signed chart; crit: ready with fixes, `.ai-docs/reports/crits/2026-12-25-design-systems-full-palette.md` | 0130, 0131 | `.ai-docs/reports/systems/2026-12-25-full-palette.md`; the fixes and the plan, `2026-12-25-full-palette-2.md`. They replace `2026-12-24-chromatic-steps.md` and the design `2026-12-25-chromatic-step-role.md`, not to be built |
| The foundations of the type | `/sistema-progetta` | 2026-12-23; crit: ready with fixes, `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`; fixes signed on 2026-12-24 | 0093, 0096 to 0102 | `.ai-docs/reports/systems/2026-12-23-type-foundations.md`; the fixes, `.ai-docs/reports/systems/2026-12-24-type-foundations.md` |
| The foundations of the icons | `/sistema-progetta` | 2026-12-24 | 0046 to 0052 | `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`, corrected in `-2.md` |
| The foundations of the motion | `/sistema-progetta` | 2026-12-24; crit: ready with fixes, `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`; fixes signed on 2026-12-24 | 0059, 0060, 0061 | `.ai-docs/reports/systems/2026-12-24-motion-foundations.md`; the fixes, `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md` |
| The foundations of space and shape | `/sistema-progetta` | 2026-12-24, third round, which fixes its second crit; its rules changed by the manager session on the user's explicit delegation, 2026-12-26; the distance of a label confirmed by the user on 2026-12-31 (ADR 0170); its first crit says "revise", the second design makes its 30 fixes, its second crit, blind, says "ready with fixes", and the third design makes its 22; the sign-off of these foundations is open | 0083 to 0092, 0142 to 0151 | `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules.md`, `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md`, `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md` |
| The foundations of the composition | `/sistema-progetta` | 2026-12-24, third round, with the fixes of the second crit | 0064 to 0067, 0070, 0072 to 0077 | `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md` |
| The foundations of the data | `/sistema-progetta` | 2026-12-24, third round, which fixes its second crit | 0105, 0106, 0109 to 0111, 0113 to 0116 | `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md` |
| Each component, until it is built | `/sistema-progetta` | 2026-12-24: the result, the decision, the A4 page and the opening, third round; the slide of words, second round; the brand work, first round | 0064, 0066 to 0070, 0073 to 0077 | `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md` |
| Each component of the data, until it is built | `/sistema-progetta` | 2026-12-24, third round: the trend by the user; the comparison and the results table by the session the user delegated | 0107, 0108, 0110, 0112, 0116 | `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md` |
| The structure of each experience, until it is built | `/ux-progetta` | not in the brief | | |
| The latest release | `/consegna` | not in the brief | | |

## Platform of the brand

Taken from Figma, Strategic Foundations `596:198` (ADR 0004, ADR 0005). Purpose: "I build
because I enjoy turning difficult ideas into working systems that people genuinely use."
Personality: ambitious, not status-seeking; precise, not inflexible; curious, not trend-driven;
serious, not closed; confident, not boastful. Voice: the five principles of the file, "Precision
Before Spectacle" to "Evidence Over Decoration". Proposition of the colour language: a technical
reader finds what matters first, and trusts it, because Monad's colour never points anywhere
else. Idea: hold the field, light the crest. Proposition of the type language: in Monad's work
the proof is as easy to read as the claim. Idea: nothing sinks, one thing rises (ADR 0030). Of
the icons: nobody has to guess what a sign means; an icon is a word you already know.

## Architecture of the brand

One brand over all: Monad. Products and modules share the whole colour language, the four
families, one scale of type and one set of spaces; they vary their content and name, never a hue
or a face; the language varies only by context and appearance; token names say the role (ADRs
0005, 0030). Where contexts differ on a role of type or a space, Evidence wins (ADR 0080).

## Principles of the product

- One meaning for the violet over violet for every emphasis.
- A mark over a fill or a text in violet.
- The signal above the states over states as loud as the signal (the user decided).
- One set of roles dosed by context over a palette per context.
- A field with a trace of the hue over neutral grey.

Of the type (ADRs 0030 and 0094), of space (ADR 0080) and of the data (ADR 0103): their parts. Of the icons
(ADR 0042): `.ai-docs/topics/icons.md`, "The language".

## Accessibility target

WCAG 3 Editor's Draft of 9 December 2026; contrast by APCA, version 0.1.9 of its base formula; ARC
Gold, Public Beta Draft of 12 March 2023, with the two colour exchange rules; focus indicators and
graphical objects at Lc 45 against each adjacent colour (ADR 0006), but Lc 30 to 40 for the edge of what
does not answer (ADR 0154); the words behind a dialog that stops the work, Lc 30 at the most (ADR 0158):
all, the user decided. Some lines miss the 45 on one side, a question for the user (ADR 0164, proposed). The formula is Armorer's own Go, written from its published document and no port of `apca-w3`, which nobody opens; the contrast a text needs comes from ARC's table by font size (the user decided, ADR 0034).

Text (the user decided, ADR 0031), at the size at which a person meets it: 18 px for all that is
read; 16 px at weight 500 or more for the short text of controls in Product; 12 pt in a page of
A4; 12 px for secondary text that proves nothing. Under 14 px it takes the contrast of ARC's 14 px
row, with no reduction. Lines of at most 80 characters, 45 to 75 the aim; line height 1.5 or more
from three lines on, but for titles and labels while no letters touch (ADR 0095); side margins at
least the size of the text; start-aligned, never justified; no hyphenation; no capitals for style;
normal width; underline for links only; letter spacing never tighter than the font's up to 24 px;
text to 200%, one column at 320 px and the reader's own spacing, with nothing lost; what a face or
a size says is in the markup too. Contrast is APCA alone: WCAG 2.2 only lends some of these
numbers. Paragraphs, groups, targets: `.ai-docs/topics/design/space.md`. Icons:
`.ai-docs/topics/icons.md` (ADR 0044).

## Level references

In `~/.local/share/armorer/references/` (the user decided); the jumps between levels are
in the briefs. Colour, seen on 2026-12-19, and two on 2026-12-23, each for the half it names:

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| A colour specification | `tailwind-colors` | `geist-colors` | `atlassian-color-roles` |
| Colour in evidence | `owid-life-expectancy` | `datawrapper-colors` | `distill-momentum` |
| Colour in a brand composition | `catppuccin-home` | `linear-home` | `modal-home`, for its colour |
| Composition of a brand work | missing | missing | `oxide-home`, for its composition |
| Colour in controls | `bootstrap-buttons-variants` | `github-primer` | `atlassian-color-states` |

Type, seen on 2026-12-23. The `type-owner-` images are the owner's references: they set the
level and the intent, and no form of them is copied.

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| A page that proves | `type-danluu` | `type-distill-figure` | `type-gwern-design` |
| A title in a brand composition | `type-ciechanowski-watch` | `type-stripe-home` | `type-owner-composition`, `type-owner-intelligent-exploration` |
| A document page, A4 | `type-arxiv-page` | `type-resolution-page` | `type-nature-page` |
| A figure or result | `geist-typography` | `type-atlassian-metric` | `type-owner-evidence` |
| An interface | `space-live-cloudscape-table` | `type-linear-app` | `govuk-table` |
| A type specification | `geist-typography` | `carbon-type-sets` | `atlassian-typography` |
| A cover in a feed | `type-cover-cloudflare` | `type-cover-github` | `type-cover-vercel-kernel` |
| A deck | `type-deck-ordinary` | `type-deck-evans` | `type-deck-figma` for its proof, `type-deck-appleton` for its composition |

## Direction

Colour: route B, Paper and hairline (the user decided on 2026-12-20, ADR 0007). Idea: ruled in
blue, written in ink, marked once. The reading surface sits one step under Paper White; Flux
Blue draws only structure (section rules, chart grids and axes, the cover's frame, the lines at
rest of ADR 0061, those of tables, lists and the bar, ADR 0148, and the scale of a progress bar);
every word is set in inks derived from Void Black, a link too, underlined (ADR 0036); Signal Violet is one node with an ink ring and a paper gap, at the joint where a
rule meets what matters. Selection is a bar of ink (ADR 0142), focus an ink ring; Delete is filled only
when pressed or in its confirmation; covers sit on Void Black. Palette, pairs and pages: the report's `source/B/`. Criterion
5 of the brief reads "defined", not "used": no role is defined for one context only, and one may
be missing with its element (the user decided on 2026-12-20).

Type: route C, "No claim is bigger than its proof" (the user decided on 2026-12-23, ADR 0032):
`.ai-docs/topics/design/type.md`.

Icons: route A, "Stop, danger, notice: you know them from the road" (the user decided on
2026-12-23, ADR 0045). Only the error is solid. Its facts are in `.ai-docs/topics/icons.md`.
Space: route A, "A gap is a line left blank" (the user decided, ADR 0082); it replaces that of the
type's route: `.ai-docs/topics/design/space.md`. Composition: route B, "The label never comes off"
(the user decided on 2026-12-23, ADR 0063): `.ai-docs/topics/design/composition.md`. Data: route A,
runs as level lines, what holds as a step (ADRs 0104, 0106): `.ai-docs/topics/design/data.md`.

The renders of a route that hold the owner's artwork, as covers and stylescapes, stay
outside the repository, in `~/.local/share/armorer/routes/` (the user decided), in the
folder named as the report; so do those with icons not yet licensed, a system's in `systems/`.

## System

- Language: Go, for the resolver, the generator and their tests (the user decided, ADR 0020); the
  renders and the Figma sync, later, read what it generates.
- Format: the DTCG Format, Color and Resolver modules 2025.10, Final Community Group Report of 28
  October 2025, for the token files, authored and generated. They hold OKLCH and no `hex` (the
  user decided, ADR 0008, superseded by ADR 0024 on the source).
- Outputs: two (the user decided, ADR 0038): the CSS of the roles, whose theme `color-scheme`
  chooses (`.ai-docs/code/internal/css.md`), and the JSON of the views, a list of every
  choice but `motion`, each with its `input`, its colours and its styles of the text
  (`.ai-docs/code/internal/views.md`; ADRs 0053, 0117, 0120 and 0135).
- Engine (the user decided, ADR 0024): decisions are authored by hand in DTCG (the five anchors,
  the role pins per theme, context and medium, the resolver document, the contrast rules, the
  constraints), with the parameters of each rule in a file of their own; what a signed rule derives
  is generated, the neutral steps the roles reference and the ten whole families of colour (ADR
  0130), each into a committed DTCG file kept in line by a check. Its stages do not mix: decisions,
  generation, resolution, validation, export. Roles stay authored: order, distinct states and every
  pair on every ground are checks that fail, never corrections. Provenance is a generated file of
  each token's kind, source, rule and measured properties; no hand-written description carries a
  measure. Generation from seeds and roles from targets are deferred, each with its trigger.
- Grammar of names: `color.<category>.<role>[.<variant>][.<state>]`, with the categories surface,
  text, border, mark, focus, action, state and data. A variant may be the ordinal of a set; each
  state is its own token; a role that exists in one state only is written with that state (none
  does since ADR 0169); the rest value of a role with states is `$root`. Primitives are `primitive.brand.<Figma
  label>`, `primitive.neutral.<L × 100>` and `primitive.chromatic.<H rounded>.<L × 100>`. A name
  never holds a hue word, a size in pixels or a product (the user decided, ADR 0009, ADR 0013).
  The measures of a canvas are `layout.<part>`, with a side when it has two, and `mark.<part>`
  (the user decided, ADR 0065), those of a result `data.<part>.<measure>` (ADR 0105); none names a
  medium. A motion is `motion.<event>`, and the parts of its lines `motion.line.<part>`, with a number
  from the nearest (the user decided, ADR 0059); its names hold no context and no choice.
- The source: the DTCG decisions, `contrast.json` and the constraints, each with its schema where
  it is ours, and the files of the two rules, by hand; the neutral and the chromatic steps, the CSS,
  the resolved views, the matrix of pairs and the provenance are generated from them, read by a
  resolver that follows the DTCG Resolver, takes the types that `.ai-docs/code/internal/dtcg.md`
  lists, and refuses by name the rest (`$extends`, a `$ref` value). A Brand or theme section may sit
  in a page, nothing inside a Brand section (ADR 0018); each, and the page, draws its ink and ground.
- Fonts: whole families, in `fonts/`, from the tag of each project: Barlow 1.408, whose figures
  line up as those of 1.422 do not, Inter 4.1, Literata 3.103 and JetBrains Mono 2.304 (the user
  decided, ADR 0033). A test refuses every other font in the repository. Only a family whose
  licence allows a public repository enters it, the SIL Open Font License 1.1 or an equivalent
  one, read at its origin; no file of DIN Next W1G or Tiempos ever does. A font goes in an
  increment of its own, and its origin, its SHA-256 and `reuse lint` are checked on the user's
  machine before the push that publishes it (the user decided, ADR 0028):
  `.ai-docs/code/fonts.md`, "The door".
- Version: none released yet, and no consumer: each change has its line in `CHANGELOG.md`, under
  "Unreleased". 0.x until the first persistent consumer: code, or Figma once its variables are
  used in persistent production designs or published libraries. From 1.0.0 a rename, a removal or
  a change of meaning of what "What a version promises" of `README.md` holds is a major version, through an
  alias marked `$deprecated` for one more (the user decided, ADRs 0011 and 0170). The sync to Figma keeps
  each variable's identity across updates and renames (the user decided, ADR 0011, ADR 0012). A changed value of a type token is then a minor version, a
  changed colour a patch (the user decided, ADR 0099).
- Contribution: a need names its view, the missing role and why the existing roles fail.
  `/sistema-progetta` judges it and the owner signs; `/progetta` and `/implementa` build it;
  `/consegna` ships it with its changelog. A need never becomes a local value.
- The token files are in `tokens/` (`.ai-docs/code/tokens.md`), read and resolved by the Go module
  (ADR 0023, `.ai-docs/code/internal/dtcg.md`): the colours, the space, the measures of a canvas and
  of a result, the motion of a change, the pairs and what each must have, `contrast.json`, and the
  gaps between roles, `constraints.json`. Not there yet: the provenance.

## Existing material

The Figma file *Personal Brand → Main* defines the brand. Every session reads it first
through the Figma MCP, and stops when the MCP or the file is not available. Its link and
its artwork stay out of the repository, which is public (the user decided, ADR 0004).

Page IDs below refer to Main. The five cards of Color Specification matched
`.ai-docs/topics/colour.md` on 2026-12-19; their heading still reads "Resonance Magenta".

Expression Dials, in Visual Alignment `596:3077`: Light–Dark for Product is TBD, and
Monochrome–Chromatic for Brand is 3 (the landscape of 2026-12-19 had them wrong). "The
colour scale measures the variety of hues": Evidence at 2 asks for few hues, not for grey.

The selected art direction (`707:37`, `707:68`, `707:79`), which the landscape left out: one hue
across a field of lines on Void Black, Signal Violet kept for the crests, and glow and gradients
kept to artwork, all else flat (the rule: `docs/colour.md`). In the two wallpaper renders of
`707:37`, reduced to 512 × 288 on 2026-12-19, every pixel with C above 0.03 lies at H 296–304,
1.4–2.7% of pixels exceed L 0.5, and the brightest reach L 0.70 and C 0.175, close to Signal Violet.

| Page | What to read |
| --- | --- |
| Design `555:652` | The supplied entry point returned no child nodes. |
| Brand Foundations `580:3077` | Strategic Foundations `596:198` names the audiences and applications. Visual Alignment `596:3077` separates Brand, Evidence and Product. Product appearance awaits tests. |
| Visual Exploration `596:4455` | `707:37` records Controlled Performance as selected. Cross-check the monogram in `707:68` and the application rules in `707:79` on Brand Foundations. The page holds three explorations, each titled: Technical Authority ("Precise, rigorous, credible, calm") and Intelligent Exploration ("Curious, inventive, independent, approachable"), not selected, and Controlled Performance, selected (`597:4500`). Under Controlled Performance, "Source references" (`707:62`) groups 8 reference images: composition `617:1318`, colour composition `617:1327`, performance evidence `618:1344`, typography `606:59` (no source, ADR 0029), editorial `616:1283`, material `618:1352`, texture `617:1308`, motion behaviour `618:1356`. They are its visual exploration: every route reads all of them, as references of level and intent, never as forms to copy (the user decided on 2026-12-19). For the type, Controlled Performance leans to Intelligent Exploration, and the monogram artwork, `704:10` and `707:37`, is respected (the user decided on 2026-12-23). |
| Color Specification `0:1` | `579:1150` holds the five cards, each with its meaning, uses and refusals. The Brand Book frame `660:1436` beside them is old and is not a source (the user decided on 2026-12-19). Values and the heading mismatch are in `.ai-docs/topics/colour.md`. |
| Typography `516:255` | No source, a template: never open it (the user decided, ADR 0029). |
| UI Kit `516:499` | Its type specimens are no source either and are not opened (ADR 0029). Color Card `577:1009` documents a specimen. Page metadata showed no product controls. |

The file returned no local variables. Its local styles and libraries remain unverified.

## Open points

- Establish how the direction transfers from artwork to information and controls. No new mark is requested.
- Distinguish who builds with Armorer from who uses each product, when that work begins.
- Choose how the generated Figma Variables reach the file, and what catches drift (ADR 0008).
- Before 1.0.0, what the resolved views make one-way: the yes of the user on `input`, `tokens` and
  the theme of a sheet and of a file, and the choices and types that must enter first (ADR 0117,
  "Consequences").
- Before 1.0.0, what the JSON of the views leaves out by name enters it with its form, or the user
  accepts that it comes with a major version, since its schema is closed: the measures and the
  lines, the times of the motion, and with them the choice `motion` in `input` (ADRs 0117 and 0120;
  decided by the manager session on the user's delegation, and the user confirms it before 1.0.0).
  The styles have entered, and the user confirmed their form (ADRs 0135 and 0170).
- **For the user, before 1.0.0** (ADR 0170, "Consequences"): the exception of ADR 0135 to ADR 0011, and three
  sentences for "What a version promises".
- In dark, native controls stay under the target until the components (ADR 0038): the edge of
  an empty field, a box, a radio button and a track at Lc 36 (34 in light), a disabled button
  at 20. The components also give `.filled` a form in forced colours.
- Full ARC Gold waited for the tokens of the type (the user decided on 2026-12-20), which are built.
  A test measures each style at its own size and weight: one pair misses, the label of a destructive
  fill on a dark sheet (ADR 0126), and text over 36 px goes over the most of Lc 90 while it is
  selected (ADR 0124) and on white paper (`.ai-docs/topics/design/type.md`, "Open points").
  Findings 5 and 9 of `.ai-docs/reports/reviews/2026-12-23-design-contrast.md` name other uses that
  fall short. The user judges the whole before 1.0.0.
