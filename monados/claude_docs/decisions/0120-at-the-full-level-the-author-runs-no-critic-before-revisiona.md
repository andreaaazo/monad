<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0120. At the full level, `/progetta` and `/implementa` run no critic of their own: the two critics of `/revisiona` read the work

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- At the full level, `/progetta` ran `Plan` then a critic, and `/implementa` a mutation
  trial then a critic, each followed by a `/revisiona` of two critics: three readers.
  The design `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`,
  choice C3, and its "To decide" 1, which the user answered yes on 2026-12-17. One
  critic cost 230,374 tokens and 13 minutes on 2026-12-16 (`claude_docs/critique.md`).
  It changes the line of ADR 0103, Q9, under which the implementation report holds the
  critique: at full it is the report of `/revisiona`. This ADR comes with increment 3.

## Drivers

1. Precision, from principle 11: the author never approves its own work.
2. Saving, from the user's request and principle 10.

## Options

| Option | Precision | Saving |
| --- | --- | --- |
| Status quo: the author's critic, then `/revisiona` of two | three readers | none |
| No author's critic at full; `Plan` and the mutation trial stay; `/revisiona` of two follows | two readers, by halves of the checklist, not anchored on the author | one critic a full run |
| No `/revisiona` at full, the author's critic only | one reader | two critics |

## Decision

- Chosen: the second option. `/progetta` and `/implementa` launch their critic at the
  normal level only, and at full name `/revisiona` of the design or of the code, whose two
  critics read it before `/consegna`. `/devops-implementa` keeps its critic at full: the
  checklist of `/revisiona` holds no bar of the pipeline.
- Why it wins: two independent readers remain, and the one dropped read the same work
  first. It loses one reader, accepted as the two that remain split the checklist.
- Details: `claude_docs/skills.md` ("Subagents").

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | saving | a critic is the largest subagent cost (`critique.md`) | an escape at full |
| No `/revisiona` at full | precision | one reader where a machine can stop | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A design at full reaches `/implementa` unread | `/implementa` stops on a design at full with no `design-<subject>` review | none: text, read by the critic of each change of a skill |
| An ADR at full claims a critique no critic made | it is marked `PENDING` until `/revisiona` | `claude_docs/checks --open-points` lists it |
| `/consegna` ships a full change no critic read | it stops on a change with no review that its level asks | its gates |

## Confirmation

- None by a check: the critic of a skill is text, read by the critic of each change of
  `.claude/skills/` (ADR 0111).

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-cost-and-speed-of-the-skills-3.md`,
  "Independent critique", found a design at full able to reach `/implementa` unread
  (finding 1), the "Critique" of an ADR at full with no owner (finding 2) and ADR 0103
  unnamed (finding 6), all accepted: the gate of `/implementa`, `PENDING`, the Context.

## Consequences

- A full run costs one critic less; `/revisiona` is its only critique.

## Revisit when

- An escape is traced to a full run.
