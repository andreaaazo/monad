<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0183. Every cloud disk starts by BIOS and by UEFI, and nobody says which

- Status: Accepted (0231)
- Date: 2026-12-30
- Area: `modules/disks`, `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; to be confirmed by the user in
  person before the first real server

## Context

- ADR 0086 gives the cloud a start by BIOS. ADR 0097 keeps for it the gap before the first partition, and the
  number 5: this one wins on it for the cloud alone, with number 3.
- 0086 keeps UEFI only if BIOS needs code outside the start and the disks. That stops a second way to install: a
  refusal lifted and a check, about 20 lines, are not one. The user asked for Droplets in person, and `README.md`
  says "by UEFI or BIOS". Increment 1 asked, at 24 added and 10 removed, tests left out: kept by the same
  session, since the design names each.
- The analysis: `claude_docs/reports/designs/2026-12-30-a-cloud-server-by-bios-with-static-addresses.md`.

## Drivers

1. Resilient: a server moved to another kind of machine still starts.
2. Agnostic: DigitalOcean and Hetzner, which the user named.
3. Essential: no question, no part without use.

## Options

| Option | 1. Resilient | 2. Agnostic | 3. Essential |
| --- | --- | --- | --- |
| Status quo: UEFI only | – | no custom image of DigitalOcean (its docs), no CX of Hetzner (its users) | nothing |
| An option of the host | a wrong answer does not start | yes | asks what the PC can read |
| The hardware report | a moved server does not start | yes | parts only where used |
| Both on every disk | starts on either (tried: one disk, SeaBIOS then OVMF) | yes | 1007 KiB of a free gap, 3 MB of modules |

## Decision

- Chosen: both on every disk. Partition 3, type EF02, holds the core of GRUB in two halves; the first sector
  points to the one in use.
- Why it wins: on driver 1, since Hetzner has both kinds. It loses on driver 3, by unused space.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | "Custom Images Limits" of DigitalOcean | both started by UEFI |
| An option | drivers 1 and 3 | ADR 0178 | the disk could not hold both |
| The report | driver 1 | read once, at the installation | BIOS cost a UEFI server more |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A cut in the write | the other half first, read back | `test-seal` |
| `efibootmgr` fails by BIOS (seen) | skipped with no UEFI | `test-seal` |
| On 4096-byte sectors partition 3 falls on the first | refused before the erase | Go |
| A provider's BIOS differs from SeaBIOS | none | a hope, until a real server |

## Confirmation

- The slice `cloud-bios`, whose disk last starts by UEFI.

## Critique

- Strongest objection: the seal at every start may not write disks, and would fail after a way back. Accepted:
  there it leaves the core alone.

## Consequences

- One-way from the first real server.
- By BIOS nothing checks the 440 bytes and the core, as by UEFI, where the cloud has no Secure Boot: who writes
  the disk replaces either. Read by the security gate.

## Revisit when

- Both providers start every type by UEFI.
