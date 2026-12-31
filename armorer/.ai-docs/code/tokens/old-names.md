<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a name changes

A part of `.ai-docs/code/tokens.md`, for a name that a version has published: from 1.0.0 it changes with a
major version, and the old one works until the next (ADRs 0011 and 0162). Which names a version promises is
in `README.md`, "What a version promises" (the user decided, ADR 0170, and ADR 0172 added to it). No name is old today. Before 1.0.0
a name is replaced, with its lines in `CHANGELOG.md`.

## A token

1. The new name takes the token whole, its value and its `$extensions`, in each file that has the old one,
   and each alias, pair and rule that named the old one names the new one: the reader refuses an alias left,
   and `TestPairsHold` a pair.
2. The old name stays in one file for each modifier value that has the new one, as
   `{"$value": "{new}", "$deprecated": "Use {new}."}`, with the `$type` of the new one unless its group gives
   it: `TestEachFileTypesItsTokens` asks for one. Where the new one is a `$root`, the value names it and the
   words do not: `"{a.b.$root}"`, "Use {a.b}.".
3. `CHANGELOG.md`: the new name under "Added"; under "Deprecated" an item that starts with the old one, says
   what to take, and to change it everywhere at once: a page with half of each can lose what it set.
4. The paths that `cmd/generate` holds, for a name that the style sheet treats by itself.
5. The signed tables, the pages and the fixtures of the tests that hold the old name take the new one: each
   test that fails names it (30 with six names, tried). Nine more learn the old one too:
   `TestPagesNameClassesThatAreThere` of `docs/`, and here `TestTwoClassesTakeFromEveryOther`,
   `TestEachStyleOfAPageHasAClass`, `TestTheWebPageSaysWhatAClassTakesInsideAnother`,
   `TestSheetHoldsTheRolesAndTheLengthsAlone`, `TestBrandWritesEveryRoleButTheOneTheWebPageNames`,
   `TestViewsHoldTheSignedColorsAndStylesAlone`, and for a motion `TestEachMotionStandsInItsOwnFile` and
   `TestLessMotionHoldsOnAMediumThatMoves` (tried on 2026-12-30 with one old name more in each group and one
   for a `$root`, `first_names.py`; the tests that open a browser were not run on it).
6. The proof in the browser, by hand: `prove.py`. Both are in the `source/` of
   `.ai-docs/reports/reviews/2026-12-30-implementation-what-a-version-promises.md`.

- A new name cannot stand inside the old one, as `a.b` and `a.b.c`, unless the old one becomes the `$root`
  of the group: the format has no token with children.
- **`color.surface.page`, `color.text.primary` and `color.text.display` cannot have an old name:** the sheet
  reads them (`.ai-docs/code/internal/css.md`, "An old name"). A `primitive.*` needs none: no product reads
  one.
- **A role cannot be retired in favour of one of those three with a mark,** as `color.state.info`, which has
  the colour of `color.text.primary`: the generator cannot tell it from a rename. It stays the alias it is
  until the next major version, and its line goes under "Changed", since the tests take a name under
  "Deprecated" for one with a mark.
- A length cannot be retired in favour of a width, `window.*`, or of a time: the sheet has no property to
  read, and the generator refuses it.
- A change of meaning is a new name with a new token; the old one cannot hold the old meaning.
- **The tests of `tokens/` and `docs/` read the names in use:** `resolve` and `permutations` leave the old
  ones out, or one old style breaks 41 tests.

## What is no token

No code waits for these. The ways of the design, choice 7 of
`.ai-docs/reports/designs/2026-12-30-what-a-version-promises.md`:

- A value of `context` or of `motion`: two values over the same files (tried). Of `medium` too, and
  `isUndrawn` of `cmd/generate` names the old one, or the style sheet stops (tried).
- An attribute, a member of a result or of the views, a font family, an address: two of each (not tried). For
  a member of a style whose name the format takes, no old one is
  kept: a break that the changelog explains (ADRs 0135 and 0172).
- A member of `$extensions` in the files of the tokens: its schema is closed and `$deprecated` marks a token
  alone, so the schema takes both members for one major version, and its words say which one to read (not
  tried; ADR 0172).
- A layer has no second name: it changes only with a break.

## Open points

- What the sync to Figma does with an old name: ADR 0162, "Revisit when".
- **When an old name goes is held by no test:** the first release after 1.0.0 adds it. It refuses an old name
  still there in a greater major than the one of its line under "Deprecated", one gone in the same major or
  with no line, and a line "Deprecated" in a minor version or a patch. Until then an item under
  "Deprecated" with no token is seen by nobody.
