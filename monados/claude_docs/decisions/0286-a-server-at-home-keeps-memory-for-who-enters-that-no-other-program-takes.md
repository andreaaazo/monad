<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0286. A server at home keeps memory for who enters, that no other program takes

- Status: Accepted
- Date: 2027-01-02
- Area: `modules/ssh`, `roles`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- After ADR 0280 a program that leaks still shuts the owner out of a server on a hard disk for 31 to 52 s: ADR 0252 wants 20.
- Short of memory, the kernel throws away the files of sshd, logind, D-Bus, the journal and systemd, which wait for the disk. So with no
  leak too: worst entries of 5 to 20 s.
  Report: `claude_docs/reports/reliability/2027-01-01-the-server-and-cloud-roles-under-load.md`; runs @@RUN16@@, 53206675316,
  53206680214, 53206686861.

## Drivers

1. The owner gets in (ADR 0252).
2. The rest loses nothing.
3. Essential (principle 10).

## Options

A hard disk, two pairs, before > after: seconds with nobody let in; last column, the worst entry.

| Option | 1. Leak, disk busy | 1. Leak, data that do not shrink | 1. Full, no leak |
| --- | --- | --- | --- |
| Status quo: ADR 0280 alone | 39, 40 | 41, 43 | 7, 11 |
| **`memory.min`, in `system.slice`** | @@B1@@ | @@B2@@ | @@B3@@ |
| The same, in a slice of its own | 39 > 21, 40 > 19 | 41 > 38, 43 > 20 | 7 > 4, 11 > 4 |
| That, and nscd | 26 > 19, 18 > 16 | 24 > 19, 40 > 41 | 4 > 3, 6 > 6 |

## Decision

- `monad.ssh.keepsMemory`, on in the role of the server at home: `memory.min`, which the kernel takes back from nobody (`cgroup-v2.rst`,
  6.18.71): 32 MiB each for sshd, the journal and systemd, 16 each for logind and D-Bus, 96 for the sessions. `system.slice` holds the sum
  of its four; what they do not use goes to the others in it, by their size (`page_counter.c`).
- **The limit of ADR 0252 stays broken, far less**: @@LIMIT@@.
- The rule written before: less time in both pairs, no build, service or program lost. Passed at home alone.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| In the cloud too | 1: 7.3 > 7.3, 7.8 > 7.2; 9.9 > 10.3, 9.5 > 8.6 with data that do not shrink: ADR 0280 is the floor of the measure, an entry each 7 s; 3 | a provider's disk were as slow |
| nscd too | 1: more in one pair of two | – |
| A slice of its own | 2: a switch back to a version without it stops it, with D-Bus and sshd, and dies half way (VM test) | – |
| One amount for the four | 1: the journal, with its files, may take the share of sshd (inferred) | – |
| `memory.low` | 1: taken back when nothing else is left | the reserve starved a service |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A session, or a visit of `monad-folder`, uses the 96 MiB of the sessions | sshd is outside | none: a limit |
| sshd restarted by an update has less cover until it is read again: its files count as of `system.slice` | – | none: a limit |
| A switch back hurts who is in | a drop-in, which nothing stops | the test of `ssh`: back and forth, a session open, no line of the journal lost |

## Confirmation

- `testReservesMemoryForWhoEntersAServerAtHome`; `memory-of-who-enters` of `test:host`.

## Critique

- "The gain is not shown to come from this change" (critic): accepted, run against ADR 0280 alone, and the cloud fell.

## Revisit when

- The first service: what it needs is weighed beside these 224 MiB.
