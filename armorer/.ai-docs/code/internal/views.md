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
  the address of the schema, and the text that says what makes the file. The package names no
  role, theme, context or medium of Armorer (principle 12).
- **A view is its `input`,** one context for each modifier, and its `tokens`, each role by its name.
  A reader finds it by the whole `input`, never by its place: the list keeps the order of
  `Permutations`, which is no promise. With a choice more, a reader that names the old ones alone
  finds no view, and knows it.
- **Its reader resolves nothing and converts nothing.** So a view that equals another is written
  too: Brand twice, product as evidence, a narrow window, a slide and a cover as a wide one. The
  file repeats values on purpose, and no hand copies them.
- **A color is written as the Color module of DTCG writes one** (2025.10): `colorSpace`,
  `components`, and `hex`, its "fallback value". So no name is invented. The file is not a token
  file: it has no groups, no `$type` and no `$root`, which the name of a role leaves out.
- **`hex` is there for a reader such as Qt:** `QColor::fromString` takes `#` with digits, or a
  name, and nothing else (Qt 6.12.1, `src/gui/painting/qcolor.cpp`). It is rounded, so
  `components` stays the exact color.
- It holds no alias, no description and no default. Where a color comes from belongs to the
  provenance (ADR 0024); a default would let a reader skip the preference of the system, so the
  schema and `README.md`, "Choose the view", say the order instead.
- **The bytes** are those of RFC 8785 with an indent, made as in `internal/dtcg`
  (`.ai-docs/code/internal/dtcg.md`): the order of the members never depends on a map.

## What it refuses

- `ErrTwice`: two permutations with one input, with that input: a reader would find two views.
- `ErrColor`: a token of another type, or with no value, with its name and its view. It is never
  skipped: `cmd/generate` leaves out by name what has no form here yet (`.ai-docs/code/cmd.md`).
- `ErrGamut`: a color that sRGB does not hold, with its role and its view. It is never clipped.
- A text that is not UTF-8, which JSON cannot hold.
- It lets through no permutation, no input and no token: each gives a file that the schema refuses.

## The tests

- A literal file, with names invented for the test, and one refusal for each rule, with its whole
  message.
- **`tokens/views_test.go` holds the inputs of the real file to the choices of the document, in
  their order and without `motion`, the one name it leaves out, and each value to the table of
  signed values,** in OKLCH and in HEX, with no role more or less in any view.
  - The HEX are literals, never what our code gives: 33 are in the signed matrix
    (`.ai-docs/reports/systems/2026-12-20-colour-foundations-3/source/out/matrix.json`), five on
    the cards of the brand, three of them in both. The pinned browser, drawing each OKLCH on a
    canvas, gave the same 35 (2026-12-24). To add one, draw it there.
  - Each fault of the schema changes one part of the real file. Every constraint of the schema was
    taken away alone, then each of the keywords it uses was switched off alone in a copy of the
    validator: a test failed each time (2026-12-24).
  - What a reader is told is held too, word for word: which view to take, for each modifier, in the
    schema and in `README.md`, tied to the values of that modifier in the document; every
    description of the schema; and the whole of `docs/program.md`, sentence by sentence. Held in
    pieces, what stood between two of them, or after the last, was free. So are held the sentences
    of "On paper" of `README.md` that the page sends to. These copies are from before 2026-12-25, and no
    pattern: a new sentence gets none (`.ai-docs/code/tokens/tests.md`, "Words get no test of
    their own"). The color that it looks up is in the file, and `$schema` leads to the schema.

## The schema

- `tokens/armorer.views.schema.json` is the contract with whoever reads the file, so it is written
  by hand: made from the tokens, it would follow each of their mistakes. It stands beside the
  resolver document, since `generated/` has one owner, the command.
- It is closed: the modifiers, their values and the members of a color are named, and a new one is
  refused. Once a product checks the file with an old copy, from 1.0.0, a new value, a new modifier
  (`motion`) and the first token of another type are each a major version, so they come before it
  (ADR 0117). A new role of color is a minor one. A change to its shape takes its line in
  `CHANGELOG.md`: no test holds this.
- It holds the names of the roles by a pattern, not one by one: the table of the tests has them,
  and a second list would be a copy.
- **What it lets through,** and the tests of the values refuse: a file cut to one view, two views
  with one input and other colors, a view with a role less. To refuse the first two it would name
  every choice, and grow by one entry for each medium (ADR 0117).
- **A medium more** asks for its value in the `enum`, for its words in the sentence of `medium`,
  here and in `README.md`, and for that sentence in the test. Until then the tests of the
  views fail, and say what is missing.

## Open points

- **The file holds colors alone, for now.** `tokens` is made to hold the type and the measures too:
  each group comes in with its form here and in the schema, and its name then leaves the list of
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
