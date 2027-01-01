<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0262. A disk that gave bad blocks is named at the login, its set whole, until a full check meets none

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the session `manager-monados`, which the user delegated

## Context

- md writes a bad block again from the other copy: a disk that rots showed only as a count in `monad-disks status`. ADR 0150
  prints at the login only the sets that are not whole: this one wins on that line.
- md's `errors` of a leg counts what a read or a scrub meets, never what a check meets (`raid1.c`, Linux 6.18.71; trial: 0
  after a check that wrote a rotten block again, 128 after a read).

## Drivers

1. What ages is told, with its disk.
2. No false alarm.
3. It goes away once mended.
4. The least new access (principle 16).

## Options

| Option | Names the disk | No false alarm | Goes away | Access |
| --- | --- | --- | --- | --- |
| Status quo | no | yes | next check | none |
| A. `mismatch_cnt` above 0 | no | no: a dropped TRIM counts the same | next check | none |
| B. `errors` alone | not what a check meets | yes | never | none |
| **C. `errors`, and dm-integrity's count over the check** | but a sector that only a check finds unreadable | yes | next full check | `/dev/mapper/control`, for the check |

## Decision

- Chosen: C. The set stays whole, exit 0. The login prints one line, whose step is the check by hand; the next month does it
  alone.
- `errors` counts since the last full check, which takes off the older ones; a disk that enters begins at zero, since `mdadm`
  gives it the count of another.
- It wins on 1 over A and B, on 3 over B. It loses on 4: that device can stop a disk too.
- Details: `claude_docs/code/modules/disks/bad-blocks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| A, or A beside C | 1, 2 | `raid1-10.c`; a trimmed block may read as anything | every disk read zeros there |
| B | 1, 3 | the trial above | a check raised it |
| The kernel's log | 1 | text, rate limited | it had a field for the leg |
| SMART | 4 | a program and a service more | nothing else read the disks |
| A count kept to compare with | 1, 2 | that copy (trial); the same number may come again | each disk kept its own |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A sector that the disk does not read, met by a check alone | `status` says how many sectors differed | none: an open point |
| A cut check loses what md wrote again | it keeps the disks that it met | `TestACutCheckKeepsWhatItMet` |
| A good disk accused | a zero as it enters | `TestAReturnedDiskHasNoErrorsOfAnother` |
| A read just before the monthly check, cleared unseen | none | accepted |

## Confirmation

- The tests above, and `count_repairs` of `disks-scrubbed`.

## Critique

- A good disk that joins was accused (important). Accepted: the zero.
- A cut check lost what it met (important). Accepted.
