<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0080. `/devops-analizza` measures before it judges, models the threats of the pipeline, and weighs five proposals in full

- Status: Superseded by 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

`/devops-analizza` read the sources of DORA but had no dimension and no number for them,
so its level 4, "measured and improving", could never be reached. It judged the security
of the pipeline as a list of settings, with no model of who attacks it. And its thirteen
dimensions, with a matrix for every proposal, ran in one context without subagents
(ADR 0065): with `all`, the last ones would go shallow.

## Decision

- The metrics of `.claude/skills/devops-analizza/metrics.md`, each with its command,
  tried on 2026-12-16: the time of CI on a pull request and of monadOS, the failures and
  reruns of each workflow, the four keys of DORA for a personal repo (releases, lead time,
  the reds of monadOS as the change failure rate, the time to restore), and the backlog
  of Renovate. The report keeps them in a table, beside the values of the latest report,
  and a level 4 needs a metric that improved.
- A threat model of the pipeline (assets, adversaries, the paths between them, their
  controls, STRIDE) before dimensions 5 and 6 are judged.
- Boundaries: the machines and their trust at run time belong to `/security-analizza`,
  one failure to `/sre-indaga`.
- Only the five findings worth the most, by value over effort, get the whole analysis;
  each other gets one line in "Next".
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Subagents, one per dimension | rejected by ADR 0065, whose context has not changed |
| A metric for every dimension | most dimensions have no honest number: a level rests on one only where it exists |
| The metrics as a task of the repo | they serve the audit only, and CI has no present use for them (principle 10) |
| The whole analysis for every finding | the context fills, and the last findings go shallow |

## Consequences

- The first audit with metrics has no numbers to compare with; the next one does.
- The lead time needs `jq` on the PC, as `claude_docs/sources.md` does for GitLab.
