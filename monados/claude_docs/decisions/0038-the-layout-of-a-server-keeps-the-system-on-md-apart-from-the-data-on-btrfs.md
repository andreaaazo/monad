<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0038. The layout of a server keeps the system on md RAID1 apart from the data on btrfs RAID1, in tiers by kind, confirmed by a benchmark first

- Status: Superseded by 0040
- Date: 2026-12-19
- Area: `modules/disks`
- Decided by: user

## Context

With a dead disk the system must boot and the data wait (ADR 0035), in the kernel (ADR
0036). btrfs over several disks waits for every disk at boot (`64-btrfs.rules.in`,
systemd 262.2); md starts an array with a disk less after 30 seconds, in the initrd too
(`mdadm-last-resort@.timer`, mdadm 4.6; `swraid.nix:81-85`). A formatted layout is a
one-way door. The analysis:
`claude_docs/reports/designs/2026-12-19-the-disks-of-the-server.md`. The user chose "Sì,
questa forma (Recommended)" on 2026-12-19.

## Drivers

1. Resilient: the system back alone, the data waiting.
2. Fast, then Optimized (space), each measured (principle 18).
3. Native first, principle 8.

Constraint of the owner: never lose data, so a bad block is repaired.

## Options

| Option | Resilient | Fast, space | Native |
| --- | --- | --- | --- |
| Status quo, no server | nothing runs | none | n/a |
| One pool of every disk | a disk gone stops all | the slowest kind for all | yes |
| Tiers by kind; system on md RAID1, LUKS, btrfs DUP; data on btrfs RAID1 | boots, data wait | measured first | yes |
| System on btrfs RAID1 mounted `degraded` | boots only past the udev rule | 2 writes | a workaround |

## Decision

- Chosen: each disk of the fastest kind holds an ESP, a system member of `systemSize`
  GiB, a host setting with no default, and a fast-data member; each other disk a
  large-data member; a set of one disk needs `alone` in the host.
- The benchmark of the first increment weighs dm-integrity under md for the system and
  md parity for the data, and sets X, before any code of the layout.
- Why it wins: on drivers 1 and 3; it may lose on 2, which the benchmark prices.
- Details: the design above, choices 2 and 3.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| One pool | driver 1 | ADR 0035 | every disk were of one kind and the data could boot reduced |
| btrfs RAID1 for the system | driver 3 | `64-btrfs.rules.in` | btrfs mounted reduced at boot by itself |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| DUP doubles the writes of the builds on `/nix` | dm-integrity under md instead | the benchmark |
| btrfs RAID1 misbehaves when a disk vanishes under writes | found before any server | R2 in the VM test of increment 2 |

## Confirmation

- The VM test of increment 2: a reboot with a disk gone reaches the system with the data
  unmounted, and a changed block is read right.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server.md`: finding 1,
  blocking, accepted: tiers by kind leave a lone fast disk unmirrored and move when a
  faster disk joins, against R2 and R5; `/progetta` changes the shape.

## Consequences

- The yes on formatting a real server comes before the first one, with the VM tests green.

## Revisit when

- The benchmark of the first increment picks dm-integrity or parity.
