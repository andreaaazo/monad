<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0044. VM (slices) has sixty minutes, so the timeouts of its tests fit it

- Status: Superseded by 0056
- Date: 2026-12-21
- Area: `ci`
- Decided by: user

## Context

- `VM (slices)` ran its three tests in turn within 30 minutes, using about 4. Increment
  A of the server's disks adds two VM tests, 5 to 10 minutes each by its design; with
  the 5 minutes of each of today's, their timeouts reach 35.
- A VM test runs only after the merge, so a wrong estimate shows as a red `main`.
- Analysis: `claude_docs/reports/devops/2026-12-21-the-time-of-the-slices-job.md`.

## Drivers

1. Never a red `main` from a budget guessed short, from principle 18: the first measure
   of a new test comes after its merge.
2. Feedback speed: a green run, and the gate, no longer.

## Options

| Option | Driver 1 | Driver 2 |
| --- | --- | --- |
| Status quo, 30 | 35 minutes of timeouts with A, by the design's upper estimate | unchanged |
| 45 | holds A, 37 with setup; short at B | unchanged |
| 60 | holds A to D, 57 with setup | unchanged: Benchmark (disks), 36 to 44 minutes, is the critical path |
| A job per test, now | holds any number | a list job and a setup per test, for 4 minutes of tests |

## Decision

- Chosen: 60 minutes, and `test:slice` prints the time of each test.
- Why it wins: driver 1 through increment D at no cost on driver 2. Each test stops at its
  own `globalTimeout`, which times its test script only (`driver.py:465,314`); the build
  and each driver's start and cleanup stay outside it.
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, 30 | driver 1 | the design's "Tests": 2 × 10 + 3 × 5 | A's tests measure under 5 minutes |
| 45 | driver 1 at B | B and D add a test each | B never comes |
| A job per test, now | driver 2, effort | 4 minutes of tests; "a matrix for the long tests" rejected (`claude_docs/topics/release.md`) | the tests measure 20 minutes or their timeouts 55 |
| The driver's own timing line | measures the test script only | `test_driver/driver.py:419-421`, nixpkgs `23bf3288` | it timed the whole run |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A hang in the build or a driver's start or cleanup holds 60 minutes, not 30 | none but the job's timeout: accepted, a green run being unchanged | the timer runs around the test script only (`driver.py:465,314`) |
| The tests outgrow 60 | each prints its time | the line `<name>: passed in <s> s` in the job's log |

## Confirmation

- None in `task check`: the sum of the timeouts is an open point of
  `claude_docs/topics/release.md`.

## Critique

- `claude_docs/reports/reviews/2026-12-21-implementation-the-time-of-the-slices-job.md`:
  the critic showed that each test's timeout leaves out the build, so a hang there holds
  60 minutes; accepted, and written as a risk (`driver.py:465`).

## Consequences

- A, B and D add their tests without touching the workflow, while their timeouts sum
  within 55, leaving 5 for the build and each driver's start and cleanup.

## Revisit when

- The tests of `test:slice` measure 20 minutes, or their timeouts 55.
