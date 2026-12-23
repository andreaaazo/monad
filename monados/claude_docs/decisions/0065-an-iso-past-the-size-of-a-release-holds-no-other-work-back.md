<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0065. An ISO past the size of a release holds no other work back

- Status: Deprecated
- Date: 2026-12-23
- Area: `.claude/skills`
- Decided by: user

## Context

- ADR 0051 says: while the long tests are red on the default branch, the skills merge only
  the repair. This ADR wins on that line, for one red.
- With kitty and its font (ADR 0064) the ISO passes the 2 GiB that GitHub takes, so the
  job ISO is red until the ISO moves to a website of the user, not yet designed.

## Drivers

1. No fault reaches a deployment unseen (principles 4 and 11).
2. The works that are ready ship.

## Options

| Option | Driver 1 | Driver 2 |
| --- | --- | --- |
| Status quo: only the repair is merged | whole | every work waits for the website |
| An exception for the size of the ISO | `test:iso` runs before the size is read, so the other faults still show | nothing waits |
| kitty merged last | whole | only the works open today ship |

## Decision

- Chosen: when only the job ISO is red, with its gate, and its log ends on the size that
  `release:build` refuses, the skills merge the other works.
- Why it wins: driver 2, with driver 1 kept by the log. Any other red still holds.
- Details: `claude_docs/skills.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | the open worktrees | the website were days away |
| kitty merged last | driver 2 | the same | no work followed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A true fault hides behind a red that everyone expects | the exception asks the jobs and the message, not the colour | a hope: `/consegna` reads it |

## Confirmation

- None: a rule of the skills, which no check reads.

## Critique

- The critic of ADR 0064 found the freeze; none read this text.

## Consequences

- `stable` stays where it is, so the machines get nothing until the ISO has its place.

## Revisit when

- The ISO leaves GitHub: this ADR is then deprecated, and its words leave `CLAUDE.md`.
