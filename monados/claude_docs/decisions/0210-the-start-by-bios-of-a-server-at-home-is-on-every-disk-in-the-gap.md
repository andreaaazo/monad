<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0210. Every disk of a server at home starts by BIOS too, from the gap, with no partition

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/boot`, `installer`
- Decided by: the manager session, on the user's delegation

## Context

- ADR 0089 gives the server at home a start by BIOS once the cloud has it, as it has since ADR 0183. This one wins on
  the line of ADR 0097 that keeps partition 5, type EF02, for it.
- The user asked for a server «funzionale in ogni caso, indipendente dai dischi o da altro».
- The analysis: `claude_docs/reports/designs/2026-12-31-a-server-at-home-by-bios.md`.

## Drivers

1. Resilient: a disk starts alone, also in another PC.
2. Reversible: the format of the first real server waits for nothing.
3. Essential. 4. Native.

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo: UEFI alone | a PC with BIOS starts nothing | – | nothing | – |
| Partition 5 of the format | yes | a new format | wrong on 4096-byte sectors | GRUB's manual |
| Partition 5 by a switch | a table written in use | by hand | one tool more | the same |
| The gap, where BIOS started the PC | no start after a move from UEFI | yes | nothing by UEFI | no |
| **The gap, on every disk** | yes | yes | 3 MB; an option goes away | no |

## Decision

- Chosen: the gap, on every disk: sectors 34 to 2047, in the two halves of ADR 0183.
- Why it wins: on 1 and 2. It loses on 4: the manual wants a partition so that no other software writes there; on a disk
  of monadOS none does. Each switch mends a damaged core.
- By UEFI, a server goes on without it when it fails, and says so.
- A disk of 4096-byte sectors is left as it is. The cloud keeps partition 3, in the same sectors.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Partition 5 of the format | 2 and 3 | disko's `gpt.nix` numbers it by its place | another program wrote in the gap |
| Partition 5 by a switch | 1 | a cut in the table | the same |
| Where BIOS started the PC | 1 | rejected in ADR 0183 too | no disk ever moved |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The step writes over a partition | it refuses a gap where one begins | `test-seal` |
| It fails by UEFI | named, and the version is written | `test-seal` |
| BIOS shows only a disk that was out: the version before starts once | that start mends it | `boot-each-disk` |
| An old BIOS wants an active entry, not written by UEFI | `installer repair` | a hope |

## Confirmation

- `boot-each-disk`, by BIOS too; `installer-bios`.

## Critique

- Strongest objection: a server by UEFI could lose an update to bytes it never reads. Accepted: it goes on.

## Consequences

- `monad.boot.server.bios` goes away. By BIOS nothing checks the core: who writes the disk owns the start.

## Revisit when

- Another program makes partitions on such a disk.
