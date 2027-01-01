<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Persistence

- Budget: 900 words (the user decided, 2026-12-19)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `state.nix` | what always survives, the bind mounts, the refused paths, the root where nothing is mounted |
| `etc.nix` | the read-only `/etc`, the assertions on what it needs, and the machine id |
| `folders.nix` | the workaround for the folders of the system |
| `home.nix` | the folders of a home: owners, binds, what is refused |
| `crashes.nix` | the memory of a crashed program, which is not kept |
| `tests.nix` | the unit tests of each refusal, the assertions of `/etc`, crashes, the owners of a home |
| `vm-test/` | the folders and the machine id across the first boot, a reboot and the switches; `nixos-enter` as an installation runs it |

## How it works

- `modules/persistence/` is the only user of impermanence: the other slices say what
  survives through its options, so impermanence never runs with this slice off.
- `monad.persistence.root` is `/persist`, read-only, marked `neededForBoot` here: the
  disks slice only mounts there.
- When nothing is mounted there, a `throw` in `fsType`, not an assertion, says so: NixOS
  reads the file system types first.
- With the slice on, `/etc` is read-only, and userborn, which `core/` turns on, keeps
  `passwd`, `group` and `shadow` in `/var/lib/nixos`.
- Always kept: `/var/lib/nixos`, `/var/lib/systemd`, `/var/log`, `/etc/machine-id`. A
  slice adds its own. The stamps of the timers are in `/var/lib/systemd`, so one missed
  while off starts at the next boot.
- `Coredump.Storage = "none"`: the memory of a crashed program holds passwords, and by
  default survives a reboot. The journal gets the stack trace (trial); `gdb` needs
  `external` and another crash.
- `/etc/machine-id` is bound by a mount in the initrd, from a file that is `uninitialized`
  until `systemd-machine-id-commit.service` ends: a reboot before it changes the id
  (trial).
- impermanence cannot bind it: its `touch` fails on a read-only `/etc`.
- `directories` and `files` refuse a path in `/etc`, where the mount unit fails (trial), in
  `/nix` or under the root, which already survive.
- A read-only `/etc` needs `systemd-resolved`, a fixed `time.timeZone` and
  `users.mutableUsers = false` (pinned source, `etc-overlay-immutable.nix`). The slice
  asserts them: others own them.
- A bind mount keeps the flags of its source, so a directory bound from `@persist`
  is `noexec`, `nosuid` and `nodev`; the directories of a home come from `@home`, which
  is not `noexec`.
- A workaround, by principle 8: impermanence names the owner of a new directory in `chown`, in
  an activation script; `userborn.service` creates the accounts later. In the chroot of an
  installation and in the initrd of a first boot each `chown` failed, `root:root` too. So
  `folders.nix` makes the missing folders of the system first, as `root`, at the same modes. It
  leaves one that exists as it is, and with no `/persist` it fails.
- `nixos-enter` ignores a failed activation: the installation says "Done" under the error
  (decided by `manager-sessioni-claude`, which the user delegated), since the first boot
  runs the step again; to reopen if one does not start. `follow` of
  `installer/vm-test/steps.py` fails on it.
- It goes by the note atop `../README.md`, when impermanence merges #333 and #334: the
  evaluation then stops (trial).

## The folders of a home

- `home.nix` makes them, not impermanence (ADR 0258).
- Under `/persist`, the home and each folder above a kept one are root's, at `0700`: the person
  owns the kept folder, and cannot move it.
- `systemd-tmpfiles` sets owners and modes (`persistence-users`), after userborn, at each start
  and at a switch that changes its lines. Without a mode, the person's is kept; one of
  `private` takes `0700` (ADR 0185).
- `bind-kept-folders.service` binds them after those lines and before any login: it enters the
  folder once, checks where it and its kept one are, and binds on it with `--no-canonicalize`.
  One out of place fails the service, which names it, and its switch; a restart mends a home.
- A switch runs it again when its unit changed, by the list or nixpkgs, or failed. Until then a
  folder taken from the list stays bound, and nothing says that one the person moved took its
  bind along.
- Refused: a kept folder inside another; a path of `directories` or `files` that is, holds or is
  in a home; `home.persistence`, which impermanence adds to home-manager, and which failed (trial).

## Rejected

| Option | Why not |
| --- | --- |
| The path of `/persist` in the disks slice | this slice uses it, so it owns it |
| `system.nixos-init.enable` | it runs no activation script, where impermanence makes its directories |
| No such script in the chroot | the same errors at the first boot |
| The accounts made before that script | a copy of `shadow` on the root of the installation |
| `0:0` in place of `root:root` | parents take it only from an internal option |
| Mount units for a home, or links | ADR 0258 |

## Open points

- Each boot logs what a read-only `/etc` refuses; no unit fails (seen): `credstore`
  and `credstore.encrypted` of `systemd-tmpfiles`, `nixos` of nixpkgs' `prepare-root`.
- A directory removed from the list keeps its data on `@home`, out of sight.
