<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0015. The persistence slice is the only user of impermanence

- Status: Accepted
- Date: 2026-12-12
- Area: `modules/persistence`
- Decided by: Claude, approved by user

## Context

What survives a reboot must be said in one place, and the path `/persist` must be owned
by the slice that uses it.

## Decision

- Only `modules/persistence/` sets `environment.persistence`; the other slices go
  through `monad.persistence.*`.
- `monad.persistence.root` is `/persist`, owned by this slice; the layout only mounts
  there.
- The owners of the directories of a home are fixed by lines of `systemd-tmpfiles`, a
  workaround (principle 8), until impermanence merges its fix.
- Details: `claude_docs/code/modules/persistence.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The path of `/persist` and its `neededForBoot` in the disks slice | the persistence slice uses the path, so it owns it; the layout only mounts there |
| A slice other than persistence setting `environment.persistence` | impermanence would run even with the persistence slice off; every slice goes through `monad.persistence.*` |
| impermanence pinned to an unmerged pull request (#334) | unreviewed code; the tmpfiles lines fix the owners until the fix is merged |
| `home.persistence`, the module of impermanence for home-manager | every slice goes through `monad.persistence.*`; an assertion refuses it, because it leaves the directories to `root` |
| `system.nixos-init.enable` | it runs no activation script, and impermanence makes its directories in one; to look at again when it does not |

## Revisit when

- impermanence merges the fix of the owners (nix-community/impermanence#223, #333,
  #334): then `home.nix` of the slice goes, and its assertion with it.
- `system.nixos-init.enable` runs what impermanence needs.
