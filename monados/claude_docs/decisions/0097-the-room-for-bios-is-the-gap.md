<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0097. The room for BIOS on the disks of a server is the gap before their first partition

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/disks`, `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0089: "the format keeps, from the first server on, the room that a start by BIOS wants on each
  disk". The format of the first real server is a one-way door.
- The analysis: `claude_docs/reports/designs/2026-12-25-the-start-of-the-server-and-the-cloud.md`, choice 3.

## Drivers

1. Reversible (principle 17): no server formatted again.
2. Essential (principle 10): nothing before its use.

ADR 0049 fixes the numbers 1 to 4 of the partitions.

## Options

| Option | 1. Reversible | 2. Essential |
| --- | --- | --- |
| Status quo: the format as it is | partition 5 fits later between the table and 1 MiB, with no format (tried) | yes |
| Partition 5 from today | yes | an empty partition; disko numbers it 4 on a disk with no partner |
| A wider gap | yes | room nobody needs: 249 KiB of 1007 are used, and GRUB's limit is 444 |

## Decision

- Chosen: the status quo. The number 5, of type EF02, is kept for it.
- Why it wins: equal on driver 1, better on 2.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Partition 5 from today | driver 2 | `gpt.nix` of disko, `_index` | something had to write it before the first BIOS |
| A wider gap | driver 2 | `mkimage.c` of GRUB 2.14 | GRUB raised its limit past 1007 KiB |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| disko moves the first partition | the test reads the first sector of each disk | `boot-server`, with increment 1 |
| A disk of 4096-byte sectors does not start by BIOS (tried with SeaBIOS); by UEFI it does | what installs by BIOS refuses it before it touches a disk | `boot-server` by UEFI; the refusal with plans 12 and 14 |

## Confirmation

- None yet: `boot-server`.

## Critique

- Neither critic found a fault in it.

## Consequences

- The design of the BIOS start adds partition 5 to a disk already formatted.

## Revisit when

- A plan changes the format of the disks before the first real server.
