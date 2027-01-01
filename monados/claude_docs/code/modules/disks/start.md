<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the status says of a start

`program/internal/sets/start.go`, only for the system, and only while a disk is set aside or a leg is out of the array.

- Facts are written where they are known, sentences only here: nothing else tells the owner.
  - `/run/monad-disks-start`: why. `/run/monad-disks-ran`: the disk of each leg, the fast data too, then a line more
    for each leg in use or set aside: when, and how many times, it had been written before this start wrote.
  - `monad.disks.startNotes`, by the start partitions (`../boot/turn.md`): `noted`, `clock <seconds>`, `undated <esp>`.
    A server without it says nothing of the clock.
- The warnings, first: a disk chosen by hand, for this time alone, and what to copy out; else the clock that had lost
  the time, by hand too; then each disk set aside whose last start had no clock, or that was written later, or more times.
- One start later the disk in use is the one written last. So `return-disks`, before all else, writes in
  `/var/lib/monad-disks/apart` how the disk in use was when each other one left, and how that one was last seen: each
  start compares them again, also with a disk that was away meanwhile. Only its entry in the array ends it, or a start
  that finds the array whole with that disk. A failed write is said, and holds each restart, which would lose it.
  - The file lives on the half in use: each half keeps its own, and the disk that joins loses its own to the copy.
  - After a start by hand each half may call the other newer: both hold files of their own.
- **Each disk has its own notes**: a leg keeps its name when its disk changes, so a line of `monad-disks-ran` counts
  only for the disk in it, and a disk declared since the start has none. One that enters its array loses its lines in
  both files (`strike`), as md copies all of it: by `join`, `replace`, `keep`, or by itself, so the units that add one
  may write the first. `replace` strikes the spares already in their place too; the `mdadm` that a person types,
  as `return-disks` prints it, strikes nothing.
- The clock still behind has its command, with letters for the time, which `date` refuses: a false time would end the
  warning. `timedatectl set-time` refuses beside chrony; `hwclock` needs `--noadjfile`, as `/etc` is read-only.
- **One command to copy at a time**: each restart, of any set, waits "once the clock is right". An update not over,
  a copy at work or another fault comes before it (`names.md`).
- A disk set aside has its name in the menu, the first 8 characters of its PARTUUID: the only one GRUB shows.

## Tests

- `start_test.go`: each sentence, whole. `return_test.go`: what is written down, and what ends it. `join_test.go`,
  `replace_test.go`, `keep_test.go`: what is struck.
- `disks-spares` and `disks-places` make new arrays many times a start: `make` and `starts` first remove the two files above, or
  `status` warns. Each step gives back its disks.
- `disks-halves`: the warning at six starts in a row, then gone once the two join. `boot-halves`: the others.

## Open points

- **The warning is lost** (accepted by the manager session, delegated by the user, who confirms it before the first
  server) when three things meet: the disks ran apart, the newer one is left out, and the power goes in the first
  start after, in the few seconds before `return-disks` writes. md writes on the disk in use as it starts, before
  there is a place to note it, so an earlier unit would only shorten them. Each start still says that each copy may
  hold files that the other lacks.
- A disk that failed while in use, then stayed out of a `monad-disks-return` run by hand, "looked newer" from the next
  start until it is back: what is noted is how the disk in use was at the start, not when that one left (read).
- A disk noted, wiped, then declared again "looked newer" until it joins: its line waits for it and its files.
- When the disks in use at the start all leave, the one that entered since has no date: `keep` refuses until a restart.
- `monad-disks-return` reads each disk again after its answer, in turn, for 15 seconds, within its 50: with three that go
  mute meanwhile, systemd can stop it before its end (unit tests; not tried).
- A last `sync` that fails shows only in the failed unit: the file is there.
- A disk chosen in the menu that did not start alone: the status gives the reason of the others, not that.
