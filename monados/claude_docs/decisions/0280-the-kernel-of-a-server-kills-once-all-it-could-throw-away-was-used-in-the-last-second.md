<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0280. The kernel of a server kills once all it could throw away was used in the last second

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/memory`, `roles`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- A program that takes memory without end breaks ADR 0252: nobody got in for 55 to 182 s on a hard disk, up to 74 in the cloud.
- With zram full the kernel throws away files in use: sshd, systemd and the journal wait to read them again (measured).
- `systemd-oomd` runs by default, watches nothing, wakes 48 times a minute.
  Report: `claude_docs/reports/reliability/2027-01-01-the-server-and-cloud-roles-under-load.md`; runs 53161049657, 53194059373,
  53194282124, 53194286719.

## Drivers

1. The owner gets in (ADR 0252).
2. Nothing healthy dies.
3. Nothing more at rest (principle 10).

## Options

Longest time with nobody let in, seconds, without > with, a hard disk. Only the leak, the largest program, died.

| Option | 1. Disk busy | 1. Disk free | 3. At rest |
| --- | --- | --- | --- |
| Status quo | 55 to 182 | 19 to 55 | oomd for nothing |
| **`min_ttl_ms` 1000** | 68 > 31, 103 > 40, 74 > 37, 71 > 40 | 19 > 10, 25 > 12 | – |
| `systemd-oomd` on the swap | 69 > 46, 91 > 27 | 21 > 13, 50 > 11 | 400 wakeups a minute (computed) |
| The same on the pressure | 84 > 69, 108 > 164 | 28 > 37, 21 > 41 | 48; it never killed |
| `vm.swappiness` 200 | 89 > 60, 88 > 92 | 33 > 34, 28 > 26 | – |

## Decision

- `monad.memory.endsThrashing`, on both servers: `min_ttl_ms` at 1000, the value of its document (`multigen_lru.rst`, 6.18.71).
  `systemd-oomd` is off everywhere.
- In the cloud ADR 0252 holds: 17 > 7 s, and 41 > 8 with data that do not shrink. **On a hard disk it stays broken**: 31
  to 40 s, and 99 > 52 and 42 with such data. Two fast disks held it before: not tried.
- A build, a service and the way back stay as they were.
- A switch: 1000 alone was tried. Not on a workstation: a kill loses unsaved work.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| `systemd-oomd` | 3; no better on 1 | a unit had to be chosen |
| `vm.swappiness` | 1: the multi-gen LRU takes files first at any value but 200 (`get_type_to_scan`) | that rule changed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A full server with no leak loses its largest program: groups with less than 16 MiB of files count as nothing to throw away (`lruvec_is_sizable`) | – | kept in six pairs, some 300 MiB available; less not tried |
| That server lets in later | – | median entry 2.4 to 3.1 s > 2.8 to 4.8, a hard disk |
| A later kernel moves the file: tmpfiles says nothing | – | `test:host` |

## Confirmation

- `testEndsTheThrashingOfAServerOnceOnlyTheLastSecondIsLeft`, `testRunsNoSecondKillerThatWatchesNothing`, `thrashing-ends` of
  `test:host`. No benchmark holds the gain: `bench:memory` would.

## Critique

- "It acts only when one second of use does not fit: false" (two critics, `vmscan.c`): accepted, tried, above.

## Revisit when

- The first service: its own `MemoryMax` ends the fault alone.
