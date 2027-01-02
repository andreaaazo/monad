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
- `cmd/monad-folder` ran one test at a time, as each sets PATH, which is of the process: 97 s here. `internal/look` fills four
  processors: 535 s of them, nearly all in runs of Git.

## Drivers

1. Each job of the builds under 10 minutes, on the slowest runner seen.
2. No test lost, and none weaker.
3. `task test:unit` stays one command.
4. The least machines.

## Options

| Option | 1 | 2 | 4 |
| --- | --- | --- | --- |
| Status quo | no | yes | nothing |
| Each test of `cmd/monad-folder` in a process of its own, beside the others | no: some 11 minutes, as the work fills the machine | yes | nothing |
| **The same, and the longest build on a machine of its own** | expected, some 7 minutes each | yes | one setup |
| The folder's build in two on one machine | no: the same sum | yes | nothing |
| A house of devices built once and copied in `internal/look` | no: a tenth of it | yes | nothing |
| Fewer steps or stories in `internal/look` | yes | no | nothing |

## Decision

- Chosen: Test (longest build) runs `scripts/test/unit longest`, the first of `lib.builds`; Test (builds) all the others. What
  one takes the other leaves.
- The tests that set what is of their whole process run each in a process of its own, twelve at once (`apart`): 97 s became 31 here,
  on four processors.
- As by 0249, the limit stays 15 minutes, and `scripts/test/unit` ends with its three longest parts and warns past 600 s.
- Wins on 1, loses on 4. Test (Python), 603 to 631 s, is for a work of its own.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| The tests alone | 1 | the rest took half |
| The build in two on one machine | 1 | one half waited, and did not compute |
| A house built once | 1 | it were half of the work |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test in no job | the first and the rest of one list | `test_unit.py`, `tools/maps` |
| A test that its process never runs is green | the parent wants the line of its pass | `apart_test.go` |
| The longest changes, and its name stays first | the log names it | open |

## Confirmation

- `scripts/test/test_unit.py`, `tests/builds-test.nix`, `../tools/maps/templates/workflows.tmpl`.

## Critique

- One critic, 6 findings, all accepted. The strongest: with the guard of `apart` gone, 102 tests ran no more and all was green.

## Revisit when

- One of the four passes 600 s in most runs of a day.
