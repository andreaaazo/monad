<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The disks of a server, worked out

What each disk holds follows from the disks its owner chose, by one rule, and the owner reads
in plain words what that keeps and what it loses (ADR 0130, 0136, 0138). `notYet` of `schema.nix`
still leaves the role out.

## The rule (`layout.go`)

- `Ways` takes any number of disks of `Least`, 40 GB, or more, of any kind and size, and gives
  the fastest layout first:

  | Disks | Layout |
  | --- | --- |
  | one | alone, on `md` |
  | two or more of the fastest kind | they are `fast`, on `btrfs` |
  | one of the fastest kind | `md`, its copy on the fastest other that holds nine tenths (`nearTenths`) of what the pair could, the larger when equal |
  | that other is smaller | they change places: the smaller is `fast`, and reads still come from the faster |
  | what is left, 1 GiB or more | two or more: `large`; one waits as `none` |
  | the third largest rest is under a 64th of the second | only the two largest are `large`: the metadata needs room on three disks |

- A second one, whose copy goes on the largest disk, comes only when the first gives less than
  nine tenths of its room. `Choices` writes both for the owner, and which is recommended.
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
  asks for a yes or another choice. `Becomes` and `Ends` say the same of a written layout, before
  the erase.
- Room is what the data can fill: a mirror counts once, and what btrfs cannot copy is unused:
  one line for each disk that leaves 1 GiB or more.
- Sizes are as sold, 1.0 TB and never larger than they are, and kinds as a shop writes them:
  `Amount` and `Kind` of `internal/machine`, for every screen.
- For a pair they say the speed of its reads and that of its saves; and the fast room given up
  for speed, when there is any.
- A spare saves the system from a second death, once it is rebuilt: then only the fast data are lost.
- The time of the format is what it writes over the pace of each kind, one disk after another:
  dm-integrity writes the system whole on each disk, and on `md` the fast data and their copy. The
  paces, 1000, 450 and 130 MiB/s, are inferred from what such disks keep up for long.
- By BIOS `Starts` (`starts.go`) names the disks that may start the server: `installation/bios.md`.
- The partner joins its mirrors once they are made, so md fills it after the format, at 195 MiB/s
  at most (`speed_limit_max`): the words say how long, and that until then one death can lose data.

## A written layout (`check.go`)

- `Check` takes the layout of a `host.nix` that the owner wrote, or of an earlier run, and says which
  disk has no room for its part, or that `partnerSize` is under the fast data: the format would
  stop on both only once the disks are wiped.
- A disk keeps 1 GiB for data beside what the layout puts on it, 1 MiB when it waits as `none`.

## Tests

- `testdata/shapes.txt`, one shape a line, from 1 to 12 disks, was written by another program
  from the rule in words. Two tests read it: the Go one, and `test-installer-shapes`, which
  gives each to the real module and cuts empty files of the real sizes with its `sgdisk`.

## Open points

- The paces are measured on no disk yet.
- `replace` of a lone fast disk by one a few MiB smaller is refused.
