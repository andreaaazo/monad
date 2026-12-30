<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The halves of the disks of a server

How a server starts when its disks did not all run together (ADRs 0108, 0124, 0144). A *half* is a
set of disks that ran, and wrote, while the others were out; a *leg*, the part of an array on
one disk.

Design: `claude_docs/reports/designs/2026-12-25-the-halves-of-the-disks-of-a-server.md`, its first
increment: with two disks, nothing is written over.

## The start

- `AUTO -all` in `mdadm.conf`: udev's `mdadm --incremental` takes no leg, in either stage. It
  joined two halves (trial). Legs named on the command line skip it (`Assemble.c:311`).
- `monad-arrays` (`arrays.nix`), in the initrd, waits 90 seconds at most for every declared
  leg to open and answer (`mute.md`). Only a leg whose own superblock gives
  it a place counts (ADR 0124). Then it names one half to mdadm:
  `choice.md`.
  - `--run`: the system starts reduced.
  - A leg of another array, or from before a `--grow`, makes mdadm refuse them all: then each
    leg alone, until one runs.
  - `Before=initrd.target`, or the switch to stage 2 could cut the second array.
- `md_fast` has no `--run`: with a declared disk missing it does not run. One that ran reduced
  before does, and `systemd-cryptsetup@fast` keeps it closed. `replace` says when each open
  leg with a place was last written, then starts it with them.
- `monad-disks-return`, in stage 2, adds back by `--add-spare` each disk that is out and that
  the rule of `return.md` lets back: not a half, nor a spare that was out during a `--grow`. That
  one, or one that gives no answer in 15 seconds, stays out, named in the journal. What `status`
  says of it: `status.md`. A server alone has no such unit.
  - Logins and the fast data wait for it, 90 seconds at most, the mount 180 or more: nobody reads a fault about to
    end, and `systemd-cryptsetup@fast` finds the disk in its place. Services do not.
- `--add-spare` writes over a leg with no check (`Manage.c:884`). So `join` and `replace` refuse a
  disk whose leg is open, out, and has a superblock or does not read (`unread.md`).

## A disk that was out

Merely old, it comes back alone, copied whole, once what the disk in use holds was read (`read.md`); then the fast data
open by themselves (`opening.md`). A half stays out and is not written: `return.md`.

To see the other half, choose its disk in the menu. To end it: `keep.md`.

## Unreadable blocks

- md lists them for each leg (`bad_blocks`). A copy marks on both legs what its source cannot read
  (`fix_sync_read_error`, `raid1.c`).
- The status (`torn`, `health.go`) compares the lists by place in the array. What another copy in use holds has no step.
  What none holds: a file may have lost a piece, and the step is a scrub, which skips free space, the LUKS header and the
  start of the btrfs (`read.md`).
- They stay, a `replace` copies them, and the set is "not whole" until a write lands there (VM); after a write error,
  only once the array starts again (`WriteErrorSeen`).

## Tests

- `test-disks-arrays`: which legs the start names, for each word of GRUB, and for a program that
  breaks, hangs or lies. `halves/choose_test.go`: 140000 random stories against what was written.
  nix-unit: the units. `boot-halves`: the menu, on real disks.
- `vm-test/halves.nix`: a disk merely old, back in both arrays; the data opened by the step that
  `systemd-cryptsetup@fast` names, LUKS closed or held open; two halves, six starts, the checksum
  of the leg left out; a leg of another array.
- `vm-test/spares.nix`, the real script and unit: a number given again, a copy cut, torn or given
  up by md, one disk grown to two, a late disk, a mute one, two halves of each array.
- `disks-server`, `boot-server`: an old disk back alone. `disks-joined`: `replace` with `md_fast` closed.

## Open points

- Two halves with one version and no turn: the highest counter wins, which has no order between
  halves.
- A `replace` cut before a spare that gave its place back is added again leaves it out:
  `--add-spare` by hand, for that one only.
- A `replace` cut as its copy begins, before md writes the new places (32 s in a slowed VM), leaves the new disk
  out, and does not run again: `--add-spare` by hand, as the journal says, then `replace`.
- Wipe a used disk before it is declared: the array of another server makes one leg start alone.
- A power cut as a disk enters `md_fast` can keep it closed (trial): `sudo mdadm --assemble --run
  --name=fast /dev/md/fast` with the leg that has a place, then restart `monad-disks-return`.
- The ISO, once it installs servers, needs `AUTO -all`, and to name no spare.
