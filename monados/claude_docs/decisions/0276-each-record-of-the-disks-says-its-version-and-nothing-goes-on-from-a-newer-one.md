<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0276. Each record of the disks says its version, and nothing goes on from a newer one

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- `monad-disks` writes what it does in `/var/lib/monad-disks/`. A server whose trial fails goes back by itself, and its older program reads
  what the newer one wrote.
- JSON in Go ignores a field it does not know: a `replace` of a later version, cut, would be gone on with by rules that it does not follow.
- No server has such a record today; after the first release it is a migration.

## Drivers

1. No data lost by a record misread.
2. The way back works: an older program says what to do.
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: care at each change, as ADR 0248 took | as far as its author sees | it goes on, rightly or not | nothing |
| **A `version`, nothing goes on from a newer one** | yes | it names the update | 50 lines |
| Unknown fields refused (`DisallowUnknownFields`) | not a field whose meaning changed | no: a harmless field stops it too | 5 lines |
| A file name for each version | yes | no: the older one sees no record, and a disk not blank | 20 lines |

## Decision

- `"version": 1` in each record of JSON, written in one place. None means 1, so what was written before reads as it did.
- A higher one: a cut `replace` and a copy that waits are not touched, and the program names the update that knows how to go on. The ways out
  by hand stay, after it: the newer version may be the broken one.
- Its fields serve for words alone: which disk a newer `replace` brings in, so the return leaves it out, and the blocks that a scrub lost.
- The progress of a newer read counts as none, and all is read again.
- When it goes up, and the rest: `claude_docs/code/modules/disks/records.md`.
- It wins on 1 and 2, and loses on 3 to the status quo.
- Door: one-way from the first release, two-way until then.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | ADR 0248 had to refuse an option for it | the records never changed |
| Unknown fields refused | 2 | any new field stops an older program, harmless or not | each field were vital |
| A file name for each | 2 | a `replace` typed again finds the disk signed, and asks for a wipe | no older program ever ran after |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Someone changes a meaning and leaves the number | the rule beside the constant, and in the doc | none: a review |
| A record of today is refused | none and 1 read the same | `version_test.go`, each record |

## Confirmation

- `TestARecordSaysItsVersion`, `TestNothingIsDoneOnARecordOfANewerVersion`.

## Critique

- The strongest objection: a scrub of a newer version that lost blocks counted as none, so `status` said whole. Cured: its fields are read.
