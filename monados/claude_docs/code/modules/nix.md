<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Nix

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the option |
| `cleanup.nix` | what is deleted, when, and what stays |
| `flakes.nix` | the flake commands, nh, who may use Nix, and no channels |
| `repository.nix` | the owner of the repo, and the assertion that the users slice is on |
| `updates.nix` | where nh takes a new version of the system from |

## How it works

- `modules/nix/`: one option, `monad.nix.enable`, turned on by the
  workstation. It is a slice and not part of `core/`, even if the store of
  every machine grows: a server will have a structure of its own (the user
  decided).
- Once a week `nh clean all` deletes the old versions and empties the store.
  It keeps the versions of the last 14 days, always the last ones the menu of
  GRUB shows, and the selected one. It also drops the `result` and direnv
  links older than 14 days.
- The number of versions is read from `boot.loader.grub.configurationLimit`,
  so the menu never lists a version that was deleted. With another boot loader
  that option still says 100, so an assertion asks for GRUB. It does not ask for
  the boot slice, which could change its boot loader without a word.
- `nix.gc` alone deletes by age only: in a VM, with five versions and the
  newest 20 days old, it left one. nh left three.
- nh over angrr, whose options have types: angrr never deletes the first
  version of a machine. It finds the versions through the roots in
  `/nix/var/nix/gcroots/auto`, and `nixos-install` writes that root as
  `/mnt/nix/var/nix/profiles/system-1-link`, which is gone after the reboot.
  Seen in a VM; the cause is its issue 64. A whole system would stay on the
  disk, about 2.6 GiB before compression.
- Nothing reads the string given to nh before the timer fires. A test covers
  the number in it; the whole string was run in a VM.
- A collection missed with the machine off runs at the next boot:
  `/var/lib/systemd`, which the persistence slice keeps, has its date.
- `buildLogRetention`: the collection never deletes the logs of the builds.
- Flakes are on for the commands typed by hand; the scripts and
  `nixos-rebuild` turn them on themselves. Channels are off: they are not
  pinned (principle 5).
- The registry of NixOS stays on, unlike on the ISO: `nix run nixpkgs#…` then
  uses the nixpkgs of the system. It costs its sources, 209 MiB.
- nh is a command too, and not only the weekly cleanup: `nh os switch` shows
  what changes between two versions, and with `--ask` waits for a yes. It adds
  nothing to the disk, because the cleanup brings it. Tried in a VM as a user
  in `wheel`, through sudo-rs: the new version, its profile and the menu of
  GRUB were written.
- `flake-registry = ""` turns off the list of names Nix downloads. They lead
  to versions nobody pinned, and without a network, on a machine that never
  fetched the list, even `nixpkgs#…` failed (seen in a VM). Any other flake is
  written in full: `github:nix-community/home-manager`.
- `allowed-users = [ "@wheel" ]`: by default every user and service may talk
  to the Nix daemon. Root always may.
- Nix calls Git to write a `flake.lock` in a repo. It is not here but in the
  home slice (see `claude_docs/code/modules/home.md`).
- The repo is in `/persist/monad` (the user decided), so the home stays clean.
  `monad.nix.repository` is read-only, as `monad.persistence.root`: this slice
  owns the path, and the disk layout mounts `@monad` there. It is a subvolume of
  its own because `@persist` is `noexec`, and the scripts of the repo run from it.
- It belongs to the person, with mode `0700`: `systemd-tmpfiles` sets both at
  every boot, because disko creates the subvolume as `root`. It does not touch
  the files inside: the installer gives them to the person.
- `programs.nh.flake` is the branch `stable` on GitHub, and not that folder (the user
  decided): the folder may be on a branch half done, and `nh os switch` would install
  it. So the tested version needs no argument, and the other one must be named:
  `nh os test /persist/monad/monados` tries it until the next reboot.
  - The machine then knows its commit (`nixos-version --json`).
  - Nix remembers for an hour where the branch was (`tarball-ttl`): `--refresh` asks
    again.
  - A new machine is in `stable` from the first release that has its two files. Until
    then `nh os switch` fails, and changes nothing.
- Verified in a VM, on a host installed from the ISO, with the repo copied by
  hand: the owner and the mode after the boot, a script of the repo run from
  there, and `nh os switch` as the person after a change of `host.nix`, from the
  build to the menu of GRUB. nh then took the folder; from GitHub it was only seen to
  evaluate vader, from `main`.

## Open points

- Not tested: an installed machine, with the real menu of GRUB.
