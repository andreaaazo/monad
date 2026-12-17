<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0058. What Claude knows of monados is one `monados/CLAUDE.md` and `claude_docs/`, nothing else

- Status: Superseded by 0061
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

A review of how Claude loads its knowledge of monados and keeps it in line found two
gaps. Started from the root of the repo, Claude Code loads `monados/CLAUDE.md` and the
skills of `monados/.claude/skills/` only with the first file read or edited under
`monados/` (code.claude.com/docs, the memory and skills pages, read on 2026-12-16).
Nothing finds a doc that the code committed by the user left behind.

## Decision

- What Claude knows of monados is one `CLAUDE.md`, in `monados/`, and `claude_docs/`
  (the user decided).
- Making it better changes only these two: no other `CLAUDE.md`, and nothing else in the
  repo.
- What the harness or CI could enforce is written as a rule or as a check that Claude
  runs, in "Checks" of `claude_docs/README.md`.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A `CLAUDE.md` in the root of the repo, for the rules of the whole repo | one `CLAUDE.md` only, in `monados/` (the user decided) |
| Permissions in `.claude/settings.json`: ask before a long test, deny commit, push and sudo | outside `monados/CLAUDE.md` and `claude_docs/` (the user decided) |
| Hooks that name the doc of a file Claude reads, or list the docs behind their code at the start | outside them (the user decided) |
| A check of `claude_docs/` in `task check`, and so in CI | outside them (the user decided) |
| Changing the skills (`task verify` in `/consegna`, no virtual machine in `/implementa`) or adding new ones | outside them (the user decided) |

## Consequences

- Started from the root of the repo, `monados/CLAUDE.md` and the skills load only with
  the first file read or edited under `monados/`. Grep and Glob are not named as
  triggers in the docs of Claude Code. Started in `monados/`, both load at once.
- Long tests, commits and sudo are kept off by the rules of `monados/CLAUDE.md` only,
  not by the permissions of Claude Code.
- A doc behind its code, or past its limit, is found only when Claude runs the checks.
