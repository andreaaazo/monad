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
- Before it deletes it asks, and a no stops it (ADR 0257): does the database open, by `--check-validity`, which opens it
  and reads nothing; is each data disk mounted, since Nix deletes a root whose link leads nowhere (`gc.cc`); is each
  version whole, in the database and on the disk, since Nix would delete one it does not know. It names each that is not.
- The versions are the one that started, the one that runs, and each direct link of `gcroots` and `profiles`. Not those
  in `auto`, where anyone may ask a root for a path that is not there (`daemon.cc`), nor in `per-user`, root's own: Nix
  still keeps what a good one holds (`gc.cc`).
- A no takes `/run/nix-leftovers` away, so the next switch and `systemctl restart` ask again. A switch forgets what
  failed (`reset_failed`, switch-to-configuration-ng): with the folder there the unit was skipped, and the greeting said
  nothing while no cleanup ran.
- The weekly cleanup runs only while that unit is well: `requisite`, since `requires` starts it again, and a start that
  its condition skips counts as good (trial).
- No test on the store of its PC turns it on (`tests/nodes.nix`).

## What mends a version

`README.md`, "A Version That Is Not Whole": the order is the point (trial, in a scratch store).

| Lost | `--repair` | The version sent again | Both, in the order of `README.md` |
| --- | --- | --- | --- |
| a path that another uses | only from a cache or a recipe, which the cleanup deletes | no: Nix counts it as there | yes |
| the version itself | no, and it exits 0: it walks the database alone (`verifyAllValidPaths`) | yes | yes |
| the database | the same | yes, once the old one is moved away | yes |

An older version is not sent again: the next update takes its slot, so one to go back to is left.

## Open points

- After a clean shutdown that unit looks at no disk: with one out the weekly cleanup drops its roots, as on a
  workstation.
- The version sent again by `nh` is not tried on a server that lost one: in `test:host` a build of the same recipe stands
  for it. Nor an update that takes the slot of a lost version.
