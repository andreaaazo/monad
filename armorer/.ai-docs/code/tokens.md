<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tokens

The decisions of the system, as data, with the tests that hold them: the colours in DTCG 2025.10 (ADR
0023), the rules that derive their steps (ADRs 0024 and 0130), the pairs of colours with the contrast each
must have (ADRs 0024 and 0034), the gaps the roles keep between them (ADR 0024), the measures of a canvas
(ADR 0065), the space and the shape (ADRs 0083 to 0092, 0142, 0144 and 0150), the measures of a drawn
result (ADRs 0105, 0106 and 0113), the motion of a change (ADRs 0059 and 0060), and the styles of the text
(ADRs 0093 and 0123). Its parts: `.ai-docs/code/tokens/rules.md` has the two rules of the steps,
`.ai-docs/code/tokens/tests.md` how the tests hold it all, with those of the lengths in
`.ai-docs/code/tokens/lengths.md` and of the page to copy in `.ai-docs/code/tokens/page.md`,
`.ai-docs/code/tokens/unheld.md` what no test holds, and `.ai-docs/code/tokens/old-names.md` how a name
changes from 1.0.0. The tests of the changelog are here, in "The changelog".

## The files

| File | What it holds | Written |
| --- | --- | --- |
| `armorer.resolver.json` | which files make the tokens, and the choices: `theme`, then `context`, then `medium`, then `motion` | by hand |
| `primitive.tokens.json` | the brand colours, the curve of a motion, the four faces and their three weights | by hand |
| `type.tokens.json` | the styles of the text, for a wide window | by hand |
| `theme/light.tokens.json`, `theme/dark.tokens.json` | the roles, each an alias of a primitive but the veil behind a dialog, a colour with an alpha | by hand |
| `context/brand.tokens.json` | the three roles that Brand changes, over dark, and its larger title in a wide window | by hand |
| `context/product.tokens.json` | the same larger title | by hand |
| `space.tokens.json` | the distances, the place of the text, the edges, the least target and the widths of a window | by hand |
| `data.tokens.json`, `mark.tokens.json` | the lines and the heights of a drawn result in a window, the node with its ring there, and the box of a choice | by hand |
| `medium/narrow.tokens.json` | the place of the text in a window under 75 rem, and the four styles that it changes: two claims, the name and the title | by hand |
| `medium/slide.tokens.json`, `medium/cover.tokens.json` | the seven measures and the six `space.*` of that canvas, its runs, and each style there | by hand |
| `medium/sheet.tokens.json` | the seven measures of a page of A4, its distances, the place of its text, the measures of a result, each style there, and the four states on a sheet, each an alias of the ink of the text | by hand |
| `extensions.schema.json` | what a token holds in `$extensions`, each member with its words (ADR 0123) | by hand |
| `motion/constant.tokens.json` | what no dose changes: the short fade, and of the lines the width, the rest and the space they keep | by hand |
| `motion/still.tokens.json`, `motion/moving.tokens.json` | the two doses: how a change comes and goes, and where its lines start | by hand |
| `rules/neutral.json`, `rules/neutral.schema.json` | the rule of the neutrals, and its schema | by hand |
| `rules/chromatic.json`, `rules/chromatic.schema.json` | the rule of the ten families of colour, and its schema | by hand |
| `contrast.json`, `contrast.schema.json` | which role sits on which ground, for which use, and its schema | by hand |
| `constraints.json`, `constraints.schema.json` | which roles grow fainter in order, which stay apart, and by how much, and its schema | by hand |
| `generated/neutral.tokens.json` | the neutral steps that the roles name | by `task generate` |
| `generated/chromatic.tokens.json` | the 133 steps of the ten families, with a role or without | by `task generate` |
| `generated/armorer.css` | the roles, the distances, the edges, the place of the text and the measures of a result as custom properties, and the styles of the text as classes, for a web page (`.ai-docs/code/internal/css.md`) | by `task generate` |
| `generated/roles.md` | the list of the roles of colour, to read: the description of each and its HEX in light, in dark and in Brand (`.ai-docs/code/internal/roles.md`) | by `task generate` |
| `generated/armorer.views.json`, `armorer.views.schema.json` | the roles and the styles of the text resolved, a list with one view for each choice, and their shape (`.ai-docs/code/internal/views.md`) | by `task generate`; the schema by hand |
| `testdata/browser/` | the page of the browser test, and its script | by hand |
| `testdata/dtcg-2025.10/` | the two official schemas of DTCG, byte for byte | by the authors of the format (`.ai-docs/sources.md`) |

- The values and the roles are signed: changing one is a change of form, for `/sistema-progetta`.
- Evidence and Product take the theme as it is. Brand brings the dark file itself, whatever the theme. Each
  names its dose of the motion.
- **`medium` is what the view is read on** (ADR 0053): `wide`, a window of 75 rem or more, and `narrow`,
  one under that; `sheet`, a page of A4 or a web page that is printed; `slide` and `cover`, a canvas each,
  in the colours of a window. It comes after `context`: before it, Brand would bring its own states back
  over it, and the generator refuses that.
- **`wide` names no file:** the sets hold its values. `narrow` has one length and four styles of its own
  (ADR 0122), and the colours of `wide`. A claim beside its proof leaves those styles at `window.seam`, in
  the style sheet alone (ADR 0159). The 75 rem between the two media are `window.wide`, and stand in words
  too, in the document, the schema of the views, `README.md` and the changelog:
  `TestTheWordsSayWhereAWideWindowStarts` holds each to the token.
- **A medium is one file at most, `medium/<medium>.tokens.json`** (ADR 0078), with the groups of every work
  in it. A name written twice in one file is refused; of two files of one medium the format takes the last,
  and says nothing. From 1.0.0 a renamed medium is the exception: for one major version its two names read
  the file of the new one. `TestEachMediumIsOneFile`, which refuses that today, learns the pair then, and
  `isUndrawn` of `cmd/generate` the old name, or the style sheet stops: "uneven views" (ADR 0162).
- Two of the views, a dark sheet in Evidence and in Product, are never printed by a page: on paper a chosen
  dark takes the light scheme (ADR 0040), and a program is told the same: on a sheet, always light (ADR
  0117). They are signed, measured and written as the rest, since each choice has its view; nobody is to
  take them.
- **The generated neutrals and families are two more sources of the set `primitive`,** not sets of their
  own: a set would add an entry to the order and change no colour, since a token that two files of the sets
  declare is refused either way.
- JSON holds no comment: each file written by hand has its licence in a `.license` file beside it, the
  generated ones and the official schemas in `../REUSE.toml`.
- Biome formats the files written by hand. It skips `generated/`, whose one owner is the command
  (`.ai-docs/code/cmd.md`), and the official schemas: never format or edit them. Their folder has the name
  of the one of the test suite (`.ai-docs/code/internal/dtcg.md`), so one pattern of the JSON scripts skips
  both. The pattern starts from the root of the monorepo: given this folder alone, the formatter rewrites
  the official schemas, and the test of their digests fails.

## The pairs

- `contrast.json` holds the 45 signed rules: a role, its grounds, its use and, for a text, its
  smallest size and lightest weight. `internal/contrast` measures them, and says how much contrast
  each use needs (`.ai-docs/code/internal/contrast.md`).
- **The inverse and the states have the weights of the styles that take them** (ADR 0124): the
  inverse on a fill 500, as a label, and each state twice, 500 as a label and 600 as a strong word
  inside a text. Their descriptions say the lightest, and a test holds them to this file. Another holds
  the weights here to those styles, one row for each style that takes the ink, so the two files change
  together.
- **The tightest is the error on `pressed` in light, 70.8 for 70:** its lightness holds to 0.475.
- **No text is under 18 px here,** and the schema starts there. The 16 px of a sheet never enter this
  file: a test measures each style at its own size, over the grounds that this file gives its inks
  (ADR 0124).
- `when` names the inputs a rule is for, by the names of the resolver document. Two rules have it:
  in light the ink ring is the edge of the node, in dark and in Brand the ring is the ground and the
  core is what shows (the user decided). Any other pair holds in every view.
- A path is the one the reader gives, `.$root` included, so a renamed role is refused by name.
- `why` says what the pair protects. No test reads its words.

## The constraints

- `constraints.json` holds the signed gaps, which `internal/contrast` measures. On the page the four
  series lose at least Lc 8 from one to the next, the step is stronger than its runs by at least
  14, and primary, secondary and placeholder text lose at least 10. The ink round the layer in front is
  stronger than the grey of a control at rest, which a window behind keeps, by at least 35. The primary
  action at rest, hovered and pressed differs by at least 0.04 of lightness, any two of them.
- **Each `least` sits at the smallest signed gap or just under it,** so a small change of a colour
  can break one: the tightest are hover to pressed in dark, 0.04 for 0.04, the step to its runs in
  light, 14.5 for 14, and series 2 to 3 in dark, 8.7 for 8. The 35 is a judgement and no measure, for
  37.9 in light: the grey may grow two steps of 0.01 stronger, to `neutral.58` at 35.1; at 36 it could
  grow one, 36.5, at 37 none (the manager session, on the user's delegation, 2026-12-30).
- A gap that fails is a question for the user, never a colour to correct (ADR 0024). A gap the user
  wants smaller changes in the file, with its `why`.
- `why` says what the gap protects, in one sentence. No test reads its words.

## The measures

- A *canvas* is a slide, a cover or a composed page of A4. Each has seven signed lengths in px
  (ADR 0065): `.ai-docs/topics/design/composition.md`, "Canvases", says what they are for.
- **They exist on the three canvases alone,** but for `mark.node` and `mark.ring`, which a window has
  too (ADR 0078), and nothing says so but the files that hold them. A list of media beside each token,
  as the space has, is for a value that some media must not take; here there is no value to hide.
  **`mark.choice` is none of them:** it is the box of a control (ADR 0142), and has that list.
- A token that points to one its view lacks is refused, with its name and the view
  (`.ai-docs/code/internal/dtcg.md`). Whoever looks for a path in a view that lacks it finds
  nothing, with no error: no code does yet, and the first that does brings the refusal, the
  increment that draws the pieces (the user decided, ADR 0076).
- **What follows from them has no token,** since a value that follows from another cannot disagree
  with it: the gutter, the axis, the label, the thick part of the line. A test holds the sums as
  literals; when code computes them, that test reads the code.
- Of them the style sheet holds the node and its ring alone, and the resolved views none of them
  (`.ai-docs/code/cmd.md`).

## The result

`.ai-docs/topics/design/data.md` has the language and what each measure is for.

- **One set, `data`, has two files,** the data and the marks, as in a window: the node with its ring,
  and the box of a choice, which is of no result. It stands before the choices, and
  the file of a sheet, a slide or a cover changes what it names; that of `narrow` none.
- **`data.group.*`, `.plot.*`, `.row.*` and `.step.*` name their media** in `$extensions`, as `page.*`
  does (ADR 0113): on a slide, on a cover and on a composed page of A4 the composition gives them. There
  they have a value all the same, and no code reads the list yet: the increment of the canvases does
  (ADR 0132).
- **`mark.node` and `mark.ring` have the same words on every medium** (the session
  `manager-sessioni-claude` decided on 2026-12-25, delegated by the user, who confirms them before
  1.0.0): the canvases and the data had signed two texts for one name.
- `data.run-small` has words of its own on a cover, 8 px: under half a run, not two thirds (ADR 0106).

## The motion

`.ai-docs/topics/design/motion.md` has the language, the signed values and the one rule for the
code. Here is how the files say them.

- **Two doses, a file each** (ADR 0060): `still` for Evidence and for whoever asks for less motion,
  `moving` for Product and Brand. What no dose changes is in the set `constant`, written once: a copy
  of it in `still` would come after a medium, and take back what that medium gives.
  `TestEachMotionStandsInItsOwnFile` refuses one.
- **`motion` is the last choice** (ADR 0125): `full` names no file, and `reduced` names `still`, so
  less motion wins over the context, and over a medium that gives a motion of its own one day.
- **Product and Brand name `moving` alone.** The signed list names `still` before it, for the 0 ms of
  the signature: until that comes no test sees the line, so it comes back with it ("Open points" of
  `motion.md`).
- **The moving values reach every medium,** a slide too, though only a window moves: `docs/motion.md` says
  so to whoever draws, and no test can.
- `contrast.schema.json` has no `motion`: the generator refuses a colour that less motion changes, so
  a pair for one of the two could only be a mistake. The test that compares the choices names that
  one exception, and any other choice forgotten there still fails it.
- No generated file holds the group nor the choice (ADR 0120): `.ai-docs/code/cmd.md`.

## The space

`.ai-docs/topics/design/space.md` has the language and what each token is for, and `docs/space.md` how to
use them.

- **One set, `space`, holds the five groups,** as in a wide window, before the choices. No context changes
  one (ADR 0160); a narrow window changes `page.margin`, a canvas the six `space.*`, a sheet both groups.
- **`page.*` and `mark.choice` have a value on a slide and on a cover too,** the one of a window, since the
  format cannot say that a token is absent. The list `media` in their `$extensions` names the media they
  are for (ADR 0088). A sheet gives `page.*` its own, and leaves `mark.choice` as in a window. No code
  reads the list: whoever draws a slide does. What each file takes: `.ai-docs/code/cmd.md`.

## The styles of the text

`.ai-docs/topics/design/type.md` has the language and the roles, with their sizes. Here is how the
files say them.

- **A style is one token, whole in each file that changes it:** the last one replaces the one before,
  its words and its `$extensions` too. So a style on a slide repeats what does not change, and a test
  holds the words of each to be the same in every view.
- **`type.tokens.json` is the set `type`, for a wide window,** before every choice. A context changes
  its title alone, and a medium comes after it: so a narrow window writes the smaller title again.
- **A style names its face and its weight as primitives,** and writes its size, its line and its
  spacing itself, since a primitive of size would be used with no role (ADR 0097).
- **A family is three names:** the face, its substitute, which only `fonts/fonts.css` defines, and a
  generic one. A program with no page skips the second, and the files of Inter say "Inter Variable":
  the resolved views do both, `README.md` tells who reads the tokens, `.ai-docs/code/fonts.md` why.
- **What the format has no member for stands in `$extensions`** (ADR 0123), a map that the official
  schema leaves open. `extensions.schema.json` closes it, and says what each member means. The ink is a
  path with no braces, since an alias has no form there: a test holds it to the two inks of a text.
- **A line of `type.body` is `space.next`,** in each medium: a test holds the two files together.
- The resolved views hold each style, whole (ADR 0135, `.ai-docs/code/internal/views.md`), and the
  style sheet gives each a class (ADR 0133, `.ai-docs/code/internal/css.md`).

## A group or a medium more

What asks for each step is a test, or the generator. Tried with the signed tokens of four works.

- **A group:** its rows in the signed table; its names in the grammar and in the names that the
  tests read in the changelog; the files that may hold it, and its type; a line in the changelog;
  in `cmd/generate`, its form or its name among what the generated files leave out. A group that
  only a slide or a cover has leaves the style sheet with its view, and the resolved views ask for
  that last step.
- **A value that a medium changes** is a whole token there: the description of the other file does
  not come along, and a test asks for one.
- **A group of two types,** as the motion, times and lengths: the type stands on a group or on its
  tokens, and `TestEachFileTypesItsTokens` takes both. A group with the wrong type, whose values fit
  it, is seen by the signed table alone.
- **`$extensions`:** a member enters `extensions.schema.json` with its words (ADR 0123), and its place
  in the tests of that schema. One of a style enters `aspects` of `internal/views` and of
  `internal/css`, and the schema of the views, or the generator stops. The official schemas leave the
  map open, so the test that puts an unknown flag in every object skips it.
- **A medium,** or another choice: the literal of the choices, the list of the views, where a medium
  stands under both choices of `motion`, `when` in `contrast.schema.json`, its name in the changelog,
  its place in `cmd/generate`, and what the resolved views ask (`.ai-docs/code/internal/views.md`, "The
  schema"). A choice also adds a member to `view`.

### The lines of each work

- **A group enters a generated file with its form, or its name enters what that file leaves out** (ADR
  0120). One with neither stops the file by name. So no work waits for the forms of another to leave
  its tokens out. A group of lengths has its form from its type: with no name in the list it is
  published, and only the browser test and `TestSheetHoldsTheRolesAndTheLengthsAlone` see it (ADR 0120
  has its old name).
- **The writer takes a length, a line and a style** (`.ai-docs/code/internal/css.md`, "A value that is no
  colour"), and each file has its own list, in `isLeftOut` of `cmd/generate/main.go`.
- **A group more also enters what the works share:** `namesIn`, with one name of the group in
  `TestNamesOfEachGroupAreReadInDescriptions`, and **no test sees it forgotten** (tried); and the map
  of `TestEachFileHoldsItsOwnKind`, from a folder to what it may hold.
- **To write what was left out is more than to take the word out.** The times of the motion bring a
  form of their own to `internal/css`, as the styles did: `text` gives one string for one token. The
  motion gives the reduced views back to the style sheet, which takes three choices today: its word
  and the call of `leaveOutChoice` leave together, since either one alone stops the command
  (`.ai-docs/code/cmd.md`).

### The tests that stop

Run them all again after each fix, and never make a test read less to turn it green.

- `TestTokensAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles` and
  `TestEachFileHoldsItsOwnKind` gain the signed rows, the names, the changelog, the files and kinds.
- A length more goes in `lengths()`, and `propertyNames()` stays the colours alone: tests want each of
  its names in Brand and in the browser. The signed table holds the media of each token.

## The descriptions

- A primitive says its intent, never a measure nor its origin: both go to the generated provenance,
  a later increment (ADR 0024). A role keeps its requirements, as Lc 45 or 36 px.
- A primitive does not name the roles that use it: that would be false as soon as one moves (the
  user decided on 2026-12-23).
- A family of colour says its hue in a word, and what is true of it whoever takes a step: the brand
  colour that has that hue, or that it is for artwork.

## The changelog

- `CHANGELOG.md` takes a line for each change to a name, a value or a meaning (ADR 0011).
  `changelog_test.go` holds it to the roles both ways: the newest release that names a role, under "Added"
  or "Removed", does not remove it, and a name that is no role any more is under "Removed" there.
- **Only "Added", "Removed" and the start of an item of "Deprecated" say whether a name is in use.** So a
  role taken out of "Added" is found even when another heading names it. Anywhere else a name must stand.
- The tests read each name in backticks that starts with a group a product reads, as `color.` or `type.`,
  in the words of a line too. These pass, and stay for the review: a name removed and changed in one
  release, one removed that no release added, and a role that is only in the words of another line of
  "Added", or in the list of another category.
- **Each choice has an entry of its own,** which starts with "The choice" and its name, and holds each of
  its values in backticks. The tests read them as they read the names, both ways and by release: a value
  under the wrong choice selects nothing. The entry goes on to the next item or heading, and there all that
  is in backticks with no dot is a value. A review holds the rest: an entry that starts with other words,
  as "The new choice", and one with no value, as a whole choice under "Removed". When a choice does go, a
  test asks for each of its values there.
- **The newest entry of a choice that says "With none made" names its default:** a test compares it with
  the document, since a product that passes nothing gets that one.
- **A rename is a removal and an addition:** the old name under "Removed", or from 1.0.0 "Deprecated", the
  new one under "Added". A name replaced in place in an old line stays for the review, as does a changed
  value or meaning with no line.
- It takes a line for each change to a CSS rule that `docs/web.md` gives, too: a product keeps a copy, and
  nothing else tells it. It names no primitive: no product reads one. A review holds both.
- Keep a Changelog 1.1.0: on 2026-12-23 still the default of the site, with 2.0.0 a preview.

## Open points

- No role sets text larger than 36 px on a surface other than the page. `color.text.display`
  is Lc 85.4 on the page in light, and 91.4 on the raised surface, past its Lc 90, so its
  words say "on the page" (the user decided on 2026-12-23). A figure that needs it goes to
  `/sistema-progetta`.
- Two edits of the files pass every test (tried on 2026-12-24). A theme that names the file of
  another before its own: a role missing from its own takes the value of the other. And a role of
  colour written again in a slide or a cover, with the same colour and other words.
