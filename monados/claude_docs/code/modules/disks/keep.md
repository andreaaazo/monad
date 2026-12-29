<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Keeping one half of the disks

`sudo monad-disks keep <a disk in use>`, `program/internal/sets/keep.go`: the one command that erases a *half*
(`halves.md`; ADR 0108, **which the user confirms before the first server**). It takes the turn of `join` (`turn.md`).

- In each array where the disk works, it erases the legs set aside, and nothing else on their disks.
- It reads each leg again, and refuses: a disk set aside, or beside which nothing is; an array that fewer than two legs
  in use hold whole, as what no longer reads there may be left only on what it erases; a leg in use that is faulty,
  copied, checked, or of an unknown last write; a leg set aside that does not read, has no date, or that `return.md`
  lets back; a `look` that is open, or its copy that waits; a start partition not mounted; no terminal.
- It shows `status` and both last writes, wants `erase` typed, then judges all again: any change stops it.
- Before a system, the disks kept take the next starts, or a cut copy would start by the ESP of a half that is gone:
  `kept` in `/run/monad-disks-start`, then each `monad-boot-align-<n>` by its name (`../boot/turn.md`). Else it erases
  nothing, and puts the old word back.
- The unit of an ESP whose versions are gone fails, until `nh os switch --continue-on-activation-failure`.

Tests: `keep_test.go`; `test-seal`. Open: with two disks it always refuses, until it reads what the disk in use holds; a
block that reads but holds old data is not seen; no VM yet.
