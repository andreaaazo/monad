<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design

Armorer starts with the work in Personal Brand → Main. ADR 0003 covers the
method. The brief of the colour language was signed on 2026-12-19 (ADR 0005, ADR
0006), the route on 2026-12-20 (ADR 0007), and the colour foundations the same day,
revised after two crits (ADR 0018). Add signed sections from `.ai-docs/templates/design.md` as the user
decides them.

## Inputs to the brief

On 2026-12-19 the owner confirmed the following scope in the strategy session.
These answers established the request of the brief signed the same day.

- Monad is the shared identity. Armorer is the name of the system across
  Monad's visual products, including the brand, documentation, website and
  software (the user decided).
- Define the shared foundations across Monad before applying them to any
  product (the user decided). The current colour research and strategy are
  independent of any platform, toolkit or product workflow.
- The monados shell is a future application of Armorer. Exclude it from
  the current research question, reference selection, requirements, examples
  and evaluation criteria (the user decided). The benchmark in `README.md`
  is also a possible later application.
- Retain the Monad mark, Controlled Performance, the five original colours in
  `.ai-docs/topics/colour.md` and the four families in `README.md` (the user
  decided). DIN Next W1G, Inter, Tiempos Text and JetBrains Mono are fixed.
  Their roles, sizes, weights, spacing and hierarchy remain open. No mapping
  from the original colours to functional roles is set.
- The owner alone approves the work and set no fixed deadline. Keep external
  reference images and origins in `~/.local/share/armorer/references/` (the
  user decided).
- Use desk research only for the current colour strategy (the user decided).
  Defer interviews and other participant studies unless the owner requests
  them later. Label assumptions about users separately from observed evidence.
- The owner deferred product trials and implementation choices.

## What is supported

From the mandatories of the colour-language brief (ADR 0005, ADR 0006).

| What | Values |
| --- | --- |
| Platforms the project ships to, each at its pinned version | none pinned: the colour language is platform-agnostic; crit renders are pages in Chromium 159 |
| Themes and modes | contexts Brand, Evidence, Product; Brand dark; Evidence and Product in light and dark: the reader's explicit choice, remembered, then the preference of the system, then light, a technical fallback only (the user decided, ADR 0025); Evidence designed light first; Product's first appearance to be tested; no high-contrast mode (the user decided). In the tokens: the modifier `theme`, light or dark, and the modifier `context`, evidence, product or brand, evidence by default (ADR 0025), of the DTCG Resolver; Brand is dark on Void Black in both themes (ADR 0010); the platform's forced colours are honoured, and a Brand or theme section may sit inside a page (ADR 0018) |
| Densities | not set by the colour language |
| Scale factors | renders at 1 |
| Window classes | not set by the colour language |
| Locales, and the longest among them | English |
| Gamut | sRGB; Display P3 later (the user decided); a token outside sRGB is refused, never clipped (ADR 0010) |

## Engagement

| Gate | Asked by | Signed on | ADR | Report |
| --- | --- | --- | --- | --- |
| The brief | `/strategia-definisci` | 2026-12-19 | 0005, 0006 | `.ai-docs/reports/briefs/2026-12-19-colour-language.md` |
| The route | `/direzione-esplora` | 2026-12-20 | 0007 | `.ai-docs/reports/directions/2026-12-20-colour-language.md` |
| The identity | `/brand-disegna` | not in the brief | | |
| The name | `/copy-scrive` | not in the brief | | |
| The foundations of the system | `/sistema-progetta` | 2026-12-20, colour, third round; its fixes 2026-12-21 | 0008, 0009, 0011, 0012, 0013, 0018, 0019 | `.ai-docs/reports/systems/2026-12-21-colour-foundations.md` |
| Each component, until it is built | `/sistema-progetta` | not in the brief | | |
| The structure of each experience, until it is built | `/ux-progetta` | not in the brief | | |
| The latest release | `/consegna` | not in the brief | | |

## Platform of the brand

Taken from Figma, Strategic Foundations `596:198` (ADR 0004, ADR 0005). Purpose: "I
build because I enjoy turning difficult ideas into working systems that people
genuinely use." Personality: ambitious, not status-seeking; precise, not inflexible;
curious, not trend-driven; serious, not closed; confident, not boastful. Voice: the
five principles of the file, "Precision Before Spectacle" to "Evidence Over
Decoration". Proposition of the colour language: a technical reader finds what
matters first, and trusts it, because Monad's colour never points anywhere else. Idea:
hold the field, light the crest.

## Architecture of the brand

One brand over all: Monad. Products and modules share the whole colour language and
vary their content and name, never a hue; the language varies only by context and
appearance; token names say the role (ADR 0005).

## Principles of the product

- One meaning for the violet over violet for every emphasis.
- A mark over a fill or a text in violet.
- The signal above the states over states as loud as the signal (the user decided).
- One set of roles dosed by context over a palette per context.
- A field with a trace of the hue over neutral grey.

## Accessibility target

WCAG 3 Editor's Draft of 9 December 2026; contrast by APCA, `apca-w3` 0.1.9; ARC Gold,
Public Beta Draft of 12 March 2023, with the two colour exchange rules; focus
indicators and graphical objects at Lc 45 against each adjacent colour (the user
decided, ADR 0006). The user stated on 2026-12-19 that the licence of `apca-w3` covers
the uses beyond the web, and keeps APCA in any case.

## Level references

In `~/.local/share/armorer/references/` (the user decided), seen on 2026-12-19; the
jumps between levels are in the brief.

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| A colour specification | `tailwind-colors` | `geist-colors` | `atlassian-color-roles` |
| Colour in evidence | `owid-life-expectancy` | `datawrapper-colors` | `distill-momentum` |
| Colour in a brand composition | `catppuccin-home` | `linear-home` | missing |
| Colour in controls | `bootstrap-buttons-variants` | `github-primer` | `atlassian-color-states` |

## Direction

Route B, Paper and hairline (the user decided on 2026-12-20, ADR 0007). Idea: ruled
in blue, written in ink, marked once. The reading surface sits one step under Paper
White; Flux Blue draws only structure (section rules, chart grids and axes, the cover's
frame); every word is set in inks derived from Void Black; Signal Violet is one node
with an ink ring and a paper gap, at the joint where a rule meets what matters.
Selection is the node, focus an ink ring; Delete is filled only when pressed; covers sit
on Void Black. Its palette, pairs and pages are in the report's `source/B/`; its covers
and stylescape, which hold the owner's artwork, stay outside the repository in
`~/.local/share/armorer/routes/2026-12-20-colour-language/` (the user decided).

Criterion 5 of the brief reads "defined", not "used": no role is defined for one
context only, and a role may be missing where its element is missing (the user decided
on 2026-12-20).

## System

- Language: the resolver, the generator and their tests are written in Go (the user
  decided, ADR 0020); the renders and the Figma sync, later, read what the Go code
  generates.
- Format: the DTCG Format, Color and Resolver modules 2025.10, Final Community Group
  Report of 28 October 2025, for what is authored and what is generated. They hold OKLCH
  and no `hex` (the user decided, ADR 0008, superseded by ADR 0024 on the source).
- Engine (the user decided, ADR 0024): decisions are authored by hand in DTCG (the five
  anchors, the chromatic steps, the role pins per theme and context, the resolver
  document, the contrast rules, the constraints), with the neutral rule's parameters in
  a file of their own; what a signed rule derives is generated, the neutral primitives
  for the steps the roles reference, into a committed DTCG file kept in line by a check.
  Its stages do not mix: decisions, generation, resolution, validation, export. Roles
  stay authored: order, distinct states and every pair on every ground are checks that
  fail, never corrections. Provenance is a generated file of each token's kind, source,
  rule and measured properties; no hand-written description carries a measure.
  Generation from seeds, roles from targets and chromatic steps from a rule are
  deferred, each with its trigger, with no abstraction for them.
- Grammar of names: `color.<category>.<role>[.<variant>][.<state>]`, with the categories
  surface, text, border, mark, focus, action, state and data. A variant may be the
  ordinal of a set; each state is its own token; a role that exists in one state only is
  written with that state; the rest value of a role with states sits in `$root`.
  Primitives are `primitive.brand.<Figma label>`, `primitive.neutral.<L × 100>` and
  `primitive.chromatic.<H rounded>.<L × 100>`. A name never holds a hue word, a size in
  pixels or a product (the user decided, ADR 0009, ADR 0013).
- The source: the DTCG decisions, `contrast.json` and the constraints, each with its
  schema where it is ours, and the neutral rule's file, written by hand; the neutral
  primitives, the CSS, the resolved views, the matrix of pairs and the provenance are
  generated from them, read by a resolver that follows the DTCG Resolver and refuses by name what it does not support
  (`$extends`, a `$ref` value). The CSS orders theme and context as two cascade layers.
  Nesting is supported for a Brand section or a theme section inside a page; nothing
  nests inside a Brand section (ADR 0018); such a section draws its own ink and ground.
- Fonts: all 53 installed files of the four families enter the repository, commercial
  ones and the Test Tiempos trial cuts included, each with its version and SHA-256; the
  licence texts of DIN Next W1G and Tiempos start as placeholders the owner replaces.
  They go alone, in an increment of their own, and their hashes and `reuse lint` are
  checked on the user's machine before the push that publishes them (the user decided,
  ADR 0019).
- Version: none built yet. 0.x until the first persistent consumer: code, or Figma once
  its variables are used in persistent production designs or published libraries. From
  1.0.0 a rename, a removal or a change of meaning is a major version, through an alias
  marked `$deprecated` for one major version. The sync to Figma keeps each variable's
  identity across updates and renames (the user decided, ADR 0011, ADR 0012).
- Consumers: none.
- Contribution: a need names its view, the missing role and why the existing roles
  fail. `/sistema-progetta` judges it and the owner signs; `/progetta` and `/implementa`
  build it; `/consegna` ships it with its changelog. A need never becomes a local value.
- The token files exist only in the report `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`, `source/tokens/`, until
  an increment of the engine brings them to `armorer/tokens/`, resolved by the Go module
  at `armorer/` (ADR 0023). The first increment, the resolver, is designed in
  `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`.

## Existing material

The Figma file *Personal Brand → Main* defines the brand. Every session reads it
first through the Figma MCP, and stops when the MCP or the file is not available.
Its link stays out of the repository, which is public (the user decided, ADR 0004).
No reference artwork is included here either.

On 2026-12-19 the Figma MCP returned nine pages, including three separators. Page
IDs below refer to Main. The five cards of Color Specification matched
`.ai-docs/topics/colour.md` that day; their heading still reads "Resonance Magenta".

The landscape of 2026-12-19 on the chromatic direction quoted the Expression Dials
from a transcription of 2026-12-12. Read in Visual Alignment `596:3077` the same
day, the file differs on two of them: Light–Dark for Product is TBD, not 2, and
Monochrome–Chromatic for Brand is 3, not 4. The file wins.

That frame also says "The colour scale measures the variety of hues". The
landscape read Monochrome–Chromatic as the amount of colour: Evidence at 2 asks
for few hues, not for grey. The landscape also left out the selected art direction
(`707:37`, `707:68`, `707:79`): one hue across a field of lines on Void Black,
Signal Violet kept for the crests, and glow and gradients kept to artwork while
the logo, text, icons, controls, status indicators and charts stay flat. In the
two wallpaper renders of `707:37`, reduced to 512 × 288 on 2026-12-19, every
pixel with C above 0.03 lies at H 296–304, 1.4–2.7% of pixels exceed L 0.5, and
the brightest reach L 0.70 and C 0.175, close to Signal Violet.

The landscape's brand inputs P2 and P3 came from `../assets/`, which is no longer
read (the user decided on 2026-12-19). The uses and refusals it quoted are confirmed
by the five cards of Color Specification; the book neutrals and the line "Colour
has one job" are not, and no later work rests on them.

| Page | What to read |
| --- | --- |
| Design `555:652` | The supplied entry point returned no child nodes. |
| Brand Foundations `580:3077` | Strategic Foundations `596:198` names the audiences and applications. Visual Alignment `596:3077` separates Brand, Evidence and Product. Product appearance awaits tests. |
| Visual Exploration `596:4455` | `707:37` records Controlled Performance as selected. Cross-check the monogram in `707:68` and the application rules in `707:79` on Brand Foundations. The page holds three explorations, each titled: Technical Authority ("Precise, rigorous, credible, calm") and Intelligent Exploration ("Curious, inventive, independent, approachable"), not selected, and Controlled Performance, selected (`597:4500`). Under Controlled Performance, "Source references" (`707:62`) groups 8 reference images: composition `617:1318`, colour composition `617:1327`, performance evidence `618:1344`, typography `606:59`, editorial `616:1283`, material `618:1352`, texture `617:1308`, motion behaviour `618:1356`. They are its visual exploration: every route reads all of them, as references of level and intent, never as forms to copy (the user decided on 2026-12-19). |
| Color Specification `0:1` | `579:1150` holds the five cards, each with its meaning, uses and refusals. The Brand Book frame `660:1436` beside them is old and is not a source (the user decided on 2026-12-19). Values and the heading mismatch are in `.ai-docs/topics/colour.md`. |
| Typography `516:255` | Specimen `516:508` groups headers, body, labels, serif and monospace. Analytics `547:7484` and type scale algorithm `547:7062` are supporting material. |
| UI Kit `516:499` | Typography Component `517:567`, Title `526:377` and Color Card `577:1009` document specimens. Page metadata showed no product controls. |

The local variable collection query returned an empty list. Further script
queries were blocked by MCP approval policy. Page metadata and frame screenshots
were available. Local styles and external libraries remain unverified.

## Open points

- Establish how the existing direction transfers from artwork to information
  and controls. No new mark is requested.
- Distinguish the people building with Armorer from the people using each
  product. Establish product-specific requirements when that work begins.
- ARC's minimum size of content text reads 18 px on its main page and 16 px on
  its test page; the stricter holds until a type brief settles it (ADR 0006).
- The excellent level reference of a brand composition is missing; find one
  before the first crit of a brand composition.
- Choose how the generated Figma Variables reach the file, and the check that catches
  drift (ADR 0008).
- For the design of the engine's increment 2, the neutral generator
  (`.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, "For the next increments"):
  - the steps come from the roles, and the two anchors of the rule from the primitives;
    both enter with the decisions, in increment 3. So the generated file, its task and
    its check enter there too, and the design of increment 2 says where its generator
    reads the anchors until then;
  - the generator reads the files written by hand alone, never its own output: the roles
    and contexts name exactly the 22 signed steps;
  - Go may fuse a product and a sum on some processors, with another last digit: an
    explicit `float64(…)`, or a proof that rounding hides it, keeps the file identical
    on every machine.
- No output resolves the tokens with an empty input, which gives light with evidence and
  loses the preference of the system: the increment of the CSS tests the order of ADR
  0025.
- Full ARC Gold waits for the fonts to be qualified and for the type brief (the user
  decided on 2026-12-20). Text pairs are measured at 18 px, the content minimum of ADR
  0006, until the type brief sets the sizes (ADR 0018).
