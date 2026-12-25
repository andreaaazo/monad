<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0074. The last full scrub of a server counts for 35 days

- Status: Accepted
- Date: 2026-12-24
- Area: `modules/disks`
- Decided by: user

## Context

- The design has every block read each month, and `monad-disks status` exit 3 when the last
  check is old; it gave no limit for "old".
- Two monthly scrubs can end more than 31 days apart: the month, up to a day by which
  systemd moves each timer (`AccuracySec=1d` in nixpkgs), and what the later one takes more
  than the earlier, as the data grow.
- Analysis: `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`.

## Drivers

1. A scrub that is late or cut is seen: "never lose data", the owner's constraint.
2. A healthy server exits 0 every day, or its alarm is ignored.
3. The fewest reads of the disks and the fewest parts (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: no scrub | a block that went bad shows when its good copy dies | no alarm | none |
| Monthly, 31 days | seen the same day | 3 at the end of a month of 31 days, for up to a day | one number |
| Monthly, 35 days | seen within 4 days | 0 while a scrub takes under 3 days more than the last | one number |
| Every two weeks, 31 days | seen after two are missed | 0 | twice the reads |

## Decision

- Chosen: monthly, 35 days from the end of the last full scrub.
- Why it wins: the design accepts a month between two scrubs, so 4 days more cost little on
  the first driver, and it is the only monthly one with no false alarm.
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| 31 days | 2 | the dates above | the scrubs ran at fixed times |
| Every two weeks | 3 | an HDD of 18 TB at 200 MB/s is read whole in 25 hours | a month were too long for a block to stay bad |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A scrub that takes 3 days more than the last exits 3 until it ends | the text names the date and the unit; the limit is one constant, `freshness` | none: no server runs yet |
| Linux before 6.19 cuts a scrub at a reboot (`btrfs.nix`), and nothing resumes it | exit 3 names the unit to start | `cut_short` of `disks-scrubbed` |
| The clock is wrong | a date in the future is not fresh | `TestStatusSaysWhenEachSetWasScrubbed` |

## Confirmation

- `TestStatusSaysWhenEachSetWasScrubbed` holds the last minute that counts and the first that
  does not.

## Critique

- Strongest objection: the first draft counted the whole length of a scrub in the gap, but
  only its growth counts, so 33 days would do, and show a missed scrub 2 days sooner.
- Answer: accepted, and the gap corrected. 35 stays: the 2 days are for data that grow.
