<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The name of a leg

How `monad-disks` reaches a leg (ADR 0155). A *leg*: `halves.md`.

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

## Tests

- `names_test.go`: each command once the number changed. `disks-mute`, third start: the return with no name, which the
  test looks for first; then it marks the leg, and the rule that holds udev lets the fourth start go.

## Open points

- A leg that never opened, as one whose partition was mute when udev read it, is said not open, with no step: a restart
  opens it.
