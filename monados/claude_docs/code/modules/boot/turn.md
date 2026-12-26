<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The menu of a server, and whose turn it is

`grub/server.cfg` and `mirror.sh --align` (ADR 0144). A *half*: the disks that ran while the others were out
(`claude_docs/code/modules/disks/halves.md`).

## The menu

- One entry for each version on the disks whose turn it is, newest first: `monadOS 12`. Two halves can write two
  versions with one number: at one turn the first by store path is listed, the same at each start
  whatever order the firmware gives the disks, and the other is in the last entry.
- An entry adds to the kernel's line `monad.disks=`, the disks in turn that hold its version, or the others when none
  does. It tries its copies, then the older versions, then the copies of the disks out of turn, still for
  the files of those in turn, then `exit`: without it GRUB starts the kernel it loaded, with no initrd (trial).
- `Files missing or old? Start from one disk`, there with two disks or more, lists the versions of each, and adds
  `monad.disk=`: the only way to the disks out of turn, so a start from them is always noted. A copy that does not
  load comes from another disk, and the files stay those of the disk chosen. With no copy left GRUB restarts.
- `probe` gives the PARTUUID. When it fails the word is empty: the disks that wrote last start.

## Whose turn

- A disk chosen by hand runs for that start alone. md cannot say so: reduced, its counter grows at each burst of
  writes (`md.c:2898`, 6.18), and a switch gives it the highest serial.
- `monados/turn`, a number in a block of GRUB, not signed. No file, or one GRUB cannot read, is 0. The highest
  starts. Who can write the partition can also delete its files: no signature needed.
- `monad-boot-align-<n>` writes it, once md holds the store on its disk, so never on the half left out. One
  number a start, in `/run/monad-boot-start/turn`:
  - chosen by hand: below zero, one past the highest of the others;
  - not chosen, with a disk away: the time of this start, that of `/run/monad-disks-start`, or one past the
    highest in sight when the clock is behind. So the half that started last goes on, whichever disk dies and
    comes back;
  - not chosen, with each disk in: the highest of them, so a disk back in the mirror takes the number of the others.

## Who enters

- `users.motdFile` is `/run/monad-boot-start/greeting`, there only when:
  - the disk was chosen by hand: for this time alone, and what to copy out. Until each partition of the half
    holds its number it says that the next start may stay here, and which unit says why;
  - a disk is away and the clock had lost the time, behind a number in sight or the last version written (the time
    of `newest-<serial>`): the files may not be the newest, and how to look at the other. It goes once each disk is in.

## Tests

- `test-seal`: each number, a clock at zero, a partition that cannot be written, a disk missing, a switch, disks that
  die in turn.
- `boot-halves`, real GRUB: the half that ran last, twice, the second with a clock at zero; the other disk by hand,
  its copy damaged, which the unit names; a power cut after a switch there; the first one dead, then back; each copy
  of the disks in turn damaged. `no-kvmclock`: else the initrd takes the time of the host, and no clock is ever at
  zero.

## Open points

- A restart before the number is written, seconds, or 90 with a disk missing: the next start may stay on the disk
  chosen.
- A half that ran alone with a clock that lost the time, then both with the clock right: the later one may lose, and
  nobody says it. The other is in the menu.
- Signatures ignore dates, as in GRUB: else GnuPG refuses a key of the future, and a switch deletes a slot, then
  fails to sign. Not tried: whether NTS, which dates certificates, mends the clock alone. By hand: `date --set`.
- A clock once far ahead, as a year 70 read as 2070, leaves a number no later time passes: the order holds, one
  past the highest, but each start with a disk away warns of a clock that is right.
- An ESP whose GRUB is older than this has the old menu, until a switch or `--align` writes it.
- No test holds the order of two versions with one number, nor `start_disk` with no copy left: tried in QEMU.
- `regexp` takes `-1` as an option: hence its `--`.
