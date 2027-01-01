<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# `modules/folder`: what its units see

Nix evaluates here what another device wrote, by itself, as the person. So the unit holds what that evaluation may read: the folder, and what
the program made.

| Place | What it is |
| --- | --- |
| `sight.nix` | what is hidden from each unit that opens what came: the look, the visits, the servers, the stick, and the units of `let-in` and `put-out` |
| `internal/judge/`, `internal/data/` | the words that Nix gets |

## How it works

- **No lock changes here** (`--no-update-lock-file`): a `flake.nix` with other inputs than `flake.lock` waits for `nh os switch`. But the tree of
  a put-out (`tree.md`): `nix flake update monad` reads each input that its lock lacks, in this same sight.
- **That alone is not enough**, with Nix 2.35.6 (trials): it refuses the input only once it read it, and a copy stays in its store, which each
  account reads. A Git repository whose commit is known needs no lock at all (`builtins.fetchGit`).
- So the unit does not see the places: nothing of `/persist` but the folder, no home, log, stick, secret or shared memory.
- No terminal either: `PrivateDevices` leaves `/dev/pts`, and a file there is what the person types (trial).
- `PrivatePIDs`: `/proc/<number>/root` of any program of the person leads to all that the unit hides. The program is the first process there,
  and what it leaves on ends with it.
- The stick sees `/run/media`, where its own is. Who only reads the folder gets it read only (`BindReadOnlyPaths`).
- The agent holds the key outside: a socket is enough.

## Open points

- `updates`, at the end of `put-out`, evaluates on the terminal of the owner, with nothing hidden: `nh` does the same right after.
- The stick sees any other stick that is mounted meanwhile.
- It hides a list of places. What stays, named one by one, would hold a new place too.
- A Git repository hidden in the folder is opened by Git, which Nix starts. With Git 2.56.1 nothing of its configuration ran: hooks,
  `core.fsmonitor`, `core.pager`, `core.sshCommand`, `core.alternateRefsCommand`, `uploadpack.packObjectsHook`, a promisor remote.
- The evaluation reaches the network of the house: an input may be there.
