<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/roles

The writer of the list of the roles, `tokens/generated/roles.md`: what each role of colour is for,
copied from its description, and its HEX in each view that a column names (ADR 0141), and its
alpha where it is not whole, as `` `#F3F1F4`, alpha 0.75 ``. It is for a person or an agent who
chooses a role with no JSON to resolve.

## How it works

- `(*Page).Write(permutations)` gives the bytes; it writes no file. `Page` holds what is ours: the
  text over the first table, and the columns, each a view by its whole `input` with the word over
  it. The package names no role, theme or context of Armorer (principle 12): `cmd/generate` gives
  Light, Dark and Brand.
- A table for each group, the first two names of a path, in the order of the tokens.
- An old name is not in it (ADR 0162): one chooses from this list. `cmd/generate` takes it out.
- **The words of every column stand in the row,** each once. Brand describes `color.surface.page`
  and `color.mark.ring` in words of its own: taken from the first column alone, as in the draft of
  the design, they were lost, and nothing said so.
- It is a copy, and no home: a rule in it is changed in its description, then `task generate`.

## What it refuses

- `ErrView`: no view, or two, with the input of a column.
- `ErrRoles`: a column whose roles are not those of the first, or not in their order: a row would
  hold the colour of another role.
- `ErrWords`: what would break the table. That is a role with no words, a description with `|`, `<`
  or a line end, a name with `|`, a backtick or a line end. The reader of the tokens takes them all.
- `ErrColor` and `ErrGamut`, as in `.ai-docs/code/internal/views.md`, with the role and the column.
- A page with no column panics: its one caller names three.

## The tests

- A literal page, with names invented for the test, and one refusal for each rule, with its whole
  message.
- `TestTheListOfTheRolesHoldsEachLookOfAScreen` of `docs/` holds the real file to what its opening
  says: each role has, in one of the three columns, its colour and its words in every view of a
  screen. A colour of Product alone, or of a slide alone, which no column shows, fails there. Paper
  is left out: the opening sends to "On paper" of `docs/web.md`.
