<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# cmd

The commands of the module. Today one, `cmd/generate/`, which derives the generated files.

## cmd/generate

- `generate DIRECTORY FILE` prints one generated file of that folder of tokens. `FILE` is its
  path inside the folder: `generated/neutral.tokens.json`, the steps that the neutral rule
  derives; `generated/armorer.css`, the style sheet; or `generated/armorer.views.json`, the
  roles resolved in every view. It writes no file: `scripts/generate` writes it, or compares
  it, so a failed run never leaves a half-written one.
- **It only wires,** and it is the one place of the code that knows the names of our files: the
  rule, the resolver document, the generated files, the three modifiers, for the style sheet its
  layer, the media that are a narrow window and paper, its ground and its ink, and for the views
  the address of their schema. `internal/dtcg` reads and writes tokens, `internal/ramp` derives,
  `internal/css` writes the style sheet, `internal/views` the views (principle 12).
- It never opens the file it makes, so a broken or missing one is made again, and its output
  is never its own input. The test gives it a file that names one more step: the output stays
  the same.
- **What the generated files leave out is named here,** in one list for each file, by the start of
  the path (ADR 0120). The two are equal today: what a work adds to each is in
  `.ai-docs/code/tokens.md`, "The lines of each work". The rest goes to `internal/css`, which writes
  a length and a line and refuses by name any other type, and to `internal/views`, which refuses all
  that is no colour. No test sees the two lists swapped, until a group enters one file alone. A new
  medium is refused by `internal/css` alone; the views are written with it, and the tests of
  `tokens/` stop it. A new group of colours is written, and is seen; a group that only a slide or a
  cover has is dropped unseen from the style sheet, and `TestEachFileHoldsItsOwnKind` of `tokens/`
  refuses it. Each later work crosses its own word out. Left out are:
  - the primitives, which no product reads;
  - the measures, `layout.*` and `mark.*`, on a sheet, a slide and a cover: they are of a page
    composed whole, every web page that prints would get them, and the views have no form for them
    yet. This is provisional: `tokens` in the views is made to hold them. On those three alone:
    the data will give `mark.node` a value in a window (ADR 0113), and that day it must stop both
    files, not vanish;
  - from the style sheet alone, the views of a slide and of a cover, since it does not draw them
    yet. A colour that only they change would go unseen there, so a test of `tokens/` refuses it.
- **A narrow window goes to the style sheet with no width** (ADR 0122), so `internal/css` refuses by
  name a value that it changes. It sees only what the sheet holds: a group left out here may differ
  in a narrow window, and nothing says so.
- Dropping all that is no colour was shorter, and refused: a new kind of token would vanish.
- It reads the default context and the default medium, the screen, from the document, never
  from a copy here: evidence and product have the same colours today, so a wrong copy would give
  the same file.
- The views are every choice of the document, with no filter: a slide and a cover too.
- It prints nothing on a failure, and names the step that failed with its cause. `go run`
  turns every failure into exit 1, so the command has no other status.
- `run` takes the arguments and the output, so its tests need no process. One test runs
  `main`, as the test program started again: were its exit status 0 on a failure,
  `scripts/generate` would replace the file with an empty one.
- A test compares each generated file with what its sources give, as `task generate:check`
  does: no test runs that script, and a check that never fails says nothing.
- Another holds the list of that script, and its order, against the files in
  `tokens/generated/`: with the style sheet first, a role on a new step would stop
  `task generate` for good.

## Open points
