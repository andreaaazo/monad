<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0067. Every skill follows the structure and the principles of the DevOps skills

- Status: Superseded by 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

`/progetta`, `/implementa`, `/revisiona`, `/consegna` and `/spiega` were short lists,
each in its own shape: no role, no order between the rules, no method for the sources,
no report. `/devops-analizza` and `/devops-implementa` had all of these. The user asked
that every other skill be very close to them, in structure and principles.

## Decision

- Every skill has `disable-model-invocation: true`, and
  `disallowed-tools: Agent WebFetch` (ADR 0065) (the user decided).
- An analysis (`/devops-analizza`, `/progetta`, `/revisiona`) has a role and its bar,
  the precedence, the sources, its phases, a report kept in `claude_docs/reports/`
  (ADR 0066), and a short reply in Italian that names the next skill.
- A skill that changes the repo (`/devops-implementa`, `/implementa`, `/consegna`)
  reads and verifies before it writes, follows the rules of the repo, checks after, and
  reports each point: done or not, verified or not, and how to undo it.
- `/spiega` reads from wide to narrow, and puts into the doc what it had to learn from
  the code.
- The precedence is the same everywhere: a choice of the user, then the principles and
  the design characteristics, then the best practice of the industry. No skill proposes
  again an option an ADR rejected, unless its context changed.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Each skill in its own shape, as before | the same rule was written in a different way in each, and most had no bar and no sources |
| One skill with modes | the user starts each step by its name, and `disable-model-invocation` keeps each step with the user |
| The whole structure in one shared file that the skills read | the structure is the prompt of each skill; only the method of the sources, long and the same for all, lives apart, in `claude_docs/sources.md` |

## Consequences

- The skills are longer, and are read only when the user starts one.
- A change to the shared structure touches every skill, in the same change.
