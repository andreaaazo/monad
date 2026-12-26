<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Which disk comes back

The rule for a leg that was out of its array while the others ran (ADR 0108, 0123; the words, in
`halves.md`): `program/internal/halves`. `Read` decodes a superblock; `Return` gives the option of mdadm
that brings the leg back, or why it stays out. It writes on no disk, and `return-disks` calls it.

## The rule

| The leg | The answer |
| --- | --- |
| it lists as active a whole leg in use, with number 0 or 1: merely old, or a copy that was cut | `--add-spare` |
| a spare, and it lists as active a whole leg in use, with any number | `--add-spare` |
| every other one | it stays out, and why |

- md ends a write only once the superblocks say which disk is gone: a leg that lists a disk has no write
  that this disk lacks. But the writes under way as it dies, and a flush, end at once
  (`raid1_end_write_request`, `md_flush_request`; new ones wait, `md_write_start`): an accepted loss.
- The number tells, not the place: a place is given again, and a number from `raid_disks` up too. An array
  born with one disk may give 1 twice, but `raid_disks` then differs: mdadm refuses too (`compare_super1`).
- A copy gets the new writes too (`raid1_write_request`): with its source out, it may hold the only one. md
  can turn it back into a spare (`raid1_remove_conf`), and nothing tells the two apart: so a spare needs a
  witness too, with any number, or after two replacements it would never return.
- Out too: another `raid_disks`; a leg that is faulty, or a replacement; a superblock with a wrong
  checksum, or a feature that `Read` does not know.
- A leg in use proves something only when it is whole: not while it is copied, nor with blocks it could
  not write (`MD_FEATURE_BAD_BLOCKS`), which the other may hold.

## Why only --add-spare

Tried in a VM, mdadm 4.6 and Linux 6.18.68. `--add` tries `--re-add` first (`Manage.c`), so it does the same.

- **An old disk by `--re-add`**: a spare takes its place, its copy ends, and the bitmap is cleared
  (`md-bitmap.c`). md then says `in_sync`, `degraded` 0, and 65536 sectors differ.
- `--add-spare` always copies all and gives a new number, but checks nothing: it erases a leg that must stay
  out.

## By hand

- `mdadm --examine` shows places, never numbers. So a person can tell only on a server with two disks that
  never had another: `Array State : AA` on the leg that was out, and an empty list from `mdadm
  --examine-badblocks` on the one in use. `Return` and `systemd-cryptsetup@fast` say so.
- Then `sudo mdadm /dev/md/system --add-spare /dev/mapper/integrity-system-<n>`.

## Tests

- `halves_test.go`: each case; bytes that mdadm wrote; that the stories catch `--re-add`, by seed too, and a
  person who skips a check; and that no disk is written over with a write that its source lacks.
- `stories_test.go`: the judge, written without seeing the rule. It reads only the data: a confirmed write
  stays on a whole disk, and whole disks in use never differ. 20000 stories for each of 7 shapes, seeds from
  0. It plays the start as it will be, and leaves out the joined halves of `halves.md`, replacements,
  blocks written in part, and bad blocks.
- When the judge or the rule changes, a seed plays another story: `TestTheRuleKeepsWhatAWrongOneLoses` turns
  red, and wants a new one.
- The numbers of ADR 0123: A, seeds 0 to 999999 of each shape, with `stories` raised; the rest, 0 to 99999. B
  is `--re-add` for whole legs, where `offer` first sets every bit of `s.log.marks`; read back, only while the
  array is short of a disk.

## Open points

- No test holds yet what each option does in mdadm, nor opens `md_fast` by the step that the message of
  `systemd-cryptsetup@fast` names: both ship with the unit, in a VM. Until then `vm-test/server.py` and
  `modules/boot/vm-test/steps.py` mend `md_system` by `--re-add`: right there, as nobody took the place.
- The unit checks the bad blocks itself: a person should not have to.
- With three disks or more, a chain of faults loses a write (seen in a VM): md turns a copy back into a
  spare, its source dies, a stale disk starts, and gives a number that the spare lists to another disk.
- **The unit that will call the rule waits for a start that names no spare to mdadm**, held by the test
  `test-disks-arrays` of that work. Today an old spare whose number was given again, or one cut while it takes
  a place, starts as whole with no copy (VM: 61440 sectors differ), so it proves nothing.
