<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Which half of the disks a server starts

`arrays.nix`, once each disk answered (`mute.md`), and `program/cmd/monad-arrays` (ADR 0144). *Half*
and *leg*: `halves.md`. What the status says of it: `start.md`.

- `program/cmd/monad-arrays` reads a copy of each superblock, opens no device, and names the
  legs that ran together to the end (`together.md`). One with blocks it could not write counts too. It starts from the leg
  with the highest counter:
  1. `monad.disk=`: of the disk a person chose in the menu;
  2. `monad.disks=`: of the disks that hold the version GRUB loaded, so that it finds its files;
  3. of all.
- Never from a leg merely old: another went on from it.
- Nor from a leg of another array, by its `Array UUID`, once GRUB names a disk: the second and the last rule, and what follows them,
  take only the array of that disk. With no word of GRUB the highest counter starts, whatever its array.
- A disk chosen in the menu that did not start alone is said on the screen, after the choice.
- The unit has the last word. When the program fails, takes 5 seconds, or names a stranger, not
  the leg that wrote last of those asked, or an old one (its array is whole, and a newer leg of it is
  out), the next rule holds. After the third, or when mdadm refuses the legs chosen, it takes those that `mdadm --examine`
  shows written last by one update: one counter, second and `Array State`; then each alone, the newest first. Never all:
  mdadm compares counters and places, no numbers, and joins two halves (real md).
- `/run/monad-disks-start` says which held: `menu`, only when the server would have started
  from others, `version`, `latest`, `mdadm`, or `alone`, when those written after did not start. `monad.boot.server.choice` reads it: `claude_docs/code/modules/boot/turn.md`.
- `md_fast` starts from the legs that the program names, of all, or by the same words of mdadm when it fails; the journal
  names each one left out. With one half it stays closed, so a wrong answer closes the data, and opens none.
  - It gets no leg of a disk whose system is of another array than the one started: mdadm would refuse them all.
  - It gets `--run` when every declared leg is here, answers, and is of one array, a spare too: a cut between the
    superblocks of an add leaves one that says a place which the other lacks, and mdadm waits for it (trial).

## For the installer

- `monad-arrays --newest <superblock>...` (`monad.disks.arrays`, ADR 0170) starts from the highest counter too, and
  gives its legs only when every other one, spare or cut, is merely old by the rule of `return.md`
  (`halves.Newest`): exit 65 when one may hold more, 1 on a fault. One used that could not write some blocks
  vouches for no other.
- The start never stops there: it leaves a half out unwritten, and `status` says it. The installer writes, so it stops.

## Why

- The program judges, since a rule on superblocks in Bash cannot be tried on 140000 stories. Its first draft
  joined halves twice in them: a number md gave again, and a leg in line with only some of the others. So
  each pair is judged, with the counters.
- The unit checks what it can without the program, by `mdadm --examine`: a fault of the program may start the
  wrong half, never write on the one left out, which mdadm never opens.
- A start by hand whose disk cannot start alone goes on from the others, with the kernel of that disk: when they
  lack its version it stops, as any start without its version, and a restart starts as always.
- A disk is found by the PARTUUID of its first partition, the only name GRUB and udev share.

## Tests

- `test-disks-arrays`: each rule, a disk that is not here, one of another server, and the program broken, hung, silent
  or lying, for the fast data too; when these get `--run`.
- `internal/halves/choose_test.go`, `stories_test.go`: random starts, pulls and spares, against what was written.
- `disks-halves`: `latest`, six starts. `boot-halves`: `version` and `menu`. `disks-spares`, whose unit
  lacks the program: a disk of another server, written more; the cut of an add; with it, two halves that count alike.

## Open points

- A leg whose superblock does not copy makes the program fail, so the words of mdadm choose: in the stories they join two
  halves 3 times in 280000, when clocks restart.
- Closed: two halves with one version and no turn: `halves.md`.
