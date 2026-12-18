<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Nix

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch, and the read-only place of the repo |
| `cleanup.nix` | what is deleted, when, and what stays; the assertion that GRUB is the boot loader |
| `flakes.nix` | the flake commands, nh, who may use Nix, and no channels |
| `repository.nix` | the owner of the repo, and the assertion that the users slice is on |
| `updates.nix` | where nh takes a new version of the system from |
| `tests.nix` | the unit tests: the versions kept, GRUB needed, the owner of the repo, the users slice needed |

## How it works

- `modules/nix/`: `monad.nix.enable`, turned on by the workstation. A slice and not part
  of `core/`, even if the store of every machine grows (the user decided; the rule is in
  `claude_docs/code/modules.md`).
- Once a week (the default `dates` of `programs.nh.clean`) `nh clean all` deletes the old
  versions and empties the store. It keeps the versions of the last 14 days, always the
  last ones the menu of GRUB shows, and the selected one; it also drops the `result` and
  direnv links older than 14 days (`nh clean all --help` of nh 4.5.2, the pinned one).
- The number of versions is read from `boot.loader.grub.configurationLimit`, so the menu
  never lists a version that was deleted. With another boot loader that option still says
  100, so an assertion asks for GRUB. It does not ask for the boot slice, which could
  change its boot loader without a word.
- `nix.gc` alone deletes by age only: in a VM, with five versions and the newest 20 days
  old, it left one; nh left three. A test covers the number given to nh; the whole string
  was run in a VM, since nothing reads it before the timer fires.
- A collection missed with the machine off runs at the next boot: the timer is
  `Persistent`, and `/var/lib/systemd`, which the persistence slice keeps, has its date.
- `buildLogRetention = "14d"`: the collection never deletes the logs of the builds, so
  `systemd-tmpfiles-clean` deletes those older than 14 days, every day (`nix-daemon.nix`).
- Flakes are on for the commands typed by hand; the scripts and `nixos-rebuild` turn them
  on themselves. Channels are off: they are not pinned (principle 5).
- `flake-registry = ""` turns off the list of names Nix downloads: they lead to versions
  nobody pinned, and without a network, on a machine that never fetched the list, even
  `nixpkgs#…` failed (seen in a VM). Any other flake is written in full:
  `github:nix-community/home-manager`.
- The registry of NixOS stays on, unlike on the ISO: `nix run nixpkgs#…` then uses the
  nixpkgs of the system. It costs its sources, 209 MiB (measured).
- `allowed-users = [ "@wheel" ]`: by default every user and service may talk to the Nix
  daemon. Root always may. Nobody is in `trusted-users`, which is the same as root.
- nh is a command too, not only the weekly cleanup: `nh os switch` shows what changes
  between two versions, and with `--ask` waits for a yes. It adds nothing to the disk,
  because the cleanup brings it. Tried in a VM as a user in `wheel`, through sudo-rs: the
  new version, its profile and the menu of GRUB were written.
- Nix calls Git to write a `flake.lock` in a repo: Git is in the home slice
  (`claude_docs/code/modules/home.md`).
- The repo is in `/persist/monad` (the user decided), so the home stays clean; not in
  `/etc/nixos`, which is read-only. `monad.nix.repository` is read-only, as
  `monad.persistence.root`: this slice owns the path, and the disk layout mounts `@monad`
  there. A subvolume of its own because `@persist` is `noexec`, and the scripts of the
  repo run from it; a unit test holds `noexec` off.
- It belongs to the person, with mode `0700`: `systemd-tmpfiles` sets both at every boot,
  because disko creates the subvolume as `root`. It does not touch the files inside: the
  installer gives them to the person (`claude_docs/code/installer.md`).
- `programs.nh.flake` is the branch `stable` on GitHub, and not that folder (the user
  decided): the folder may be on a branch half done, and `nh os switch` would install
  it. So the tested version needs no argument, and the other one must be named: `nh os
  test /persist/monad/monados` tries it until the next reboot. How `stable` moves is in
  `claude_docs/topics/release.md`.
  - The machine then knows its commit (`nixos-version --json`, from
    `system.configurationRevision` in `flake-modules/hosts.nix`).
  - Nix remembers for an hour where the branch was (`tarball-ttl`): `--refresh` asks
    again.
  - A new machine is in `stable` from the first release that has its two files. Until
    then `nh os switch` fails, and changes nothing.
- Verified in a VM, on a host installed from the ISO, with the repo copied by hand: the
  owner and the mode after the boot, a script of the repo run from there, and `nh os
  switch` as the person after a change of `host.nix`, from the build to the menu of GRUB.
  nh then took the folder; from GitHub it was only seen to evaluate vader, from `main`.

## Rejected

| Option | Why not |
| --- | --- |
| angrr to choose what stays | it never deletes the version `nixos-install` made: it finds the versions through `/nix/var/nix/gcroots/auto`, where that root is `/mnt/…/system-1-link`, gone after the reboot (seen in a VM; its issue 64, open on 2026-12-18). A whole system, about 2.6 GiB, would stay |
| `nix.gc` with `--delete-older-than` | by age only: a machine not rebuilt for two weeks keeps one version |
| `nix-env --delete-generations +3` before `nix.gc` | a command of ours in a unit of nixpkgs, and after a rollback it keeps every newer version |
| `nix.optimise`, `auto-optimise-store` | equal files were 7% of the store of a development PC; worth it when the disk is nearly full, and the second can slow every build |
| `min-free`, `max-free` | they collect during a build when the disk is almost full: for build servers and small disks |
| `keep-outputs` | it keeps the build tools too; for working offline |
| `harmonia-gc` | faster, but it does not choose which versions stay; for a very large store |
| `beesd` | it deduplicates btrfs all the time, with 1 GiB of memory by default |
| `nh os switch` from the folder of the repo | it installs whatever branch is checked out there (the user decided) |
| The machines on `main` | Renovate changes it twice a day, and nothing was installed from it yet (the user decided) |
| Following the last tag | its name changes at every release, so it needs a script (the user decided) |
| Packages one month late, as in Omarchy | fixes are late too; the tests do that work (the user decided) |
| The stable channel of NixOS | older programs; for a server (the user decided) |
| `system.autoUpgrade` | updates go through Renovate and a pull request; for a server nobody looks after (the user decided) |
| The repo in the home | the user wants the home clean (the user decided) |

## Open points

- Not tested: an installed machine, with the real menu of GRUB.
