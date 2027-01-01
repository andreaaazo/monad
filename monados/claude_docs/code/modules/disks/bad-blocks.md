<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A disk that gives bad blocks

How the owner learns that a disk of a mirror rots, while both copies are good (ADR 0262). Blocks that no copy holds: `halves.md`.

## How it works

- md writes a bad block again from the other copy. Two counters say whose it was, each blind to the other's case (Linux 6.18.71):
  - `errors` of the leg, in `/sys`, for a read or a scrub (`fix_read_error`, `raid1.c`). md keeps it in the superblock, over a restart.
  - the count of dm-integrity, by `dmsetup status`, for the monthly check, which raises no `errors` (`process_checks`; trial). Only root
    reads it, so `check-array` keeps in its result, as `met`, the legs on which it grew. A leg goes there with its disk.
- `errors` counts since the last full check: at its end the check takes off those that it found as it began. It reads both once md is at
  rest, so that a disk just copied is among them.
- A disk that enters gets a zero: `mdadm --add-spare` copies the superblock of another one, its count too (`Manage.c`, 4.6).
- `status` names a disk with `errors`, or in `met`. The set stays whole, exit 0, and the line says it beside that word; in a set that is
  not whole it is one line more, with no step.
- The step is the check, which ends the line once it meets nothing. It never says to take the disk out: the other copy would be the
  only one.
- A cut check adds what it met to `met`: md wrote it again already, and the next one would find nothing.
- Not by `mismatch_cnt`: where md drops a TRIM, or a disk gives anything for a trimmed block, two good copies differ.
- Only a leg in use counts: no check reads a spare.
- The unit keeps its private `/dev`, with `/dev/mapper/control` alone beside it.

## Tests

- `check_test.go`: what a check keeps, whole or cut, and each answer of `status`. `return_test.go`: the zero. `test-disks-greeting`: the
  line at the login, alone, with a late scrub, beside a set that is not whole.
- `disks-scrubbed`: a rotten block met by the check, told, then gone at the next. `disks-server`: two legs, met by reads.

## Open points

- A sector that the disk itself does not read, met by a check alone, names no disk: dm-integrity counts only what does not match, and
  md only `mismatch_cnt`. On the slower disk of a mixed mirror the check is the only reader. To try: `ioerr_cnt` of a SATA or SAS
  disk, with `scsi_debug`.
- A disk added by hand with `mdadm` keeps the count that it copied, until a full check.
- Bad in both arrays, a disk has a step in each.
