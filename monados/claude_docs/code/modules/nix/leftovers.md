<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a server deletes after a power cut

`leftovers.nix`, and the line of `cleanup.nix` that waits for it. Its steps in a machine: `core/vm-test/steps.py`.

## How it works

- `leftovers = false`, on servers (ADR 0208): the first start after a power cut deletes all that
  has no root, and the paths counted and gone, before Nix answers.
- A shutdown reads the size and the times of Nix's database, flushes the store, then writes them in
  `/nix/var/nix/flushed`. A start takes it away, and cleans if they changed.
- It waits for the data disks: Nix deletes a root whose link leads nowhere (`gc.cc`). It
  fails until they mount.
- The weekly cleanup runs only while that unit is well: `requisite`, since `requires` starts it
  again, and a start that its condition skips counts as good (trial).
- It deletes only when the version that runs, the one that started and each root are whole, in
  Nix's database and on the disk: Nix would delete one it does not know. No test on the
  store of its PC turns it on (`tests/nodes.nix`).
- Else it says what mends it. `--repair` walks the database alone (`verifyAllValidPaths`): a path gone that
  another uses comes back. One that Nix no longer knows, or gone with no user, only by a new build, as `README.md` says
  (trial).
- It leaves out `gcroots/auto`, where anyone may ask a root for a path that is not there (`daemon.cc`); Nix still
  keeps what a good one holds (`gc.cc`).

## Open points

- After a clean shutdown that unit looks at no disk: with one out the weekly cleanup drops its roots, as on a
  workstation.
- Not tried: `monad-boot retire` while Nix does not know the version before.
