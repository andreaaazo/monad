<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The craft

The standards the design skills hold their work to (ADR 0003). A value marked [E] is a
heuristic of the craft: a starting point to calibrate by eye at the size of use, never a
constant, and not verified on a source. Every other fact names its source.

## Renders

- A render is an image made from the source by a command, never drawn by hand after the
  fact (principle 19): the renders of "Commands" of `CLAUDE.md` and `AGENTS.md` for what
  is built, or, where they read "none", images the user captures from the running build,
  each named by what it shows, its size of use and scale factor, and marked captured by
  hand; for a design before code, vectors or a page drawn in a scratch copy, outside the
  working tree, and turned into images by a tool of the machine, which the report names.
  That source is kept beside the renders, by "Reports" of `.ai-docs/README.md`, and a
  round that answers a crit starts from it.
- What the project supports (its platforms, themes and modes, densities, scale factors,
  window classes, locales and gamut) is one list, "What is supported" of
  `.ai-docs/topics/design.md`: the renders, the tests and the audits read it.
- The renders of what is built are the same on each run of the same commit: the typefaces
  come from the repo, never from the machine; no clock, network or random value reaches
  them; motion is held at a named time. The reference images are made where the tests
  compare them, and a tolerance of that comparison is a number the project sets, with its
  reason.
- Each render is looked at with `Read`, at its size of use; a large one is also looked at
  reduced, at the size it will be seen. A design for several scale factors is rendered
  at each.
- A model shrinks an image past its limits before it sees it, and the finest pixels are
  lost: by the vision page of the Claude documentation (read on 2026-12-19), a long edge
  of 1,568 px and 1,568 visual tokens on the standard tier, 2,576 px and 4,784 tokens on
  the high-resolution tier of Claude 4.7 and later models; and in a request of more than
  20 images, a side past 3,000 px is refused. A render judged at its pixels is cut at 1:1
  into tiles of at most 1,092 × 1,092 px, which that page shows not resized on either
  tier; the reduced view of the whole is a separate image, named as such.
- Every claim of a report points at the render that shows it, by file and place. A
  report keeps its renders in a folder beside it, by "Reports" of `.ai-docs/README.md`.
- Compare side by side, on the same content and at the same size: a choice is made
  looking at the comparison, never at one image remembered against another.
- Render the worst case too: the longest text and the shortest, the longest language, the
  most data, each theme and density, and the smallest window with the largest text, the two
  together, once with a layer open.

## Colour

- Colour is designed in OKLCH (the user decided): a lightness `L`, a chroma `C` and a hue
  `H` in a space made so that equal steps look equal. Oklab and Oklch are defined in CSS
  Color Module Level 4, a W3C Candidate Recommendation Draft, and the Design Tokens Color
  Module 2025.10 (Final Community Group Report, 28 October 2025) writes a colour token in
  `"colorSpace": "oklch"`, with `L` from 0 to 1, `C` from 0, `H` from 0 to 360, an alpha,
  and an optional `hex` fallback (both read on 2026-12-19).
- A ramp steps `L` by even amounts for the roles it serves; `C` tapers toward its light
  and dark ends, where the gamut narrows; `H` may drift along the ramp where the eye sees
  a fixed hue shift, and the drift is written.
- The gamut is chosen: sRGB, or Display P3 where the platforms show it. A token outside
  sRGB carries its sRGB fallback, mapped by a method the system names, and both are
  rendered.
- Neutrals carry a trace of the brand hue, so that greys and colours belong together.
- Colour has roles: surface, content, border, accent, each state (information, success,
  warning, danger), focus, selection. A role is a token; a hue is not a role.
- The accent is rare, so that it still points at something.
- A dark theme is designed, never inverted: surfaces rise in lightness with their
  elevation, chroma drops, and each pair is proven again.
- Colour never carries a meaning alone (principle 21): a state also has a shape, an icon
  or a word. The state colours are checked under simulations of the common deficiencies of
  colour vision.
- Where a platform has a mode of high contrast or of forced colours, the system honours
  it as a mode of its own: colours from the platform, borders and focus still visible, no
  meaning carried by a background or a shadow alone.

## Contrast

- Contrast is computed by APCA (the user decided), at the version and the level the
  project pins in `.ai-docs/topics/design.md`, never judged by eye.
- What APCA is, by its origin (`Myndex/apca-w3`, read on 2026-12-19): a method that
  predicts the perceived contrast of text and of non-text content on a display; base
  algorithm 0.0.98G-4g; the library `apca-w3` 0.1.9, in beta. It returns a signed value,
  `Lc`, from about −108 to 106: the sign is the polarity, dark on light or light on dark,
  and the two are not equal.
- Its readability criterion, ARC (`readtech.org/ARC`, a Public Beta Draft of 12 March
  2023, read on 2026-12-19, pinned by its date), sets three levels. Bronze, the minimum,
  covers the primary content text, with a Simple Mode and no lookup by size and weight,
  and leaves out logos and incidental text. Silver covers all text: the contrast needed
  depends on the size and weight of the text, looked up per weight, and logos need Lc 15
  less. Gold is the highest.
- Its licence (its `LICENSE.md`, read on 2026-12-19): `apca-w3` is licensed to the W3C
  for web content only, and its prohibited uses include any use not specific to web
  content on self-illuminated displays; its code may not be changed except to port it to
  a language; each release of a product that incorporates it must use its most recent
  version; a commercial integration gives Myndex Research free access on request, to
  audit it; the right to use a file is revoked when it is removed from its repository;
  and its name may describe only a compliant implementation.
- A project that is not web content has that licence checked for its use by the user
  before it ships APCA. Where it does not cover the use, the user chooses, by an ADR,
  between a written licence from its author and another method of contrast (principle
  21). Where it does, the project pins the version (principle 6) and moves the pin to
  each new release of `apca-w3` before a release of its own.
- Armorer uses no library: it writes the formula in Go from its published document, and
  claims no compliance. The user chose to publish it, and accepted the risk (ADR 0034):
  whether the terms above, or the notice of that document, reach a formula written again
  is a legal question that nothing here settles. Nobody opens the code, the tests or the
  data of `apca-w3` or `SAPC-APCA`.
- WCAG 3 is a Working Draft (10 September 2026; the Editor's Draft of 9 December 2026;
  both read on 2026-12-19). Its requirements are core or supplemental, each with a
  status such as Developing. Nine of its values read "@@ ... to be determined" in the
  Working Draft: the measure of text contrast ("@@[contrast measure to be determined]"),
  the contrast of the pointer ("@@[non-text-contrast]"), and the minimum and enhanced
  values of text style and of the spacing of blocks of text among them. Its model of
  conformance is still open: tiers, or scores with Bronze, Silver and Gold, by its
  editor's note.
- APCA fills the place of the contrast measure by the choice of the user, not by the
  standard. Each other open value is set by the user, with its source, in
  `.ai-docs/topics/design.md`, and read again at each new draft; a report states each
  requirement met or missed, never a level of conformance to WCAG 3.
- Each pair is measured as it is shown: transparent colours composited on their real
  background, the worst part of a gradient or an image, each theme. A value is never
  rounded toward its threshold.

## Type

- A typeface is chosen for the idea and for reading, from the faces the project may
  license for each use (embedded in an application, on the web, in print, in a mark); the
  licence of each is recorded. The default of the machine is never a choice.
- Roles before sizes: display, title, body, label, caption, data, code. Each role has
  its size, weight, line height and tracking, as tokens.
- The scale comes from the content: the size of the body first, the other steps by a
  ratio chosen for the range the product needs [E].
- Large sizes are tracked tighter and small sizes looser; line height shrinks as size
  grows [E]. Optical sizes or a variable axis are used where the face offers them.
- Body text has a measure of comfortable length, about 45 to 75 characters [E].
- Data uses tabular figures; numbers align on their decimal point.
- Every language the product ships is covered by the face, its marks and its punctuation,
  and set by its own rules.
- Type is rendered on each platform it ships to, at its smallest size, where hinting and
  pixel grids change it.

## Space and layout

- The spacing scale comes from the type, such as steps of the body line height, never a
  default multiple taken for granted [E].
- Proximity carries structure: close within a group, apart between groups, so that groups
  read without lines or boxes.
- A layout hangs on few strong axes; an element almost aligned is aligned or moved
  clearly apart.
- Density is a mode of the system, with its own values, not a smaller copy.
- A layout is designed for each window class the product supports, recomposed, never
  only shrunk.
- A language written right to left mirrors the layout: its order, its alignment and the
  icons that point a direction; never its numbers, a mark, or the controls of time in
  media [E].

## Shape and elevation

- Radii form a scale tied to size; a nested corner is the outer radius minus the padding
  between them [E].
- Elevation is shown by the surface and its border first, by shadow only where the theme
  allows it; in a dark theme a higher surface is lighter.
- What covers leaves no figure or word cut into another meaning: it covers a thing whole,
  or the page under it recedes.

## Icons

- Icons form a family: one grid, keylines, one stroke, one corner, one perspective, drawn
  together, never collected.
- Each size has its drawing where detail would blur; at small sizes the strokes sit on
  the pixel grid.
- An icon that carries a meaning has its accessible name; an icon alone is used only where
  its meaning is certain.

## Images

- Photographs and illustrations follow one direction, written from the idea: what they
  show and what they never show, their light, their crop and their colour, and for an
  illustration its line, its shapes and its hand. A set is made or chosen together, never
  collected.
- An image is composed for each window class, its subject kept, never only scaled, and
  exported at each scale factor.
- An image that carries a meaning has its text alternative, and one that carries none is
  marked decorative; words that must be read are text, never part of an image
  (principle 21).
- Each image has its origin and its licence for that use, recorded
  (`.ai-docs/sources.md`).

## Data

- Categorical colours differ in lightness as well as in hue, and stay apart under each
  simulated deficiency of colour vision; they are few, and past them a label or a shape
  carries the category [E].
- A sequential scale steps `L` in one direction; a diverging one meets at a neutral
  middle, its two arms in equal steps.
- Data is labelled directly where it can be, the legend second, and colour is never its
  only key (principle 21); each chart has its data as text or a table too.
- Every mark on a scale is a measure, or the figure says beside it that it is not; the
  key is true at every point of the drawing.
- A table that goes on over a second sheet repeats its head there: each printed sheet is
  read alone.
- A mark that joins or compares two values measures the two numbers the text names, and
  no others.
- A claim over a drawing is true in the unit the drawing shows: where series that start from
  different levels are compared, a share in per cent stands beside the change in that unit,
  never in its place.
- A claim on a series over time is computed from all its values, by a statistic the page
  names, never from its two ends.
- A number written on a mark is the value of that mark: a median, a mean or a sum that no
  mark holds has a mark or a place of its own.
- A piece that travels alone, as a slide, a cover or an image, names what was measured,
  what it compares and the condition that makes the result true.

## Motion

- Motion has a purpose: feedback, orientation, continuity between states, or character
  where the brand asks for it. A motion with none of them is removed.
- Duration grows with distance and size, and shrinks with how often the motion is met;
  entering eases out, leaving for good eases in, what stays near slows at its end, and
  small feedback is the fastest [E]. Durations and easings are tokens.
- Motion never blocks input, never loops without a reason, and has its reduced variant
  where the platform asks for less motion.
- Nothing flashes.

## Optical corrections

- What looks equal is not what measures equal, so geometry is corrected by eye at the
  size of use, and each correction is written as a deviation from the construction [E]:
  - round and pointed shapes overshoot the lines that flat ones sit on;
  - a shape is centred on its visual mass, not on its box;
  - horizontal strokes are thinner than vertical ones of the same apparent weight;
  - the space between shapes is judged by its area, not by its narrowest gap;
  - light on dark looks heavier than dark on light, so the negative is a little thinner.
- Curves have their nodes at the extremes and continuous tangents; a corner where a line
  meets a curve is a defect unless it is meant.

## Finishing

Before any presentation:

- Type: the punctuation of the language (its quotation marks, apostrophes and dashes), no
  line of one word at the end of a paragraph, numbers bound to their units, display sizes
  kerned by eye.
- Geometry: coordinates on the declared grid, radii and strokes from their scales, no
  near alignment.
- Colour: every value from a token, no extra colour that is almost one of them, every pair
  measured.
- Content: real, final and checked; no placeholder text, no name or number invented.
- Files: named by what they show, exported from their source, each opened after export.

## Honesty about the level

- Work that is correct but ordinary is called so, with the visible reason and what would
  raise it: a more specific idea, a different face, better images, another round
  (principle 20). Ordinary work presented as excellent is the most costly fault of a
  studio.

## Open points

- None.
