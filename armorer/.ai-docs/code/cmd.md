<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# cmd

The commands of the module. Today one, `cmd/generate/`, which derives the generated files.

## cmd/generate

- `generate DIRECTORY FILE` prints one generated file of that folder of tokens. `FILE` is its
  path inside the folder: `generated/neutral.tokens.json`, the steps that the neutral rule
  derives, or `generated/armorer.css`, the style sheet. It writes no file: `scripts/generate`
  writes it, or compares it, so a failed run never leaves a half-written one.
- **It only wires,** and it is the one place of the code that knows the names of our files: the
  rule, the resolver document, the generated files, and for the style sheet its layer, its
  modifiers, the medium that is paper, its ground and its ink. `internal/dtcg` reads and writes
  tokens, `internal/ramp` derives, `internal/css` writes the style sheet (principle 12).
- It never opens the file it makes, so a broken or missing one is made again, and its output
  is never its own input. The test gives it a file that names one more step: the output stays
  the same.
- **What the style sheet leaves out is named here,** and the rest goes to `internal/css`, which
  refuses by name what has no form: a new medium, and what is no colour in a window or on a sheet.
  A new group of colours is written, and is seen; a group that only a slide or a cover has is
  dropped unseen, and `TestEachFileHoldsItsOwnKind` of `tokens/` refuses it. Each later work
  crosses its own word out. Left out are:
  - the primitives, which no product reads;
  - the views of a slide and of a cover, since the sheet does not draw them yet. A colour that only
    they change would go unseen, so a test of `tokens/` refuses it;
  - on paper the measures, `layout.*` and `mark.*`: they are of a page composed whole, and every
    web page that prints would get them. On paper alone: the data will give `mark.node` a value in
    a window (ADR 0078), and that day it must stop the generator, not vanish.
- Dropping all that is no colour was shorter, and refused: a new kind of token would vanish.
- It reads the default context and the default medium, the screen, from the document, never
  from a copy here: evidence and product have the same colours today, so a wrong copy would give
  the same file.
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
