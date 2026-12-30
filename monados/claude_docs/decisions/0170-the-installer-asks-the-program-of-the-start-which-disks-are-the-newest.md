<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0170. The installer asks the program by which a server starts which disks are the newest, and stops in doubt

- Status: Accepted
- Date: 2026-12-30
- Area: `installer/program`, `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- The installer called older a disk with files that the others lack: a spare took the place of disk 1, 0 and 2
  worked, then the server started from 1 alone (trial). `Array State` shows places, not who holds them. A
  disk copied halfway, which may know that 0 went on, was not even asked.
- It wins on the events as the rule of the newest in ADR 0157; the rest of 0157 stands.

## Drivers

1. No disk that may hold the only copy of a write is called older.
2. One rule for the start, the return and the installer.
3. No slice bound to the insides of another (principle 1).

## Options

| Option | False and sure | Copies of the rule |
| --- | --- | --- |
| Status quo: events and `Array State` | 947 of 7860 answers with 3 disks and 2 places, 98 of 5767 with 2 | two |
| The rule written again in the installer | 0 | two |
| The package `halves` imported | 0 | one, but two Go modules tied by `replace` and a vendored `internal/` |
| **`monad-arrays --newest`, offered by `monad.disks.arrays`** | 0 | one |

## Decision

- `halves.Newest`: the legs that ran together to the end, and only if every other one is merely old by ADR 0108's
  rule, the spares and the copies cut halfway too. Else exit 65, and the installer stops, saying which copies were
  last written alone.
- The ISO carried the program already, in the system of its server: 0 bytes more.
- When it is missing, fails, or names a stranger, the installer stops with the cause: it never goes back to
  `Array State`. A disk alone here opens without it.
- A disk of an older monadOS reads the same: md writes the superblock, 1.2 since the first server. A field that
  `halves` does not know stops it, and the screen names the file and why.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It stops with nothing to lose: 2301 more of 17722 stories with 3 disks and 2 places, 1250 of 12617 with 2; 259 and 2 fewer | the screen says how to see each disk, and how to go on | the stories, which count cases, not how often they happen |
| The ISO and the server judge by two programs | the same store path | `testJudgesTheDisksOfAServerByTheProgramThatStartsIt` |
| The program names a wrong disk | only disks it was asked about | `TestEnrollUsesNoDiskWhenNoneSaysWhichIsTheNewest` |

## Confirmation

- `TestNoStoryLosesAWrite` judges `Newest` on 140000 stories, 35000 more with writes that fail.
- `TestEnrollCallsNoDiskOlderWhenItIsInDoubt`, `TestEnrollShowsTheProgramTheDisksWithNoWholeCopyToo`.
- The counts: the old rule written again in a scratch test, on the disks of `newStart`, seeds from 0 to 19999.

## Critique

- Of both critics: a disk copied halfway, though it is here, never reached the program, so the installer opened a
  stale one unasked, and the stories hid it. Accepted: it is shown too, and the stories judge it.

## Consequences

- With a number from 2 up, which md gives twice, a merely old disk stops the installer: the owner unplugs it.
