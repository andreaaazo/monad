<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0288. Four jobs run the unit tests, the longest build on a machine of its own

- Status: Accepted
- Supersedes: 0249
- Date: 2027-01-02
- Area: `ci`, `scripts/test`
- Decided by: the session `manager-monados`, delegated by the user

## Context

- Under ADR 0249 Test (builds) was cut at its 15 minutes in six pull requests, and ended in 14 min 20 s on `main`.
  `test-monad-folder` took more than 11, the other builds some 7.
- On a runner `cmd/monad-folder` took 394 s, `internal/look` 262 s, `internal/data` 32 s, one after the other.
- `cmd/monad-folder` ran one test at a time, as each sets PATH, which is of the process: 95 s of processor in 97 s here.
  `internal/look` already fills four processors: 535 s of them, nearly all in runs of Git, of 0.4 ms each.

## Drivers

1. The whole job under 10 minutes, on the slowest runner seen.
2. No test lost, and none weaker.
3. `task test:unit` stays one command.
4. The least machines.

## Options

| Option | 1 | 2 | 4 |
| --- | --- | --- | --- |
| Status quo | no | yes | nothing |
| Each test of `cmd/monad-folder` in a process of its own, beside the others, and nothing else | no: some 11 minutes, as the sum of the work fills the machine | yes | nothing |
| **The same, and the longest build on a machine of its own** | yes | yes | one setup |
| The folder's build in two on one machine | no: the same sum | yes | nothing |
| A house of devices built once and copied in `internal/look` | no: a tenth of it | yes | nothing |
| Fewer steps or stories in `internal/look` | yes | no | nothing |
| A longer limit | no | yes | nothing |

## Decision

- Chosen: Test (longest build) runs `scripts/test/unit longest`, the first of `lib.builds`; Test (builds) all the others. What
  one takes the other leaves, so a build added to the flake is in one of them with no list to change.
- The tests that set what is of their whole process run each in a process of its own, twelve at once (`apart`): 97 s became 31 here,
  on four processors.
- Wins on 1, loses on 4.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| The tests alone | 1 | the other builds took half |
| The build in two on one machine | 1 | one half waited, and did not compute |
| A house built once | 1 | it were half of the work |
| Fewer steps or stories | 2 | two of them proved the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test in no job | the first and the rest of one list | `test_unit.py`, `tools/maps` |
| A test that its process never runs is green | the parent wants the line of its pass | `apart` |
| The longest changes, and its name stays first | the log ends with the longest parts | open |

## Confirmation

- `scripts/test/test_unit.py`, `tests/builds-test.nix`, `../tools/maps/templates/workflows.tmpl`.

## Critique

- PENDING

## Revisit when

- One of the four passes 600 s in most runs of a day.
