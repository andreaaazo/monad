<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0061. What Claude knows of monados is one `monados/CLAUDE.md` and `claude_docs/`, and skills come only when the user asks (supersedes 0058)

- Status: Superseded by 0084
- Supersedes: 0058
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

ADR 0058 kept everything of Claude in `monados/CLAUDE.md` and `claude_docs/`, and
rejected new skills. On 2026-12-16 the user asked for two: one that audits the CI/CD
and the DevOps of the repo against the best practice of the day, and one that implements
what the user approves from it.

## Decision

- What Claude knows of monados is one `CLAUDE.md`, in `monados/`, and `claude_docs/`
  (the user decided). There is no other `CLAUDE.md`, and no settings or hooks of Claude
  Code.
- A skill is added or changed only when the user asks for it, in
  `monados/.claude/skills/` (the user decided). The first two so made are
  `/devops-analizza` and `/devops-implementa`.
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
| Skills that Claude adds or changes on its own (`/allinea`, `/registra`, `/stato`, `task verify` in `/consegna`) | a skill comes only when the user asks for it (the user decided) |

## Consequences

- Started from the root of the repo, `monados/CLAUDE.md` and the skills load only with
  the first file read or edited under `monados/`. Started in `monados/`, both load at
  once.
- Long tests, commits and sudo are kept off by the rules of `monados/CLAUDE.md` only,
  not by the permissions of Claude Code.
- A doc behind its code, or past its limit, is found only when Claude runs the checks.
- `/devops-implementa` edits files outside `monados/` (`.github/`, the root
  `Taskfile.yml`, `tools/`), because that is where the CI/CD of the repo lives.
