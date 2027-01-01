<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0248. A replace cut in its format goes on when typed again, by a name written before its table

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- It wins on two lines of ADR 0205: a `replace` records itself "from the end of the format", and a cut in the format "still
  wants the person". Stopped there, it asked for a `wipefs` by hand, of a disk that it had itself half formatted. A format
  can take hours: dm-integrity writes the whole disk.
- Incident: `claude_docs/reports/incidents/2027-01-01-monados-red-on-main-disks-closed.md`.

## Drivers

1. Nothing of a person is erased unasked.
2. The way on is the same command.
3. An older version that reads the record does no harm.
4. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo: the `wipefs` by hand | yes | no | yes | nothing |
| **A PARTUUID of ours, recorded before the table** | by what each partition holds | yes | yes: void with no `start` | 90 lines |
| The one that `sgdisk` draws, recorded after it | the same | not between the two | yes | 80 lines |
| A flag `formatted` beside `start` | the same | yes | no: it copies on a disk half formatted | 80 lines |

## Decision

- `replace` takes a random UUID from the kernel, records it as `drawn`, then gives it to the start partition by
  `sgdisk --partition-guid`. Once the disk is formatted, it becomes `start`.
- Typed again, with that PARTUUID on the disk, it closes the disk, and looks at each partition: `vfat` on the
  first, dm-integrity or LUKS on the others, are its own; anything else it refuses, with the `wipefs`. Then it draws the
  table of today with the same PARTUUID, and formats.
- No start does: no passphrase is stored. `status` gives the command.
- Why it wins: 2, at a small cost on 1, the files of the second risk. It loses on 4. Door: two-way.
- Details: `claude_docs/code/modules/disks/resume.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | the red run | the format never stopped |
| The PARTUUID of `sgdisk` | 2 | `sgdisk` sleeps a second, `settle` may take two minutes | the kernel drew no UUID |
| A flag | 3 | `json.Unmarshal` skips a field it does not know | no version ever went back |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The person put files on the disk meanwhile | the kinds of each partition | `resume_test.go` |
| Files on its start partition, or in a LUKS of theirs, are erased | none: both look like ours | a hope |
| A leg half formatted does not read | it is closed first | `resume_test.go`, `disks-closed` |
| A deploy changed the table meanwhile | it is drawn again | `resume_test.go` |

## Confirmation

- `disks-closed`: a `replace` killed in the format, then typed again.

## Critique

- "Files put on a kept partition are erased": accepted, each is looked at. "The kept table may not be today's": accepted,
  it is drawn again.

## Consequences

- `join` keeps no record: it asks the `wipefs`.
