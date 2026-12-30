<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# An update of a server from another machine

The PC of the owner evaluates, the server builds, by ADR 0087. What the server then writes, and
when it goes back, is in `confirm.md` and `trial.md`; what it compiles, in `compile.md`.

## Files

| File | What it holds |
| --- | --- |
| `README.md`, "Update a Server" | the steps of the owner, the one place of the commands |
| `modules/nix/tools.nix` | `dix` |
| `vm-test/remote.nix` | the server, the PC and its GitHub |
| `vm-test/typed.exp` | a person at a terminal: types a line at each prompt, and the password |
| `vm-test/remote.py` | `by_the_steps`, `pc_off` |

## Where it ends

- The lost PC, a server nobody can enter, a theft: `installer/README.md`.
- GitHub tells of a release to who watches the repository. `Custom` with `Releases` alone would hide the
  issues of a red `main` (`claude_docs/topics/ci/alerts.md`).

## What nh does

Read in nh 4.5.2, `nh-remote` and `nh-nixos`, and seen in the test:

- The PC evaluates, copies the recipes, and the server builds, then runs the activation as the unit
  `nixos-rebuild-switch-to-configuration`: it outlives the connection.
- `nh os switch` is three steps, each asked by the PC: the switch, which already writes the trial, the
  profile of the system, then the same write again.
- To show what changes it runs `dix snapshot` on the server: without `dix` 3 it prints a long error
  at each update. 1.3 MB, no service, no port. `--diff never` would hide the error, and what changes.
- It opens a connection of its own each time, so `confirm.md` accepts the switch, and asks for the
  password once.

## When the PC goes off

| Moment | On the server | Then |
| --- | --- | --- |
| It evaluates or builds | the build may stop, nothing runs | start again |
| `test` runs | the unit ends, the version runs, nobody confirms | the guard goes back |
| `switch` writes | the unit ends, the version is on trial | the greeting says the restart |

- A power cut leaves on the PC an empty cache, and empty recipes that count as valid: Nix does not
  flush them (`fsync-store-paths`). `keep-derivations` would spare some of them from a collection:
  the README turns it off.
- In the last one the profile stays at the version before, until the next switch: a root of the
  store keeps the new one (`trial.md`).
- `nh os switch` alone, typed on the server, would evaluate `stable` there and leave the repo in its
  store: the README sends back to the PC.

## Tests

`test:slice`, a server with 2 threads and 4 GiB:

- `update-remote`: types the commands of the README as they are, its words in place of `<…>`; one
  that fails stops it. The server must name the next one each time, and nothing at the end. The commit,
  the identity, the changes and the profile are the right ones. No path valid on the server holds a
  repo, a host, a person or a secret but its own.
- `update-cut`: a power cut of the PC while the server builds, its store flushed first; a shutdown
  while the version starts, then the server goes back; a power cut while `switch` writes, then the
  greeting names the restart.
- A drop-in of the unit, whose `ExecStartPre` waits on a pipe, holds the moment still.
- The guard has 5 minutes: the PC evaluates before each command, slower in CI.

## Learned from the tools

- Nix looks up its registry for `nixpkgs#…`, never for `github:…`: the PC serves `github.com` and
  `api.github.com` to itself, from files, with its own certificate.
- Nothing downloads: the server builds the few paths that differ, their build inputs registered
  (`system.build.tools`). A slice turned on only in the new version builds the world.
- The filter of `expect` ignores `(?i)`: `[Pp]assword`.
- `systemctl show … | grep -q` failed 43 of 60 times on a true state (`tests.md`): use `--value`.
- The PC is the DHCP server: a server started while it is off asks again after up to 64 seconds.

## Open points

- The PC lost: its steps were never typed. Missing: a test with no sources of nixpkgs before, no repository
  after, both versions (ADR 0087): `claude_docs/code/installer/steps.md`.
- A private repository also needs a token of GitHub on the PC (`access-tokens`): not in the README, not
  tried.
- A power cut of the server before `switch` may leave empty paths there too, which the next `test`
  takes as built (inferred): `fsync-store-paths` on servers, its cost not measured.
- Not tried on real machines, nor from a PC without NixOS.
