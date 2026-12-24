<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tokens

The decisions of the system, as data, with the tests that hold them: the colours in DTCG
2025.10 (ADR 0023), the rule that derives the neutrals (ADR 0024), the pairs of colours with
the contrast each must have (ADRs 0024 and 0034), the gaps the roles keep between them
(ADR 0024), and the measures of a canvas (ADR 0065). Its part, `.ai-docs/code/tokens/tests.md`,
says how the tests hold them; those of the changelog are here, in "The changelog".

## The files

| File | What it holds | Written |
| --- | --- | --- |
| `armorer.resolver.json` | which files make the tokens, and the choices: `theme`, then `context`, then `medium` | by hand |
| `primitive.tokens.json` | the brand colours and the chromatic steps | by hand |
| `theme/light.tokens.json`, `theme/dark.tokens.json` | the roles, each an alias of a primitive | by hand |
| `context/brand.tokens.json` | the two roles that Brand changes, over dark | by hand |
| `medium/slide.tokens.json`, `medium/cover.tokens.json` | the seven measures of that canvas | by hand |
| `medium/sheet.tokens.json` | the seven measures of a page of A4, and the four states on a sheet, each an alias of the ink of the text | by hand |
| `rules/neutral.json`, `rules/neutral.schema.json` | the rule of the neutrals, and its schema | by hand |
| `contrast.json`, `contrast.schema.json` | which role sits on which ground, for which use, and its schema | by hand |
| `constraints.json`, `constraints.schema.json` | which roles grow fainter in order, which stay apart, and by how much, and its schema | by hand |
| `generated/neutral.tokens.json` | the neutral steps that the roles name | by `task generate` |
| `generated/armorer.css` | the roles as custom properties, for a web page (`.ai-docs/code/internal/css.md`) | by `task generate` |
| `generated/armorer.views.json`, `armorer.views.schema.json` | the roles resolved, a list with one view for each choice, and their shape (`.ai-docs/code/internal/views.md`) | by `task generate`; the schema by hand |
| `testdata/browser/` | the page of the browser test, and its script | by hand |
| `testdata/dtcg-2025.10/` | the two official schemas of DTCG, byte for byte | by the authors of the format (`.ai-docs/sources.md`) |

- The values and the roles are signed: changing one is a change of form, for
  `/sistema-progetta`.
- Evidence and Product name no file: they take the theme as it is. So their list is empty in
  the document, and Brand brings the dark file itself, whatever the theme.
- **`medium` is what the view is read on** (ADR 0053): `wide`, a window, which names no file;
  `sheet`, a page of A4 or a web page that is printed; `slide` and `cover`, a canvas each, in the
  colours of a window. It comes last in the order: before `context`, Brand would bring its own
  states back over it, and the generator refuses that. `narrow` comes with the foundations of the
  type; the generator refuses it until then.
- **A medium is one file at most, `medium/<medium>.tokens.json`** (ADR 0078), with the groups of
  every work in it. A name written twice in one file is refused; of two files of one medium the
  format takes the last, and says nothing. From 1.0.0 a renamed medium is the exception: for one
  major version its two names read the file of the new one, and `TestEachMediumIsOneFile`, which
  refuses that today, learns the pair with the rename.
- Two of the views, a dark sheet in Evidence and in Product, are never printed by a page: on
  paper a chosen dark takes the light scheme (ADR 0040), and a program is told the same: on a sheet,
  always light (ADR 0117). They are signed, measured and written as the rest, since each choice has
  its view; nobody is to take them.
- **The generated neutrals are the second source of the set `primitive`,** not a set of its own: a
  set of its own would add an entry to the order and change no colour, since a token that two files
  of the sets declare is refused either way.
- JSON holds no comment: each file written by hand has its licence in a `.license` file beside it,
  the generated ones and the official schemas in `../REUSE.toml`.
- Biome formats the files written by hand. It skips `generated/`, whose one owner is the command
  (`.ai-docs/code/cmd.md`), and the official schemas: never format or edit them. Their folder has
  the name of the one of the test suite (`.ai-docs/code/internal/dtcg.md`), so one pattern of the
  JSON scripts skips both. The pattern starts from the root of the monorepo: given this folder
  alone, the formatter rewrites the official schemas, and the test of their digests fails.

## The neutral rule

- `rules/neutral.json` says how the neutrals are derived: their two ends, by the paths of two
  primitives; the group that holds them; the peak of chroma; the decimals each step keeps.
- `rules/neutral.schema.json` checks the file alone, and its descriptions document each member. It
  is draft-07, as the official schemas of DTCG: editors support it whole. What depends on the two
  ends is checked by `internal/ramp`.
- The rule names its group, so that the code names none (principle 12), and holds no list of steps:
  a role that names a step is what makes it (`.ai-docs/code/internal/ramp.md`).
- Paths have no braces: braces are an alias of DTCG, and this file is ours.
- The hue has no setting: it always runs straight, so there is nothing to choose.
- **A role that names a new step** makes `task generate:check` and the tests fail until `task
  generate` runs. Then the step takes its row in the table of the tests.

## The pairs

- `contrast.json` holds the 39 signed rules: a role, its grounds, its use and, for a text, its
  smallest size and lightest weight. `internal/contrast` measures them, and says how much contrast
  each use needs (`.ai-docs/code/internal/contrast.md`).
- **18 px is the only size for now.** The schema starts there, so the first smaller size must bring
  its row of the table and its test. The sizes of ADR 0031 come with the foundations of the type.
- `when` names the inputs a rule is for, by the names of the resolver document. Two rules have it:
  in light the ink ring is the edge of the node, in dark and in Brand the ring is the ground and the
  core is what shows (the user decided). Any other pair holds in every view.
- A path is the one the reader gives, `.$root` included, so a renamed role is refused by name.
- `why` says what the pair protects. No test reads its words.

## The constraints

- `constraints.json` holds the signed gaps, which `internal/contrast` measures. On the page the four
  series lose at least Lc 8 from one to the next, the step is stronger than its runs by at least
  14, and primary, secondary and placeholder text lose at least 10. The primary action at rest,
  hovered and pressed differs by at least 0.04 of lightness, any two of them.
- **Each `least` sits at the smallest signed gap or just under it,** so a small change of a colour
  can break one: the tightest are hover to pressed in dark, 0.04 for 0.04, the step to its runs in
  light, 14.5 for 14, and series 2 to 3 in dark, 8.7 for 8.
- A gap that fails is a question for the user, never a colour to correct (ADR 0024). A gap the user
  wants smaller changes in the file, with its `why`.
- `why` says what the gap protects, in one sentence. No test reads its words.

## The measures

- A *canvas* is a slide, a cover or a composed page of A4. Each has seven signed lengths in px
  (ADR 0065): `.ai-docs/topics/design/composition.md`, "Canvases", says what they are for.
- **They exist on the three canvases alone,** and nothing says so but the files that hold them: a
  window has none. A list of media beside each token, as the space has, is for a value that some
  media must not take; here there is no value to hide.
- A token that points to one its view lacks is refused, with its name and the view
  (`.ai-docs/code/internal/dtcg.md`). Whoever looks for a path in a view that lacks it finds
  nothing, with no error: no code does yet, and the first that does brings the refusal, the
  increment that draws the pieces (the user decided, ADR 0076).
- **What follows from them has no token,** since a value that follows from another cannot disagree
  with it: the gutter, the axis, the label, the thick part of the line. A test holds the sums as
  literals; when code computes them, that test reads the code.
- No product reads them today: the style sheet and the resolved views leave them out
  (`.ai-docs/code/cmd.md`).

## A group or a medium more

What asks for each step is a test, or the generator. Tried with the signed tokens of the type, of
the space and of the data, each laid over this folder.

- **A group:** its rows in the signed table; its names in the grammar and in the names that the
  tests read in the changelog; the files that may hold it, and its type; a line in the changelog;
  in `cmd/generate`, its form or its name among what the generated files leave out. A group that
  only a slide or a cover has leaves the style sheet with its view, and the resolved views ask for
  that last step.
- **A value that a medium changes** is a whole token there: the description of the other file does
  not come along, and a test asks for one.
- **A group of two types,** as the edges of the space, lengths and a line:
  `TestEachFileTypesItsGroups` wants one type on the group, so it learns to read those on its
  tokens.
- **`$extensions`:** `schemas_test.go` puts an unknown flag in every object and wants it refused.
  The format leaves that map open, so the first work that has one teaches the test to skip it.
- **A medium,** or another choice: the literal of the choices, the list of the views, `when` in
  `contrast.schema.json`, its name in the changelog, its place in `cmd/generate`, and what the
  resolved views ask (`.ai-docs/code/internal/views.md`, "The schema").

## The descriptions

- A primitive says its intent, never a measure nor its origin: both go to the generated provenance,
  a later increment (ADR 0024). A role keeps its requirements, as Lc 45 or 36 px.
- A primitive does not name the roles that use it: that would be false as soon as one moves (the
  user decided on 2026-12-23).

## The changelog

- `CHANGELOG.md` takes a line for each change to a name, a value or a meaning (ADR 0011). A test
  holds it to the roles both ways: the newest release that names a role, under "Added" or "Removed",
  does not remove it, and a name that is no role any more is under "Removed" there.
- **Only "Added" and "Removed" say whether a name stands.** So a role taken out of "Added" is found
  even when another heading names it. Anywhere else a name must stand: its release adds it, or it
  already stood.
- The tests read each name in backticks that starts with `color.`, `layout.` or `mark.`, in the
  words of a line too. These pass, and stay for the review: a name removed and changed in one
  release, one removed that no release added, and a role that is only in the words of another line
  of "Added", or in the list of another category.
- **Each choice has an entry of its own,** which starts with "The choice" and its name, and holds
  each of its values in backticks. The tests read them as they read the names, both ways and by
  release: a value under the wrong choice selects nothing. The entry goes on to the next item or
  heading, and there all that is in backticks with no dot is a value. A review holds the rest: an
  entry that starts with other words, as "The new choice", and one with no value, as a whole choice
  under "Removed". When a choice does go, a test asks for each of its values there.
- **A rename is written as a removal and an addition:** the old name under "Removed", the new one
  under "Added". A name replaced in place in an old line passes the test, and stays for the review;
  so does a changed value or meaning with no line.
- It takes a line for each change to a CSS rule that `README.md` gives, too: a product keeps a copy,
  and nothing else tells it. It names no primitive: no product reads one. A review holds both.
- Keep a Changelog 1.1.0: on 2026-12-23 still the default of the site, with 2.0.0 a preview.

## Open points

- No role sets text larger than 36 px on a surface other than the page. `color.text.display`
  is Lc 85.4 on the page in light, and 91.4 on the raised surface, past its Lc 90, so its
  words say "on the page" (the user decided on 2026-12-23). A figure that needs it goes to
  `/sistema-progetta`.
- Two edits of the files pass every test (tried on 2026-12-24). A theme that names the file of
  another before its own: a role missing from its own takes the value of the other. And a role of
  colour written again in a slide or a cover, with the same colour and other words.
