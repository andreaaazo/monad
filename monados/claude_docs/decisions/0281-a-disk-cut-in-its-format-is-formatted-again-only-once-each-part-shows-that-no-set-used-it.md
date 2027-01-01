<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0281. A disk cut in its format is formatted again only once each part shows that no set used it

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- It wins on a line of ADR 0248: with its PARTUUID on the disk, `vfat`, dm-integrity and LUKS "are its own".
- Each disk in use has its copy of the record. One that goes out during the format keeps it; the others fill the new disk, then
  die. After a start from that one, `status` named the `replace` that erased the newest copy.
- "Never lose data" (the user).

## Drivers

1. No copy that may be the only one is erased unasked.
2. A true cut goes on by the same command (ADR 0248).
3. `status` names no step that loses data.
4. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | no: a full disk has the same kinds | yes | no | nothing |
| The `wipefs` by hand, as before ADR 0248 | yes, asked | no | yes | less code |
| The superblock of md refuses | not one just erased, nor a btrfs | yes | with the return | 90 lines |
| **Each part reads as the format leaves it** | yes | yes | with the return | 120 lines |
| The dates of record and superblock | no: a clock may be wrong | yes | yes | 60 lines |

## Decision

- Before it closes anything, `replace` reads each partition but the start one. One with a signature, or open, must hold 128 KiB of
  zeros, as `integritysetup` leaves them, or a LUKS no btrfs. Else it refuses.
- The format first erases the signatures of its partitions: a superblock seen later is of a set, not of an older life.
- So `return-disks`, which reads them at each start, removes the record once the new disk shows one: `status` names no `replace`.
- It wins on 1 and 3, loses on 4. Door: two-way.
- Details: `claude_docs/code/modules/disks/resume.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | `disks-places` | no disk went out in a format |
| The `wipefs` | 2 | ADR 0248 | a format were short |
| The superblock alone | 1 | an add erases it first (ADR 0270) | it did not |
| The dates | 1 | a clock that lost the time (`start.md`) | each start had the time |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A true cut is refused: just before the first zeros of a part, in a LUKS with no key yet, or before the signatures go | the message gives the `wipefs` | `resume_test.go` |
| Files on its start partition | none, as in ADR 0248 | a hope |

## Confirmation

- `disks-places`: a start from a disk that went out; `resume_test.go`.

## Critique

- "A part whose first sector does not read shows no signature": each is read first. "An old superblock removes the record of a true
  cut": the format erases it. Both accepted.

## Consequences

- A `replace` typed again takes seconds more.
