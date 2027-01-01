<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident monadOS red on main, disks-closed, 2027-01-01

- Skill: /sre-indaga
- Commit: `1020fd8f`, red; read and cured on `08ce6bd3`.
- Severity: SEV 2: `monadOS Gate` is red on `main`, by this among others; no system was hurt.

## Summary

- `monad-disks replace` formatted the new disk, then stopped: "the kernel does not name the start partition of the new disk".
  The program is wrong: on a true server no copy starts.
- `udev` adds the partitions of a new table before `sgdisk` does, without their PARTUUID. On a slow machine they stay so.
- Cured by the lock that `udev` respects; and a `replace` stopped in its format goes on when typed again.

## Impact

Red in one run of three. On a server the data stay in use, in one copy, until the owner types the `wipefs` it asks, and
`replace` again.

## Way back

None needed: `stable` is on `b5adc9a5`, without the record of a cut replace.

## Timeline

2027-01-01, UTC, from git and the jobs:

- 00:31: `ea049bcf` (#529) makes `replace` read the PARTUUID from the kernel.
- 03:07, 03:57: `disks-closed` green (53078624116, 53079014609).
- 04:52: red (53086316631). 05:38: issue #580.

## Root cause

1. `replace` had ended with an error, 300 s before the test gave up (the log).
2. `notes` reads `PARTUUID=` in the `uevent` of the first partition. The kernel writes it only for a partition that it read
   from the table itself: one added by `BLKPG` has none (verified, `block/partitions/core.c`).
3. `udev` adds them by `BLKPG`. `sgdisk` opens the disk to write and closes it before its table (`gpt.cc:846`), and sleeps a
   second between the table and the order to the kernel to read it. `udev` sees the close, reads the table, and adds what the
   kernel lacks (verified, `reread-partition-table.c`; reproduced: 3 partitions, none named, 8 tables of 8).
4. `sgdisk` then has the kernel read all again, which gives the names, unless a partition is open: it warns, and exits 0
   (reproduced, 3 of 3).

- For the red run, 3 and 4 are inferred: its log lacks the words of `sgdisk`. A link of `udev` missing then would give the
  same error; the cure covers it.
- Trigger: a slow runner. Cause: two programs divide one disk with no lock, and `replace` has no way on between the table
  and the end of the format.
- The skill: `/implementa`, a row in "Escapes". Proposed for its bar: "A command that writes a partition table runs in
  `udevadm lock`, or udev adds its partitions first." Accepted by the manager session.

## Detection

CI, once in three.

## Fix

Drivers, by weight: 1, the partitions always have their name; 2, a stop in the format needs no step by hand; 3, no risk for a
person's data; 4, small.

| Option | 1 | 2 | 3 | 4 | Loses on |
| --- | --- | --- | --- | --- | --- |
| **A `udevadm lock` around `sgdisk`** | yes (reproduced, 8 of 8) | no | yes | one line | chosen |
| B wait for the name | it never comes (reproduced) | no | yes | a loop | 1 |
| C ask the kernel again, by `blockdev --rereadpt` | while nothing is open | no | yes | a loop | 1 |
| **D a name of ours, recorded before the table** | the kernel may still lack it | yes | yes | 90 lines | chosen, ADR 0248 |
| E as it is | no | no | yes | nothing | 1 |

- A loses on 2, D on 1: both. C, the runner-up, wins if a program took no lock.
- Searched: systemd names this lock for who divides a disk (`BLOCK_DEVICE_LOCKING.md`). Refused on 2026-12-27 around the
  whole format, as `mkfs` needs the link of `udev`; here it holds `sgdisk` alone.
- Door: two-way. An older version takes the new record as void.
- Replayed: the kernel names each partition, and the copies start.

Actions, one commit: 1, A, for `join` too; 2, D; 3, the tests.

## Regression test

- `disks-closed`: a program opens the first partition at once; `replace` is killed in the format, and typed again. TRIAL
- Go: the lock; the record before the table; each step of the second run, failed; what was put on the disk since.

## Lessons

- Luck: a test that looks for something else saw it.

## Independent critique

PENDING

## Sources

- Logs and jobs of the three runs, by `gh`, 2027-01-01.
- systemd 262.2: `udev-watch.c`, `reread-partition-table.c`, `udevadm-lock.c`. Linux 6.18.71: `block/partitions/core.c`.
  gptfdisk 1.0.10: `gpt.cc`, `diskio-unix.cc`.
- Trial in a machine on the PC: sixteen tables, eight with the lock; a partition held open in three, without it.
