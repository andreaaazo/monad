<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The halves of the disks of a server

How a server starts when its disks did not all run together (ADRs 0108, 0124). A *half* is a
set of disks that ran, and wrote, while the others were out; a *leg*, the part of an array on
one disk.

Design: `claude_docs/reports/designs/2026-12-25-the-halves-of-the-disks-of-a-server.md`, its first
increment: with two disks, nothing is written over.

## The start

- `AUTO -all` in `mdadm.conf`: udev's `mdadm --incremental` takes no leg, in either stage. It
  joined two halves (trial). Legs named on the command line skip it (`Assemble.c:311`).
- `monad-arrays` (`arrays.nix`), in the initrd, waits 60 seconds at most for every declared
  leg; after 5 the screen names the disks it waits for. It names to mdadm only the legs whose
  own superblock gives them a place (ADR 0124). mdadm takes the one with the highest counter,
  leaves out, unwritten, each one that this one does not count or reports as failed
  (`Assemble.c:1662`): the same half starts (trial), until the other one runs alone again.
  - `--run`: the system starts reduced. systemd gives it 120 seconds.
  - A leg of another array, or from before a `--grow`, makes mdadm refuse them all: then each
    leg alone, until one runs.
  - `Before=initrd.target`, or the switch to stage 2 could cut the second array.
- `md_fast` has no `--run`: with a declared disk missing it does not run. One that ran reduced
  before does, and `systemd-cryptsetup@fast` keeps it closed. `replace` starts it with the open
  legs that have a place.
- `monad-disks-return`, in stage 2, adds back by `--add-spare` each disk that is out and that
  the rule of `return.md` lets back: not a half, nor a spare that was out during a `--grow`. That
  one, or one that gives no answer in 15 seconds, stays out, named in the journal. `status` gives
  the command. A server alone has no such unit.
  - Logins and the fast data wait for it, 90 seconds at most, and the mount 180: nobody reads a fault about to
    end, and `systemd-cryptsetup@fast` finds the disk in its place. Services do not.
- `--add-spare` writes over a leg with no check (`Manage.c:884`). So `join` and `replace` refuse a
  disk whose leg is open, out, and has a superblock or does not read (`unread.md`).

## A disk that was out

Merely old, it comes back alone, copied whole, and with two disks the fast data open in the same start. A
half stays out and is not written: `return.md`.

To see the other half, start with its disks alone. Its counter grows: from then on it may win.

## Tests

- `test-disks-arrays`: which legs the start names. nix-unit: the units.
- `vm-test/halves.nix`: a disk merely old, back in both arrays; the data opened by the step that
  `systemd-cryptsetup@fast` names, LUKS closed or held open; two halves, six starts, the checksum
  of the leg left out; a leg of another array.
- `vm-test/spares.nix`, the real script and unit: a number given again, a copy cut, torn or given
  up by md, one disk grown to two, a late disk, a mute one, two halves of each array.
- `disks-server`, `boot-server`: an old disk back alone. `disks-joined`: `replace` with `md_fast` closed.

## Open points

- **An open leg that gives no answer stops every start, on whole mirrors too. No server goes into
  use before this ends, nor before increment 4** (the manager session, delegated by the user).
  Mute as the kernel reads its partitions, a disk keeps the good ones closed too (VM). ADR 0133
  ends both, once it ships.
- Until increment 4 mdadm picks the half, by a counter with no order between halves: it may lack
  the version GRUB loaded, and then the start stops (inferred).
- With three or more disks, spares counted, two halves whose counters differ by one at most join,
  until increment 4 (340 of 990000 random starts, in a model): files break, and `status` says
  whole.
- A `replace` cut before a spare that gave its place back is added again leaves it out:
  `--add-spare` by hand, for that one only.
- A `replace` cut as its copy begins, before md writes the new places (32 s in a slowed VM), leaves the new disk
  out, and does not run again: `--add-spare` by hand, as the journal says, then `replace`.
- Wipe a used disk before it is declared: the array of another server makes one leg start alone.
- A power cut as a disk enters `md_fast` can keep it closed (trial): `sudo mdadm --assemble --run
  --name=fast /dev/md/fast` with the leg that has a place, then restart `monad-disks-return`.
- The ISO, once it installs servers, needs `AUTO -all`, and to name no spare.
