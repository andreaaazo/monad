<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0205. A cut replace is taken up by a unit, from a record

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- `replace` copies for hours. After a power cut the data stay closed (ADR 0035) until someone types it again.
- Design: `claude_docs/reports/designs/2026-12-31-an-old-disk-and-a-cut-replace.md`, choice 3.

## Drivers

1. Resilient: the data come back alone.
2. Nothing is formatted or erased with nobody there.
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: typed again | no | yes | nothing |
| btrfs resumes its own copy | no: it wants the data mounted with a disk missing | yes | nothing |
| **A record and a unit** | yes | yes | 600 lines |

## Decision

- `replace` records, from the end of the format until it ends well, the old disk, the new one, and the PARTUUID of its
  start partition, random at each table.
- At a start with a record `monad-disks-replace` does what the command does, but never formats and never asks.
- A refusal waits in the unit, which tries again each minute. A failure ends it for good: `status` gives the command.
- A record of a disk that is gone, not declared or formatted since does nothing: `status` names it.
- **A new disk cut before its place**, beside numbers above 1, enters by the record alone (ADR 0226 leaves it out): when
  each disk in use has a `Device UUID` that the record named just before the add, the new one lists it as active, and its
  bitmap is all marked.
- **ADR 0035** wants the owner to act before the data are mounted: typing `replace` was that, but not for a set that misses
  another disk, was left stopped, or keeps one copy of a part. The data start after the copy.
- Why it wins: driver 1.
- Details: `claude_docs/code/modules/disks/resume.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | `replace.go` | power never went |
| btrfs alone | 1 | ADR 0035 | data opened with a disk missing |
| The new disk enters while its record names no place given | a write | 1 of 800000 stories: the power goes before the word | md told before it gave a place |
| It enters by the numbers it lists | a write | 56 of 500000 stories; by UUID none of 2000000, where 119819 enter | no number came twice |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It runs beside another change of the disks | the turn of `join` | `resume_test.go` |
| It fails a version on trial | it waits, with no `Restart=` | `resume_test.go`, nix-unit |
| The disk was swapped or formatted since | the PARTUUID | `resume_test.go` |
| The stories are not md | the bitmap, too | `record_test.go`; `disks-spares` |

## Confirmation

- `disks-grown`: a power cut in the copy, nothing typed.

## Critique

- "A refusal fails a version on trial": accepted. "It starts an array beside a disk that does not answer, maybe the newest":
  accepted, it starts none.

## Consequences

- A cut in the format still wants the person: the passphrase is stored nowhere.
