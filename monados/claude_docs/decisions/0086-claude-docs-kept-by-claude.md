<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0086. What Claude knows of monados lives in `claude_docs/`, kept by Claude alone, read from wide to narrow, with few ADRs (supersedes 0001, 0059, 0060, 0068, 0084)

- Status: Superseded by 0099
- Supersedes: 0001, 0059, 0060, 0068, 0084
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

On 2026-12-16 the area `claude_docs` had 19 ADRs in 7 days, the most of any area, and
`claude_docs/README.md` was 5 lines under its limit, with three templates and the
"Checks" as Bash to copy. The skills had no doc. The user asked for a folder as ordered
as it can be, and for the analyses worth keeping to be kept. The analysis:
`claude_docs/reports/studies/2026-12-16-skills-and-claude-docs.md`. This ADR merges the
decisions in force on how the folder is made; each choice of the user keeps its mark.

## Decision

- What Claude knows of monados is one `monados/CLAUDE.md`, with what every session
  needs, and `claude_docs/`, inside `monados/` (the user decided). No other `CLAUDE.md`,
  no settings or hooks of Claude Code, no check of the folder in `task check` or CI (the
  user decided).
- Claude writes, orders and checks `claude_docs/` alone, and the user does not edit it
  (the user decided). It splits, moves, merges and deletes docs as the folder grows.
- `code/` holds each path as it is today, `topics/` what no path owns, `skills.md` the
  skills, `decisions/` the ADRs in one register that only grows, `reports/` the photos
  of the analyses (ADR 0087), `templates/` the shape of a new doc, slice or ADR.
- Claude reads from wide to narrow and stops when it knows enough: `CLAUDE.md`,
  `overview.md`, `principles.md`, the doc of the path, the ADRs in force of its area and
  of the areas above it, then the code. A doc in line with its code is trusted.
- `claude_docs/checks` runs the checks: the limits, the SPDX header, the register
  against the ADRs, the slices against their docs, the paths named, and the docs and
  `skills.md` behind their code. Claude runs it at the first task of a session and
  before it ends a turn that wrote here, and fixes what it prints. With
  `--decisions AREA` it lists the ADRs in force of an area, with `--open-points` the
  open points of every doc.
- An ADR only for a decision with real alternatives that the user took, or that is
  costly to undo; any other choice goes into the doc of its path with its reason. When
  the ADRs in force of one subject grow, Claude merges them into one ADR that
  supersedes them.
- An ADR never moves and is never renamed; only its status line and its `Details:`
  line change. The paths in its text are of its date, so the check of the paths named
  leaves out the ADRs, and checks the `Details:` line of each ADR in force.
- The skills, how they are added and how they learn: ADR 0088.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| One `CLAUDE.md` with everything | 3114 lines, more than 15 times the advised size: context in every session, less adherence |
| A diary of the work | it repeats `git log` and the ADRs (the user decided) |
| A `CLAUDE.md` in each slice, `.claude/rules/`, `@` imports, or docs outside `monados/` | the user wants one place; an import loads whole and saves nothing |
| A folder per area with its own register | 30 registers, most of one line, and the numbers ambiguous |
| The user reviews each change to the folder | not wanted by the user |
| Permissions, hooks, or a check in CI | not wanted by the user |
| An ADR for every choice | 19 ADRs in one area in 7 days, most of them choices a doc holds as well |
| Moving the superseded ADRs to an archive folder | an ADR never moves: its links and its register line would break |
| A backlog file of the open points | a second place for each one (principle 9); `--open-points` lists them |
| The checks as Bash in the README | 44 lines to copy by hand, and no linter reads them |

## Consequences

- The ADRs of the area `claude_docs` in force are 0065, 0086, 0087 and 0088.
- `claude_docs/checks` is linted by the Bash linters of `task check`, as any script.
- Started from the root of the repo, `monados/CLAUDE.md` loads with the first file
  read under `monados/`.
- A doc behind its code is found only when Claude runs the checks.
