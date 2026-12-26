<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The disks of a server, worked out

What each disk holds follows from the disks its owner chose, by one rule (ADR 0130, 0136).
The interview does not ask for them yet, and `notYet` of `schema.nix` leaves the role out.

## The rule (`layout.go`)

- `For` takes any number of disks of `Least`, 40 GB, or more, of any kind and size:

  | Disks | Layout |
  | --- | --- |
  | one | alone, on `md` |
  | two or more of the fastest kind | they are `fast`, on `btrfs` |
  | one of the fastest kind | `md`, its copy on the fastest other that holds nine tenths (`nearTenths`) of what the pair could, the larger when equal |
  | that other is smaller | they change places: the smaller is `fast`, and reads still come from the faster |
  | what is left, 1 GiB or more | two or more: `large`; one waits as `none` |
  | the third largest rest is under a 64th of the second | only the two largest are `large`: the metadata needs room on three disks |

- `systemSize` is 64 GiB, or 24 with a disk under 128 GB.
- A disk 63 MiB smaller than the lone fast one still holds its copy: the fast one leaves its
  last 64 MiB free (`claude_docs/code/modules/disks/server.md`). Two brands of one size differ
  by a few MiB.
- The host file gets the result, never the rule: a later rule changes no server.
- `partnerSize` is the whole of the fast data, to the MiB: `end` counts as `sgdisk` does.
- `stick` is a new UUID each time.

## Tests

- `testdata/shapes.txt`, one shape a line, from 1 to 12 disks, was written by another program
  from the rule in words. Two tests read it: the Go one, and `test-installer-shapes`, which
  gives each to the real module and cuts empty files of the real sizes with its `sgdisk`.

## Open points

- The owner does not read the layout yet, nor what it keeps and loses.
- A lone fast disk whose copy goes on a slower one may leave a large disk unused. Asking the owner between speed and room comes next, with the check of a written
  `host.nix` and what `lsblk` cannot tell of a disk behind USB or a RAID card.
- `replace` of a lone fast disk by one a few MiB smaller is refused.
