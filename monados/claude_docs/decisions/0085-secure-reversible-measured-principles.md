<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0085. Three more principles: secure and private, reversible, measured; and no fact of the code in the principles

- Status: Accepted
- Date: 2026-12-16
- Area: `monados`
- Decided by: Claude, approved by user

## Context

The fifteen principles had no rule for three characteristics of `README.md`: Secure and
Private were one line of principle 5, reversibility lived only in the checklist of
`/revisiona`, and no rule asked a setting chosen for speed to name its measure. Three
facts of the code lived in the principles, where they would go stale. The analysis:
`claude_docs/reports/studies/2026-12-16-skills-and-claude-docs.md`.

## Decision

- Principle 16, secure and private by default: every surface answers a need and a
  threat, never a grab bag of settings; no secret in the repo or the store; a machine
  tells and keeps only what it needs.
- Principle 17, reversible by default: two-way and one-way doors; a one-way change comes
  with its migration plan, its backup, its test before `stable`, and the approval of the
  user.
- Principle 18, measured, not assumed: a setting for speed, size or power names its
  benchmark, or is marked not measured with its source.
- The principles hold rules only. The slices that use the options of others moved to
  `claude_docs/code/modules.md`, the install of mise in CI to `claude_docs/topics/ci.md`,
  and the warnings of today became the rule that `task check` fails on one.
- Details: `claude_docs/principles.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A principle for each characteristic of `README.md` | they are already the bar; a principle says how to meet them |
| A principle on observability | the machines are no fleet; `/sre-indaga` covers a failure |
| A principle of simplicity | principle 10, essential only, holds it |
| The doors left in the checklist of `/revisiona` only | a snippet given without a skill was not bound by them |

## Consequences

- `claude_docs/principles.md` has 297 lines, 3 under its limit: the next principle
  splits it by "Limits" of `claude_docs/README.md`.
- The checklist of `/revisiona` points to principles 16, 17 and 18 and keeps only what
  a review adds to them.
