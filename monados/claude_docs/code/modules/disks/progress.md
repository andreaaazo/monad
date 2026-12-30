<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How far the read is, and what a lost block asks

The lines of `monad-disks status` for an old disk that waits for the read of `read.md`: `progress.go`, in
`program/internal/sets/`. The greeting prints them too.
Design: `claude_docs/reports/designs/2026-12-26-the-read-before-a-disk-comes-back.md`, its increment 4.

## How it works

- `status` has no privilege, and asks the kernel nothing: it reads two files.
  - The record of the read, which any account can read. Beside the parts it holds `waits`, the old disks that the read
    named; `moved`, when it last wrote; `lost`, the parts with a block lost; `since`, when the read that met the last of
    them began; `ended`, that no stop cut it; `fault`, why it failed; and, of the parts read whole, their bytes and
    time.
  - The folder `/run/monad-disks-read`, which systemd makes with the unit and removes with it: there, a read runs. A
    record that moved before it is of an earlier run. `keep` takes away the one it makes.
- **Percent**: the bytes that the scrubs read, of data and of trees (`btrfs_scrub_progress`), over those that the btrfs
  uses (`statfs`). Both count each copy, so a disk half full does not stand still at 50%. At most 99.
- **Until**: the time of the parts read, stretched over what is left; nothing before one part reads whole.
- No record for 30 minutes: a disk in use is very slow, or gives no answer.
- A unit that runs may be reading the other array: so each read writes how it ended, also before its first part.
- No line when the old disk waits for none: missing, silent, set aside, not open, a copy of `look --write` that waits, an
  array that does not run, not named by the read. Before the first record, only a disk with a place by the configuration.

## What it says

| The read | The line |
| --- | --- |
| runs | how much, until when; that closed data open once all reads, when the disks that wait fill the array |
| runs, a block lost | how much; that no disk comes back, and that the steps show at its end |
| stopped, failed | why, at how much, the command that goes on, the journal |
| ended, a block lost | the fact, then the steps below, then what else failed |

1. `journalctl --since=<since>` names files, by the subvolume of each. `--boot` would name none after a restart, and
   with no date it names those already mended. One in `@previous`, the root of the last start, needs no step but a
   restart, which deletes it (`root.nix`).
2. System, or fast data open: `look <old>` shows each file as it was, to copy over the one in use; one of `/nix/store`:
   `nix-store --repair-path`, which needs a cache that holds it (tried, Nix 2.35.6).
   Fast data closed: `look --write <old>`, and `keep` as the answer.
3. The read again, by hand: `restart`, as `start` does nothing while the unit reads the other array.
4. No file named, or none that can be put back: a new installation, which erases the large disks too, so all that is
   needed goes to another machine first. Alone, after the read again, when only the first 17 MiB did not read.

- The leg of the old disk has no step of its own then: it comes back by itself.
- A stop of the read in its first 17 MiB is no lost block: `dd` fails when it is killed, so the stop is asked first.
- A part lost is kept at once, also when a stop comes, and past the 7 days after which all is read again.

## Tests

- `progress_test.go`: each line, whole, of the system and of the fast data, closed and open; each case with no line.
- `read_test.go`: the record that a read leaves, of a stop at its start, of a disk that dies; which counters of the
  kernel are bytes read, and the bytes held.
- `disks-read`, `disks-closed`: the steps of a lost block, as `nobody`; the command of the status, run as it is, names
  the file; a read that runs, and one that failed.

## Open points

- The percent has not been seen in a VM: its disks hold one part, and the first shows none.
- The time is of the parts read: a disk is slower towards its end, and with other work.
- The kernel reads whole each chunk that crosses two parts, for both (`scrub.c:2685`): with chunks of 1 GiB the percent
  runs about 6% ahead, and may say 99% for the last hour of a large disk.
