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

- A program that takes memory without end breaks ADR 0252: nobody got in for 55 to 182 s on one hard disk, for 34 and 43 in the cloud.
- Once zram is full only files are left to throw away: sshd, systemd and the journal wait for the disk to read them again, until the
  kernel kills (measured each second).
- `systemd-oomd` runs everywhere by default, watches nothing, wakes 48 times a minute.
  Report: `claude_docs/reports/reliability/2027-01-01-the-server-and-cloud-roles-under-load.md`.

## Drivers

1. The owner gets in (ADR 0252).
2. Nothing healthy dies.
3. Nothing more at rest (principle 10).

## Options

Longest time with nobody let in, seconds, without > with, one hard disk, two pairs each. The leak, the largest program in each, was
all that died.

| Option | 1. Disk busy | 1. Disk free | 3. At rest |
| --- | --- | --- | --- |
| Status quo | 55 to 182 | 19 to 55 | oomd for nothing |
| **`min_ttl_ms` 1000** | 68 > 31, 103 > 40 | 19 > 10, 25 > 12 | – |
| `systemd-oomd` on the swap | 69 > 46, 91 > 27 | 21 > 13, 50 > 11 | 400 wakeups a minute more (computed) |
| The same on the pressure | 84 > 69, 108 > 164 | 28 > 37, 21 > 41 | 48 a minute; it never killed |
| `vm.swappiness` 200 | 89 > 60, 88 > 92 | 33 > 34, 28 > 26 | – |
| The first, and `memory.min` for who enters | 79 > 19, 55 > 22 | 29 > 9, 55 > 8 | up to 224 MiB held |

## Decision

- `monad.memory.endsThrashing`, on @@WHERE@@: `min_ttl_ms` at 1000, the value of its document (`multigen_lru.rst`, 6.18.71).
  `systemd-oomd` is off on every machine.
- **The limit of ADR 0252 stays broken on a slow disk**: 31 and 40 s, not 20; @@RANDOM@@. Two fast disks held it already, 7.5 and 9 s,
  and were not tried with this.
- @@CLOUD@@
- It wins on 1. With no leak no entry passed 10 s, within what two runs of today's system differ by.
- A switch, since 1000 alone was tried. Not on a workstation: not measured, and a kill there loses unsaved work.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| `systemd-oomd` | 3; no better on 1 | a unit had to be chosen |
| `memory.min` too | better on 1: a work of its own, ADR 0286 | – |
| `vm.swappiness` | 1: until 64 files are missed the multi-gen LRU takes files at any value but 200 (`vmscan.c`, `get_type_to_scan`) | that rule changed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A full server with no leak loses its largest program: with the swap full, groups with less than 16 MiB of files each count as nothing to throw away (`lruvec_is_sizable`) | – | kept in two pairs with RAM and swap full, some 300 MiB of files left; not tried with fewer |
| A later kernel moves the file: tmpfiles says nothing | – | `test:host` |

## Confirmation

- `testEndsTheThrashingOfAServerOnceOnlyTheLastSecondIsLeft`, `testRunsNoSecondKillerThatWatchesNothing`; `thrashing-ends` of
  `test:host`. No benchmark holds the gain: `bench:memory` would, a work of its own.

## Critique

- "It acts only when one second of use does not fit: false" (two critics, on `vmscan.c`): accepted, tried with no leak, and written above.

## Revisit when

- The first service: its own `MemoryMax` ends the fault alone.
