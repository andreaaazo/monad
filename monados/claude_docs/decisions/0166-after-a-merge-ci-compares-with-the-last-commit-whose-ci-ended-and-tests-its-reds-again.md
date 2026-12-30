<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0166. After a merge CI compares with the last commit whose CI ended, and tests its reds again

- Status: Accepted
- Date: 2026-12-30
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0128 compares with the last commit whose CI passed whole: one red test, and each push tests again all that changed
  since.
- This wins on its line "A run red, cancelled or not over is not green", for a red run. Two-way door.
- Analysis: `claude_docs/reports/devops/2026-12-30-the-runs-of-main-that-pile-up.md`, proposal 1.

## Drivers

1. Nothing green that is not known to pass, from principle 11: `stable` needs that `Gate`.
2. A push tests, and waits for, only what it can have changed, from principle 14.
3. The fewest parts, from principle 10.

## Options

Machine minutes, replayed on 31 runs of `main`; minutes to the verdict, median and p90, simulated.

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | holds | 9,035; 34 and 53 | nothing new |
| A. The last commit whose CI ended, and what is not green there | holds | 5,949; 28 and 40 | a list between two scripts |
| B. A, with one CI at a time, the last push waiting | holds | a quarter less (simulated); 32 and 45 | a word more |
| C. Any commit where the derivation passed | a later red is lost | 5,424 | a store of derivations |

## Decision

- Chosen: A. The state is the job each test has in a run, by name and end:
  - `(true, boot)`, green: it passed;
  - `(false, boot)`, green: left out, with the derivation of its last pass;
  - any other end, or no job: not known to pass.
- `last-tested` prints the green ones, hosts and slices apart; `test:changed` leaves out only a test named there with the same
  derivation.
- A red of a run that ended after the compared one began counts too, when that one left the test out: no minute more on 36 runs.
- Not compared with: a run cancelled, not over, or with no job of a test.
- Why it wins: driver 2, by 34%; it loses driver 3 by a list.
- Details: `claude_docs/topics/ci/slices.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 2 | `main` were red for minutes, not days |
| B | 2: a later verdict | machines were scarcer than time |
| C | 1; 3: only logs hold a derivation | pushes often went back |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A red, or a test that never ran, passes for green | only a name with a green end counts | `ChainTest`: each list written first |
| The jobs change name: each push looks further back | `tools/maps` wants both names | `test_docs.py` |
| An intermittent test last passed, and is left out | as in 0128: monadOS runs all | a hope |

## Confirmation

- `../scripts/ci/test_last_tested.py`, `scripts/test/test_changed.py`, `tools/maps`.

## Critique

- With pushes that overlap, a red that ended late was lost, and `Gate` turned green. Accepted: late reds count.

## Consequences

- A red can come from a merge older than those the summary covers: it names that test apart.
