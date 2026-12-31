<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Which disk comes back

The rule for a leg that was out of its array while the others ran (ADR 0108, 0123; words: `halves.md`):
`program/internal/halves`. `Read` decodes a superblock; `Return` gives the option of mdadm that brings the
leg back, or why it stays out. It writes on no disk; `return-disks` does, for any leg (ADR 0132).

## The rule

| The leg | The answer |
| --- | --- |
| it lists as active a whole leg in use, with number 0 or 1: merely old, or a copy that was cut | `--add-spare` |
| a spare, and it lists as active a whole leg in use, with any number | `--add-spare` |
| every other one | it stays out, and why |

- md ends a write only once the superblocks say which disk is gone: a leg that lists a disk has no write
  that this disk lacks. But the writes under way as it dies, and a flush, end at once
  (`raid1_end_write_request`, `md_flush_request`): an accepted loss.
- The number tells, not the place: a place is given again, and a number from `raid_disks` up too, so a disk that
  came back once proves nothing (ADR 0132). An array born with one disk may give 1 twice, but `raid_disks` then
  differs: mdadm refuses too (`compare_super1`).
- A copy gets the new writes too (`raid1_write_request`): with its source out, it may hold the only one. md
  can turn it back into a spare (`raid1_remove_conf`): a spare needs a witness too, with any number, or two
  replacements would shut it out.
- `Return` cannot tell that copy on a spare: `return-disks` does (ADR 0129). A spare lists no free place (`R`: held
  twice), and its bitmap is all marked, as `mdadm` writes it (`write_bitmap1`), until md writes its own
  (`md_start_sync`).
- Out too: another `raid_disks`; a leg that is faulty, or a replacement; a superblock with a wrong
  checksum, or a feature that `Read` does not know.
- A leg in use proves something only when whole: not while it is copied, nor with blocks it could not write
  (`MD_FEATURE_BAD_BLOCKS`), which the other may hold. The leg that is out only lacks its own: `halves.md`.

## Why only --add-spare

In a VM, mdadm 4.6, Linux 6.18.68. `--add` tries `--re-add` first (`Manage.c`).

- **An old disk by `--re-add`**: a spare takes its place, its copy ends, and the bitmap is cleared
  (`md-bitmap.c`). md then says `in_sync`, `degraded` 0, and 65536 sectors differ.
- `--add-spare` copies all, with a new number and no check.

## What the start does

- `return-disks` asks the disks out, all at once (`mute.md`), adds back each leg the rule lets in, and waits 5 seconds
  for its place: then `systemd-cryptsetup@fast`, ordered after it, opens the data. For one with no place, as when md
  copies another, `monad-disks-read` waits, then opens them, as for one back later: `opening.md`.
- An old disk waits for `monad-disks-read`, unless two whole ones are in use: `read.md`. While a copy of
  `look --write` has no answer, none comes back, and one not open waits too: `write.md`.
- The journal names one that stays out, and why, and one not open (`names.md`); `status` exits 1. The unit fails only
  when a read or mdadm does, which stops no update (`boot/confirm.md`). A disk that had a place, maybe a half, gets no
  command that erases it: `status` gives its step (`status.md`).

## Tests

- `halves_test.go`: each case; bytes that mdadm wrote; the stories catch `--re-add` and a rule for every disk.
- `stories_test.go`: the judge, blind to the rule: a confirmed write stays on a whole disk, and whole disks in
  use never differ. 20000 stories for each of 7 shapes, and 5000 where a write fails on one disk and a
  read forgives it; no joined halves, no replacements.
- `cut_test.go`: the same, with copies that md gives up and disks added after, by each sign.
- `disks-halves`: an old disk back in both arrays, whole; the other half, unwritten.
- A new judge or rule turns `TestTheRuleKeepsWhatAWrongOneLoses` red: it wants a new seed.
- The counts of ADR 0123: seeds from 0, `stories` raised.

## Open points

- By increments 1 and 4 of `claude_docs/reports/designs/2026-12-31-an-old-disk-and-a-cut-replace.md` (ADRs 0204, 0226): a
  disk back beside numbers above 1; one that came back as a spare, until a `replace` (`--help`, VM).
- Closed: a half, or a disk that nothing proves old, waits for `keep`, as both may hold writes of their own.
- The rule wants a start that names no spare to mdadm (ADR 0124): an old one whose number was given again would
  start as whole, not copied (VM).
