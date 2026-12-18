<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0001. What Claude knows of the project lives in `CLAUDE.md` and `claude_docs/`, kept by Claude alone, and the skills act as the roles of an engineering company, hold their bar, and get the critique their risk asks for

- Status: Accepted
- Date: 2026-12-18
- Area: `claude_docs`
- Decided by: user

## Context

- The project adopts the harness: one `CLAUDE.md`, the folder `claude_docs/`, the critic
  and the skills of `.claude/`. This ADR records the rules every skill and doc inherits,
  so that each has its reason in the register from the first day.

## Drivers

1. Single source of truth (principle 9): each fact of the project in one doc, the one of
   its path.
2. Current documentation first, never invent (principle 15): every claim with its source,
   read at the pinned version.
3. Fail loud (principle 11): the author never approves its own work.
4. Essential only (principle 10): the critique a change's risk asks for, and no more.

Constraints of the user:
- Claude alone writes `claude_docs/`.
- No other `CLAUDE.md`, no hook, no setting of Claude Code.
- A skill or an agent only when the user asks, and each skill started by the user.
- At most three subagents in a run.
- No `WebFetch`.
- The long tests only in CI.
- A skill, or a rule of `CLAUDE.md`, improves only on the user's yes: Claude proposes the
  line, word for word, and where it goes; the user chooses.
- No tool assumed: the skills and the docs name what to find, and Claude finds the tool.

## Options

| Option | One source | Sourced | Author never judges alone | Essential |
| --- | --- | --- | --- | --- |
| Status quo: no structure, what Claude knows lives in each conversation | none: each session learns again | memory | the author judges | nothing to keep, everything to read again |
| One long `CLAUDE.md` with everything | one place | as written | the author judges | read whole in every session, the longer the less followed |
| `CLAUDE.md` short, `claude_docs/` by path, skills as roles with an independent critic by level | each fact in the doc of its path | every source at its origin (`claude_docs/sources.md`) | a critic with an empty context, by level | one critic at the normal level, up to three at the full one |

## Decision

- Chosen: the third option.
  - `CLAUDE.md` holds what every session needs; `claude_docs/` holds each path of the code
    (`code/`), what no path owns (`topics/`), the ADRs (`decisions/`), the reports
    (`reports/`), the seeded faults (`evals/`) and the shapes (`templates/`). Claude reads
    from wide to narrow and stops when it knows enough.
  - Claude writes, orders and keeps `claude_docs/` alone, in the turn of the change or the
    decision. An ADR only for a decision with real alternatives that the user took, or that
    is costly to undo, argued in one shape ("An argued choice" of `claude_docs/README.md`).
  - Each skill acts as a role of a large engineering company, holds its bar, and is started
    by the user; each analysis keeps its whole report, a photo of its date.
  - Each run has a level, light, normal or full (`claude_docs/critique.md`), which sets its
    critique; at the full level the two critics of `/revisiona` read the work, not a
    critic of its author; a change of the pipeline gets its full critique in
    `/devops-implementa`, by the bar of that skill.
  - A fault a critic caught leaves a lesson, and a fault that escaped a row of "Escapes".
    When no line of the bar covers it, Claude proposes the line that would have caught
    it, in the bar of its skill or in `CLAUDE.md`, and the user chooses
    (`claude_docs/skills/learning.md`).
- Why it wins: it alone keeps each fact in one place and has the work read by someone who
  did not write it. It loses on cost of writing, accepted because every later session reads
  less and trusts more.
- Details: `CLAUDE.md`, `claude_docs/README.md`, `claude_docs/skills.md`,
  `claude_docs/critique.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | one source | each session rebuilds what the last one knew | the project were a single short task |
| One long `CLAUDE.md` | essential | it loads whole in every session, and the longer it is, the less of it is followed | Claude Code read a long file as well as a short one |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A doc drifts from its code | the change rewrites the doc of its path in the same turn; the critic reads "the fidelity of its docs" | a hope between two reviews |
| The critic is wrong with confidence | each verdict reruns its evidence; a rejection needs counter-evidence | the verdicts of each report |
| A level set too low lets a fault pass | the higher of two levels wins; `/consegna` sets it again | a hope; `/revisiona eval` measures the levels |
| A proposal left out lets its class pass again | the report keeps it; when the class comes back, the new proposal names it | a hope |

## Confirmation

- `/revisiona eval` and `/revisiona eval normal`, once the project has a case
  (`claude_docs/evals/README.md`).

## Critique

- `PENDING`: no critic read this ADR in the project yet.

## Consequences

- Every session starts from `CLAUDE.md`; every change costs its doc and, at its level, its
  critique.

## Revisit when

- The user asks for another structure of `claude_docs/` or of the skills.
