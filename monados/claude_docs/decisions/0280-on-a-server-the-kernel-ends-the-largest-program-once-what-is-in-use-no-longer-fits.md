# 0280. On a server the kernel ends the largest program once what is in use no longer fits in the RAM

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/memory`, `roles`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- A program that takes memory without end breaks ADR 0252: nobody got in for 55 to 182 s on one hard disk, for 34 and 43 in the cloud.
- Once zram is full only files are left to throw away: sshd, systemd and the journal wait for the disk to read them again, until
  the kernel kills (measured each second).
- `systemd-oomd` runs everywhere by default, watches nothing, wakes 48 times a minute.
  Report: `claude_docs/reports/reliability/2027-01-01-the-server-and-cloud-roles-under-load.md`.

## Drivers

1. The owner gets in (ADR 0252).
2. Only what is at fault dies.
3. Nothing more at rest (principle 10).

## Options

Longest time with nobody let in, seconds, without > with, one hard disk, two pairs each. Only the leak died.

| Option | 1. Disk busy | 1. Disk free | 3. At rest |
| --- | --- | --- | --- |
| Status quo | 55 to 182 | 19 to 55 | oomd for nothing |
| **`min_ttl_ms` 1000** | 68 > 31, 103 > 40 | 19 > 10, 25 > 12 | – |
| `systemd-oomd` on the swap | 69 > 46, 91 > 27 | 21 > 13, 50 > 11 | 400 wakeups a minute more (computed) |
| The same on the pressure | 84 > 69, 108 > 164 | 28 > 37, 21 > 41 | 48 a minute; it never killed |
| `vm.swappiness` 200 | 89 > 60, 88 > 92 | 33 > 34, 28 > 26 | – |
| The first, and `memory.min` for who enters | 79 > 19, 55 > 22 | 29 > 9, 55 > 8 | up to 224 MiB held |

## Decision

- On both servers the kernel keeps what was used in the last second, or kills at once: `min_ttl_ms`, at the value of its document
  (`multigen_lru.rst`, 6.18.71). `systemd-oomd` is off on every machine.
- **The limit of ADR 0252 stays broken on a slow disk**: 31 and 40 s, not 20. On two fast disks it held already, 7.5 and 9 s. Not
  measured in the cloud.
- It wins on 1 in ten comparisons of ten, six beside `vm.swappiness`, and on 3. With no leak nothing was worse.
- Not on a workstation: not measured, and a kill there loses unsaved work.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| `systemd-oomd` | 3; no better on 1 | a unit had to be chosen |
| `memory.min` too | better on 1: a work of its own, once measured in the cloud | the cloud loses nothing |
| `vm.swappiness` | 1: until 64 files are missed the multi-gen LRU takes files at any value but 200 (`vmscan.c`, `get_type_to_scan`) | that rule changed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A full server with no leak loses a program | it acts only when one second of use does not fit | none died in six runs, 109 to 165 MiB left |
| A later kernel moves the file: tmpfiles says nothing | – | `test:host` |

## Confirmation

- `testKeepsInTheRamOfAServerWhatWasUsedInTheLastSecond`, `testRunsNoSecondKillerThatWatchesNothing`; `memory-kept-in-use` of
  `test:host`. No benchmark holds the gain.

## Critique

- PENDING.

## Revisit when

- The first service: its own `MemoryMax` ends the fault alone.
