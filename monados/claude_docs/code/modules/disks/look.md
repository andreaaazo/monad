<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A look at a disk that is out

`sudo monad-disks look <disk>`: a shell that shows, read only, what a disk out of its arrays holds, as on the day it went
out, and the fast data while they stay closed. The owner copies a file back from there before the read erases that disk.
In `program/internal/sets`: `look.go`, with the opening of `opening.md`. Design:
`claude_docs/reports/designs/2026-12-26-the-read-before-a-disk-comes-back.md`, its increment 3. `look --write`: `write.md`. Who sends to it: `progress.md`.

## How it works

- `look` refuses a second one, a disk not declared, one with no part out, and too little memory. It stops the read,
  keeps its record, then gives the terminal to `systemd-run --pty --wait`. Whatever ends it, it says how to go on with
  the read.
- A part of an array that does not run is no old one: it may be the only copy in use (`halves.md`).
- A unit, `monad-disks-look`, holds the shell: all closes with it, whatever ends it. It is transient, so nothing is
  added to a server that never looks.
- `open-disk` is its work. For each part that is out:

| Step | Why |
| --- | --- |
| `mdadm --examine` of the leg, 15 seconds | where its data start: md is not asked to run it, which would write its superblock |
| `dmsetup create … --readonly`, linear | the data, placed as on a disk in use when erased, and a hold on the leg: `mdadm --add-spare` finds it busy |
| the steps of `opening.md` | the file of the changes is in a tmpfs of the unit, not on the system |
| `mount -o ro` at `old/system`, `old/fast` | the fast data in use, when closed, last, at `fast` |

- A part that does not open is named, and the others are shown: a lost block of the fast data in use can keep them from
  opening, just when the old ones are needed (VM).
- The system opens with the stick, `stickSize` bytes, as in the initrd; when it is away, or the disk does not know it
  (`stick.md`), cryptsetup asks the recovery passphrase on the terminal.
- The old btrfs and the one in use have the same UUID: the kernel mounts both, under a temporary one (VM).
- Memory: a key takes at most 1 GiB, and half of the memory of the server (`utils_pbkdf.c`, cryptsetup 2.8.8), one at a
  time. The changes take half of what is free beside it, at most 256 MiB a part; under 16 it refuses. A log to replay
  took 300 KiB (VM).
- `PrivateMounts`: no other session, nor a service, sees the mounts.
- At the end the data in use go first (`umount --lazy`): a process that waits for an old disk with no answer holds
  every mount, and `md_fast` would stay taken (VM).
- `close-disk`, its `ExecStopPost`, asks `dmsetup remove --deferred` of each `look-*`: one still held goes by itself
  when that disk answers (VM).

## With other work

- The return, the read, `join` and `replace` end it first (`leaves`): they need the leg. Its terminal then says that
  another command ended it. When a disk with no answer still holds something, they say so; the read and `join` stop.
- The return and the read write back the first 4 KiB of a leg, to know that it answers (`mute.md`): the same bytes, but the
  journal of dm-integrity below changes. `look` writes neither.
- `status` says the same while it is open: the disk is out.

## Tests

- `look_test.go`: each refusal, each part that does not open, the passphrase, a disk that gives no answer, each end.
- `disks-closed`: both disks shown, no write in them, a terminal killed, a read that ends it; the checksum of the disks
  after it. `disks-read`: a file with a bad block copied back from the old disk, which then comes back.
- By hand, in a VM: the count of writes of the old disk and each partition, the same before and after; a disk mute
  before and during it; two separate halves; an array that does not run; the LUKS of the data in use erased; the stick
  away; the program killed; no room for the changes.

## Open points

- With the array of the fast data stopped, their last copy is not shown.
- The large data of a server, on btrfs, are not shown: a disk of theirs opens only with the others.
- A program killed by `SIGKILL` while a disk is mute keeps the data in use taken until it answers.
- The wiring of `main.go` (`Hand`, `Self`) has no unit test: `disks-closed` runs it.
