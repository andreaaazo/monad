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
- **`medium` is what the view is read on** (ADR 0053): `wide`, a window of 75 rem or more, and
  `narrow`, one under that, which name no file; `sheet`, a page of A4 or a web page that is printed;
  `slide` and `cover`, a canvas each, in the colours of a window. It comes last in the order: before
  `context`, Brand would bring its own states back over it, and the generator refuses that.
- **`narrow` has no value of its own yet** (ADR 0122): its views have the colours of `wide`, and the
  first length that it changes stops the style sheet, which has no width for it until the space
  brings `window.wide`. The 75 rem stand in words, in the document, the schema of the views,
  `README.md` and the changelog: tests hold them, and no token does yet.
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

### The lines of each work

- **A group enters a generated file with its form, or its name enters what that file leaves out**
  (ADR 0120). One with neither stops the file by name. So no work waits for the forms of another
  to leave its tokens out. A group of lengths has its form from its type: with no name in the list
  it is published, and only `TestSheetHoldsTheRolesAlone` sees it.
- **The writer takes a length and a line** (`.ai-docs/code/internal/css.md`, "A value that is no
  colour"), and each file has its own list, in `isLeftOut` of `cmd/generate/main.go`. A branch where
  `isLeftOut` takes no file does not have the writer yet: there one list serves both files.
- The drafts of the works are in `source/` of
  `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`: `space.diff` and
  `data.diff`, made before `narrow` was there. Over it each stops on one piece (tried, each alone):
  - **`space.diff`, on the literal of `css.Sheet`** in `cmd/generate/main.go`. That line holds
    `Narrow: narrowName` already: add `Width: "window.wide"` beside it by hand. The rest applies.
  - **`data.diff`, on the case "a medium with no form"** of `cmd/generate/main_test.go`. The case
    has the name `poster` already: skip the piece. Skip also the line that applies and is wrong
    now, `narrow` in the list of `isUndrawn`: a narrow window is drawn, and with its views dropped
    the generator stops on "on narrow: no context "evidence"". The rest applies.
- **The drafts of the type are `pairs.diff`, then `styles.diff`,** in `source/` of
  `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`: two increments, in this order. They
  take the place of `type.diff` and `type-before-values.diff` of the review above, and of the two
  drafts of the design of the type tokens.
- **`motion.diff` and `motion-before-values.diff` are superseded** by the draft of the design of the
  motion tokens, increment 3: with no default for `motion` in the document, their guard panics
  instead of refusing it by name (reproduced). Made before `narrow` was there, that draft stops
  over it on five pieces (tried): `CHANGELOG.md`, the names at the top of `cmd/generate/main.go`,
  the document, and two of `tokens/tokens_test.go`, the choices and the list of the views. Lay them
  by hand and keep `narrow`: that list as the draft has it drops it, and says 48 views for 60.

| Work | The style sheet leaves out | The views leave out | Beside the words |
| --- | --- | --- | --- |
| The type, 2 | `"type."` | `"type."` | nothing |
| The motion, 3 | `"motion."` | `"motion."` | `leaveOutChoice`, called for `motion` in `deriveSheet` and in `deriveViews`: it keeps the views of `motion: full`, takes the choice out of `input`, and stops by name when a dropped view holds something else, or when `motion` has no default. `motion` stands last in the document, after `medium`, and stays out of `contrast.schema.json`: ADR 0125, which comes with the design of the motion tokens |
| The space, 3 | `"window.seam"`, `"window.stack"` | `"edge."`, `"page."`, `"space."`, `"target."`, `"window."` | in `css.Sheet`: `Width: "window.wide"`, beside the `Narrow` that is there |
| The data, 2 | nothing | `"data."`, `"mark."` | on a canvas and on paper, `"mark.tie"` in the place of `"mark."`; in `internal/css`, a dash in a name, with two paths of one property refused, for `data.run-small` |

- **`narrow` is there for all** (ADR 0122): the signed files of the type, the space and the data
  name it. Only the space gives the style sheet its rule, and brings the test that ties the 75 rem
  of the words to `window.wide`. A narrow window with no width is then a case that nobody has: its
  lines in `internal/css` and their tests can go.
- **The type and the motion do not need the writer.** On a branch without it, their word goes in the
  one list, as `strings.HasPrefix(path, "type.") ||`, wrapped as the linter asks. Where such a
  branch meets the writer, take `cmd/generate` as the writer has it and lay the draft made for it
  there again: a merge stops in two places for the type and in three for the motion (tried). The
  space and the data give values to the style sheet, so they need the writer.
- Where two works change the same line, both words stay.
- **To write what was left out is more than to take the word out.** The styles of the type and the
  times of the motion each bring a form of their own to `internal/css`: `text` gives one string for
  one token, and never sees `$extensions`. The type waits for `window.wide`, of the space. The
  motion gives the reduced views back to the style sheet, which takes three choices today.

### The tests that stop

Each work changes them in its own pull request; the second to ship finds those of a shared row
done. Tried with the signed tokens and the lines above, over `narrow` as it is built, each test
alone: together, the panic of `TestReadersOfTheViewsAreToldEachChoice` hides those after it. For
the type, 1 stops with the weights of the pairs and 9 with the styles, three of them of
`internal/contrast`; its drafts mend them all. 10 stop for the space, and 12 for the data, two of
them of `internal/css`. For the motion, 12 stopped before `narrow` was there, and two more once its
first was fixed; its own draft, laid by hand where it stops, mends all but one. So run them all
again after each fix, and never make a test read less to turn it green.

| Who | The tests | What changes in them |
| --- | --- | --- |
| each of the four | `TestTokensAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, `TestEachFileHoldsItsOwnKind`, `TestEachFileTypesItsGroups` | the signed rows, the names, the changelog, the files and their types |
| the first of the type, the space and the data, for `$extensions` | `TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference` | it skips what `$extensions` holds |
| the first of the space and the data after the type | `TestExtensionsSchemaDescribesEveryMember` | its list gains `media` and its items, `/media/*`: each enters `extensions.schema.json` with its words (tried) |
| the second of the motion and the space | `TestRunLeavesOutTheMotionAndItsChoice` | its sample folder gains what the other brought (it stops with the three works together; the fix was not tried) |
| the type, the data | `TestTokensAreDescribedAndInsideSRGB` | nothing: the tokens gain the descriptions they lack, the families and the weights, and the values of the sheet |
| the space, the data | `TestSheetHoldsTheRolesAlone` | the signed properties, in a list of their own, and never `window.*`. `propertyNames()` stays the colours: `TestBrandWritesEveryRoleButTheOneTheReadmeNames` wants each of its names in Brand (tried), and the browser test a colour for each |
| the space | `TestSheetSetsNothingElse` | the rule of the narrow window |
| the space | `TestRunRefusesFaultsAndWritesNothing`, the two cases of a size that a narrow window changes; `TestRunReportsOutputItCannotWrite` | the sample folder gains `window.wide`, and the two cases are no fault any more: the sheet has a rule for them (tried) |
| the data | `TestMeasuresMeanTheSameOnEachCanvas` | nothing: `mark.node` gains its description on a sheet |
| the data | `TestRunRefusesFaultsAndWritesNothing`, "a mark in a window of another name" and "a mark in a window among the views" | the first takes `mark.tie`, which stays off paper; the second goes, since the views leave out every mark (both tried). The case of a group with almost that name stays |
| the data | `TestWriteRefusesWhatTheSheetCannotSay`, "a path with a dash" and "a first part with a dash"; `TestWriteRefusesAValueWithNoForm`, "a value with a name the sheet cannot hold" | another sign, as `_`; `ErrName` names the dash; a new case gives one property to `a.b-c` and `a.b.c` |
| the motion | `TestModifiersAreTheSignedOnes`, `TestChangelogNamesTheChoices` | the choice `motion` |
| the motion | `TestContrastSchemaNamesTheChoicesOfTheDocument` | it compares with the document without `motion`, and every other choice still fails it |
| the motion | `TestEveryViewOfTheDocumentIsRead`; then `TestViewsHoldTheSignedColorsOfTheRolesAlone` and `TestEachScreenKeepsTheColorsOfAWideWindow`, which stop once it is fixed | the tests read both values of `motion`, 60 views; the JSON is looked up without it, and a canvas is compared with the window of the same `motion` |
| the motion | `TestRunRefusesFaultsAndWritesNothing`, four cases of its own draft | the first view that they name is of `narrow`, no longer of `sheet`: one word each (tried) |
| the motion | `TestViewsAreEveryChoiceOfTheDocument`, `TestViewsSchemaTakesTheChoicesOfTheDocumentAlone`, `TestReadersOfTheViewsAreToldEachChoice` | they compare with the document without `motion`, named once, and every other choice still fails them |

The first of the space and the data also brings a test of the lists of media: the signed list of
each token, and that the document has each medium it names. The other adds its rows.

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
