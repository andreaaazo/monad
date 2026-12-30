<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Type

A part of `.ai-docs/topics/design.md`: the language of the type, by its signed brief (ADRs
0029 to 0031) and its route (ADR 0032); the principle that names its styles (ADR 0093); and
its foundations, by their own brief (ADRs 0094 and 0095), a first round (ADRs 0096 to 0098)
and the fixes of its crit (ADRs 0099 to 0102), all signed by the user. The reports are in the
table "Engagement" of `design.md`. The tokens are in `tokens/` (`.ai-docs/code/tokens.md`, "The
styles of the text"); the resolved views hold them, and the style sheet gives each a class. How to use
them is in `docs/type.md`; here are the reasons.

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
violet node closes a claim with a measured proof, never after a name; it no longer marks a choice
(ADR 0142).
Its pages are in the report's `source/C/`; their space and shape were a sketch, which
`.ai-docs/topics/design/space.md` replaces.

- **Its size** is ((n − 1) × line + cap height of the text) / cap height of Barlow, for n =
  2, 3 or 4 lines, cut down to the whole pixel so that none is taller than its proof: 58, 98
  and 138 px over text of 18 on 28 (ADR 0096). It takes the least of that and of the lines
  really beside it. A value whose proof has one line is no claim: it stays in the text or in
  a table (the user decided, ADR 0101).
- **Under 56 rem, `window.seam`,** a claim has one step, 58 px, above its proof: the equal height is
  lost and only "never taller" holds. A proof there is at most 28 rem wide. This answers the
  large result that at 390 px missed its room with Barlow 1.408. From 56 rem it stands beside its proof
  and is as tall, in a narrow window too, in the column that the proof leaves it (ADRs 0159 and 0160).
- **Enlarged text:** a claim grows with it, up to the width of the page (the user decided,
  ADR 0096).
- **Tables and commands** on a narrow view: a table of words puts each cell under its label, and a
  command wraps (the user decided, ADR 0098); a table of figures keeps its columns, and one to compare
  may be cut at the side, if the cut is seen and said (ADR 0147).
- **On a cover, a slide and an A4 page** the composition wins on the form of a result
  (`.ai-docs/topics/design/composition.md`): there the claim is the difference, and the two
  values stand on their levels. What a cover must hold is the same in both: the value
  measured and the one it is compared with, the sample, and the conditions said once, never a
  title that states a result (the user decided, ADR 0100).

## The roles

The styles keep the known names for common text and add two, claim and proof (the user
decided, ADR 0093). Eleven roles; size and line in px, from the tokens:

| Role | What it is | Face, weight | Wide | Narrow | Sheet | Slide | Cover |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `name` | the name that opens a page of Brand or a CV | Barlow 500 | 138/140 | 48/52 | 85/88 | 276/280 | 92/100 |
| `title` | a whole: a page, a task, a work | Barlow 500 | 30/36; 58/64 in Product and Brand | 30/36 | 27/32 | 60/72 | 92/100 |
| `heading` | a part, a group, a row | Barlow 500 | 24/28 | 24/28 | 21/25 | 48/56 | 56/64 |
| `claim` | a result, by the lines of its proof: `.2`, `.3`, `.4` | Barlow 500 | 58, 98, 138, from 56 rem | 58, under 56 rem | 52 | 117, 197, 277 | 158 |
| `voice` | the author in person, in one paragraph | Literata 400 | 24/36 | 24/36 | 21/32 | 48/72 | 56/70 |
| `proof`, `body` | what a claim rests on; running text | Inter 400 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `strong` | words to be found inside text; the name of what is chosen | Inter 600 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `label` | a small thing: a control, a column, a state | Inter 500 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `data` | figures to compare, dates in a list; tabular | Inter 400 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |
| `code` | commands, paths, identifiers; no ligatures | JetBrains Mono 400 | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |

- All that is read has one size (the user signed, ADR 0096). 16 px in controls and 12 px for
  secondary text have no role, since no page needs them (the user decided); the floors of ADR
  0031 stay. A claim takes proportional figures, in a pair too.
- **A name in a table or a list** is a `label`, and a `strong` once it is chosen (ADR 0142): on the
  approved pages of the rules of space 500 and 600, in a table that is only read too. Where it opens a
  text of its own it is a `heading`, as each run of "Choose the run to compare", signed by the user.
- **Ink** (the user decided, ADR 0102): each style names its own. Up to 36 px as seen, a slide
  at 1280 px and a cover at 390, it is `color.text.primary`; above it, `color.text.display`.
  `label` also takes the secondary ink, the disabled one, a state or the inverse, `strong` a state.
- **Contrast:** a test measures each style at its own size and weight, in every ink it may take, on
  each ground of that ink, in every view. One pair misses: `label` on
  `color.action.destructive.pressed`, on a dark sheet, 73.8 for 75 (ADR 0126). On white paper, which
  is no ground of a view, a text over 36 px has 93.4 for a most of 90 ("Open points"). A4 stays under
  the 18 px of ARC Gold, by the user's decision (ADR 0031).
- **The Font Weight Test** of ARC asks no offset for the four faces: none is smaller or lighter
  than Barlow Regular.
- No role draws Barlow under 21 px, or in a weight but 500.
- A title or a label may be tighter than 1.5 while no letters touch (ADR 0095).
- Why the marks of prose are curly (`docs/type.md`, "Set a text"): at 18 px the straight ones look typed,
  not set. The user signed it on 2026-12-24, row 18 of
  `.ai-docs/reports/systems/2026-12-24-type-foundations.md`. The page to copy is held to it
  (`.ai-docs/code/tokens/tests.md`, `texts_test.go`).

## The tokens

Signed, in `source/tokens/` of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`. What was
decided after changed them as they entered `tokens/`, whose values win:

- a proof keeps its lines whole: it has no `trim` (ADR 0090);
- the space between the words of a claim is its natural width: the −0.1 em of `wordSpacing` is gone
  (the user decided on 2026-12-24);
- a cover has one role more, `type.claim.unclear` (ADR 0076);
- on A4 a heading stands on the line of 25 px, for 24, as the text and the space do;
- the words of the claims, of `type.label` and of `type.strong`, and the 36 px of the two inks of a
  text: the signed ones were false in some media. Of the claims only `type.claim.2` may say what a
  slide decides, since such a decision stands beside two lines (the user decided, ADR 0069).

Their form:

- Names: `type.<role>`, and `type.claim.2`, `.3`, `.4` (the user decided, ADR 0097). Families
  and weights are primitives; no primitive holds a size, or it would be used with no role.
- The modifier `medium`, after `context`: `wide`, the default, from 75 rem, `narrow`, `sheet`,
  `slide` and `cover` (ADRs 0053 and 0122). Each medium is one file at most (ADR 0078), with the
  measures of a canvas and the styles together.
- What the format lacks (ink, figures, trim, ligatures, balance) stands in `$extensions`, under
  `io.github.andreaaazo.armorer`. The last token replaces the whole one before, so each value
  for a medium holds the whole token.
- **In the style sheet a page asks for a style with one class,** `.type-body`, which holds all of it; a
  style with the ink of the page takes that of the text around it (ADR 0133). How to use them is in
  `docs/web.md`, "Text", which names both links: with `armorer.css` alone a style is drawn
  in another font, with no error.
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

- **One review at the full level, `/revisiona`, once before 1.0.0, on all the names together:** the
  styles, the colours and the space (the manager session, on the user's delegation, 2026-12-29). So the
  code of the classes had its crit, and no review of its own. What it looks at first:
  - **the break of a paragraph.** The signed pages leave no word alone on a last line, by
    `text-wrap: pretty`, and no token says so: today a page copies a rule, and a rule that each page
    copies is forgotten. Its better home is a value `pretty` of the member `wrap`, in `type.body`,
    `type.proof` and `type.voice`. It touches two published schemas, `tokens/extensions.schema.json` and
    `tokens/armorer.views.schema.json`; `tokens/type.tokens.json` and the files of `tokens/medium/` that
    write those styles again; the forms of `internal/css`; and `docs/program.md`. It can move a line of a
    proof, and so the number of its claim. The crit:
    `.ai-docs/reports/crits/2026-12-29-type-classes.md`, finding 4.
- **To build,** by the report of 2026-12-24, in five increments. The reader and the tokens are built
  (`.ai-docs/code/internal/dtcg.md`, `.ai-docs/code/tokens.md`), and so are the resolved views
  (`.ai-docs/code/internal/views.md`). Of the style sheet the faces are built, `fonts/fonts.css`
  (`.ai-docs/code/fonts.md`), and the classes, with the claim that is measured on its proof
  (`.ai-docs/code/internal/css.md`), and the check of the pages, for those that Armorer gives to copy:
  the page of `docs/web.md` (`.ai-docs/code/tokens/tests.md`, `texts_test.go`; `.ai-docs/code/docs/web.md`,
  `web_test.go`), the slide, the cover and the sheet. **What a reader makes is checked by nothing,** and
  the pages of `docs/` say so: a check for them would be a command that opens a browser, which waits for
  the first component (ADR 0155; the manager session, on the user's delegation, 2026-12-30). Which rules
  it could read is in `.ai-docs/reports/reviews/2026-12-30-implementation-check-of-the-pages.md`.
- **The yes of the user is due before 1.0.0** on four one-way doors, answered so far by the manager
  session on the user's delegation: the names `type.*`, the five members of `$extensions` (`ink`,
  `figures`, `ligatures`, `trim`, `wrap`), `narrow`, and the thirteen classes `.type-*` of the style
  sheet (ADR 0133), with two choices that only the user can make: `name` or `opening`, and three
  classes for a claim or one: until they say otherwise, the ones they signed stay. With them go the
  address `fonts/fonts.css` and the names of its fonts, and not the names of the files (ADR 0133). The
  user also confirms that `type.label` may take `color.text.disabled`, one ink more than their ADR 0102
  lists (ADR 0124). Before 1.0.0 the schema of those members also needs a version of its own, and a
  renamed style needs its way back: today the reader refuses `$deprecated`, and an alias of a style
  stops the generator. The form of a style in the resolved views waits for the same yes: one flat
  object, its ink by name, each length with its unit, a `rem` of 16 px, enlarged as the system of the
  reader enlarges a text, its face by the name inside its file (ADR 0135). With it goes an exception to
  ADR 0011 that is only proposed, and the version of that file, which nothing says yet. Each holds
  1.0.0 back.
- **The names of the faces were not tried on macOS and Windows.** With fontconfig, Pango and Qt, on
  Linux, `Inter Variable`, `Barlow`, `Literata` and `JetBrains Mono` find their files. Pango skips a
  WOFF2 file, so there the three in that format were unpacked first.
- **A claim is measured on its proof in the box of `docs/web.md`, and in no other:** it takes the least
  of its step, of the letters of its proof and of its column, and shrinks before it is cut (ADR 0134).
  Outside `.value` it has its step beside any proof. In a browser without `text-fit` that step is a
  ceiling, 71 px in a column of 33 rem and 43 in one of 20: confirmed by the manager session on
  2026-12-30, on the user's delegation (ADR 0159). On the page to copy the tests refuse two claims
  compared with two classes, a claim with no box, one that shrank to its column, one beside more lines
  than its number, and a value wider than "+1,234 MiB/s". On the page of a reader nobody does.
- **A command breaks inside an option:** `--` ends a line and `boots 3` starts the next, today too. The
  break is only drawn, so what is copied stays whole (inferred). The component of a command keeps each
  option in one piece; what settles it is a browser test on a command longer than its line
  (`.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`, finding 9).
- **With the text at 200% the two claims of the page to copy are not one height:** from a window of 1792
  px, 56 rem there, the second proof takes two lines and the first three, so "15 s" is drawn smaller than
  "7.34 s", against "two claims of one height". It is older than the grid of the page (ADR 0160); at 20 and
  24 px it does not happen (measured to 3000 px, 2026-12-30). What closes it: words of the second proof that
  hold three lines at 200% too, and a browser test that asks one height of two compared claims with a text
  of 32 px.
- **The text of an empty field, `color.text.placeholder`, has no style** (ADR 0124).
  `/sistema-progetta` decides which one it takes, and whether it prints: at 16 px on a sheet it
  misses its Lc, 69.8 for 70 in light and 59.7 for 70 in Brand. On a screen, at 18 px, it holds
  its Lc, and 4.5:1 of WCAG 2.2 too: 4.94 at the least, on the light page.
- **Text over 36 px goes over the most of Lc 90 while it is selected,** 95.0 in dark and 104.7 in
  light: accepted (ADR 0124).
- **The label of a destructive fill misses by 1.2 on a sheet in Brand,** 73.8 for 75 at 16 px, when a
  page, a web page too, is printed with a confirmation open: accepted by the manager session (ADR
  0126), and the user confirms it before 1.0.0, since ARC Gold is their target.
- **On white paper the text over 36 px goes over the most of Lc 90,** 93.4 for the name and the claims
  of a light sheet: a browser leaves the ground of a page out unless its reader asks for it, and no
  token can know. On the ground it has 85.4. Accepted by the manager session on 2026-12-25, on the
  user's delegation, as the selected text is; the user confirms it before 1.0.0. What closes it: the user
  looks at the claim on a sheet printed without its ground, the same print that `composition.md` waits
  for. If it glares, a lighter ink for a sheet is a new colour, for `/sistema-progetta`.
- **May a quotation in `type.voice` have more than one paragraph?** For the user. The signed rule says
  one, and `space.group` and `space.part` speak of paragraphs in Literata, by ADR 0081. If it may, the
  description of `type.voice` says so; if not, the words of those two distances change.
- **A proof of more than four lines takes `type.claim.4`,** the largest there is (the manager session, on
  the user's delegation, 2026-12-30). So beside six or seven lines a claim keeps the size of four. If it
  ever looks small there, the question for the user is whether that text is still a proof.
- The insight of the brief of the language is assumed: no hiring manager or technical lead was
  asked how they read. Its task test waits for the user, as every study with people.
- The insight of the brief of the foundations is assumed too: whoever makes a page would make a
  size out of words. It is tested on the first ten pages made with them.
- The miss that the user accepted at 320 px, "123 Mbit/s" on two lines with the reader's own spacing,
  is gone on a screen by ADR 0134.
- Not tried: Firefox, Safari, a screen reader, a printed sheet, a projector, and forced colours,
  which ask a computer with a contrast theme.
