<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A look that writes

`sudo monad-disks look --write <disk>`: the owner puts a file of an old disk back in the fast data while they stay closed,
before the read erases that disk (ADR 0152). **Nothing undoes itself: the data stay as they were until the owner types
`keep`.** In `program/internal/sets`: `write.go`, `compare.go`, `waiting.go`; the rest of the shell: `look.md`.

**A one-way door: a `keep` cannot be undone. It was approved by delegation, and waits for the user's own yes before the
first server.**

## How it works

| Step | Why |
| --- | --- |
| it refuses data that are mounted, unlocked, or whose array does not run | what a service writes meanwhile would be lost at a `keep` |
| it forgets what the read found whole | the data may change |
| `cryptsetup open` of `/dev/md_fast` as `look-fast`, then the whole btrfs at a hidden place | `@fast` and its copy, side by side |
| it refuses a subvolume inside `@fast`, by name | a snapshot leaves it empty: a `keep` would lose it (VM) |
| the record, `/var/lib/monad-disks/look.json`, synced; then the snapshot `look-fast` | no copy is ever without a record |
| the copy alone at `copy/`, beside `old/` | the owner never reaches the data |
| at the end of the shell: unmounted, synced, measured | nothing still writes in what the list shows |
| each name changed, added, removed or not read, at most 100 of each, then the count | the owner answers on what they read |
| what was typed before is forgotten (`TCFLSH`) | a `keep` typed ahead answers a list that nobody read |
| `keep`: `exch`, then the old `@fast` is deleted | one step of btrfs: the data are the old ones, then the new |
| `drop`: the copy is deleted | |
| `btrfs subvolume sync`, then the record goes, then it says `kept` or `dropped` | after a cut in between, the next run ends it |

- Any other answer, no answer, a closed terminal, an ssh that falls or a power cut leaves the copy. The next
  `look --write` goes on with it, also when the old disk is gone.
- A `keep` cut after its one step is known by the parent of the data (`btrfs subvolume list -q`): the next run ends it.
- A `keep` is refused when the data changed after the copy was made (`gen` past `cgen`): only a `drop` is left.
- A name is the same with the same number and time of change, which a new mode, owner or ACL moves too: no content is
  read, so a lost block stops nothing.

## While a copy waits

- No disk comes back: the return, the read, `join` and `replace` stop on the record, and on an empty one. The
  return still judges each disk, and lists the halves for the status.
- `status` says it first under the fast data, exits 1, and gives the day it began and what it takes.
- A record whose data do not open keeps every disk out: the error gives the `rm` of it. The next `look --write` that opens
  the data goes on with the copy.

## Room

- Each file written in the copy takes its size, and one removed there frees nothing: 200 MiB removed freed 0 (VM). It says
  so before the shell, with the MiB free.
- Data full: a `keep` works. Metadata full: it is refused, the data are as before, and a `drop` works (VM).
- `df` counts a forgotten copy. No part of a server warns of little room.

## With other work

- The data are closed: no service writes in them meanwhile, or loses anything.
- A disk with no answer: the shell ends in 13 seconds, the copy waits, and the answer comes once the disk does (VM).

## Tests

- `write_test.go`: each refusal, each step that fails, each answer, a real terminal, a cut `keep`. `compare_test.go`:
  real folders.
  `waiting_test.go`: what waits, and what the status says. nix-unit: which servers have the record.
- `disks-closed`: the file with a lost block put back from the old disk, a power cut before the answer, no disk back
  meanwhile, `keep`, and the read that then goes on.
- By hand (`dm-log-writes`): a power cut at each flush of a `drop` (74 points) and of a `keep` (76, and 76 with a
  program that holds the copy): each has the old data or the new.

## Open points

- Two disks, one lost for good: a copy that waits keeps a new one out too.
- With btrfs across the fast disks there is nothing to write in.
