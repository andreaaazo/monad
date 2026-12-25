<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0116. A workstation opens the disk it declares, and names the one it misses

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/disks`, `installer`
- Decided by: the session `manager-sessioni-claude`, for the user

## Context

- ADR 0049 gave a server the path of its declared disk. A workstation still opened its
  partitions by label, and every monadOS writes the same labels.
- Beside an old disk, 5 starts of 11 opened the other system and stopped, 3 opened its
  `/boot` or its data with no error (trial). An update wrote its menu on the old disk.
- Design: `claude_docs/reports/designs/2026-12-25-an-old-disk-in-a-workstation.md`.

## Drivers

1. Resilient, a design characteristic: it opens what it declares, or stops.
2. Fail loud (principle 11).
3. Minimal (principle 10): one way for both roles (the manager session, for the user).

## Options

| Option | Resilient | Loud | Minimal |
| --- | --- | --- | --- |
| Status quo: the label | no (trial) | nothing is named | nothing |
| `<device>-part<k>` | one disk per path | must name the disk | 5 lines |
| A PARTUUID made from `device` (disko, `gpt.nix`) | a new name too; not beside a `dd` clone | the same | a second way |
| Labels of each install | the same | the same | breaks `installer enroll` |

## Decision

- Chosen: `<device>-part<k>` for `/boot`, the system and the data disk.
  - The main disk missing: the initrd names it, and the steps that the USB stick holds.
  - The data disk missing: the start goes on, each new shell says it, and its folders are
    immutable (`chattr +i`) under their mounts (the manager session, for the user).
  - `installer enroll` finds the system by label, and asks which disk when there are two.
- Why it wins: on driver 1, with the way of the server. It loses when a disk changes name, as in
  a USB case: accepted, since the stick holds the steps (trial).
- Details: `claude_docs/code/modules/disks/workstation.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The label | 1 | trial | no disk ever moved |
| A PARTUUID | 3 | a clone keeps it (trial) | disks often changed name |
| Labels of each install | 3 | the ISO knows no host | the stick did |
| Only a notice for the data | 2 | files under a mount look lost | the lock broke the login |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| disko numbers the partitions otherwise | the test holds the numbers | `testOpensOnlyTheDisksItDeclares` |
| plymouth empties `ExecStartPre` | ours comes after | the VM test `disks` reads the console |
| The lock stays on the disk itself | it skips a mount point | the VM test `disks` writes once the disk is back |

## Confirmation

- The unit tests of `missing.nix`, `TestEnrollAsksWhichOfTwoDisksOfMonadOS`, and the VM test
  `disks`, beside a disk whose labels win.

## Critique

- "The repair for a main disk moved into a USB case cannot work: the initrd has no USB storage
  driver." Accepted: it has it. The PARTUUID, which needs no steps, stays rejected on driver 3.

## Consequences

- It extends ADR 0049, which stands. `task run` still opens by label.

## Revisit when

- Disks change name often: then the PARTUUID.
