<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# monad-yamlfmt

The YAML formatter of the repo, `../tools/monad-yamlfmt/`. A part of
`claude_docs/topics/ci.md`.

## What it does

- It is a Go program on `google/yamlfmt`, with four stages: yamlfmt; `structural`, which
  runs the fixers on the tree, then yamlfmt again; `scalarlayout`; `documentend`.
- It refuses a result that changes what the YAML means, and then writes nothing.
- yamllint checks what it writes, both strict: so the jobs of a workflow are in
  alphabetical order, and `on` is quoted.
- The YAML tasks build it first; its tests run in the root `task test:unit`.
- Its settings are `../tools/checks/config/yaml/monad-yamlfmt.yml`. A rule that works with
  one value only is refused with any other (`internal/config/validation.go`).

## The blocks

- A `|` or `>` block keeps the style and the lines of its author, and only its indentation
  changes (ADR 0090). One `>` is filled again to `max_line_length`: a single paragraph with
  no two blanks in a row. A longer line of any other stays, for yamllint to refuse.
- yamlfmt 0.21.0, its last release, breaks blocks in five ways (its pinned source). Each
  workaround is in one place, since no setting avoids it but in the second row:

| yamlfmt | Here |
| --- | --- |
| `trim_trailing_whitespace` drops the last line break of the file | `yamlfmtadapter` trims by itself, and never passes that setting |
| it counts the breaks of a `>` from the start of its value, so it adds or drops lines | `scan_folded_as_literal` must be true: its own mode that copies the lines |
| it breaks a long line only past the width, so yamllint refuses what is left, and in a `>` even where a break is data | `yamlfmtadapter` never passes `max_line_length`: only `scalarlayout` fills |
| it drops the line break that opens a block, unless its header has a comment | `internal/blockscalar` doubles it before each encoding |
| it moves a list element by two columns, whatever the indentation, so `\|4` is wrong there | `structural` encodes with two |

- `documentend` drops the blank lines at the end of a document only when the verifier says
  they are not data, as they are under `|+`. `scalarlayout` reads from the tree which lines
  open a `>`, so it leaves alone the YAML a `|` holds.
- `internal/composition/blocks_test.go` formats 3588 documents, each form of a block in ten
  places: same data, and the same file the second time. An update of yamlfmt that repairs a
  fault turns it red where the workaround is now wrong.

## Open points

- A comment after the last value, of any kind, is not stable: the encoder puts a blank line
  before it on the second pass, which yamllint refuses, and has no setting for it. After
  blank lines kept by `|+` or `>+`, the file is refused.
- yamllint wants the text of a `- |` at four columns and the formatter writes it at two, so
  no such file passes `task check` (trial), as before for one before another element. Which
  of the two yields is a decision of its own (the manager session, on delegation of the
  user, 2026-12-25), due with the first file of the repo that has one: today none does.
- yamllint refuses a block that holds a blank line or an indented one, wherever it is
  (`empty-lines`, `check-multi-line-strings`), though the formatter accepts it.
- A block with a space at the end of a line is refused, since the trim would change it.
- `retain_line_breaks` and `retain_line_breaks_single`, off in the repo, write comments into
  the blocks: a file with no last line break that ends with a block is refused.
- With an `indent` other than two, a block with a written indentation in a list is refused.
