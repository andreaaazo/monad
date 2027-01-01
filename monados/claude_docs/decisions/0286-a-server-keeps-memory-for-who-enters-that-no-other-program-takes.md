<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0286. A server keeps memory for who enters, that no other program takes

- Status: Accepted
- Date: 2027-01-02
- Area: `modules/ssh`, `roles`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- After ADR 0280 a program that leaks still shuts the owner out of a server on one hard disk for 31 and 40 s: ADR 0252 wants 20.
- Short of memory, the kernel throws away the files of sshd, logind, D-Bus, the journal and systemd, and each waits for the disk to read
  them again (measured each second). So does a server full with no leak: its worst entries took 9 to 20 s.
  Report: `claude_docs/reports/reliability/2027-01-01-the-server-and-cloud-roles-under-load.md`.

## Drivers

1. The owner gets in (ADR 0252).
2. The rest loses nothing: a build, a service, an update.
3. Essential (principle 10).

## Options

Longest time with nobody let in, seconds, today > with it, two pairs each; last column, the worst entry.

| Option | 1. Leak, disk busy | 1. Leak, data that do not shrink | 1. Full, no leak |
| --- | --- | --- | --- |
| ADR 0280 alone, hard disk | 68 > 31, 103 > 40 | @@RANDOM@@ | 20 > 13, 9 > 9 |
| `memory.min` alone, hard disk | 89 > 18, 84 > 26 | 130 > 44, 153 > 44 | not run |
| **Both**, hard disk | 79 > 19, 55 > 22 | 154 > 30, 74 > 33 | 12 > 3, 17 > 4 |
| **Both**, cloud | 33 > 7, 14 > 7 | 74 > 11, 67 > 10 | @@CROWD@@ |

## Decision

- `modules/ssh` sets `memory.min`, which the kernel takes back from nobody (`cgroup-v2.rst`, 6.18.71): 96 MiB for `entry.slice`, of
  which 32 for sshd, 32 for the journal, 16 each for logind and D-Bus; 96 for the sessions; 32 for systemd.
- In the cloud ADR 0252 now holds in every phase tried. **On a hard disk it is nearly held**: the rule written before the runs, under 20
  s in each, was not passed, by 21.8 s in one pair and by 30 and 33 with data that do not shrink. It enters as the first cure that lets
  the owner in: 4 entries of 216 failed, where 65 did.
- It loses nothing on 2: builds 9 > 11 and 10 > 10 in the cloud; on two fast disks the same builds, and a service between 8% less and 11%
  more, one pair.
- No option: no server wants to be without it. Not on a workstation: nobody enters it.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| ADR 0280 alone | 1 | – |
| One amount for the four | 1: the journal counts the files it writes, and on an old server would take the share of sshd (`memory_recursiveprot`) | – |
| `memory.low` | 1: taken back when nothing else is left, as in a leak (`cgroup-v2.rst`) | the reserve starved a service |
| A limit on every other program | 2: no service has one to measure yet | the first service: its own `MemoryMax` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A session, or a visit of `monad-folder`, uses the 96 MiB of the sessions | sshd is outside | none: a limit |
| What ends the sessions, or a shutdown, ends sshd or the journal too soon | their slice is another, and does not stop with the machine | the test of `ssh` ends every session, and enters again |
| The four shares were set after the runs | in use, a minute old: 3, 11, 2 and 4 MiB | `test:host` reads each |

## Confirmation

- `testReservesMemoryForWhoEntersAServer`; `memory-of-who-enters` of `test:host`. No benchmark holds the gain: `bench:memory` would, a
  work of its own.

## Critique

- @@CRITIQUE@@

## Revisit when

- The first service: what it needs is weighed beside these 224 MiB, a ninth of the smallest server.
