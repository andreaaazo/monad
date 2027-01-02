<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The menu of a server, and whose turn it is

`grub/server.cfg` and `mirror.sh --align` (ADR 0144). A *half*: the disks that ran while the others were out
(`claude_docs/code/modules/disks/halves.md`).

## The menu

- One entry for each version on the disks whose turn it is, newest first: `monadOS 12`. Two halves can write two
  versions with one number: at one turn the first by store path is listed,
  and the other is in the last entry.
- An entry adds to the kernel's line `monad.disks=`, the disks in turn that hold its version, or the others when none
  does. It tries its copies, then the older versions, then the copies of the disks out of turn, still for
  the files of those in turn, then `exit`: without it GRUB starts the kernel it loaded, with no initrd (trial).
- `Files missing or old? Start from one disk`, there with two disks or more, lists the versions of each, and adds
  `monad.disk=`: the only way to the disks out of turn, so a start from them is always noted. A copy that does not
  load comes from another disk, and the files stay those of the disk chosen. With no copy left GRUB restarts.
- `probe` gives the PARTUUID. When it fails the word is empty: the disks that wrote last start.

## Whose turn

- A disk chosen by hand runs for that start alone. md cannot say so (ADR 0144), and a switch
  gives it the highest serial.
- `monados/turn`, a number in a block of GRUB, not signed. No file, or one GRUB cannot read, is 0. The highest
  starts. Who can write the partition can also delete its files: no signature needed.
- It counts only where GRUB's key signed `boot.cfg`, or the `parameters` of a slot: so not on a disk of another
  monadOS, yet on a damaged half, or the older would start alone (ADR 0144).
- `monad-boot-align-<n>` writes it, once md holds the store on its disk, so never on the half left out, and before
  the versions, so it makes `monados/` on a blank disk. One
  number per word of `/run/monad-disks-start`:
  - chosen by hand: below zero, one past the highest of the others;
  - kept (`../disks/keep.md`): as if not chosen. With unknown versions, none;
  - not chosen, with a disk away: the time of that file, or one past the highest in sight when the clock is
    behind;
  - not chosen, with each disk in: the highest of them, so a disk back in the mirror takes the number of the others.

## What the status reads

- `monad.boot.startNotes`, `/run/monad-boot-start/notes`: facts, put into words by `monad-disks status`
  (`../disks/start.md`):
  - `noted`, by hand, or `kept`: each partition not missing of that half holds its number;
  - `clock <seconds>`: a disk is away and the clock was behind this time, the higher of a number in sight and the last
    version written (`newest-<serial>`);
  - `undated <esp>`: a disk left out whose last start had such a clock. Its mark, `clock=lost` beside its
    number, lasts until it runs with the clock right, or each disk in.

## Tests

- `tests.nix`: the kernel's line, which older versions read.
- `test-seal`: each number, a clock at zero, a partition that cannot be written, a disk missing, a switch, disks that
  die in turn, a blank disk.
- `boot-halves`, real GRUB: the half that ran last, twice, the second with a clock at zero; the other disk by hand,
  its copy damaged, which the unit names; a power cut after a switch there; the first one dead, then back; each copy
  of the disks in turn damaged; each slot of the newest half damaged: the menu waits. The second machine holds
  a disk of another monadOS. `no-kvmclock`, or the initrd takes the host's time. Without a disk, two QEMU wait
  side by side; disk 1 starts last.

## Open points

- A restart before the number is written, seconds, or 90 with a disk missing: the next start may stay on the disk
  chosen.
- A half that ran alone with a lost clock, then both with it right: the later one may lose. The status warns.
- Signatures ignore dates, as in GRUB: else GnuPG refuses a key of the future, and a switch deletes a slot, then
  fails to sign.
- A clock once far ahead leaves a number no time passes: the order holds, but each start with a disk away warns.
- A half with `boot.cfg` and both `parameters` damaged does not count. With Secure Boot off the firmware may start
  the GRUB of another monadOS (trial).
- No test holds the order of two versions with one number, nor `start_disk` with no copy left.
