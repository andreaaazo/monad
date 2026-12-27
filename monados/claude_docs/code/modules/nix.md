<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Nix

- Budget: 1100 words (the user decided, 2026-12-19)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch, the repo on GitHub, and the read-only place of its copy |
| `cleanup.nix` | what is deleted, when, and what stays; the assertion that GRUB is the boot loader |
| `flakes.nix` | the flake commands, nh, who may use Nix, and no channels |
| `repository.nix` | the owner of the repo, while the users slice is on |
| `tools.nix` | the commands a server leaves out |
| `updates.nix` | where nh takes a new version of the system from |
| `tests.nix` | the unit tests |

## How it works

- `monad.nix.enable`, turned on by the workstation. A slice and not part of `core/`,
  even if the store of every machine grows (the user decided; the rule is in
  `claude_docs/code/modules.md`).
- Once a week `nh clean all` empties the store: it keeps the versions of the last 14
  days, those the menu of GRUB shows and the selected one, and drops the `result` and
  direnv links older than 14 days.
- The number of versions is `monad.boot.versions`, 3, or 2 on a server, so the menu never
  lists a deleted one; what a disk of a server holds beside those is a root of the store.
  An assertion refuses another boot loader, whose versions it cannot know (null).
- A test covers the number given to nh; the whole string ran in a VM, since nothing reads
  it before the timer fires (trial).
- A collection missed with the machine off runs at the next boot: the timer is
  `Persistent`, and `/var/lib/systemd`, which the persistence slice keeps, has its date.
- `buildLogRetention = "14d"`: the collection never deletes the logs of the builds, so
  `systemd-tmpfiles-clean` deletes those older than 14 days.
- Flakes are on for the commands typed by hand; the scripts and `nixos-rebuild` turn them
  on themselves. Channels are off: they are not pinned (principle 5).
- `flake-registry = ""` turns off the list of names Nix downloads: they lead to versions
  nobody pinned, and without a network even `nixpkgs#…` failed (trial). Any other flake
  is written in full: `github:nix-community/home-manager`.
- The registry of NixOS stays on, unlike on the ISO: `nix run nixpkgs#…` uses the nixpkgs
  of the system, for 209 MiB of sources (measured).
- `allowed-users = [ "@wheel" ]`: by default every user and service may talk to the Nix
  daemon. Nobody is in `trusted-users`, which is the same as root.
- `tools = false`, on servers: no `nixos-rebuild`, `nixos-option`, `nixos-build-vms`,
  Python, `man`. nh calls none (its source). `dix` instead, by `boot/remote.md`.
- `nh os switch` shows what changes between two versions, and with
  `--ask` waits for a yes; it works as a user in `wheel`, through sudo-rs (trial).
- Nix calls Git to write a `flake.lock` in a repo: Git is in the home slice
  (`claude_docs/code/modules/home.md`).
- The repo is in `/persist/monad` (the user decided), not in `/etc/nixos`, which is
  read-only. `monad.nix.repository` is read-only: this slice owns the path, and the disk
  layout mounts `@monad` there.
- A subvolume of its own because `@persist` is `noexec`, and the scripts of the repo run
  from it; a unit test holds `noexec` off.
- It belongs to the person, with mode `0700`: `systemd-tmpfiles` sets both at every boot,
  because disko creates the subvolume as `root`, whose it stays without the users slice:
  the cleanup and the updates do not read it. The installer gives the files inside to the
  person (`claude_docs/code/installer.md`).
- `programs.nh.flake` is the branch `stable` of `monad.nix.origin`, which each host states
  (ADR 0069), and not that folder (the user decided). Its type refuses a dot: a pasted
  `alice/monad.git` fails here, not at the first update. The other version must be named: `nh os test /persist/monad/monados` tries
  it until the next reboot.
- How `stable` moves is in `claude_docs/topics/release.md`. A new machine is in it from
  the first release that has its two files; until then `nh os switch` fails, and changes
  nothing.
- The machine knows its commit: `nixos-version --json`, from
  `system.configurationRevision` in `flake-modules/hosts.nix`.
- Nix remembers for an hour where the branch was (`tarball-ttl`): `--refresh` asks
  again.
- In a VM nh took the folder; from the address of GitHub, `boot/remote.md` (trial).

## Rejected

| Option | Why not |
| --- | --- |
| angrr to choose what stays | it never deletes the version `nixos-install` made, about 2.6 GiB: its root points at `/mnt/…`, gone after the reboot (trial; its issue 64) |
| `nix.gc` with `--delete-older-than` | by age only: a machine not rebuilt for two weeks keeps one version |
| `nix-env --delete-generations +3` before `nix.gc` | a command of ours in a unit of nixpkgs, and after a rollback it keeps every newer version |
| `nix.optimise`, `auto-optimise-store` | equal files were 7% of a store; worth it with a disk nearly full, and the second can slow every build |
| `min-free`, `max-free` | they collect during a build when the disk is almost full: for build servers and small disks |
| `keep-outputs` | it keeps build tools too; for offline work |
| `harmonia-gc` | faster, but it does not choose which versions stay; for a very large store |
| `beesd` | it deduplicates btrfs all the time, with 1 GiB of memory by default |
| `nh os switch` from the folder of the repo | it installs whatever branch is checked out there (the user decided) |
| The machines on `main` | Renovate changes it twice a day, and nothing was installed from it yet (the user decided) |
| Following the last tag | its name changes each time: it needs a script (the user decided) |
| Packages one month late, as in Omarchy | fixes are late too; the tests do that work (the user decided) |
| The stable channel of NixOS | older programs; for a server (the user decided) |
| `system.autoUpgrade` | updates go through Renovate and a pull request; for a server nobody looks after (the user decided) |
| The repo in the home | the user wants the home clean (the user decided) |

## Open points

- Not tested: an installed machine, with the real menu of GRUB.
- The installer still needs the person: without the users slice its plan stops, before the
  erase, on a missing attribute (`installation/nix/plan.nix`).
