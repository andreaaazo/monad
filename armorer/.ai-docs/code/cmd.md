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
- **The style sheet takes every token but the primitives,** which no product reads. A new
  group leaves by itself, and is seen; a list of the groups that leave would drop it in
  silence. A token that is no colour stops it: `internal/css` refuses it by name.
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
