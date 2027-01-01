<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A replace that was cut

How a start goes on with a cut `replace` (ADR 0205), and gives a disk back the place a spare took:
`resume.go`, twice in `program/`, and the unit `monad-disks-replace` of `upkeep.nix`. *Leg*: `halves.md`.

## The record

`/var/lib/monad-disks/replace.json`: the new disk, the old one, a random PARTUUID for the new one's start partition, and who
was beside it (below).

- `replace` writes the PARTUUID as `drawn` just before the table, as `start` once the disk is formatted, before any set takes
  it, and removes the record at a good end, never with one copy left of a part. The last `replace` writes over it.
- Of a disk that is gone, not declared or with another PARTUUID, or when it does not read, it does nothing: `status` names it,
  with the `rm`.
- **Cut in the format** (ADR 0248): typed again, it closes the disk, and formats it with no `wipefs`, unless a partition holds
  what no format of ours makes; no start does. To an older version a record with no `start` is void.

## What the unit does

`resume-replace` runs the code of `replace`, without the format, the questions and the measure of the disk. It opens each leg
that the start left closed.

- **A refusal waits inside it**, tried again each minute and said once: an update on trial or running, another change of the
  disks, a leg not open, a copy of `look --write`, what does not read. `Restart=` would fail a version on trial: `faults.go`
  counts `auto-restart`.
- It waits with no turn, which would hold back that update (`turn.md`).
- A step that fails, no room and one copy left included, ends it: the record says so, `status` gives the command. A stop
  writes nothing: the next start goes on.
- **It judges nothing for a person**: with the data at rest, it waits while another disk of theirs is not open, was mute at
  the start or left the array stopped, as it may hold newer files; one copy left of a part leaves them closed.
- Its `degraded` mount is its own. The data start last.

## A disk with no place yet

A stop just after `--add-spare` leaves the new disk a spare that lists an empty place, as a cut copy does (ADR 0129): beside
numbers above 1 no rule lets it back. The unit, or the command typed again, takes it in when all of these hold:

- a person typed the `replace` of the record;
- it is a spare, of a place and not by declaration;
- each disk in use was in use as it entered: before each add the record names them, by the `Device UUID` that mdadm draws
  at each add;
- it lists each of them as active, and its bitmap is all marked.

md ends a write only once each disk that it lists knows of one that left: so the new one holds nothing that they lack. In
2000000 stories 119819 enter with no look at the bitmap, none with the only copy of a write; by numbers, 56 in 500000.

## A place that a spare took

An old disk back while a declared spare holds its place is a spare too. The return then writes a record with
`/dev/disk/by-id/none` as the old disk, unless one is there, and starts the unit: md copies the disk, then lets the spare go.
As nobody typed anything, it waits until all the data of the disk are in use, and mounts none.

## The unit

- After the return, the read of `read.md`, which it would stop, each `unlock-*` and each mount of the data, which could open
  them in the middle of the copy: 90 seconds with a set closed, 180 on md.
- `monad-disks-return` wants it: `multi-user.target` would wait for all of these at every start, and for hours with no
  `Type=exec`.
- `CAP_SYS_ADMIN`, md, the mapper and the partitions of the declared disks; the network namespace of the host, where alone
  `udevadm trigger --settle` hears udev (`udevadm-trigger.c`), but no address family of a network.

## Tests

- `resume_test.go`: a cut and a failure at each step, from each state; each refusal and record. `record_test.go`: the
  stories. nix-unit: the unit. `disks-closed`: a cut in the format, a partition held open.
- `disks-grown`: a power cut in the btrfs copy, the data last. `disks-joined`: a closed leg. `disks-spares`: a disk with no
  place yet. `disks-partner`: a place given back.

## Open points

- `btrfs replace` ends only with its copy (`turn.md`): a restart in order waits until systemd gives up, as for a typed one.
- `replace` stops the read that brings an old disk back, which waits for the next start.
