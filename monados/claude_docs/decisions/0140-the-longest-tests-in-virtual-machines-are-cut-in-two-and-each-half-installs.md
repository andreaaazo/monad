<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0140. The longest tests in virtual machines are cut in two, and each half installs

- Status: Accepted
- Date: 2026-12-26
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- In 22 runs of CI with five slice tests or more, the last job ends at 980 s (median): in 21 it is
  `boot-server`, `disks-server`, `update-running` or `disks-partner`, 10 to 14 minutes each.
- A server is installed first, in 145 to 193 s: about 70 are the keys of its three LUKS (CI logs).

## Drivers

1. A pull request that changes a slice waits less, from principle 14.
2. No step is lost, and each finds the state it tests, from principle 11.
3. The fewest parts, from principle 10.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | 980 s | yes | nothing new |
| A. Two pieces of one test, each installs | 845 s, simulated on the 22 runs | yes, compared command by command | four names, two checks |
| B. The same, from an image Nix installs once | as A: with no shared cache each job builds it or waits | a build may lack `/dev/kvm` | an image to keep |
| C. A quick key for the disks | 70 s less an installation (inferred) | the format is not the real one | three lines |

## Decision

- Chosen: A. A test names its `pieces`; an entry of the list is the driver of the whole test, told which piece to run.
- Why it wins: driver 1 over the status quo, 2 over C, 3 over B.
- Details: `claude_docs/code/tests.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the 22 runs | few changes met it |
| B | 3 | ADR 0057; 1.2 to 3.1 GB to upload and download | the jobs shared a cache |
| C | 2 | the benchmark does it, for a number | one piece kept the real key |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A piece no job runs, a function no piece calls | a check for each | red on ten faults |
| A line taken out of a step | none: the review sees it, as before | a hope |
| A state made again differs | the same commands, less what no later step reads | the VM jobs |
| The names slow the job that lists them | one evaluation | 856 MB, as before; two took 1379 |

## Confirmation

- `tests/pieces.nix`, `scripts/test/test_slice.py`.

## Critique

- "The step check sees only functions nobody calls." Accepted: a line taken out is left to the review.
- "Four names cost the list 10 s each." Accepted: hence one evaluation.

## Consequences

- The gain is 150 s at the median. The longer piece keeps 80, 77, 74 and 70% of the old time (logs of CI); with 5
  points more, 117 s.
- 14 machine minutes more a run that tests the four.

## Revisit when

- The jobs share a cache, or one of the four is again last by more than a minute.
