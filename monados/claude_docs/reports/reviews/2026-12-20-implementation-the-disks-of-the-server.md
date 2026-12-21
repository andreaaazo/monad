<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the disks of the server, 2026-12-20

- Skill: /implementa
- Commit read: `a2a46b1`, in the worktree `server-disks-spec`, whose `modules/disks/` and
  its doc match the owner's checkout.

## Agreed

- `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`, increment 0: the
  workstation only, `system.nix`, `root.nix` and `home.nix` by mount point, vader
  unchanged.
- Level: full, as `modules/disks/` is a critical part of `claude_docs/overview.md`.

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| The system's subvolumes in one value | yes | `system.nix`, `layout.nix` | two-way | vader's `drvPath` equal; `testMountsTheSubvolumesOfTheSystemByNameWithTheirFlags`, false with `noexec` dropped from `@persist` |
| `root.nix` by mount point | yes | `root.nix` | two-way | `testEmptiesTheRootSubvolume`, false with `@nix` |
| `home.nix` by mount point | yes | `home.nix` | two-way | `testMountsTheHomeInTheInitrd`, false with `@persist` |
| The guards of `crypttab.nix` and `layout.nix` | no, moved to A | — | — | the design's choice 1 puts them in A, its plan in 0; with no server layout no test can see them (principles 4, 10) |

- Doc: `claude_docs/code/modules/disks.md`, the file and its tests.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| 1 | `@monad` `noexec` | killed by the flags test and `testLetsTheScriptsOfTheRepositoryRun` |
| 2 | `noexec` before `nosuid`, `nodev` | killed by the flags test |
| 3 | `root = "@nix"` | survived; killed now by `testEmptiesTheRootSubvolume` |
| 4 | `root.nix` reads `@home`'s mount point | equivalent: `@root` and `@home` share one LUKS device, so the device read is the same |
| 5 | `neededForBoot` on `@persist` | survived; killed now by `testMountsTheHomeInTheInitrd` |
| 6 | `@cache` left out | killed: the flags test fails to evaluate |

## Surface

None: no value of vader changes.

## Rollout

- vader takes nothing: its `drvPath` is
  `/nix/store/s4n2lq9knhm28dpw9z07ac01r014w3i1-nixos-system-vader-27.05.20261216.23bf328.drv`
  before and after, by `nix eval --raw
  path:.#nixosConfigurations.vader.config.system.build.toplevel.drvPath`.
- Signal back: a different `drvPath` or a red `flake:check`; revert the pull request.

## Checks

- `task --dir .. check`: passed. `task --dir .. test:unit`: 102 passed, 0 failed.
- Only CI shows `test:slice`, `test:host` and `test:iso`; with no value changed, none is
  expected to move.

## Verified

- Verified: vader's `drvPath`; each new test passing, and failing on its fault, in a copy
  outside the worktree. Not verified: the VM tests, run in CI only.

## Way back

- Revert the pull request: it changes code only, no state.

## Independent critique

- Level: full. The two critics of `/revisiona` read this change; no critic ran here.
- Trials: the mutation trial of six faults, by a general-purpose subagent in its own copy;
  two survivors, each killed by a new test, one equivalent.

## Sources

- The repo at `a2a46b1`, with the design above; nix of the machine, the pinned nix-unit
  through `task --dir .. test:unit`; 2026-12-20.
