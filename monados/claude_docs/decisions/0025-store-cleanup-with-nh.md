<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0025. The store is cleaned once a week by `nh clean all`

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/nix`
- Decided by: Claude, approved by user

## Context

The store of a machine grows at every rebuild, and the cleanup must keep the versions
that the menu of GRUB shows.

## Decision

- Once a week `nh clean all` keeps the versions of the last 14 days, the last ones of
  the menu of GRUB and the selected one, and empties the store.
- The number of versions is read from `boot.loader.grub.configurationLimit`.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Why not |
| --- | --- |
| angrr to choose what stays | it never deletes the version `nixos-install` made; to look at again when its issue 64 is closed |
| `nix.gc` with `--delete-older-than` | by age only: a machine not rebuilt for two weeks keeps one version |
| `nix-env --delete-generations +3` before `nix.gc` | a command of ours in a unit of nixpkgs, and after a rollback it keeps every newer version |
| `nix.optimise` and `auto-optimise-store` | equal files were 7% of the store of a development PC; worth it when the disk is nearly full, and the second can slow every build |
| `min-free` and `max-free` | they collect during a build when the disk is almost full: for build servers and small disks |
| `keep-outputs` | it keeps the build tools too; for working offline |
| `harmonia-gc` | faster, but it does not choose which versions stay; for a very large store |
| `beesd` | it deduplicates btrfs all the time, with 1 GiB of memory by default |

## Revisit when

- angrr closes its issue 64: it never deletes the version that `nixos-install` made.
