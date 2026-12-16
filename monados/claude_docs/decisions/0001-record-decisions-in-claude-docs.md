<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0001. Claude's knowledge of monados lives in `claude_docs/`

- Status: Superseded by 0086
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

Everything Claude knew of monados was in one `monados/CLAUDE.md` of 3114 lines: the
state of each part, the reasons and the rejected alternatives, mixed. Claude Code loads
a `CLAUDE.md` whole in every session, and Anthropic advises less than 200 lines per
file, because a longer one costs context and lowers adherence.

## Decision

- `monados/CLAUDE.md` holds only what every session needs, and says where to look for
  the rest.
- `claude_docs/code/` describes each path of monados as it is today,
  `claude_docs/topics/` what spans several folders, `claude_docs/decisions/` the
  decisions, as ADRs listed in a register that only grows.
- Everything stays inside `monados/` (the user decided).
- Claude keeps these docs in line by itself, by the rules of `claude_docs/README.md`.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| One `CLAUDE.md` with everything | more than 15 times the advised size: it costs context in every session and lowers adherence |
| A chronological diary of the work | it repeats `git log` and the ADRs, and goes stale without anyone noticing; the register of the ADRs is the history (the user decided) |
| A `CLAUDE.md` in each slice, or `.claude/rules/` | the user wants the docs in one place, `claude_docs/` |
| Docs outside `monados/` | they are about monados only (the user decided) |
| `@` imports of the docs in `CLAUDE.md` | an imported file loads whole at the start of every session, so it saves no context |

## Consequences

- `monados/CLAUDE.md` loads at the start only when Claude Code starts in `monados/`;
  started from the root of the repo, it loads with the first file read under `monados/`.
- The old file is in git: `monados/CLAUDE.md` before this change.
