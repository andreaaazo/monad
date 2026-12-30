<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0180. A cloud server is mended by the steps that mend one at home, not by disko's mount script

- Status: Accepted
- Date: 2026-12-30
- Area: `installer`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0163 says in "Decision": "The same system mends a machine, by disko's mount script". This one wins on that line
  alone. The design said the same (choice 5 of
  `claude_docs/reports/designs/2026-12-30-a-cloud-server-installed-from-the-pc.md`), since `installer repair` was "made for
  arrays, sticks and an ISO".
- Read again to write the command, its steps that open a LUKS volume and mount a server need no array and no stick.
- The design did not name the password. Who forgot it has no other way back.

## Drivers

1. Robust (principle 16): what a failure leaves open is known, and closed.
2. Essential (principle 10): one way for the same loss.
3. Reversible: a change for the cloud breaks nothing at home.

## Options

| Option | Robust | Essential | Reversible |
| --- | --- | --- | --- |
| Status quo: no way to mend | – | – | – |
| disko's mount script | it does not say what it opened before it failed | no code to open, but a second way, and its passphrase in a file | home untouched |
| **the steps of `installer repair`** | each step says what closes it | one way, tried at each merge at home | home's plan and two of its steps change |

## Decision

- Chosen: `cloud mend` runs the steps of `installer repair` that open, mount, compare the keys, ask, install, read back and
  retire. Only what finds the disk is new.
- It asks a new password too, by home's two steps, so one command serves the three losses.
- Why it wins: on drivers 1 and 2. It loses on driver 3, accepted: the tests of home hold its steps, and `installer-repair`
  runs them whole at each merge.
- Details: `claude_docs/code/installer/program/internal/installation/mend.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| disko's mount script | 1 and 2 | its script stops at the first error, and keeps no list | disko closed what it opened |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A step looks for an array or a stick on a cloud disk | two conditions on the plan | `mend_test.go`: each, undone alone, is seen |
| A change for one breaks the other | shared steps, tests of both | `repair_test.go`, `installer-repair`, `cloud-uefi` |
| The system in memory still lets the lost key in, as root, while the disk is open | `cloud mend` reads who enters it, and stops | `mend_test.go` |

## Confirmation

- `cloud-uefi` mends a server by the commands of `installer/README.md`: the lost key is refused in memory, by the new version
  and after `nh os rollback`.

## Critique

Two critics, 2026-12-30. The strongest objection: disko's script needs no change to the plan nor to `repair.go`, so home could
not regress, and the change would be smaller. Kept, with its cost: the script leaves an open disk that nothing knows how to
close, on a machine whose owner is not there. They also found that a memory started before the key changed let the lost
one in: the third risk.
