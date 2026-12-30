<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A look that writes

`sudo monad-disks look --write <disk>`: the owner puts a file of an old disk back in the fast data while they stay closed,
before the read erases that disk (ADR 0152). **Nothing undoes itself: the data stay as they were until the owner types
`keep`.** In `program/internal/sets`: `write.go`, `compare.go`, `waiting.go`; the rest of the shell: `look.md`.

**A one-way door: a `keep` cannot be undone. Approved by delegation, it waits for the user's own yes before the first
server.**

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
| what was typed before is forgotten (`TCFLSH`) | a `keep` typed ahead answers a list nobody read |
| `keep`: `exch`, then the old `@fast` is deleted; `drop`: the copy is | one step of btrfs: the old data, then the new |
| `btrfs subvolume sync`, then the record goes, then it says `kept` or `dropped` | after a cut in between, the next run ends it |

- Any other answer, or none, as after a closed terminal or a power cut, leaves the copy. The next `look --write` goes on
  with it, old disk or not.
- A `keep` cut after its one step is known by the parent of the data (`btrfs subvolume list -q`): the next run ends it.
- A `keep` is refused once the data changed after the copy (`gen` past `cgen`): only a `drop` is left.
- A name is the same with the same number and time of change, which a new mode, owner or ACL moves too: no content is
  read, so a lost block stops nothing.

## While a copy waits

- No disk comes back: the return, the read, `join`, `replace` and `keep` (`keep.md`) stop on the record, and on an empty
  one. The return still judges each disk, and lists the halves.
- `status` says it first under the fast data, and exits 1.
- **With the array stopped no answer can be given, and a dead disk may keep it so.** `look --write` and `replace` then
  say what the way out loses, and the `rm` of the record. No restart: `replace` starts the array.
  - The record names the legs in use, with no `bad_blocks`, once a look synced the copy, none while it may change: one
    that drops out then holds a part. Only a named one left keeps the changes. No clock judges it.
  - No leg left with a place: no `rm`, `replace` would stop.
- Data that do not open: the `rm` comes after what only an old disk may still hold.
- A disk with no answer ends the shell in 13 seconds: the copy waits for it (VM).

## Room

- Each file written in the copy takes its size, and one removed there frees nothing (VM).
- Data full: a `keep` works. Metadata full: it is refused, the data are as before, and a `drop` works (VM).
- `df` counts a forgotten copy. Nothing warns of little room.

## Tests

- `write_test.go`: each refusal, each step that fails, each answer, a real terminal, a cut `keep`. `compare_test.go`:
  real folders. `waiting_test.go`: what waits, the status, the way out, by hand in a VM too. nix-unit: which servers
  have the record.
- `disks-closed`: a file put back from the old disk, a power cut before the answer, no disk back meanwhile, `keep`, and
  the read that then goes on.
- By hand (`dm-log-writes`): a power cut at each flush of a `drop` (74) and of a `keep` (76): the old data or
  the new.

## Open points

- With no record, after a `keep` cut past its one step, `look-fast` holds the old data: only `--help` says so.
