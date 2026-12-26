<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The disks of a server, worked out

What each disk holds follows from the disks its owner chose, by one rule, and the owner reads
in plain words what that keeps and what it loses (ADR 0130, 0136). No installation reaches it yet:
`notYet` of `schema.nix` still leaves the role out.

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

## The words (`words.go`)

- `Words` says what each disk holds, the room, what stays unused and why, and which two
  deaths lose which data. The interview (`internal/interview/server.go`) shows them, and
  asks for a yes or another choice.
- Room is what the data can fill: a mirror counts once, and what btrfs cannot copy is unused.
- For a pair they say which disk is read and which one each write waits for; and the fast room
  given up for speed, when there is any.
- A spare saves the system from a second death, once it is rebuilt: then only the fast data are lost.

## Tests

- `testdata/shapes.txt`, one shape a line, from 1 to 12 disks, was written by another program
  from the rule in words. Two tests read it: the Go one, and `test-installer-shapes`, which
  gives each to the real module and cuts empty files of the real sizes with its `sgdisk`.

## Open points

- The words do not say how long the format takes.
- A lone fast disk whose copy goes on a slower one may leave a large disk unused: the words
  say so. Asking the owner between speed and room comes next, with the check of a written
  `host.nix` and what `lsblk` cannot tell of a disk behind USB or a RAID card.
- `replace` of a lone fast disk by one a few MiB smaller is refused.
