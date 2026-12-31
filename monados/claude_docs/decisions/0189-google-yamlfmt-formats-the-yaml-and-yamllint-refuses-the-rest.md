<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0189. google/yamlfmt formats the YAML, and yamllint refuses the rest

- Status: Accepted
- Supersedes: 0090
- Date: 2026-12-31
- Area: `ci`
- Decided by: user

## Context

- `../tools/monad-yamlfmt/`, 8,428 lines, wrapped google/yamlfmt to sort keys, choose quotes, fill lines, end each file with `...`,
  and refuse a result that changes the data. The user decided, 2026-12-31: yamlfmt itself, pinned as the other tools.
- On the 56 YAML files the two differ in the `...` and the indentation of 6 lines, not in data or comments (trial, 0.21.0).
  Two-way door.

## Drivers

1. The native mechanism first, from principle 8.
2. The fewest parts, from principle 10.
3. A wrong file is refused, from principle 11.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | no | a Go module | repairs order and quotes, compares the data |
| A. yamlfmt, pinned in `../tools/checks/` | yes | one line and 5 settings | yamllint refuses order and quotes; nothing compares the data |
| B. The program, cut to keys, quotes and data | half | a Go module: those parts alone are 2,199 lines with their tests | as the status quo |
| C. A, and a comparison of the data around `task fmt` | yes | a script and its test | the data too |

## Decision

- Chosen: A. It wins on 1 and 2. It loses the comparison of the data, for the one case of "Risks", and the author sorts keys and
  drops quotes by hand.
- yamllint gives way in two rules:
  - `document-end`, off: yamlfmt has no setting that writes `...`;
  - `check-multi-line-strings`, off, its default: yamlfmt writes the text of `- >-` two columns in, and yamllint wanted four. With it
    on, 0 of 108 forms of a block in a list pass; off, 80 (trial).
- `trim_trailing_whitespace` stays unset: it changed 80 of 324 documents, each good for yamllint; without it, none of those (trial).
- Its `exclude` keeps the two workflows of the release as they are until 2027-01-03.
- Details: `claude_docs/topics/ci/checks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2 | 8,428 lines, 56 files | wrong order came every week |
| B | 2 | as above | the same |
| C | 2 | one case, no file | `task fmt` changed the data of a file |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `task fmt` drops the blank line that opens a block, which is data, and exits 0 | yamllint refuses that file before, never after | a hope. `retain_line_breaks_single` refuses it, but keeps every blank line (trial) |
| One file it cannot parse stops all | it exits 1 and names it | `test_refusals.py`, by `--check` |
| It ignores a setting it does not know (critic) | without any of the 5, a test is red | `test_refusals.py` |

## Confirmation

- `test_refusals.py`: yamlfmt refuses a file not formatted; yamllint, keys out of order and needless quotes.

## Critique

- Strongest objection: `task fmt` loses data in silence where the old program did not, and this text did not say so (important).
  Accepted, and said. Two proofs were of yamllint (important): each setting has its test now.
