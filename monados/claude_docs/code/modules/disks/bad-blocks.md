<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A disk that gives bad blocks

How the owner learns that a disk of a mirror rots, while both copies are good (ADR 0262). Blocks that no copy holds: `halves.md`.

## How it works

- md writes a bad block again from the other copy. Three things say whose it was, each blind to the case of the others (Linux 6.18.71):
  - `errors` of the leg, in `/sys`, for a read or a scrub (`fix_read_error`, `raid1.c`). md keeps it in the superblock, over a restart.
  - the count of dm-integrity, by `dmsetup status`, for the monthly check, which raises no `errors` (`process_checks`; trial). Only root
    reads it, so `check-array` keeps in its result, as `met`, the legs on which it grew. A leg goes there with its disk.
  - the event `block_rq_error` of the kernel, for a sector that the disk itself does not read (ADR 0279). In a check md mends it, and neither
    count above moves (trial).
- **The event**: `listen.go` has the kernel write in `/sys/kernel/tracing/instances/monad-disks-<array>`, a folder of that check alone, from
  before the read until after it, and counts each read that failed in the partition of a leg, as `fails` of the result. It names the disk
  by number and the first sector of the request, on SATA, SAS, USB and NVMe alike. A check that is cut adds what it heard.
- The leg is found in `/sys`, under its open device: the unit has a `/dev` of its own, with no name of a disk in it.
- **What the kernel does not say** is written as `deaf`, and stops no check: a folder that does not open, words that changed, lines that it
  dropped, a disk with a number that is none here, a leg that is not found. `status` then says that no disk could be named, never `whole` alone. A deaf check takes
  back no name: that is for one that hears.
- **Killed**, a check would leave md mending what nobody hears. `ExecStopPost` runs `end-check`, which stops md, keeps what was heard as of a
  check that was cut, and closes the folder. The folder is its mark of one that was killed, so a check that
  cannot listen takes its own away.
- After a check that was cut, `status` does not say that md wrote the blocks again: where no copy reads, it did not (`halves.md`).
- Of the tracing of the kernel the unit writes in `instances` alone, and the other confined units of the disks see none of it.
- `errors` counts since the last full check: at its end the check takes off those that it found as it began. It reads both once md is at
  rest, so that a disk just copied is among them.
- A disk that enters gets a zero: `mdadm --add-spare` copies the superblock of another one, its count too (`Manage.c`, 4.6).
- `status` names a disk with `errors`, in `met`, or in `fails`, with how many reads. The set stays whole, exit 0, and the line says it beside that word; in a set that is
  not whole it is one line more, with no step.
- The step is the check, which ends the line once it meets nothing. It never says to take the disk out: the other copy would be the
  only one.
- A cut check adds what it met to `met`: md wrote it again already, and the next one would find nothing.
- Not by `mismatch_cnt`: where md drops a TRIM, or a disk gives anything for a trimmed block, two good copies differ.
- Only a leg in use counts: no check reads a spare.
- The unit keeps its private `/dev`, with `/dev/mapper/control` alone beside it.

## Tests

- `check_test.go`: what a check keeps, whole or cut, which events count, a kernel that says none, and each answer of `status`. `return_test.go`: the zero. `test-disks-greeting`: the
  line at the login, alone, with a late scrub, beside a set that is not whole.
- `disks-scrubbed`: a rotten block met by the check, told, then gone at the next; a sector that one disk of an NVMe pair (QEMU, `blkdebug`) and
  of a SATA one (`scsi_debug`) does not read; a kernel with no tracing. `disks-server`: two legs, met by reads.

## Open points

- `fails` counts requests, not sectors: md asks for 64 KiB at once.
- An NVMe disk with more paths gives its events to a path, whose number may not be that of the disk: then it is `deaf`. Not tried.
- A disk added by hand with `mdadm` keeps the count that it copied, until a full check.
- Bad in both arrays, a disk has a step in each.
