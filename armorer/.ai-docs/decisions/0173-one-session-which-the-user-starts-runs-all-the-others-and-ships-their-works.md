<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0173. One session, which the user starts, runs all the others and ships their works

- Status: Accepted
- Date: 2026-12-31
- Area: `.claude/skills`
- Decided by: user

## Context

- From 2026-12-24 one session stood in for the user: it started the skills, answered, shipped the works and closed the sessions. The user asked for a skill that does the same, in both projects (2026-12-31).
- This ADR wins, for that session alone, on ADR 0001, "each skill started by the user"; on ADR 0017, "The user commits and signs what ships", which said that publishing by Claude would win if "the user let Claude push"; and on the same rule of `CLAUDE.md` and `AGENTS.md`.
- That day a session told by message that it could push stopped, rightly: what a peer reports is no yes of the user.

## Drivers

1. The user comes back to finished works, with nothing to answer.
2. No permission wider than its use, nor taken on the word of another session.
3. Nothing is lost when a session is closed (principle 11).

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo: the user starts, answers and ships | each work waits for the user | the user alone | the user looks |
| **One session ships for all** (chosen) | yes | one session, started by the user, until its report | its list before each close |
| Each session ships its own work | yes | every session may push | each sees its own work only |

## Decision

- Chosen: `/manager-gestisci`. The user starts it; it starts the others, which end at their commit.
- What it may never do is in "What starting this skill allows" of the skill.
- Why it wins: it alone meets the first two drivers. It loses the eyes of the user before a merge, accepted: a commit is reverted, and what cannot be undone stays theirs.
- Details: `.ai-docs/skills.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | driver 1 | the user had the time of each answer |
| Each session ships | driver 2 | the forge told a session from the user |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It decides what the user would not | their choices win; the report says what it decided | a hope |
| A work is lost with its session | "Close": the default branch compared with the work, then the notes saved | #501 to #503, closed so, none lost |
| Two managers at once | "The board" stops the second | a hope |
| It acts on a false fact | each fact that carries a choice is read that day | a hope |

## Confirmation

- None: no check reads a skill. The forge still asks its checks of every pull request.

## Critique

- Two critics, normal level, 15 findings, all accepted. The strongest, both blocking: a one-way door could merge on the word of the manager, and its delivery dropped the gates of `/consegna`. Now the first waits for the user, and those gates hold.

## Consequences

- Every session already holds the rights of the user on the forge: words alone keep the others from a push.
