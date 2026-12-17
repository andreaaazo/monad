<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0082. `/revisiona` reviews a design before it is implemented

- Status: Superseded by 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

In a large engineering company a design is reviewed before any code is written. In
monados the report of `/progetta` went straight to `/implementa`, and no second reading
judged it.

## Decision

- `/revisiona` takes the path of a report of `claude_docs/reports/designs/` too, and
  reviews it as a design review: every option verified on its source, the runner-up
  argued, each one-way door given its plan, the non-goals, the level of each test, the
  plan complete and in order, then its bar (`.claude/skills/revisiona/checklist.md`)
  over what the design will write.
- Its report is of the kind `reviews` (ADR 0078), with the subject `design-<subject>`.
- `/progetta` answers each finding of the latest design review of its subject, and names
  `/revisiona` on its report before `/implementa`.
- `/implementa` does not implement a design whose latest review says "not ready": it
  stops and names `/progetta`.
- The review stays the user's choice: a design with no review is implemented as before.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A design review on every design, enforced | the user starts each skill (ADR 0067), and a small design does not need one |
| A skill of its own for design reviews | the bar is the one of `/revisiona`, and a copy would drift (principle 9) |

## Consequences

- A design that is reviewed costs one more run before the code.
- The subjects of a review are those of ADR 0078 and `design-<subject>`.
