<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0034. A work gets at most two reviews, and "ready with fixes" ends one with important findings

- Status: Superseded by 0051
- Date: 2026-12-20
- Area: `.claude/skills`
- Decided by: Claude, approved by user

## Context

- A review said "not ready" while one important finding stood, a doc of `claude_docs/`
  among them, with no limit on rounds: two designs got four reviews each, and the code of
  TLP fifteen, one with a blocking finding.
- Analysis: `claude_docs/reports/studies/2026-12-20-review-rounds-that-do-not-end.md`.

## Drivers

1. No fault reaches a deployment unseen (principles 4 and 11).
2. Each review ends in a decision (principle 14).
3. The cost of each run (`claude_docs/skills/learning.md`, "The measure").

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | every fix read again | 4 and 15 rounds, verified | highest, inferred |
| One review | a wrong fix ships unread, verified | yes | lowest |
| Three at most | as two | round 3 found as much as round 1, verified | high |
| Two at most, "ready with fixes" | a blocking fix read once more | yes | low, inferred |

## Decision

- Chosen: two at most. "Ready with fixes" while an important finding stands, each with
  its fix and check, made with no new review. The second review follows "not ready", on
  its findings and the diff. What stands then goes to the user, who may have the fix of a
  blocking finding in code reread alone. A fact of `claude_docs/` out of line is minor, and so is
  a detail of a design that a named test of its increment catches.
- Why it wins: drivers 2 and 3, as Google's "LGTM with comments" and escalation do; on
  driver 1 an important fix is not reread, held by its check and the verify.
- Details: `claude_docs/skills.md`, "The flow"; the "Scale of gravity" of
  `.claude/skills/revisiona/checklist.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | the study, "Evidence" | each round found less |
| One review | driver 1 | a fix brought a `repair` over the good copy | a test proved each fix |
| Three at most | driver 2 | important findings 8, 9, 8, 13 | a round converged |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An important fix made wrong | its check, seen to fail first | the verify of CI |
| A fault outside the diff of a second review | for a design, the review of its code | that review |
| A fact of `claude_docs/` stays wrong | listed as minor | a hope |

## Confirmation

- A third review of one work that the user did not ask for: the retrospective of
  `/staff-pianifica claude_docs` counts the reviews of each subject. No case of
  `claude_docs/evals/`: it measures what a review finds, not the rounds.

## Critique

- The study above: the strongest objection, a blocking fix shipped unread after a second
  review, was accepted: in code the user may have it reread alone.

## Consequences

- An increment may carry the fixes of its design review, which the design never shows.

## Revisit when

- An escape traces back to a fix made under "ready with fixes".
