<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/views

The writer of the resolved views: it takes the tokens of every choice, and gives one JSON file,
for a reader that takes no CSS (ADR 0038). The file is a list with one view for each choice of the
resolver document (ADR 0117) but `motion`, which changes nothing that the file holds (ADR 0120).
Nothing writes how many they are: a test compares the two.

## How it works

- `(*File).Write(permutations)` gives the bytes; it writes no file. `File` holds what is ours:
  the address of the schema, the text that says what makes the file, and the key of `$extensions`
  under which a style says what the format has no member for. The package names no role, theme,
  context or medium of Armorer (principle 12).
- **A view is its `input`,** one context for each modifier, and its `tokens`, each role by its name.
  A reader finds it by the whole `input`, never by its place: the list keeps the order of
  `Permutations`, which is no promise. With a choice more, a reader that names the old ones alone
  finds no view, and knows it.
- **Its reader resolves no alias and converts no colour.** It looks up the ink of a style by name,
  in the same view, and takes a `rem` as 16 px, enlarged as its system enlarges a text (ADR 0135).
  So a view that equals another is written too: Brand twice, product as evidence, a narrow window, a
  slide and a cover as a wide one. The file repeats values on purpose, and no hand copies them.
- **A color is written as the Color module of DTCG writes one** (2025.10): `colorSpace`,
  `components`, `hex`, its "fallback value", and `alpha` where the color is not whole (ADR 0151): a
  whole one has none, and `hex` keeps six figures. So no name is invented. The file is not a token
  file: it has no groups, no `$type` and no `$root`, which the name of a role leaves out.
- **A style is one flat object** (ADR 0135): the five members of the Typography type of DTCG, with
  `ink` and, where the token has them, `figures`, `ligatures`, `trim` and `wrap`, which the token
  keeps in `$extensions`. The first six are always there, a spacing of 0 too: a program that finds no
  member would take a zero or a black of its own.
  - The ink is the name of a colour of the same view, and not its value: 9 to 13 roles share the value
    of `color.text.primary`, and the file would grow from 367 kB to 431.
  - A length keeps its unit. In pixels alone, a program would ignore a text that its reader enlarged.
  - The type of a value decides its form, never its name: the package knows no `type.`.
  - The writer gives the family as it receives it. The names of the faces are ours, so `cmd/generate`
    changes them before (`.ai-docs/code/cmd.md`).
- **`hex` is there for a reader such as Qt:** `QColor::fromString` takes `#` with digits, or a
  name, and nothing else (Qt 6.12.1, `src/gui/painting/qcolor.cpp`). It is rounded, so
  `components` stays the exact color.
- It holds no alias, no description and no default. Where a color comes from belongs to the
  provenance (ADR 0024); a default would let a reader skip the preference of the system, so the
  schema and `README.md`, "Choose the view", say the order instead.
- **An old name holds the object of the one in its place,** in each view (ADR 0162), so a program that looks
  it up goes on. `deprecated`, at the root, gives the words of each old name once, as the tokens have them;
  with no old name the member is absent, and the file is as before.
- **The bytes** are those of RFC 8785 with an indent, made as in `internal/dtcg`
  (`.ai-docs/code/internal/dtcg.md`): the order of the members never depends on a map.

## What it refuses

- `ErrTwice`: two permutations with one input, with that input: a reader would find two views.
- `ErrForm`: a value with no form in the file, with the name of its token and its view. It is never
  skipped: `cmd/generate` leaves out by name what has no form here yet (`.ai-docs/code/cmd.md`). It is
  a token of another type, or with no value; and a style with no font, with an ink that is no whole
  colour of its view, or with a member in `$extensions` that the writer does not know. That last one stops a
  sixth member of ours, which would enter the tokens and be missing here in silence.
  - Of two styles with no ink it names the first by name, so the message never depends on a map.
- `ErrGamut`: a color that sRGB does not hold, with its role and its view. It is never clipped.
- `ErrOld`: an old name whose view does not hold the one in its place, as a role that would name a
  primitive. The file would give `null`.
- A text that is not UTF-8, which JSON cannot hold.
- It lets through no permutation, no input and no token: each gives a file that the schema refuses.

## The tests

- A literal file, with names invented for the test, and one refusal for each rule, with its whole
  message.
- **`tokens/views_test.go` holds the inputs of the real file to the choices of the document, in
  their order and without `motion`, the one name it leaves out, and each value to the tables of
  signed values,** in OKLCH and in HEX, with no role and no style more or less in any view. The
  names of the faces are a literal of the test, `facesOfTheViews`, and never what our code gives.
  - The HEX are literals, never what our code gives: 33 are in the signed matrix
    (`.ai-docs/reports/systems/2026-12-20-colour-foundations-3/source/out/matrix.json`), five on
    the cards of the brand, three of them in both. The pinned browser, drawing each OKLCH on a
    canvas, gave the same 35 (2026-12-24). To add one, draw it there.
  - Each fault of the schema changes one part of the real file. Every constraint of the schema was
    taken away alone, then each of the keywords it uses was switched off alone in a copy of the
    validator: a test failed each time (2026-12-24).
  - What a reader is told is held too, word for word: which view to take, for each modifier, in the
    schema and in `README.md`, tied to the values of that modifier in the document; every
    description of the schema; and `docs/program.md` up to its styles, sentence by sentence. Held in
    pieces, what stood between two of them, or after the last, was free. So are held the sentences
    of "On paper" of `docs/web.md` that the page sends to. These copies are from before 2026-12-25, and
    no pattern: a new sentence gets none (`.ai-docs/code/tokens/tests.md`, "Words get no test of their
    own"). The color that it looks up is in the file, and `$schema` leads to the schema. The styles are
    held by their names and their numbers (`.ai-docs/code/docs/program.md`).

## The schema

- `tokens/armorer.views.schema.json` is the contract with whoever reads the file, so it is written
  by hand: made from the tokens, it would follow each of their mistakes. It stands beside the
  resolver document, since `generated/` has one owner, the command.
- It is closed: the modifiers, their values and the members of a color and of a style are named, and a
  new one is refused. Once a product checks the file with an old copy, from 1.0.0, a new value, a new
  modifier (`motion`) and the first token of another type are each a major version, so they come
  before it (ADR 0117). A new role of color, or a new style, is a minor one. A change to its shape
  takes its line in `CHANGELOG.md`: a test holds the names that its two items give, those of the
  members of a color and of a style among them, and none of the words.
- `deprecated` entered it before 1.0.0, since a member more is a major version after it. Its words are any
  text that is not empty: a name that goes with nothing in its place needs no new shape.
- It holds the names of the roles by a pattern, not one by one: the table of the tests has them,
  and a second list would be a copy. **The name decides the form:** under `color.` a colour, under
  `type.` a style, and a name of neither is refused. A form that takes one or the other would let a
  colour stand under `type.body`.
- **What a program must do that a toolkit leaves out stands in the schema, member by member,** since a
  reader may have nothing else: what a `rem` is, the axes `wght` and `opsz`, the features `tnum`,
  `pnum`, `liga` and `calt`, where the letters stand in a line, and what the absence of a member
  means. `docs/program.md` says it again, with what Qt does. Its words on `figures`, `ligatures`, `trim` and
  `wrap` are those of `extensions.schema.json`, one text in two files, and a test compares them.
- **What it lets through,** and the tests of the values refuse: a file cut to one view, two views
  with one input and other colors, a view with a role less. To refuse the first two it would name
  every choice, and grow by one entry for each medium (ADR 0117).
- **A medium more** asks for its value in the `enum`, for its words in the sentence of `medium`,
  here and in `README.md`, and for that sentence in the test. Until then the tests of the
  views fail, and say what is missing.

## Open points

- **The file holds the colors and the styles alone, for now.** `tokens` is made to hold the measures
  too: each group comes in with its form here and in the schema, and its name then leaves the list of
  this file in `isLeftOut` of `cmd/generate`. The style sheet has a list of its own (ADR 0120). A
  group with neither a form nor a name stops the file by name. The choice `motion` stays out of
  `input` with its tokens, until it changes a value of the file (ADR 0120).
- It does not check that every view holds the same roles: `internal/css` refuses that first,
  since the script derives the style sheet before, and the test of the values sees it.
- `Write` handles an error of `Canonicalize` that nothing can cause today: its input was just
  made by `json.Marshal`.
- No product reads the file yet. Tried on 2026-12-24 with the Qt 6.10.2 of the machine: QML and
  C++ took the HEX unchanged, and refused `oklch(…)`; QML read the list, each view by its whole
  input, and found none with a member less. No typed reader was tried on the list.
- **The styles were tried on 2026-12-25 in the same Qt, against the pinned browser,** by what its
  page says, in one view of each medium and in a window at a scale of 1.5: 79 styles. The widths are
  within 2.1 px, 1.0 % at the most, on a sheet; the lines are as high. Its baselines are a formula
  set beside the browser, within 0.3 px, and never read from what Qt draws. The trial is
  `source/compare.sh` in the folder of
  `.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views.md`.
- **Two readers with this file, its schema, `README.md` and the fonts alone wrote a program each**
  (`.ai-docs/reports/reviews/2026-12-25-type-in-the-resolved-views.md`). With Pango the baselines of
  53 styles are within 0.2 px of the browser. With Qt, what is drawn says that each part of it puts
  the letters elsewhere: QML at the ascent, `QTextDocument` at four fifths of the line.
  `source/baseline.py` beside that report draws both. No test runs them: they ask for the toolkits
  of a machine. Not tried: Android, iOS, GTK 4 at a scale, KDE, Windows, macOS.
- Neither the file nor its schema says which version of Armorer it is (ADR 0135, "Due before 1.0.0").
