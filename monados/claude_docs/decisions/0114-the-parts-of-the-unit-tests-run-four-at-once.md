<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0114. The parts of the unit tests run four at once

- Status: Accepted
- Date: 2026-12-25
- Area: `scripts/test`, `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- Test took 363 to 599 s in the green runs of `main` on 2026-12-25, past our 330 s; the
  speed of the runner sets most of it.
- `scripts/test/unit` ran its parts in a row: nix-unit 120 to 205 s, the secrets 50 to 86,
  `test-seal` 27 to 39.
- Analysis: `claude_docs/reports/quality/2026-12-25-all.md`, proposal 5, part E.

## Drivers

1. Test under 330 s in CI.
2. Every red named, its log whole, none by chance.
3. The memory of the PC.
4. One command on the PC and in CI (principle 14).

## Options

| Option | Time | Reds | Memory | One command |
| --- | --- | --- | --- | --- |
| Status quo | 508 s, median | all | 1.9 GB | yes |
| A. Four at once, in the script | 354 s, median of 10 | all | 3.6 GB | yes |
| B. The `deps` of go-task | as A | the first only (trial) | as A | yes |
| C. A CI job for each part | the longest part | all | n/a | no |
| D. Less in `test-seal` | 30 s less at most | a proof lost | 1.9 GB | yes |

## Decision

- Chosen: A. At most four parts, the processors of the runner, each in its process group;
  nix-unit is two of them, its groups of tests taken in turn.
- A log comes whole when its part ends; those of the reds last, the first to fall at the end.
- Interrupted, it shows the reds and what still ran, then ends every group.
- Why it wins: B, the native way, names one red and leaves children alive.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | 14 green runs | the runner were faster |
| B | driver 2 | go-task 3.55.0 (trial) | it named each red and ended each group |
| C | driver 4, 35 s of setup a job | the log of Test | a part passed 330 s |
| D | driver 2 | its 170 runs are the cuts it proves | the program ran faster |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test with a time limit falls on a busy runner | timed Go tests use a false clock; the others have 60 s for 6 | the ten runs |
| A cancelled job shows nothing | each red is named as it falls | not tried on GitHub |

## Confirmation

- `test_unit.py`; ten runs of Test in its pull request, all green, 273 to 401 s: driver 1
  is not met yet.

## Critique

- Strongest objection: interrupted, it named neither the reds nor a part that hung
  (important). Accepted: it does. A Go test gave a shell one second: it waits now.

## Consequences

- A test waits for what it needs, never for a fixed time, and never reads the terminal.

## Revisit when

- Next, for driver 1: `test-seal` first of the builds, then the rest of `test:unit` at once.
