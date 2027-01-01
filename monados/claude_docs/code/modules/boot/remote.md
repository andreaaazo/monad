<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# An update of a server from another machine

The owner's PC evaluates the folder of their machines, the server builds (ADRs 0087, 0225), then `confirm.md`, `trial.md`;
what it compiles: `compile.md`.

## Files

| File | What it holds |
| --- | --- |
| `README.md`, "Update a Server" | the steps, one place of the commands |
| `modules/nix/tools.nix` | `dix` |
| `vm-test/remote.nix` | the server, the PC, its folder and its GitHub |
| `tests/typed.py`, `tests/typed.exp` | who types the commands of a README; what a server may hold of the folder |
| `vm-test/remote.py`, `test_remote.py` | `by_the_steps`, `pc_off`; what they type |

## Where it ends

- The lost PC, a theft: `installer/README.md`.
- GitHub tells of a release who watches the repository (`claude_docs/topics/ci/alerts.md`).

## The folder

- `flake.lock` is the version. `nh os test --update` moves it to the newest release, by a `nix flake update` before the
  evaluation (`update.rs`), so the server carries it. `switch` makes that version while nothing changes there; the server refuses
  another.
- `path:.`: in a Git folder Nix hides what is not added.
- **No lock comes from a server** (ADR 0257).
- Nix writes it in place, with no sync (`writeFile`, Nix 2.35.6). Empty after a power cut, it stops every command,
  `--override-input` too (trial): deleted, the first step writes the newest.
- A release that did not stay leaves it moved. The tag of the one before, which ends with the commit of the server, writes it
  again; `original` stays `stable`, so `--update` moves on (trial).

## What nh does

In nh 4.5.2, `nh-remote` and `nh-nixos`:

- The PC evaluates, copies the recipes, and the server builds, then runs the activation as the unit
  `nixos-rebuild-switch-to-configuration`: it outlives the connection.
- `nh os switch` is three steps, each asked by the PC: the switch, which already writes the trial, the
  profile of the system, then the same write again.
- It shows what changes by `dix snapshot` there: with no `dix` 3, a long error.
- It opens a connection of its own each time, so `confirm.md` accepts the switch.

## When the PC goes off

| Moment | On the server | Then |
| --- | --- | --- |
| It evaluates or builds | the build may stop, nothing runs | start again |
| `test` runs | the unit ends, the version runs, nobody confirms | the guard goes back |
| `switch` writes | the unit ends, the version is on trial | the greeting says the restart |

- A power cut leaves on the PC an empty cache, and empty recipes that count as valid (`fsync-store-paths`). The README
  turns off `keep-derivations`, which would spare some.
- One of the server leaves such paths there too: its next start deletes them (`monad.nix.leftovers`,
  ADR 0208, `test:host`).
- In the last one the profile stays before; a root keeps the new one (`trial.md`).
- `nh os switch` alone, typed on the server, names no flake (`monad.nix.folder`) and stops: the README
  sends back to the PC.

## Tests

`test:slice`, a server with 2 threads and 4 GiB, a folder in a Git repository, with another host and person, on an older
release:

- `update-remote`: types the commands of the README, its words in place of `<…>`; one that fails stops it. `flake.nix`
  names another release before the fourth step. The server names each next one, nothing at the end. The release,
  the identity, the changes and the profile are the right ones; `/etc/monad` has the folder's lock; no path is another
  host, person or secret.
- `update-cut`: a power cut of the PC while the server builds, its store flushed first; a shutdown while the version
  starts, then the server goes back; the lock, emptied; a power cut while `switch` writes. Then another release comes out, the
  lock moves, and comes back by the tag; `test` with no `--update` stays.
- `next.nix` puts the machine of the test, with the part, in place of the one that the real `lib.machines` makes, whose
  role wants real disks. `cloud-uefi` updates a real one.
- A drop-in of the unit, waiting on a pipe, holds it.
- `update-alone`, the PC lost: `claude_docs/code/installer/steps/lost-pc.md`.

## Learned from the tools

- The PC serves GitHub to itself, from files, with its own certificate.
- A test's machine has no commit of nixpkgs (`nixos-test-base.nix`): `remote.nix` puts it back for `nixpkgs#age`.
- No download: the server builds the paths that differ, their build inputs registered
  (`system.build.tools`). A slice turned on only there builds the world.
- `systemctl show … | grep -q` fails on a true state (`tests.md`): use `--value`.
- A server started while the PC, its DHCP, is off asks again within 64 seconds.

## Open points

- Never tried on real machines, nor without NixOS.
