<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Type

A part of `.ai-docs/topics/design.md`: the language of the type, by its signed brief (ADRs
0029 to 0031) and its route (ADR 0032); the principle that names its styles (ADR 0093); and
its foundations, by their own brief (ADRs 0094 and 0095), a first round (ADRs 0096 to 0098)
and the fixes of its crit (ADRs 0099 to 0102), all signed by the user. The reports are in the
table "Engagement" of `design.md`. The tokens are designed and not built: none is in
`tokens/` yet.

## The language

- Proposition: in Monad's work the proof is as easy to read as the claim. Idea: nothing
  sinks, one thing rises (ADR 0030).
- Proposition of the foundations: say what a text is, never how large; only its proof can
  make it larger (ADR 0094).

## Principles

Of the language (ADR 0030):

- The proof at reading size over a page that looks clean.
- One thing rises over a level for everything: in a view (a window, an A4 page, a slide, a
  cover) at most one element takes the largest size; a result with its comparison is one.
- The face says who speaks over the face sets a mood: Barlow names; Inter explains, and
  holds measured values; Literata carries a quote, a thesis, an opening or a judgement
  (the user decided); JetBrains Mono carries code, commands and identifiers.
- Size and space over weight, capitals and boxes.
- One scale dosed by context over a scale per context.

Of the foundations (ADR 0094):

- Quiet until proven, a calm page over a page with something large: only a value measured
  or verified, with its unit, sample and method, may be a claim. On a slide that decides,
  the decision is one too (the user decided, ADR 0069).
- The rule over the picture: a claim is never taller than its proof, everywhere; it is
  exactly as tall only side by side, at the default size of text. On a phone the two are
  seen together in one view.
- One size for a role over a size for each taste: a role takes one step of the scale in
  each medium and context, set by the system, with no size variant.
- Words fixed before the size over words bent to it: the copy is written from its source
  first, and the setting changes no word of it.
- A check that refuses over a guide that explains: the pages are made by the owner, with
  Claude.

## The route

Route C, "No claim is bigger than its proof" (the user decided on 2026-12-23, ADR 0032). A
claim is as tall as the lines that prove it, stands beside them on one axis, and shares
their first and last line; two systems compared are two claims of one height. Names and
tasks take a fixed step. Unit, sample, conditions and limits are the lines of the claim. The
violet node closes a claim with a measured proof, or marks the choice, never after a name.
Its pages are in the report's `source/C/`; their space and shape were a sketch, which
`.ai-docs/topics/design/space.md` replaces.

- **Its size** is ((n − 1) × line + cap height of the text) / cap height of Barlow, for n =
  2, 3 or 4 lines, cut down to the whole pixel so that none is taller than its proof: 58, 98
  and 138 px over text of 18 on 28 (ADR 0096). It takes the least of that and of the lines
  really beside it. A value whose proof has one line is no claim: it stays in the text or in
  a table (the user decided, ADR 0101).
- **On a narrow window** a claim has one step, 58 px, above its proof: the equal height is
  lost and only "never taller" holds. A proof there is at most 28 rem wide. This answers the
  large result that at 390 px missed its room with Barlow 1.408.
- **Enlarged text:** a claim grows with it, up to the width of the page (the user decided,
  ADR 0096).
- **Tables and commands** are read whole on a narrow view, with no scroll to the side: a table
  of figures keeps its columns, and under 368 px each value stands beside its label; a table
  of words puts each cell under its label; a command wraps (the user decided, ADR 0098).
- **On a cover, a slide and an A4 page** the composition wins on the form of a result
  (`.ai-docs/topics/design/composition.md`): there the claim is the difference, and the two
  values stand on their levels. What a cover must hold is the same in both: the value
  measured and the one it is compared with, the sample, and the conditions said once, never a
  title that states a result (the user decided, ADR 0100).

## The roles

The styles keep the known names for common text and add two, claim and proof (the user
decided, ADR 0093). Eleven roles; size and line in px, from the signed tokens:

| Role | What it is | Face, weight | Wide | Narrow | Sheet | Slide | Cover |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `name` | the name that opens a page of Brand or a CV | Barlow 500 | 138/140 | 48/52 | 85/88 | 276/280 | 92/100 |
| `title` | a whole: a page, a task, a work | Barlow 500 | 30/36; 58/64 in Product and Brand | 30/36 | 27/32 | 60/72 | 92/100 |
| `heading` | a part, a group, a row | Barlow 500 | 24/28 | 24/28 | 21/24 | 48/56 | 56/64 |
| `claim` | a result, by the lines of its proof: `.2`, `.3`, `.4` | Barlow 500 | 58, 98, 138 | 58 | 52 | 117, 197, 277 | 158 |
| `voice` | the author in person, in one paragraph | Literata 400 | 24/36 | 24/36 | 21/32 | 48/72 | 56/70 |
| `proof`, `body` | what a claim rests on; running text | Inter 400 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `strong` | words to be found inside text | Inter 600 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `label` | a small thing: a control, a column, a state | Inter 500 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `data` | figures to compare, dates in a list; tabular | Inter 400 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `code` | commands, paths, identifiers; no ligatures | JetBrains Mono 400 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |

- All that is read has one size (the user signed, ADR 0096). 16 px in controls and 12 px for
  secondary text have no role, since no page needs them (the user decided); the floors of ADR
  0031 stay. A claim takes proportional figures, in a pair too.
- **Ink** (the user decided, ADR 0102): each style names its own. Up to 36 px as seen, a slide
  at 1280 px and a cover at 390, it is `color.text.primary`; above it, `color.text.display`.
  `label` also takes the secondary ink, a state or the inverse, `strong` a state.
- **Contrast:** 273 rows of role, medium, theme and ground were measured. 11 miss, all `label`
  at 16 px on a sheet: nine of a state, which there takes the ink of the text and then meets
  it (ADR 0048), and two of the inverse on a pressed control, which paper does not have. A4
  stays under the 18 px of ARC Gold, by the user's decision (ADR 0031).
- **The Font Weight Test** of ARC asks no offset for the four faces: none is smaller or lighter
  than Barlow Regular.
- No role draws Barlow under 21 px, or in a weight but 500.
- A title or a label may be tighter than 1.5 while no letters touch (ADR 0095).

## The tokens

Signed, in `source/tokens/` of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`.

- Names: `type.<role>`, and `type.claim.2`, `.3`, `.4` (the user decided, ADR 0097). Families
  and weights are primitives; no primitive holds a size, or it would be used with no role.
- The modifier `medium`, after `context`: `wide`, the default, from 75 rem, `narrow`, `sheet`,
  `slide` and `cover`. All are built (ADRs 0053 and 0122), and each medium is one file at most
  (ADR 0078): the names, the order and the paths are the same here, and these tokens go into the
  files that exist, beside the measures of a canvas.
- What the format lacks (ink, figures, trim, ligatures, balance) stands in `$extensions`, under
  `io.github.andreaaazo.armorer`. The last token replaces the whole one before, so each value
  for a medium holds the whole token.
- From 1.0.0 a changed value of a type token is a minor version, with its page before and after
  in the changelog (the user decided, ADR 0099).

## Level references

In the table of `.ai-docs/topics/design.md`, "Level references", with two more, for the
foundations:

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| A page of prose | `form-page-rust` | `form-page-tuftecss` | `form-page-butterick` |
| A page on a phone | `type-phone-cloudflare` | `type-phone-webdev` | `type-phone-butterick`, for its composition: nothing rises in it |

What 16 design systems publish on roles, scale, line height, tracking, weights and figures is
in `.ai-docs/reports/research/2026-12-23-landscape-type-foundations.md`.

## Open points

- **To build,** in five increments, by the report of 2026-12-24. The first, the reader, is built
  (`.ai-docs/code/internal/dtcg.md`). The second, the tokens, is designed
  (`.ai-docs/reports/designs/2026-12-24-type-tokens.md`), reviewed, and ships in three: `narrow`
  and the weights of the pairs, which are built, then the styles. After it the style sheet; the
  check of the pages; the resolved views.
- **The yes of the user is due before 1.0.0** on three one-way doors, answered so far by the
  manager session on the user's delegation: the names `type.*`, the five members of `$extensions`
  (`ink`, `figures`, `ligatures`, `trim`, `wrap`), and `narrow`. The user also confirms that
  `type.label` may take `color.text.disabled`, one ink more than their ADR 0102 lists (ADR 0124): its
  words then say the weight it is signed at, 500, as those of the other inks do.
  Before 1.0.0 the schema of those members also needs a version of its own.
- **The tokens can enter alone:** the second increment names `type.` among what both generated files
  leave out, and the third takes it out of the style sheet (ADR 0120). The exact lines:
  `.ai-docs/code/tokens.md`, "The lines of each work".
- **The third increment waits for the tokens of the space:** a claim changes in a narrow window,
  whose width is `window.wide` (tried: without it the style sheet stops). A style is several
  declarations, and its ink, trim, figures and wrap are in `$extensions`: it brings a form of its
  own to the writer.
- **The tokens change as they enter,** by what was decided after they were signed:
  - a claim stands 14 px from its proof, `space.within`, with the node at the end of the
    proof, and not 42 px (ADR 0083);
  - a proof keeps its lines whole: it loses its `trim` (ADR 0090);
  - the space between the words of a claim is its natural width: `wordSpacing` goes from −0.1
    em to none (the user decided on 2026-12-24);
  - a cover has one role more, `type.claim.unclear` (ADR 0076), in `medium/cover.tokens.json`. Its
    signed file names no `$schema`, which a test asks of each file;
  - on A4 a heading stands on the line of 25 px, not 24, as the space asks;
  - the words of the claims, of `type.label` and of `type.strong`, and the 36 px of the two inks of
    a text: the signed ones were false in some media. Before and after are in the design, Choice 7.
- **The text of an empty field, `color.text.placeholder`, has no style** (ADR 0124).
  `/sistema-progetta` decides which one it takes, and whether it prints: at 16 px on a sheet it
  misses its Lc, 69.8 for 70 in light and 59.7 for 70 in Brand. On a screen, at 18 px, it holds
  its Lc, and 4.5:1 of WCAG 2.2 too: 4.94 at the least, on the light page.
- **Text over 36 px goes over the most of Lc 90 while it is selected,** 95.0 in dark and 104.7 in
  light: accepted (ADR 0124).
- **The label of a destructive fill misses by 1.2 on a sheet in Brand,** 73.8 for 75 at 16 px, when a
  page, a web page too, is printed with a confirmation open: accepted by the manager session (ADR
  0126), and the user confirms it before 1.0.0, since ARC Gold is their target. `README.md` says it,
  in "On paper", when the styles enter: until then no token gives a label 16 px.
- The insight of the brief of the language is assumed: no hiring manager or technical lead was
  asked how they read. Its task test waits for the user, as every study with people.
- The insight of the brief of the foundations is assumed too: whoever makes a page would make a
  size out of words. It is tested on the first ten pages made with them.
- One miss is accepted by the user: at 320 px, with the reader's own spacing, "123 Mbit/s"
  breaks on two lines and stands 5 px over its proof.
- Not tried: Firefox, Safari, a screen reader, a printed sheet, a projector, and forced colours,
  which ask a computer with a contrast theme.
