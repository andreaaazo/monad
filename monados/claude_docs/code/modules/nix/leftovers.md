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
- Before it deletes it asks, and a no stops it: does the whole database read, by `--dump-db` (of 115 pages damaged one
  at a time it saw each that broke a query, and `--check-validity` one; trial); is each data disk mounted, since Nix
  deletes a root whose link leads nowhere (`gc.cc`); is each version whole, in the database and on the disk, since Nix
  would delete one it does not know. It names each that is not, once, by its
  link of the profile when it has one: a line each, under 80 letters, since `systemctl status` cuts at the terminal.
- The versions are the one that started, the one that runs, and each direct link of `gcroots` and `profiles`. Not those
  in `auto`, where anyone may ask a root for a path that is not there (`daemon.cc`), nor in `per-user`, root's own: Nix
  still keeps what a good one holds (`gc.cc`).
- After a no it waits for the next start, but with a disk out, where the next switch asks again. A switch forgets what
  failed (`reset_failed`, switch-to-configuration-ng), so until the restart that ends each update the greeting is silent.
- A link of an older version comes back when a cut undoes its removal, and not that of its path from the database.
- The weekly cleanup runs only while that unit is well: `requisite`, since `requires` starts it again, and a start that
  its condition skips counts as good (trial).
- No test on the store of its PC turns it on (`tests/nodes.nix`).
- systemd refuses a sixth start of a unit within 10 seconds (`DEFAULT_START_LIMIT_BURST`, 262.2): `test:host` starts this one
  some fifteen times, so each start comes after `reset-failed`, which counts from zero; else the faster machine is red.
- It holds under 80 letters what the unit says, and not the line of systemd that names its `Description`, 106 when it fails
  (`_SYSTEMD_UNIT=`, and not `--unit=`, which adds the lines of systemd on it).

## What mends a version

`README.md`, "A Version That Is Not Whole": the order is the point (trial, in a scratch store).

| Lost | `--repair` | The version sent again | Both, in the order of `README.md` |
| --- | --- | --- | --- |
| a path that another uses | only from a cache or a recipe, which the cleanup deletes | no: Nix counts it as there | yes |
| the version itself | no, and it exits 0: it walks the database alone (`verifyAllValidPaths`) | yes | yes |
| the database | the same | yes, once the old one is moved away | yes, with the server off |

An older version is given up: its generation by hand, its slot by the next update. Why: ADR 0277.

## Open points

- After a clean shutdown that unit looks at no disk: with one out the weekly cleanup drops its roots, as on a
  workstation.
- The version sent again by `nh` is not tried on a server that lost one: in `test:host` a build of the same recipe stands
  for it. Nor an update that takes the slot of a lost version, nor the repair of the installer with the database moved
  away.
- A switch does not wait for it, by the source of switch-to-configuration, but Nix answers nobody until it ends, ten minutes at most: after a
  power cut with a data disk out, or at the first update from a version without it, the guard may take a version just tested for one that
  nobody confirmed, and go back. Nothing is lost: update again. Five minutes in `TimeoutStartSec` would be enough.
