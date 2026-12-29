<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The room that a replace needs on btrfs

Decisions: ADR 0059, 0072.

- btrfs allocates in chunks: of data, a tenth of the btrfs and 1 GiB at most (`space-info.c`,
  v6.18.68). A disk with free space in its chunks can have none unallocated, and only that
  counts here.
- A replace makes each chunk of the dead disk read-only before it copies it, and stops when it
  cannot, the data whole (`scrub.c`; trial).
- For SYSTEM it wants more than one data chunk unallocated, on the average of the disks
  (`calc_available_free_space`): 1100 MiB pass with chunks of 1 GiB, 900 do not (trial).
- With one writable disk, btrfs forces an empty chunk for each it copies
  (`btrfs_inc_block_group_ro`), so SYSTEM, when last, moves first.
- METADATA last is not moved: each data chunk before it takes one more, so 2 GiB can be refused.
  The balance that the message asks for drops the empty ones, and the next replace passes
  (trial, twice, with 5 and 6 data chunks; more, or a btrfs above 50 GiB, not verified).
- The second copy of SYSTEM needs room on each disk, and a new mount, which counts the new disk
  (trial): a restart, with the data mounted elsewhere.
- Both refusals give the same steps, `makeRoom` in `replace.go`, each on its own mount point. The
  one of the copy leaves the btrfs mounted under `/run`, which a restart empties: it says that the
  replace, run again, mounts it.

## In the tests

- `filling` writes every file, with `oflag=direct`: through the page cache, the timing of a flush
  decides how many chunks a file opens (trial).
- `disks-scrubbed` wants 1 GiB unallocated before it pulls the disk, and names the chunks.
- A write that meets a chunk of METADATA made read-only, by a replace or a scrub, opens a second
  one, which stays (trial), and left METADATA last twice in CI. `disks-server` opens one on
  purpose, merges it, then puts SYSTEM last: the state of ADR 0072.
- `btrfs scrub start --limit` puts back at its end the limit it found (`cmds/scrub.c`, 7.3), and a
  replace obeys it: `end_scrub` waits for it, or the next scrub keeps the slow one. No test goes
  red without that wait: it is a race.
- A full disk has `commit=600`: btrfs drops empty chunks within 30 seconds (trial).
- `disks-halves` and `disks-grown` may last 20 minutes: they took 718 and 766 s on 2026-12-29, and each of their two or
  three starts with a disk absent takes 30 more since ADR 0162.
- A test waits 300 seconds for a device (`test-instrumentation.nix`), a server 90, as long as `monad-arrays`.
  `disks-halves` takes back the 90 in the initrd; a trial, by
  `QEMU_KERNEL_PARAMS=systemd.default_device_timeout_sec=90`.
