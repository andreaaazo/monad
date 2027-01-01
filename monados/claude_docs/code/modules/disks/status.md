<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the status says of a set

The lines of `monad-disks status` under a set that is not whole: `health.go`, and for the half that runs `start.go`,
in `program/internal/sets/` (ADRs 0108, 0132, 0135, 0144). The words *half* and *leg*: `halves.md`.

The last set, `stick`, is no disk: `try.md`.

## The order

- From the top: under the system, a replace that did not end (`resume.md`); any warning on the start (`start.md`); what became of the files;
  what to do, or what the server does alone and until when; then the disks, one a line. A fault that has only a disk to name has no first two.
- *In use*: a disk that works. *Set aside*: one that stays out until a person chooses, never one that comes back alone.
- **No line says to take out a disk that another set may need**: only one whose every leg is set aside, or, once it
  gave no answer, one that no set uses now and whose sets miss none.
- One disk has one step, the same under each of its sets: the owner reads the first. A leg not open: `names.md`.
  Unreadable blocks, and what btrfs met: `halves.md`. One that waits for a read: `progress.md`. While a copy of
  `look --write` waits, it is the answer (`write.md`), for a leg not open and a missing disk too, and no line offers a
  new disk or `keep`, which are refused, or the files of the others, which lack the copy. With their array stopped, a
  silent disk is asked first, then the restart comes: no disk out or missing holds it back, unless a btrfs would close.

## Two halves

- `status` has no privilege, and a superblock is root's. So `return-disks` lists each leg that had a place and may
  hold writes of its own, with mdadm's `Update Time`, in `/run/monad-disks-return/aside`.
  - `RuntimeDirectoryPreserve`: a failure for another disk does not take the list away. A leg that a new run cannot
    read keeps its line.
  - A leg that is back, or gone, or of an array that stopped, no longer counts.
- "May": the rule cannot tell a half from some disks merely old (`return.md`); one step.
- The step of each disk set aside, the first that holds:
  1. an array that set it aside misses a disk: connect it and restart, as its superblock may let the other back; a
     dead one is replaced;
  2. another set has a leg there: leave the disk in;
  3. none has: leave it, or put a new one in its place and keep it.
- Then `keep` (`keep.md`), once both were looked at, and only when no array that set a disk aside misses one.
- It wins over "gave no answer" (`mute.md`): its superblock was read since.
- The journal names the leg and the reason, and sends to the status for the step. A spare in doubt gets its
  own there: a new disk only when it has no other part, and last the command (ADR 0129).

## A set that stays closed

- One that misses a disk (ADR 0035; the fast data on md: `halves.md`): nothing changes on its files, then what to
  connect. The fast data with a disk set aside stay closed too, and say so.
- With a mute disk, the restart waits until it answers: before, it does not end (`mute.md`). With an update
  not over, the step is to end it; with a copy at work or another fault, that comes between (`names.md`).
- A btrfs says also never to mount it `degraded` by hand on one disk, then on the other: once they are together, files
  of both are lost, with no error (trial, two loop devices).
- Only while it is closed: one that lost a disk in use goes on until the next start.

## Tests

- `main_test.go`, `start_test.go`: each branch, whole. `return_test.go`: the list written, left, emptied, not writable.
  nix-unit: the folder of the unit.
- `disks-halves`: step 2, at six starts. `boot-halves`: the half that runs, by version and by hand; the clock's
  command, as printed; the disk whose last start had no clock. `disks-spares`: step 3, on both arrays. `disks-scrubbed`:
  the btrfs; a block changed above md, by its steps as printed.

## Open points

- A `replace` cut before the new leg enters: until the next start, the status calls the new disk set aside.
- "Written later" trusts both clocks: one wrong yet ahead of every number in sight shows nowhere.
- A btrfs gone read-only has no step.
- With a copy that waits, its array stopped and a disk chosen in the menu, no line says to choose it again.
