<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The read of the closed fast data

How `monad-disks-read` reads the fast data on md while they stay closed (ADR 0035), writes nothing on them, and opens them
at the end (ADR 0146). In `program/internal/sets`: `opening.go`. What it reads, and the record: `read.md`.

A `volume` says what is opened, where, and with which room. `look` opens each btrfs in the same way, in memory:
`look.md`.

## How it opens them

btrfs mounts only once its log is replayed, `ro` too, and with `rescue=nologreplay` the scrub refuses. So, in this order:

| Step | What it does |
| --- | --- |
| `O_TMPFILE` in `/var/lib/monad-disks`, 1 GiB, sparse | room for what the replay changes; no name, so nothing is left after a power cut |
| `losetup --find --show /proc/<pid>/fd/<n>` | a disk of that file |
| `cryptsetup open --type plain`, 64 bytes of `/dev/urandom` | a key that only the memory holds: `read-fast-new` |
| `cryptsetup open --readonly /dev/md_fast` | the data: `read-fast` |
| `dmsetup create`, `snapshot … N 8` | the data, with each write in the file: `read-fast-copy` |
| `mount -o ro` at `/run/monad-disks-read` | in the mount namespace of the unit: no service sees it |

- Each device is let go as the next one holds it (`--detach`, `remove --deferred`), so the last `umount`, or a kill, closes
  all. Between two steps a kill can leave one, which would hold the data closed: the next opening, the start of the data,
  `join` and `replace` remove it first.
- The names do not start by `fast-`: a udev rule takes those (`server.nix`).
- `--disable-locks`: the unit cannot write `/run/cryptsetup`.
- LUKS opens once at a time: when `/dev/mapper/fast` stayed open with nothing mounted, the copy is made on it, and it is
  left open.
- With less than 1 GiB free, or a system that takes no writes, it does not begin, and says how many MiB are missing.
- After the mount and after each part, `dmsetup status` says whether the copy filled up (`Invalid`): not read, never clean,
  with the command to try again.
- Data that do not open, or do not mount, may hold a block that does not read: the old disk stays out, named. Two of the
  trees of btrfs with no good copy show so, the others as a block lost (VM).

## The end

- The system is read first; a block lost there is said at once, and the fast data are read all the same.
- md gives a place only after its other work, as a resync after a power cut or the copy of another disk. The start waits
  5 seconds for it, then leaves the wait to the unit, with no limit while md works.
- Once each place of `md_fast` has a disk, `systemctl start --no-block /persist/fast default.target` mounts the data and
  starts the services that needed them. It names both, as `replace` and the journal do: a mount starts no service, and a
  target starts again only what it wants itself (`transaction_drop_redundant`, systemd 262.2), while `local-fs.target`
  wants the mount. With a disk missing they stay closed: `halves.md`.
- Data in use are read where they are mounted, and one unmounted meanwhile counts as not read.
- A part, the add of a disk or the wait for a place that takes 30 minutes says so, and again each 30: a disk that gives no
  answer never keeps the other out in silence.
- Each array is read once, also when md refuses its old disk; again only when its disks in use change.

## Tests

- `opening_test.go`: each step that fails, what is left open, the copy that fills up, the wait for a place, the order of the
  two arrays, a file with no name.
- `disks-closed`, of `vm-test/read.nix`: a log to replay and a bad block; the checksum of `md_fast` after two reads and a
  power cut in one; the block mended, a service that starts by itself; `replace` during a read.
  - Its service has no default dependencies: `multi-user.target` waits for one that has them, 180 seconds with a disk
    away (VM). Logins do not wait.
- `disks-spares`: three fast disks, one old, with md at work; a mount that `default.target` does
  not want. `disks-halves`: an old disk back in both arrays.
- By hand, in a VM: the copy that fills up, 560 MiB of memory with two writers on the system, a kill, a system
  read-only.

## Open points

- `default.target` starts too in a rescue shell that a person opened, if a disk comes back meanwhile.
- 1 GiB holds the changes of a log, not measured on a large server: 7000 synced writes took 4 MiB.
