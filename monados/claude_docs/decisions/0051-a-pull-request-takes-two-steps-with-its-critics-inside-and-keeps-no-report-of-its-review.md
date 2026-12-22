<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0051. A pull request takes two steps, with its critics inside, and keeps no report of its review

- Status: Accepted
- Supersedes: 0034
- Date: 2026-12-22
- Area: `.claude/skills`
- Decided by: user

## Context

- The secrets took 26 runs of a skill, and #160, two lines of code, five reports. From
  2026-12-20 to 2026-12-22 reports were 66% of the lines written, code and tests 23%
  (`../armorer/` and generated files left out).
- Three merges broke the long tests; the next landed on the red.
- It wins on two lines of ADR 0001 (each analysis keeps its report; at the full level the
  critics of `/revisiona` read the work), and on "in `/revisiona`" of ADR 0022.

## Drivers

1. No fault reaches a deployment unseen (principles 4 and 11).
2. The cost of a change, in runs of a skill: each reads its context again.
3. Essential only (principle 10).

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo, ADR 0034 | a second session judges | 4 to 6 runs (counted) | a report a run |
| Critics inside `/implementa` and `/progetta` | the same critics; the author judges | 2 runs | a file git ignores |
| The same, with `/revisiona` on critical parts | a second session where it weighs most | 3 or 4 runs there | the same file |

## Decision

- Chosen: the critics inside.
  - `/implementa` launches its critics, makes their fixes, and leaves a handover for
    `/consegna`; `/progetta` does the same with a design.
  - A design is due only for a one-way door, or in a critical part with more than one real
    solution. The full level is what its row lists.
  - A pull request holds at most 1000 changed lines, tests included.
  - While the long tests are red on the default branch, the skills merge only the repair.
- Why it wins: driver 2. The price on driver 1: in 56 reviews the critics found 17 of 19
  blocking faults (two name no finder), and the reviewer alone 35 of 206 important ones.
- Details: `claude_docs/skills.md`, `claude_docs/critique.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 2 and 3 | the counts above | the second session found blocking faults alone |
| `/revisiona` on critical parts | driver 2 | the user chose two steps; it stays on request | a fault of a critical part escapes |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The author dismisses a true finding | it goes back to its critic, then to the user | the count in the pull request |
| Renovate merges on red by itself | none here: a check of CI, for `/devops-analizza` | none yet |
| A critical path judged normal | `/consegna` sets the level again | a hope |

## Confirmation

- "Escapes" of `claude_docs/skills.md` over the next five works: more than before bring back
  the separate review.

## Critique

- One critic: the rule on red does not bind Renovate, which merged #167 and #188 on it.
  Accepted: said above, and an open point of `claude_docs/skills.md`.

## Consequences

- The reports written before stay; a work begun before ships its own.
