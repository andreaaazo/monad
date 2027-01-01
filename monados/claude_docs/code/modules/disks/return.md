<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Which disk comes back

The rule for a leg that was out of its array while the others ran (ADRs 0108, 0123, 0204, 0226, 0263; words: `halves.md`):
`program/internal/halves`. `Read` decodes a superblock and its bitmap; `Return` gives the option of mdadm that brings
the leg back, or why it stays out. It writes on no disk; `return-disks` does, for any leg (ADR 0132).

## The rule

| The leg | The answer |
| --- | --- |
| it lists as active a whole leg in use, with number 0 or 1: merely old, or a copy that was cut | `--add-spare` |
| whole, beside any number: the roll names it, and it went at most 1 update past its last whole moment | `--add-spare` |
| a spare, and it lists as active a whole leg in use, with any number | `--add-spare`; when a copy on it may have been cut, after the read beside number 0 or 1, else never |
| every other one | it stays out, and why |

- md ends a write only once the superblocks say which disk is gone: a leg that lists a disk has no write
  that this disk lacks. But the writes under way as it dies, and a flush, end at once
  (`raid1_end_write_request`, `md_flush_request`): an accepted loss.
- The number tells, not the place. md gives one from `raid_disks` up again, once its disk is out. An array born with one
  disk may give 1 twice, but `raid_disks` then differs: mdadm refuses too (`compare_super1`).
- A copy gets the new writes too (`raid1_write_request`): with its source out, it may hold the only one. md can turn it
  back into a spare (`raid1_remove_conf`), whose copy `return-disks` judges.
- What proves a disk beside a later number, and that no copy was cut on a spare: `roll.md`.
- Out too: another `raid_disks`; a leg that is faulty, or a replacement; a superblock with a wrong
  checksum, or a feature that `Read` does not know.
- A leg in use proves something only when whole: not while it is copied, nor with blocks it could not write
  (`MD_FEATURE_BAD_BLOCKS`), which the other may hold.

## Why only --add-spare

`--add` tries `--re-add` first (`Manage.c`), and with a spare in the place of an old disk md then says `in_sync`, with
65536 sectors that differ (VM). `--add-spare` copies all, with a new number and no check.

## What the start does

- `return-disks` asks the disks out, all at once (`mute.md`), adds back each leg the rule lets in, and waits 5 seconds
  for its place: then `systemd-cryptsetup@fast`, ordered after it, opens the data. For one with no place, as when md
  copies another, `monad-disks-read` waits, then opens them, as for one back later: `opening.md`.
- It reads each superblock once, for 15 seconds, by `dd iflag=direct`: md skips the cache. A disk in use counts when
  `in_sync` before and after: md leaves that of a faulty one whole (`md_update_sb`). One unread is named, and fails
  when no other vouches.
- An old disk, or a spare caught as it took its place (`roll.md`), waits for `monad-disks-read`, unless two whole ones are in use: `read.md`. While a copy of
  `look --write` has no answer, none comes back, and one not open waits too: `write.md`. Nor does the new disk of a `replace` of a
  newer version: `records.md`.
- The journal names one that stays out, and why, and one not open (`names.md`); `status` exits 1. The unit fails only
  when a read, a write or mdadm does, which stops no update (`boot/confirm.md`). A disk that had a place, maybe a half,
  gets no command that erases it: `status` gives its step (`status.md`).

## Tests

- `halves_test.go`: each fact at its edge; bytes that mdadm wrote.
- `stories_test.go`, `cut_test.go`: random stories, and a judge blind to the rule; a rule without one fact loses a write.
  A new one turns `TestTheRuleKeepsWhatAWrongOneLoses` red: it wants a new seed.
- `disks-places`: a second return, a number given to another, a cut before the place. `disks-halves`: an old disk in both
  arrays.

## Weighed and left

- All the spares in one `--add-spare`, with one roll before and one after: the unit runs 3.2 s with six, but who enters
  waits for it 0.3-0.8 s of 26 (CI, one pair), and the roll decides which old disk comes back.

## Open points

- Closed: a half, or a disk that nothing proves old, waits for `keep`.
- The rule wants a start that names no spare to mdadm (ADR 0124): an old one whose number was given again would
  start as whole, not copied (VM).
