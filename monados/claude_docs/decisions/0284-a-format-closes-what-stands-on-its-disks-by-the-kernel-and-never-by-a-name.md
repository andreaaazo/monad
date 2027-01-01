<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0284. A format closes what stands on its disks by the kernel, and never by a name

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`, `installer/program`
- Decided by: the manager session, on the user's delegation

## Context

- disko's `disk-deactivate.jq` takes the name of an old LVM group by `grep -o '[a-zA-Z0-9-]*'`, then runs `vgremove -f` on it.
  A group `data_`, `_data`, `data.` or `data+` on the disk to erase removed the group `data` of a disk never touched, and the
  format ended well (trials, with the script of an installation).
- It takes ZFS pools by their label too. Only the missing `zpool` of `script.nix` kept them.

## Drivers

1. A disk that stays loses nothing.
2. A stop says truly whether something was erased.
3. Every road has it.
4. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | no | no | yes | nothing |
| Our step in the installer, then disko's | yes | yes | not the cloud test, nor a hand | 60 lines |
| The groups by their UUID, by LVM | no: a `dd` copy has the same | yes | yes | 20 lines |
| **Our program in the place of disko's** | yes | yes | yes | 120 lines |
| Refuse a disk with LVM | yes | yes | yes | 10 lines, and no PC with Ubuntu installs |

## Decision

- `disko.devices._legacyDestroy` and `_destroy` run `monad-disk-clear`. Details: `claude_docs/code/modules/disks/clear.md`.
- It wins on 1 to 3, loses on 4. Door: two-way.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | `disks-cleared` | disko took the whole name |
| A step before disko's | 3, 4 | the file by names still runs | the option were not there |
| By UUID | 1 | two whole copies, `holds.md` | LVM told them apart |
| Refuse | the install | most old Linux disks | such disks were rare |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| disko renames the option, or stops using it | the evaluation fails, or a unit test | `tests/script.nix` |
| Something that disko closed stays open | refused before the wipe; a restart cures it | `disks-cleared` |
| A wipe fails halfway | the end is another, and the words are of an erase that began | `test-disk-clear` |

## Confirmation

- `disks-cleared`, `test-disk-clear`, `erase_test.go`, the unit tests of the script.

## Critique

- "Disko's other script, `_destroy`, still runs the old file": ours takes its place too.
- "A btrfs of two locked disks holds the one closed first": all is unmounted before anything is closed.
- "A name of the layout open on another disk is filled": refused. "At home the stick has lost its old key": said. All accepted.

## Consequences

- None more.

## Revisit when

- disko takes the whole name of a group, and stops before it wipes what is in use.
