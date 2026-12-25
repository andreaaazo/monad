<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The halves of the disks of a server

How a server starts when its disks did not all run together (ADR 0108). A *half* is a set of
disks that ran, and wrote, while the others were out; a *leg*, the part of an array on one
disk.

Design: `claude_docs/reports/designs/2026-12-25-the-halves-of-the-disks-of-a-server.md`; the model
of its rule is in `source/`. Its first increment is here: with two disks, nothing is written over.

## The start

- `AUTO -all` in `mdadm.conf`: udev's `mdadm --incremental` takes no leg, in either stage. It
  joined two halves in 3 starts of 6, as it drops its lock before the array runs
  (`Incremental.c:536`; trial). Legs named on the command line skip it (`Assemble.c:311`).
- `monad-arrays`, in the initrd, waits 30 seconds at most for every declared leg, then names
  them all to mdadm. mdadm takes the leg with the highest counter, leaves out each one that
  this leg does not count or that reports it as failed (`Assemble.c:1662`), and writes on none
  of those: so the same half starts each time (trial), until the other one runs alone again.
  - `--run`: the system starts reduced.
  - `--name`: a leg that is missing, or has no superblock, is skipped; without it mdadm gives
    up on the first (`Assemble.c:322-342`).
  - A leg of another array makes mdadm refuse them all: then each leg alone, in order, until
    one runs.
  - mdadm stops an array that it could not start (`Assemble.c:1910`): the next try finds none.
  - `Before=initrd.target`, or the switch to stage 2 could cut the second array.
- `md_fast` has no `--run`: with a declared disk missing it does not run, and leaves no array
  behind. One that ran reduced before does, and `systemd-cryptsetup@fast` keeps it closed.
- So no `mdadm-last-resort` timer ever starts: udev leaves no array waiting.
- `replace` starts `md_fast` by name, with every open leg.
- What opens after `monad-arrays`, a spare too, stays out until the next start; `status` says
  "is not in its array".
- `--add-spare` writes over a leg with no check (`Manage.c:884`). So `replace` adds back only a
  spare that is still in the array, and `join` and `replace` refuse a disk whose leg is open, out,
  and has a superblock or does not read. `wipefs` hides a read error: they read the leg.

## An old disk, by hand

A disk that was out while the server ran stays out, and is not written, until its owner adds it:

1. `sudo mdadm --examine /dev/mapper/integrity-system-*`, and read `Array State`: a letter for
   each place, a dot for one that was missing.
2. Each of two disks marks the other with a dot: they ran apart. Do not add it: `--re-add`
   writes over it, with no warning, and `status` says whole (trial).
3. Only the one that runs marks the other: it is merely old. `sudo mdadm /dev/md/system --re-add
   /dev/mapper/integrity-system-<n>`.
4. When a spare took a place, the letters do not tell: a half with a spare has no dot. Leave it
   out until increment 2.

To see the other half, start with its disks alone. Its counter grows: from then on it may win.

## Tests

- nix-unit: the text of `monad-arrays`, `mdadm.conf`, the message of `systemd-cryptsetup@fast`.
- `vm-test/halves.nix`: a disk merely old; two halves, six starts, the checksum of the leg left
  out, then that half alone, whole; a leg of another array.
- `disks-server`: `--re-add` of an old disk. `disks-partner`: a late spare, back at the next
  start. `disks-joined`: `replace` with `md_fast` closed.

## Open points

- Until increment 2 an old disk does not come back alone.
- Until increment 4 mdadm picks the half, by a counter that has no order between halves: it may
  not be the one used last, nor hold the version GRUB loaded, and then the start stops
  (inferred).
- **Alone, this stops the silent writes with two disks. With three or more, spares counted, a rare
  case stays until increment 4**: two halves whose counters differ by one at most join (340 of
  990000 random starts, in a model). md takes both as whole: files of both break, and `status`
  says whole. Increment 4 proves it gone in a VM with three disks too. No server, even with two
  disks, goes into use before it (the manager session, delegated by the user).
- A `replace` cut after a spare gave its place back, before it is added again, may leave it out:
  `--add-spare` by hand, for that one only.
- A declared disk with the array of another server makes the first leg start alone, even an old
  one: wipe a used disk before it is declared.
- The ISO, once it installs servers, assembles by udev: it needs `AUTO -all`.
