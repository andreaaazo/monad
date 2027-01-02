<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Reliability audit of the server and cloud roles under load, 2027-01-01

- Skill: /sre-analizza
- Commit read: `5196645aa`; measured: `b101372a`

## Summary

The limit of ADR 0252, in within 20 s, 95 of 100 within 10, holds at rest, with a busy or full disk, in a build, a scrub, a rebuild,
degraded and on the way back. A program that leaks memory breaks it: nobody gets in for 55 to 182 s on a hard disk, 8 to 74 in the cloud.
So does, in one entry of 131, a memory full with no leak on a hard disk. Two fast disks hold it. One cure, in main (#913), holds it in the
cloud; with a second, at home, a hard disk still breaks it, far less: @@LIMIT@@.

## Failure model

Assets: the access of the owner, the data. Recovery, service level: ADR 0176.

| Failure, by likelihood and cost | Way back today | Missing |
| --- | --- | --- |
| A program leaks | the kernel kills it, late | an end in time, memory for who enters |
| The memory full, no leak, a hard disk | none: 6 of 131 entries past 10 s, one past 20 | memory for who enters |
| An update on a loaded or full cloud server | back in its minute and 2 to 6 s; with 9 MB left none builds | a test |
| A rebuild or a monthly read beside a service | it keeps 16 to 33% of its work | nothing, before a service |
| The server is lost with its data | none | the copy off it: user's decision (ADR 0231) |

## Scorecard

| Dimension | Level | Evidence |
| --- | --- | --- |
| Deployment | 3 | `update-*`, at rest |
| Way back | 3 | 62 to 66 s for 60, loaded and full |
| Data | 0 | no copy off the server: user's decision |
| Capacity | 2 | `measures.md`: no test holds it |
| Detection | 3 | the greeting, tested; no alerts: user's decision (ADR 0035) |
| Degradation | 1 | a leak shuts the owner out |
| Rebuild, dependencies | – | not assessed |

## Proposals

Weights: failure removed, data 3; characteristics, essential 2; convenience, effort 1.

### 1. End a leak in time, and at home keep memory for who enters

- **Failure**: with zram full the kernel throws away the files of sshd, systemd and the journal, which wait for the disk.
- **Choice**: `min_ttl_ms` at 1000 (ADR 0280), nobody let in for 41 > 8 s in the cloud, 68 to 103 > 31 to 40 on a hard disk, 99 > 52 and 42
  with data that do not shrink. At home 224 MiB of `memory.min` too (ADR 0286): @@B1@@; with such data @@B2@@.
- **Dropped**: `systemd-oomd` on the swap, 46 and 27 s, 400 wakeups a minute; on the pressure, never killed; `vm.swappiness` 200, no gain;
  the memory in the cloud, 7.3 > 7.3; in a slice of its own, which a switch back stops with D-Bus and sshd; nscd too, no less in one
  pair of two.
- **Runner-up**: `memory.min` alone, 18 and 26 s, 44 with data that do not shrink.
- Two-way; M. Risk: a full server with no leak loses its largest program; none did in @@PAIRS@@ runs.

### 2. Hold the gain in a benchmark that exists

- **Failure**: a kernel or a change takes the gain away, and no test turns red.
- **Choice**: in `bench:memory`, a leak beside a held disk: seconds from the swap full to the kill, 1 to 7 with the cure, 14 to 79 without. In `update-cloud`, the way back with 9 MB left.
- **Runner-up**: entries under load in `update-cloud`: green with the cures reverted, 2 s at worst.
- Two-way; S.

## Next

- The three greetings of a connection may take 22 s at home, 13 in the cloud, by their limits (ADR 0206 accepts 5 for the disks): time them
  under load.
- A rebuild leaves a service on the same disks 23 to 25%: md takes a leg of dm-integrity for an idle disk (`is_rdev_holder_idle`;
  inferred).
- No test cuts the power inside a switch.

## Already the best

- The weight of the builds: idle never ends an update (53146648635). `vm.swappiness`. The scrub, since #862.

## To decide

By `manager-monados`, on the user's delegation: the limits of the access, yes; the two cures, yes, with what stays broken said.

## Independent critique

Normal level: one critic on this draft, ten findings, one blocking, all accepted.

- Blocking: "only a leak breaks the limit" was false: a full server on a hard disk cut one entry at 20 s. Now in the summary and the model.
- Proposal 2 was entries in `update-cloud`, green with proposal 1 reverted: now the leak in `bench:memory`.
- Proposal 3, one deadline for the greetings, had no measure and did not name ADR 0206: now in "Next".
- The share within 10 s, the builds on a full disk and three levels were missing or kind: corrected.

## Sources

- `source/2027-01-01-the-server-and-cloud-roles-under-load/`: `measures.md`, each run with its number; `load.patch`, the trial.
- `curl`, `gh`, today: Linux 6.18.71 (`multigen_lru.rst`, `cgroup-v2.rst`, `vmscan.c`, `md.c`), systemd 262.2, OpenSSH 10.6p2.
- Not verified: a real disk, a provider, a plain NixOS beside ours.
