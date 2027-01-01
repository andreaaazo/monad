<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer opens a server

`opened.go` and `internal/mirror`, for `installer enroll` on a server (ADR 0157), and `open.go`, for
`installer open`. The parts of a server are found by the labels of its partitions (`Parts` of
`internal/machine`).

## The look, which writes nothing

- While something holds a part of a monadOS here (its partition has a child in `lsblk`), as an installation
  or an `open` that runs does, nothing is asked or opened, and the screen says to run `reboot`: a look would
  call each whole disk not whole (trial).
- Each part, for `enroll` the system's alone, is opened over a layer: `dmsetup` makes a snapshot of the
  partition whose changes go to a sparse file on the ISO, in memory. What replays a journal writes there:
  the disk stays the same, byte by byte (trial, `cmp` of whole images). 256 MiB hold the largest journal,
  of 64.
- `integritysetup open --allow-discards`, as the server opens it. Without it each trimmed block reads as
  damaged, and `mdadm --examine` finds nothing (trial): `dm-integrity.c` gives it a tag of its own.
- No whole copy: no active place, no state of the others, a copy cut halfway, or a disk still listed that
  answers no more. Only a layer that the ISO cannot make stops the look.

## Which disks are used

- `monad-arrays --newest`, by which a server starts too (`monad.disks.arrays`, ADR 0170), names the copies to use. It
  reads spares and copies cut halfway too: they may know that another went on.
- A copy is older, and left out, only when its superblock lists as active one of those used (`return.md`), never by
  its events.
- In doubt (exit 65) it stops, and the screen says which copies were last written alone. When the program fails, or
  names a stranger, it stops with the cause.
- A copy last written with a disk that is not here, or does not read, cannot know whether that one went on
  (`Lacks`): the screen asks before a disk is opened.
- It stops at the disks of two servers, and at a workstation's beside a server's. A cloud server's is told, and left.

## `installer open`

- Everything stays over the layers: md, LUKS and btrfs replay what they must in memory. The mounts are
  `ro`, `degraded`.
- After a power cut md brings its two copies in line at once: 40 marks of 64 MiB filled a layer in a second,
  and md threw that copy out while the person read (trial). So the arrays start `--readonly`, are frozen
  (`--action=frozen`), then opened to write in memory, which btrfs needs to replay its log.
- `max_read_errors` rises too: past 20 blocks that do not read, md throws a copy out, and with it the
  blocks that only that copy still reads (`exceed_read_errors` in `raid1-10.c`; trial).
- Before the look, `blockdev --setro` holds each whole disk of the server: the kernel refuses to open it,
  or a part of it, to write or to discard (`bdev_read_only` in `block/`, 6.18.68 and 7.3.9; trial). The
  shell is root's: a wrong command changes nothing. A disk that cannot be held is not opened. `--setrw`
  ends it.
- The fast data are picked as the system is. The large ones are a btrfs over a LUKS for each disk, and all
  of them open, an older one too: a server keeps a checksum of each block, so btrfs reads from the other
  what the older one holds wrong (trial).
- A workstation's disk beside them is no fault: a PC that works can hold those of a dead server.
- It asks the passphrase once, and shows it: 64 letters typed blind are typed wrong. It asks
  again while nothing opens and a part says that it is wrong; the screen is then cleared. `cryptsetup`
  reads it on its input, so no log holds it.
- What does not open is named, and the rest is shown. A disk that is away cannot be named, as the large set
  of one is not known: the screen says that what is missing may be there.

## The opening of `enroll`

- The layers are closed first, then the chosen parts are opened for real and `mdadm --assemble --run`
  starts them, one alone too: the server takes the other back at its next start (trial).
- The mounts have `nodiscard`: the server opens a hard disk without discards, and reads no trimmed block.
- Every exit closes what was opened, the last first. An `enroll` that stops writes nothing.

## Open points

- A disk that is not here, and whose place a spare took, is not asked about: no place in `Array State` is empty.
