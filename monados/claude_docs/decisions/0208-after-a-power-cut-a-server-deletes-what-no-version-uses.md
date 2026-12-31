<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0208. After a power cut a server deletes what no version uses

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/nix`, `roles`
- Decided by: the manager session, on the user's delegation

## Context

- Nix counts a path as there before its files are on the disk. After a power cut the next update takes it
  as it is: of 4361 recipes and builds, 1555 gone, 139 and 49 altered (two trials, Nix 2.35.6).
- A switch flushes the store before it starts a version (`main.rs`): what a cut of an update damages has
  no root.

## Drivers

1. Resilient (design characteristics): no update takes a damaged path.
2. Fast: a quarter more time on an update at most.
3. Best practice first (principle 8): what Nix has.

## Options

| Option | Damaged | Time | Of Nix |
| --- | --- | --- | --- |
| Status quo | 1694, 1604 (trials) | – | – |
| `fsync-store-paths` | 150, each build (first trial) | not measured | yes |
| `sync-before-registering` | none (source) | 39 ms a path, 160 s for 4061 recipes (trial) | yes, "FIXME: remove" |
| One `sync` of ours after the build | the recipes (source) | one `sync` | no |
| Delete at each start what has no root | none (trial) | each update sends its 3500 recipes and build inputs again | in our unit |
| **The same, only after a cut** | none (trial) | then 4750 paths take 2 s on an SSD, 55 on one disk of 120 operations a second (trial) | in our unit |

## Decision

- `monad.nix.leftovers = false` on both servers: `nix-store --gc` without `keep-derivations`, then
  `--verify`, which drops what is counted and gone, before the daemon answers.
- A shutdown reads the size and the times of Nix's database, flushes the store, then writes them down. A
  start takes them away, and cleans if they differ.
- When it fails or passes its 10 minutes (not tried) Nix answers. No switch waits.
- It deletes only when each version is whole, on the disk and in Nix's database. Else it runs `--verify`
  alone, which still counts a gone path that another uses (trial), and names `--repair`, which needs the
  network.
- With a data disk out it fails until it is back.
- A cut between `test` and `switch`: the version tested has no root, and is fetched again.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| `fsync-store-paths` | 1: not for builds (NixOS/nix#7126), 2.36.1 too | Nix synced them |
| `sync-before-registering` | 2 | recipes went in one record |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It deletes what a root keeps | the two above | `test:host` |
| A path built with a root, cut at once, stays empty | no step of ours makes one | – |
| A cut instead of the restart of a trial, and a cleanup that fails: `confirm` refuses a good version | it goes back, and is tried again; a silent failure would leave empty paths | – |

## Confirmation

- `test:host`. The way out: `../README.md`.

## Critique

- Silent with a data disk out, run again in a switch, slower updates, a file that others make false: accepted.

## Consequences

- The next update sends each recipe.
