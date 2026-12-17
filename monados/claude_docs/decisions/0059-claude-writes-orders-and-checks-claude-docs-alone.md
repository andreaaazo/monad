<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0059. Claude writes, orders and checks `claude_docs/` alone

- Status: Superseded by 0086
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

The user wants Claude to find at once the context a request needs, and to keep
`claude_docs/` by itself as it grows, without the help of the user.

## Decision

- Claude writes, orders and checks `claude_docs/` alone, and the user does not edit it
  (the user decided).
- Claude runs the "Checks" of `claude_docs/README.md` at the first task of a session in
  monados, and before it ends a turn that wrote there. It fixes what they print in the
  same turn.
- Claude orders the folder as it grows: it splits, moves, merges and deletes docs, by
  "Order" of `claude_docs/README.md`.
- What a session had to read in the code because the doc did not say it goes into that
  doc, so the next session reads it there.
- A change to how the folder is made is Claude's decision, recorded as an ADR of the
  area `claude_docs` with "Decided by: Claude".
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The user reviews every change to `claude_docs/` | the user does not want to edit or review it (the user decided) |
| Claude writes there only when asked | the docs fall behind the code, and each session reads the code again |

## Consequences

- Claude's own decisions on the folder are in the register like those of the user.
- Nobody else reads the docs, so only the "Checks", and the source named for each fact,
  keep them right.
- "Dimmi soltanto" and "non modificare" still cover the folder, as `monados/CLAUDE.md`
  says: the decision is recorded once the user lets Claude edit.
