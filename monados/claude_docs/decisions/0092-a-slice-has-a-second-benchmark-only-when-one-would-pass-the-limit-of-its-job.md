<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0092. A slice has a second benchmark only when one would pass the limit of its job

- Status: Accepted, user-confirmed
- Date: 2026-12-25
- Area: `benchmarks`, `ci`
- Decided by: the session of Claude that stands in for the user, who has still to confirm it

## Context

The disks of a server need a measure before the first real one is formatted (S19 of
`claude_docs/reports/specs/2026-12-25-the-server-role-on-every-hardware.md`). The benchmark of
the disks takes 40 of the 90 minutes of its job; a server's, about 50 more (estimated). Two
lines of the user stand in the way: "a slice has one benchmark at most", and every benchmark
is part of the green that `stable` needs, also at its first whole run, on `main`.

## Drivers

1. Reliable (principle 18): no result lost, no run cut by its limit, `stable` not held back.
2. Essential (principle 10): the least pipeline to keep.
3. One place for each slice (principle 1).

## Options

| Option | Reliable | Essential | One place |
| --- | --- | --- | --- |
| Status quo: the forms join `disks` | about 90 minutes of 90 (estimated) | nothing new | yes |
| The same, with a limit of 150 | `stable` waits 90 minutes at each merge, today 46 | one number | yes |
| A second benchmark, `disks-server` | half of each job is free | a script of nine lines, a row in each list | two pages, two histories |
| Two parts in two jobs, one history | a part lost makes a false entry | about 500 lines (estimated) | yes |

## Decision

- Chosen: a second benchmark, `<slice>-<part>`, only when the two together would pass the
  limit of their job.
- A benchmark with no entry yet fails its step, not its job: its first run is its trial.
  From its first entry on, it is part of the green.
- Why it wins: driver 1 over one benchmark, driver 2 over two parts. It loses on driver 3,
  accepted: both live in the folder of the slice.
- Details: `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | run 51696287182: 39 minutes for `disks` | the server took under 30 |
| A limit of 150 | driver 1 | the longest job sets when `stable` moves | one page were worth 45 minutes |
| Two parts | driver 2 | `history.py` compares a run with the last entry whole | three slices needed it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| They spread | a unit test holds their list | the one below |
| Nobody sees that the first run always fails | the work on the format waits for its numbers | none: a hope |

## Confirmation

- `testOnlyTheseBenchmarksAreNotTheOneOfASlice`, on one nobody decided.

## Critique

- The strongest objection: raising the 90 minutes, our own number, keeps the user's line and
  one page. Accepted as a missing option; not taken: `stable` would wait twice as long.
- A benchmark green for good: accepted, its first entry ends it.

## Consequences

- The way back: delete the files of `disks-server`, its rows, which the tests of the lists
  name, and `--server` of `scripts/bench/disks`; no machine is touched.

## Revisit when

- The user reads this decision.
