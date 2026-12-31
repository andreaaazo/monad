<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0139. An old disk comes back only once a scrub has read what the disk in use holds

- Status: Accepted (0231)
- Date: 2026-12-26
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- A start copies the disk in use over an old one (ADR 0132): a block that no longer reads there is then lost on both
  (VM). That ADR wants a read first, with the fast data closed (ADR 0035).
- Design: `claude_docs/reports/designs/2026-12-26-the-read-before-a-disk-comes-back.md`.

## Drivers

1. Resilient: no last good copy erased.
2. The owner knows the file.
3. Essential, principle 10.
4. Fast: the fast data stay closed.

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo; `check` of md | no: with one disk it reads 0 KiB (VM) | no | | |
| `dd` of the whole leg | yes | the block | a record | the whole disk |
| `btrfs scrub resume` | no: a cut can hide a bad block (`scrub.c:2305`) | the file | nothing | what is used |
| **The call under it, 16 GiB at a time** | yes, but free space | the file (VM) | a record | what is used |
| `bbl=no`: the copy stops at the block | yes (VM) | the block | one word | nothing |

## Decision

- Chosen: the scrub in parts, in `monad-disks-read`, a unit that nothing waits for. It reads, judges the old disk again,
  adds it, then opens the fast data. It writes nothing on them: a snapshot in memory over a LUKS read-only.
- A part counts once its call ended with nothing lost, on the same disks; a restart reads the others.
- A block that does not read: the old disk stays out, unwritten; `monad-disks look` opens it.
- Two whole disks in use, no bad block: no read.
- **A mark of md on a block of the disk in use no longer keeps the other out by itself**: after a clean read it holds
  nothing, or one of two copies of btrfs's own blocks.
- Why it wins: drivers 1 and 2.
- Details: `claude_docs/code/modules/disks/read.md`.

## For the user to sign, before the first server

**Not signed yet.** A block read at 14:00 that breaks at 15:00, before its copy at 15:20, is lost.
Since 2026-12-29 the copy also erases an old disk that has unreadable blocks, as any other old one.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| `dd` of the whole leg | 2, 4 | an 8 TB disk: 10 to 20 hours | the data had no checksums |
| `bbl=no` | 2 | VM: the old disk is left half copied | the wait mattered more |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A stop or a kill in the read | the call is cancelled, the LUKS closed | `disks-read` |

## Confirmation

- `disks-read`: with a bad block in a file, the old leg keeps its checksum.

## Critique

- "An older version copies with no read" (blocking, true: VM). The first version installed on a server holds the whole
  design.

## Consequences

- The fast data on md stay closed for minutes, 20 hours on 8 TB.

## Revisit when

- The user opens the fast data on one disk (ADR 0035).
