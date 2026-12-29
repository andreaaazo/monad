<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the status says of a start

`program/internal/sets/start.go`, only for the system, and only while a disk is set aside or a leg is out of the array.

- Facts are written where they are known, sentences only here: nothing else tells the owner.
  - `/run/monad-disks-start`: why. `/run/monad-disks-ran`: when, and how many times, each leg had been
    written, the fast data too, before this start wrote.
  - `monad.disks.startNotes`, by the start partitions (`../boot/turn.md`): `noted`, `clock <seconds>`, `undated <esp>`.
    A server without it says nothing of the clock.
- The warnings, first: a disk chosen by hand, for this time alone, and what to copy out; else the clock that had lost
  the time, by hand too; then each disk set aside whose last start had no clock, or that was written later, or more times.
- One start later the disk in use is the one written last. So `return-disks`, before all else, writes in
  `/var/lib/monad-disks/apart` how the disk in use was when each other one left, and how that one was last seen: each
  start compares them again, also with a disk that was away meanwhile. Only a start that finds the array whole with
  that disk ends it, or `keep` (`keep.md`). A failed write is said, and holds each restart, which would lose it.
  - The file lives on the half in use: each half keeps its own, and the disk that joins loses its own to the copy.
  - After a start by hand each half may call the other newer: both hold files of their own.
- The clock still behind has its command, with letters for the time, which `date` refuses: a false time would end the
  warning. `timedatectl set-time` refuses beside chrony; `hwclock` needs `--noadjfile`, as `/etc` is read-only.
- **One command to copy at a time**: each restart, of any set, waits "once the clock is right". An update not over,
  a copy at work or another fault comes before it (`names.md`).
- A disk set aside has its name in the menu, the first 8 characters of its PARTUUID: the only one GRUB shows.

## Tests

- `start_test.go`: each sentence, whole. `return_test.go`: what is written down, and what ends it.
- `disks-spares` makes new arrays many times in one start: `make` and `starts` of `server.py` first remove the two
  files above, or the status warns of the arrays before.
- `disks-halves`: the warning at six starts in a row, then gone once the two join. `boot-halves`: the others.

## Open points

- **The warning is lost** (accepted by the manager session, delegated by the user, who confirms it before the first
  server) when three things meet: the disks ran apart, the newer one is left out, and the power goes in the first
  start after, in the few seconds before `return-disks` writes. md writes on the disk in use as it starts, before
  there is a place to note it, so an earlier unit would only shorten them. Each start still says that each copy may
  hold files that the other lacks.
- A disk that joined, then left before the next start, still "looked newer". One replaced is named no more, but
  until the new one enters its line of `monad-disks-ran` speaks of that one, which is blank.
- `monad-disks-return` asks one disk after the other, 15 seconds each, within its 50: four mute disks pass it, and
  systemd stops it before the last is asked (read in the code, not tried).
- A last `sync` that fails shows only in the failed unit: the file is there.
- A disk chosen in the menu that did not start alone: the status gives the reason of the others, not that.
