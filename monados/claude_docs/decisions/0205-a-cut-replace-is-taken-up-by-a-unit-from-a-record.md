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

- `replace` copies for hours. A power cut stops it, and the server restarts with its data closed (ADR 0035) until someone
  types the same command.
- Design: `claude_docs/reports/designs/2026-12-31-an-old-disk-and-a-cut-replace.md`, choice 3.

## Drivers

1. Resilient: the data come back with nobody there.
2. Nothing is formatted or erased with nobody there.
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: typed again | no | yes | nothing |
| btrfs resumes its own copy | no: it wants the data themselves mounted with a disk missing | yes | nothing |
| **A record and a unit** | yes | yes: the unit never formats | 350 lines |

## Decision

- `replace` writes, once the new disk is formatted and its passphrase is in, a record in `/var/lib/monad-disks`: the old
  disk, the new one, and the PARTUUID of its start partition, random at each table. It goes when the `replace` ends well.
- `monad-disks-replace` runs at a start with a record, after the return, and does what the command does, but never
  formats and never asks.
- A refusal, or one that does not read, ends nothing: the unit stays up, and tries again each minute. A step that fails
  ends it, and no start takes it up again: `status` gives the command.
- A record whose disk is gone, is not declared, or has another PARTUUID does nothing, and `status` names it.
- **What ADR 0035 asks**: the data stay unmounted until the owner acts. They acted by typing `replace`, and the unit goes
  on with that alone. **What it does not ask**: that no btrfs is opened with a disk missing. This one is, in a mount of
  its own that no service sees, as the command does; no unit of the data starts before each copy is whole.
- Why it wins: driver 1.
- Details: `claude_docs/code/modules/disks/resume.md`, written with it.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | `replace.go` | power never went |
| btrfs alone | 1 | ADR 0035 | data opened with a disk missing |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It runs beside another change of the disks | the turn of `join`, taken at each try | `replace_test.go` |
| It fails a version on trial | it waits inside itself; no `Restart=`, as `auto-restart` counts as failed | `replace_test.go`, nix-unit |
| The disk was swapped or formatted since | the PARTUUID | `replace_test.go` |

## Confirmation

- `disks-grown`: a power cut in the copy, then whole with nothing typed.

## Critique

- "A refusal fails a version on trial": accepted, the unit waits.

## Consequences

- A cut while the disk is formatted still wants the person: the passphrase is stored nowhere.
