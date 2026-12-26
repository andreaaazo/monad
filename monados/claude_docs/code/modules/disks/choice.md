<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Which half of the disks a server starts

`arrays.nix`, once each disk answered (`mute.md`), and `program/cmd/monad-arrays` (ADR 0144). *Half*
and *leg*: `halves.md`.

- `program/cmd/monad-arrays` reads a copy of each superblock, opens no device, and names the
  legs that ran together to the end: each counts each other, counters one apart at most
  (`halves.Choose`). It starts from the leg with the highest counter:
  1. `monad.disk=`: of the disk a person chose in the menu;
  2. `monad.disks=`: of the disks that hold the version GRUB loaded, so that it finds its files;
  3. of all.
- Never from a leg merely old: another went on from it.
- A disk chosen in the menu that did not start alone is said on the screen, after the choice.
- The unit has the last word. When the program fails, takes 5 seconds, or names a stranger, not
  the leg that wrote last of those asked, or an old one (its array is whole, and a newer leg is
  out), the next rule holds; after the third, mdadm chooses as before.
- `/run/monad-disks-start` says which held: `menu`, only when the server would have started
  from others, `version`, `latest` or `mdadm`. `monad.boot.server.choice` reads it: `claude_docs/code/modules/boot/turn.md`.
- `md_fast` is left to mdadm: with one half it stays closed.

## What the status says of it

`program/internal/sets/start.go`, only for the system, and only while a disk is set aside or a leg is out of the array.

- Facts are written where they are known, sentences only here: nothing else tells the owner.
  - `/run/monad-disks-start`: why. `/run/monad-disks-ran`: when, and how many times, each leg had been
    written, before this start wrote.
  - `monad.disks.startNotes`, by the start partitions (`../boot/turn.md`): `noted`, `clock <seconds>`, `undated <esp>`.
    A server without it says nothing of the clock.
- The warnings, first: a disk chosen by hand, for this time alone, and what to copy out; else the clock that had lost
  the time, by hand too; then each disk set aside whose last start had no clock, or that was written later, or more times.
- The clock still behind has its command, with letters for the time, which `date` refuses: a false time would end the
  warning. `timedatectl set-time` refuses beside chrony; `hwclock` needs `--noadjfile`, as `/etc` is read-only.
- **One command to copy at a time**: each restart, of any set, waits "once the clock is right".
- A disk set aside has its name in the menu, the first 8 characters of its PARTUUID: the only one GRUB shows.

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

- `test-disks-arrays`: each rule, a disk that is not here, and the program broken, hung, silent or lying.
- `start_test.go`: each sentence of the status, whole.
- `internal/halves/choose_test.go`, `stories_test.go`: random starts, pulls and spares, against what was written.
- `disks-halves`: `latest`, six starts. `boot-halves`: `version` and `menu`.

## Open points

- "Written later" and "more times" last one start: the next finds the disk in use written last. **No server goes into
  use before a mark on that disk keeps them** until the halves join again (the manager session, delegated by the user).
- A disk chosen in the menu that did not start alone: the status gives the reason of the others, not that.
- A leg whose superblock does not copy makes mdadm choose, as before.
- Two halves with one version and no turn: the highest counter wins, and counters have no order between halves.
