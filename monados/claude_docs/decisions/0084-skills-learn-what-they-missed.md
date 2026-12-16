<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0084. What Claude knows of monados is one `monados/CLAUDE.md` and `claude_docs/`, skills come when the user asks, and a skill learns what it missed (supersedes 0061)

- Status: Superseded by 0086
- Supersedes: 0061
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

ADR 0061 let a skill change only when the user asked. The user wants the skills to act
as the best engineers in their field, and such a team updates its review guidelines
after each miss. Under ADR 0061 a fault that a skill missed, and the user found, stayed
out of the skill until the user asked again, so the next run could miss it too.

## Decision

- What Claude knows of monados is one `CLAUDE.md`, in `monados/`, and `claude_docs/`
  (the user decided). There is no other `CLAUDE.md`, and no settings or hooks of Claude
  Code.
- A skill is added, or its structure changed, only when the user asks for it, in
  `monados/.claude/skills/` (the user decided).
- A skill learns what it missed (the user decided): a fault that a skill should have
  found, and the user found instead, goes into the bar of that skill, its checklist or
  its phases, with its source, in the same turn and without being asked. Its ADR is
  needed only when the structure of the skill changes.
- What the harness or CI could enforce is written as a rule, or as a check that Claude
  runs, in "Checks" of `claude_docs/README.md`.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A `CLAUDE.md` in the root of the repo, for the rules of the whole repo | one `CLAUDE.md` only, in `monados/` (the user decided) |
| Permissions in `.claude/settings.json`: ask before a long test, deny commit, push and sudo | not wanted by the user |
| Hooks that name the doc of a file Claude reads, or list the docs behind their code at the start | not wanted by the user |
| A check of `claude_docs/` in `task check`, and so in CI | not wanted by the user |
| Skills that Claude adds, or whose structure it changes, on its own (`/allinea`, `/registra`, `/stato`) | a skill and its structure come only when the user asks for it (the user decided) |
| A miss kept out of the skill until the user asks, as in ADR 0061 | the next run could miss it again |

## Consequences

- Started from the root of the repo, `monados/CLAUDE.md` and the skills load only with
  the first file read or edited under `monados/`. Started in `monados/`, both load at
  once.
- Long tests, commits and sudo are kept off by the rules of `monados/CLAUDE.md` only,
  not by the permissions of Claude Code.
- A doc behind its code, or past its limit, is found only when Claude runs the checks.
- `/devops-implementa` edits files outside `monados/` (`.github/`, the root
  `Taskfile.yml`, `tools/`), because that is where the CI/CD of the repo lives.
- The bar of a skill grows with each miss. Past 500 lines, the length that the
  documentation of the skills recommends for a `SKILL.md`, a checklist is split by
  subject.
