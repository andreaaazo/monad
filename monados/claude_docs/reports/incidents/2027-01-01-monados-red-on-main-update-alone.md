<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident monadOS red on main, update-alone, 2027-01-01

- Skill: /sre-indaga
- Commit: `08ce6bd3`, red; read and cured on `62811dc8`.
- Severity: SEV 2: `monadOS Gate` is red on `main`, and `Gate` on each pull request that runs the test; no system was hurt.

## Summary

- `update-alone` is red in every run since #583, not by chance. The test is wrong; the server and the guide are right.
- No server meets it: what is not built is `restore`, a command that the owner types on a new PC.
- #583 moved a step of the guide, and the test, which types all that follows it, began to type `restore` too, with no network.

## Impact

No release until it is green; `folder-let-in` and `Benchmark (server)` have other causes.

## Way back

None needed: no system runs the test.

## Timeline

2027-01-01, UTC, from git and the jobs:

- 04:20:17: `update-alone` green on `1020fd8f` (53086316635), its last one.
- 10:42:09, 10:42:20: #583 opened, then merged; its CI, begun at 10:42:12, is cancelled before any slice runs (53127130891).
- 11:27:22: red on `08ce6bd3`, the first run of `main` with #583 (53128946257).
- 12:05:03: red on #595, by the same command (53132148182).

## Root cause

1. The job ends on `Cannot build '…-restore-1.drv'`, after `nix … run '…#restore' -- /srv/stick`, typed on `client`, the PC (log).
2. That is a step of "Start Again on a New PC" since #559. The test makes the folder itself, so its PC holds no `restore`.
3. `after_the_folder` of `remote.py` took the steps from the loan of the second key to the end: those that make the folder came
   before it.
4. #583 put the loan first, since `restore` now asks the servers too. The old rule types 8 commands of the guide up to
   `8f068b66`, and 12 from `cced7b3b` (reproduced): #581, #582 and #584 have no part.

- Trigger: #583. Cause: the test skips steps by their place, a fact of the guide that only a machine read.
- The server had already updated itself with no network in that run (log), and no module names `restore.nix` (search): its
  updates build nothing more for it.
- The skill: `/implementa`, a row in "Escapes". Its bar already asks for each test that reads what a change moves; the next
  rung is the unit test below, so no line is proposed.

## Detection

CI of `main`, 45 minutes after the merge; the CI of #583 would have, had it ended; a unit test, in a second.

## Fix

Drivers, by weight: 1, green; 2, seen before a machine; 3, small.

| Option | 1 | 2 | 3 | Loses on |
| --- | --- | --- | --- | --- |
| **A leave those steps out by name, and hold both lists in a unit test** | the 8 commands of the last green (reproduced) | yes (reproduced) | 50 lines | chosen |
| B by place, from `ssh-keygen` | the same | no: the next move falls again | 3 lines | 2 |
| C give the PC `restore`, and a signed copy to take back | not tried | no | a stick, its history, its passphrase | 3 |
| D revert #583 | yes | no | takes the folder off the servers | 2 |

- A loses on 3. C, the runner-up, would type the whole section; `folder-stick` and `folder-carry` already run `restore` in
  machines, and both are green in this run.
- Searched: `written` of `tests/typed.py` refuses an unknown word, not a command the machine cannot do.
- Door: two-way. Risk: a new step left out in silence; `test_remote.py` holds those left out too.
- Replayed: the failed command is not typed; what follows is, line by line, what was green on `1020fd8f`.

Actions, one commit:

1. `remote.py`: `MAKES_THE_FOLDER` names those steps, wherever they stand.
2. `test_remote.py`: what the test types of the real guide, in its order, and what it leaves out.

Not done: a check of what a server builds in an update against what the test holds. That fault did not happen, and the `update-*`
tests run on each pull request that changes it.

## Regression test

`modules/boot/vm-test/test_remote.py`, a unit test, 2 ms: red on the old `remote.py`, green with the cure. Only CI:
`update-alone` whole.

## Lessons

- Badly: a merge 11 s after the opening took the CI of #583 away.
- Well: the log named the command and its machine, so none ran here.

## Independent critique

PENDING

## Sources

- Logs and jobs of these runs, and the pull requests, by `gh`, 2027-01-01.
- `installer/README.md` and `remote.py` at `1020fd8f`, `3b2a87a0`, `8f068b66`, `cced7b3b` and `62811dc8`.
- Not verified: `update-alone` whole with the cure.
