<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0167. The checks of a language share one frame of steps

- Status: Accepted
- Date: 2026-12-30
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- `../tools/checks/scripts/` holds 20 `fmt` and `lint`, 4,516 lines. In each, 17 to 93 lines are of
  its language; about 190 are the same: its start, options, tool and list of files.
- One new rule on that list (ADR 0168) changed 17 of them.
- `claude_docs/reports/plans/2026-12-30-the-structure-said-with-less.md`, proposal 4.

## Drivers

1. Reproducible, principle 6: nothing of the machine keeps a tracked file from a check.
2. Minimal: what is the same is written, and tested, once.
3. Modular: a script is read alone, or with one more file.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | shut out 17 times | JavaScript: 424 lines | read alone |
| A sourced file of steps | shut out once, with a test | JavaScript: 87 lines, and 163 for all | two files |
| `hk` 2.19.0 | one line of the user's `config.pkl`, or `hk.exclude` in Git's, left no check, exit 0 (trial) | 15 lines a language (trial), but four keep a script (inferred) | one file, in Pkl |
| `treefmt` | not tried | formatters alone; a check writes, then fails (its docs) | one file |

## Decision

- Chosen: the file of steps, `frame.bash`. A script sources it, defines `usage` and `selects`, and
  its `main` calls `parse_arguments`, `use_config`, `use_tool` and `find_files`, then its tool.
- It wins on 1, and on 2 against the status quo. It loses to `hk` on 2, whose lines cost a
  dependency and a language.
- Steps to call, not a `main` that calls back: a script calls one twice, or leaves it out.
- One language a commit. All nine, tried in a copy: 4,090 lines become 1,190 with the frame, which
  still needs a script known by its first line, the path of `mise`, and for C++ another folder.
- A two-way door: a revert undoes it.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | above | the scripts were two |
| `hk` | 1 | above | one flag shut the machine out, and it knew the mark of ADR 0168 |
| `treefmt` | 2 | above | the lints were formatters |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault in it blinds every language | its test, and the files of each language | of the faults tried, only those of strict mode, `readonly`, `LC_ALL` and `GIT_ATTR_NOSYSTEM` stay green |
| A script says less than before | old and new compared, 36 cases a language | same statuses and files |
| The user's ignore list hides a new file | Git refuses to add it too | once tracked it is read (trial) |

## Confirmation

- `test_frame.py` and `test_refusals.py`, by `refusals:check`.

## Critique

- One critic, eight findings, all accepted. The strongest: a clean CI has none of the settings `hk`
  loses on, and the frame obeys one too. That one hides only files that Git does not track.

## Consequences

- A script started by `sh`, or as `bash fmt` from its folder, stops on an error of Bash.
