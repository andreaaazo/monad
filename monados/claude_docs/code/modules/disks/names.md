<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The name of a leg

How `monad-disks` reaches a leg, and what it says of one that no command reaches (ADR 0155). A *leg*: `halves.md`.

## Why not `/dev/mapper`

- udev makes that name once every rule of its event has run (`udev-event.c`, `update_devnode`), and the rules read the
  leg (`64-md-raid-assembly.rules`). A disk mute there leaves the leg open, with no name.
- The switch from the initrd kills udev. The next one asks each device again with `add`
  (`systemd-udev-trigger.service`), which lvm2 ignores when the first event did not end (`10-dm.rules`): the name never
  comes (VM). A `change` event gives it, and reads the disk again.

## The rule

- `return-disks`, `join` and `replace` open each leg of md as `/dev/dm-<n>`: `look` reads each `dm/name` in `/sys`
  once, and once more after a step that opens or closes legs.
- The kernel gives a number again. `node` reads `dm/name` just before each command, one that only reads too, and stops
  the program when it changed. In the instant left mdadm could still meet another device: it holds a leg from then on.
- lvm2 advises against these nodes, as one may be not loaded yet: here a leg first rests on its partition (`carrier`).
- LUKS and btrfs keep `/dev/mapper/<name>`, and so does the command given to a person, who types it later. With no such
  name, `return-disks` says so in its place.

## A leg that is not open

- A start opens it: its partition had no link in `/dev/disk/by-id`, or, on md, it took over 90 seconds. `status` names
  it on md and btrfs, `return-disks` on md, and on btrfs, which opens after it, once a disk silent at the start answers.
- One step at a time (`restart.go`; the manager session decided, for the user), the first that holds:
  1. the kernel sees no such partition: none, it is a new disk for `join` or `replace`;
  2. the disk was silent at the start: `status` says to ask it again, as a restart may not end while it is mute.
     `return-disks` asks it, with no leg to add too, then says the next step; with no leg to ask, it goes on to 3;
  3. an update is open: `sudo monad-boot status` gives its command. `status`, as nobody, reads the roots
     (`boot/server.md`), never the profile, which a refused `nh os switch` moves. None is open when what runs is:
     - the version that started, with no `monad.base` (`boot/trial.md`); when 5 starts another, the login says so;
     - the last written: the only `newest-<serial>` (two: a failed write), and a slot, `-a` or `-b`. One that waits on
       trial is open: gone back, then tested, it looks the same;
  4. a fault elsewhere, on any set: mend it, or copy the data elsewhere, since some have no mend, as a bad block on
     the only copy. A btrfs that lost a disk in use closes at a restart;
  5. a restart, once what each one waits for holds, as a silent disk (`start.md`).
- None for a leg on a disk set aside: the disk has its own step (`status.md`).
- **One rule for every restart** that the status or the journal names, or two lines contradict each other: 3, then 4,
  once each missing disk is connected. `excused`, no fault for 4: a leg not open, a disk set aside, whose restart
  `start.md` guards, a leg out for a silent disk, which the restart names, an array that does not run. Nor is a start
  partition not mounted.
  - Another leg out of its array is one. The journal excuses those that this run judged and leaves out, or each would
    wait for the other, not one that it could not judge. It names their step once every disk was asked: one may be mute.

## Tests

- `names_test.go`: each command once the number changed; `restart_test.go`: each step. `disks-mute`, third start: the
  return with no name, which the test looks for first; then it marks the leg, and the rule that holds udev lets the
  fourth start go.

## Open points

- A disk whose every leg is closed is asked by nobody: its restart may not end.
- A read error of a disk with no leg to add counts as an answer.
- A btrfs mounted `degraded` counts its missing disk as another fault.
- A closed btrfs leg may open by `systemctl start unlock-<name>`: to try in `disks-server`.
- A `join` cut before it formats: the restart opens nothing. Run it again.
- A disk in use, silent at the start, stays marked until a restart, also once it answers.
- A disk chosen in the menu and not noted may be chosen again.
