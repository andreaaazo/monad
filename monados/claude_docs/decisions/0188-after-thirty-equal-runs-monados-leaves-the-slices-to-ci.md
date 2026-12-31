<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0188. After thirty equal runs monadOS leaves the slices to the CI of the same commit

- Status: Accepted
- Date: 2026-12-31
- Area: `ci`, `release`
- Decided by: user

## Context

- `stable` wants the `Gate` of CI and `monadOS Gate` on one commit. CI tests each slice changed or not known to pass (ADR 0166);
  monadOS tests them all again: 2,603 of the 4,075 machine minutes of 8 runs.
- In 34 runs before ADR 0166, monadOS alone had four reds of a slice, each green elsewhere on the same derivation.
- The user decided, 2026-12-31: monadOS stops, but only after 30 equal runs. Until then ADR 0056 holds. Not built yet.
- Analysis: `claude_docs/reports/devops/2026-12-30-the-runs-of-main-that-pile-up.md`, proposal 3. Two-way door.

## Drivers

1. Nothing untested reaches `stable`, from principle 11.
2. No test runs twice on one derivation, from principle 14.
3. The fewest parts, from principle 10.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | holds | no | nothing |
| A. No slice in monadOS, after 30 equal runs | the 30 say what is lost | yes | two jobs fewer |
| B. A today | not known: 8 runs since ADR 0166 | yes | as A |
| C. Every slice once a week | holds, late | nearly | a trigger, and a red no push may close |

## Decision

- Chosen: A. The hosts, the ISO and the benchmarks stay in monadOS.
- A run is equal when each slice red in monadOS, at any attempt, is red in the CI of the same commit too, and monadOS tested every
  slice. It counts once both ended, not cancelled. A slice red in monadOS alone starts the count again.
- The command that counts them: `claude_docs/topics/ci/thirty-runs.md`.
- `/devops-analizza` counts them, first by 2027-01-15, and tells the user at 30: 8 on 2026-12-31.
- Then `/devops-implementa` builds it, on one condition: a change of what runs or picks the tests marks every slice changed: the
  files that `runs_the_tests` of `../scripts/ci/alert` names, `scripts/test/changed` and `tests/changed.nix`.
- Details: `claude_docs/topics/release.md`, "Open points".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | the minutes | the 30 never come |
| B | 1 | the 4 reds | the 30 were there |
| C | 3 | its red needs an alert of its own | reds by chance came often |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Nobody counts | a date | a hope |
| A red by chance is seen less | the 30 runs | their count |
| ADR 0166 leaves out a test that last passed, since "monadOS runs all": after A nothing runs it until its derivation changes | the 30 runs | their count |

## Confirmation

- `tools/maps` wants every slice in monadOS until then.

## Critique

- Strongest objection: the count said "equal" for a slice re-run to green, for a run that tested none and for an answer GitHub
  refused (important). Fixed: it reads every attempt, prints how many slices ran and stops on an error; the 8 stand.
- C keeps the mitigation of 0166 (runner-up). Held: the user chose A.
