<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0016. A work gets at most two reviews and two crits, and "ready with fixes" ends one with important findings

- Status: Accepted
- Date: 2026-12-20
- Area: `.claude/skills`
- Decided by: Claude, approved by user

## Context

- A review said "not ready", and a crit "revise", while one important finding stood, with
  no limit on rounds. The same rule of review ran without end in the operating system of
  the monorepo (the user, 2026-12-20), who asked for the same rules here.
- Analysis: `.ai-docs/reports/studies/2026-12-20-review-and-crit-rounds.md`.

## Drivers

1. No fault reaches what is seen or built unseen (principles 4, 11 and 19).
2. Each review and each crit ends in a decision (principle 14).
3. The cost of each run (`.ai-docs/skills/learning.md`, "The measure").

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | every fix seen again | no limit on rounds, verified | highest, inferred |
| One round | a wrong fix ships unseen, inferred | yes | lowest |
| Three at most | as two | a third round finds new faults, inferred | high |
| Two at most, "ready with fixes" | a blocking fix seen once more | yes | low, inferred |

## Decision

- Chosen: two reviews and two crits at most. "Ready with fixes" while an important
  finding stands, each with its fix and its check or how it will be seen, made with no
  new round. The second round follows "not ready" or "revise", on its findings and their
  fixes. What stands then goes to the user, who may have the fix of a blocking finding in
  what is built looked at alone. In a review, a fact of `.ai-docs/` out of line is minor,
  and so is a detail of a design that a named test of its increment catches.
- Why it wins: drivers 2 and 3, as Google's "LGTM with comments" and escalation do; on
  driver 1 an important fix is not seen again, held by its check and the next gate.
- Details: `.ai-docs/skills.md`, "The flow"; "Gravity and the verdict" of
  `.ai-docs/crit.md`; the "Scale of gravity" of `.claude/skills/revisiona/checklist.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | the rule, with no limit | each round found less |
| One round | driver 1 | a fix of a blocking finding can bring the next | a test proved each fix |
| Three at most | driver 2 | the study, "Why two" | a round converged |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An important fix made wrong | its check, or how it will be seen | the next gate: the crit of what is built, the review, the verify |
| A fault outside the fixes of a second round | for a design, the crit and the review of what is built | those runs |
| A fact of `.ai-docs/` stays wrong | listed as minor | a hope |

## Confirmation

- None by a check: the Verdict of each review and crit says whether it is the first or
  the second round of its work, so a third the user did not ask for shows in its report.
  No case of `.ai-docs/evals/`: it measures what a review or a crit finds, not the rounds.

## Critique

- `.ai-docs/reports/studies/2026-12-20-review-and-crit-rounds.md`: the strongest
  objection, that `/consegna` still asked a crit "ready" after the fixes of one "ready
  with fixes", was accepted: it takes the one that the report of the implementation
  names.

## Consequences

- An increment may carry the fixes of its review, which the design never shows.
- Codex reads the same rules through the links of `.agents/skills/`, restored to links.

## Revisit when

- An escape traces back to a fix made under "ready with fixes".
