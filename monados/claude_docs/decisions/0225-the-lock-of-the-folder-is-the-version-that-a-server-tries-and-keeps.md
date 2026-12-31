<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0225. The lock of the owner's folder is the version that a server tries, then keeps

- Status: Accepted
- Date: 2026-12-31
- Area: `README.md`, `modules/boot`
- Decided by: the session `manager-monados`, by delegation

## Context

- By ADR 0087 two commands name the same commit, found by hand, "since the branch may move between them". With ADR 0194 they name
  the folder, whose `flake.lock` pins monad. This wins on that line of 0087.
- Nix writes the lock in place, with no sync (`path.cc`, `file-system.cc`, 2.35.6): a power cut may leave it empty, and every
  command stops (trial). `claude_docs/reports/designs/2026-12-31-the-real-hosts-outside-the-repository.md` said to delete it.

## Drivers

1. Resilient: both commands make one version.
2. Essential (principle 10): what the owner reads and types.
3. Reversible (principle 17): the release that worked comes back.

## Options

| Option | Resilient | Essential | Reversible |
| --- | --- | --- | --- |
| Status quo: the commit typed twice | yes | 40 letters by hand | the lock stays old |
| **The lock, moved by `nh os test --update`** | yes: `switch` reads what `test` wrote | one step less | yes |
| `nix flake update`, a step of its own | yes | one more; forgotten, nothing updates | yes |

For an empty lock:

| Option | Resilient | Essential | Reversible |
| --- | --- | --- | --- |
| Delete it | the newest release, maybe a bad one | one command | no |
| **Take it from `/etc/monad` of a server** | what that server runs | one command | yes |
| A copy in the folder at each update | yes | a file and a step more | yes |

## Decision

- Chosen: `nh os test --update path:.`, then `nh os switch path:.`. An empty lock comes back by `scp` from a server.
- Why it wins: driver 2 over the first two, driver 3 over the deletion. A lock moves for every server: accepted, each tries it.
- Details: `claude_docs/code/modules/boot/remote.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The commit typed twice | driver 2 | 40 letters | the folder had no lock |
| `nix flake update` alone | driver 2 | nh runs it (4.5.2) | nh dropped it |
| Delete the lock | driver 3 | Nix takes the newest release (trial) | no machine carried it |
| A copy in the folder | driver 2 | ADR 0195 | the PC were alone |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The folder changes between the two commands | the server refuses a version that does not run | `TestTheDisksTakeOnlyAVersionThatTheServerMayKeep` |
| A release fails, and the lock has moved | the same `scp`, then no `--update` | `update-cut`: another one is out, and `test` stays |
| A machine carries the lock of before | `--update` ends before the evaluation | `update-remote`, its `flake.nix` just changed |
| The only server is off too | it starts alone | a hope |

## Confirmation

- `update-remote`, from an older release to the newest; `update-cut`, the lock emptied.

## Critique

- Taken back, then moved by `--update`, the lock is as good as deleted. Accepted: the steps leave `--update` out where the version
  matters.

## Consequences

- Forks need no step.
