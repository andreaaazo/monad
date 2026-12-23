<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# cmd

The commands of the module. Today one, `cmd/generate/`, which derives the neutral tokens.

## cmd/generate

- `generate DIRECTORY` prints the token file that the neutral rule of that folder derives. It
  writes no file: `scripts/generate` writes it, or compares it, so a failed run never leaves
  a half-written one.
- **It only wires,** and it is the one place of the code that knows the names of our files:
  the rule, the resolver document and the generated file. `internal/dtcg` reads and writes,
  `internal/ramp` derives (principle 12).
- It never opens the file it makes, so a broken or missing one is made again, and its output
  is never its own input. The test gives it a file that names one more step: the output stays
  the same.
- It prints nothing on a failure, and names the step that failed with its cause. `go run`
  turns every failure into exit 1, so the command has no other status.
- `run` takes the arguments and the output, so its tests need no process. One test runs
  `main`, as the test program started again: were its exit status 0 on a failure,
  `scripts/generate` would replace the file with an empty one.
- A test compares the generated file with what the rule gives, as `task generate:check`
  does: no test runs that script, and a check that never fails says nothing.

## Open points
