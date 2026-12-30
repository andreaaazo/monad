<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0168. A folder of working papers says itself that no check reads it

- Status: Accepted
- Date: 2026-12-30
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- The scripts a report keeps are papers of their day. The settings of Ruff and of Biome and
  `scripts/test/unit` named their folder, to leave it out. No code may name it (ADR 0002, the user
  decided).
- They left out the lint and the tests, not the format: four such scripts turned `main` red for that
  alone, on 2026-12-30.
- `claude_docs/reports/plans/2026-12-30-the-structure-said-with-less.md`, proposal 1.

## Drivers

1. Orthogonal, and ADR 0002: a folder moves, and no code changes.
2. Verifiable: code left out by mistake shows.
3. Minimal.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | three places name it, the format none | each tool in its own way | 10 lines |
| An attribute, `-check` | none does (trial) | one line, beside what it leaves out | a pathspec in 18 scripts |
| `export-ignore`, already there | none does | code out of the archives goes unread | no new word |
| Other names for these files | none does | nothing is left out | 412 Python files renamed |

## Decision

- Chosen: the attribute. `* -check` in the `.gitattributes` of the folder; each script of
  `../tools/checks/` that lists files, and `scripts/test/unit`, leave out `attr:-check`.
- It wins on 1 and 2, and loses on 3.
- They shut out the attributes of the user and of the system, and a `GIT_LITERAL_PATHSPECS` that
  would turn the mark off (principle 6).
- A marked folder is in no archive either: what ships is checked.
- Out of its reach: Go, whose test of the fonts reads the whole repository, and REUSE.
- `claude_docs/reports/` ships, so it has no mark: its one script passes the lint, and a test kept
  there would now run.
- A two-way door: a revert undoes it.
- Details: `claude_docs/topics/ci/checks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | `main` red for a format | no paper held a script |
| `export-ignore` | 2 | above | the two sets were one by nature |
| Other names | 3 | a report is never rewritten | they were few |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A mark on code: its checks pass with nothing read | what is marked and ships is red | `test_what_no_check_reads_is_in_no_archive`; a mark on `monados/` (trial) |
| The machine marks too | shut out | the tests, for the user's; a trial, for the system's; `.git/info/attributes` still gets in |
| A new script forgets the mark | the test finds each `fmt` and `lint` by itself | 17 red before the change |

## Confirmation

- `test_a_folder_that_says_so_is_left_out_of_each_check` of `../tools/checks/scripts/`, and
  `scripts/test/test_unit.py`: an invented folder, read without the mark and left out with it.

## Critique

- One critic, six findings, five accepted. The strongest: one word turns off almost every check in
  silence. So what is marked may not ship, and only the repository marks.

## Revisit when

- A folder needs one check and not another: the word would then name which.
