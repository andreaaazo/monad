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
| `folders.nix`, `home.nix` | the workarounds for the folders and the owners of a home; the refusal of `home.persistence` |
| `crashes.nix` | the memory of a crashed program, which is not kept |
| `tests.nix` | the unit tests of each refusal, the assertions of `/etc`, crashes, the owners of both sides of a home |
| `vm-test/` | the folders and the machine id across the first boot, a reboot and two switches; `nixos-enter` as an installation runs it |

## How it works

- `modules/persistence/` is the only user of impermanence: the other slices say what
  survives through its options, so impermanence never runs with this slice off.
- `monad.persistence.root` is `/persist`, read-only, marked `neededForBoot` here: the
  disks slice only mounts there.
- When nothing is mounted there, a `throw` in `fsType`, not an assertion, says so: NixOS
  reads the file system types first.
- With the slice on, `/etc` is read-only, and userborn, which `core/` turns on, keeps
  `passwd`, `group` and `shadow` in `/var/lib/nixos`.
- Always kept: `/var/lib/nixos`, `/var/lib/systemd`, `/var/log` and `/etc/machine-id`. A
  slice adds its own. The stamps of the timers are in `/var/lib/systemd`, so one missed
  while off starts at the next boot.
- `Coredump.Storage = "none"`: the memory of a crashed program holds passwords, and by
  default survives a reboot. The journal still gets the stack trace (trial); `gdb` needs
  `external` and another crash.
- `/etc/machine-id` is bound by a mount in the initrd, from a file that is `uninitialized`
  until `systemd-machine-id-commit.service` ends: a reboot before it changes the id
  (trial).
- impermanence cannot bind it: its `touch` fails on a read-only `/etc`.
- `directories` and `files` refuse a path in `/etc`, where the mount unit fails at boot and
  the switch exits 4 (trial), in `/nix` or under the root, which already survive.
- A read-only `/etc` needs `systemd-resolved`, a fixed `time.timeZone` and
  `users.mutableUsers = false` (pinned source, `etc-overlay-immutable.nix`). The slice
  asserts them: others own them.
- A bind mount keeps the flags of its source, so a directory bound from `@persist`
  is `noexec`, `nosuid` and `nodev`; the directories of a home come from `@home`, which
  is not `noexec`.
- A bind needs no folder made before it, also with impermanence#334: systemd creates the
  missing source and its parents at 0755 before it mounts (pinned source,
  `src/core/mount.c`; not seen in a boot at 262.2).
- Two workarounds, by principle 8: impermanence gives a new directory its owner with
  `chown` by name, in an activation script; `userborn.service` creates the accounts
  later. In the chroot of an installation and in the initrd of a first boot each `chown`
  failed, `root:root` too, and a home stayed of `root`.
- `folders.nix` makes the missing folders before that script, as `root`, whose they are,
  at the modes impermanence gives; those of a home only until its account exists. It leaves
  a folder that exists as it is, and with no `/persist` it fails.
- `nixos-enter` ignores a failed activation: the installation says "Done" under the error
  (decided by `manager-sessioni-claude`, which the user delegated), since the first boot
  runs the step again; to reopen if one does not start. `follow` of
  `installer/vm-test/steps.py` fails on it.
- The fixes upstream (nix-community/impermanence#223, #333, #334) are open: unreviewed
  code.
- `home.nix` adds a `systemd-tmpfiles` `d` line (`persistence-users`) for each directory
  of a home and its parents, with the owner, after `userborn.service`. Without a mode, the
  user's is kept; one of `private`, as `~/.ssh`, takes `0700` at each boot (ADR 0185).
- They cover both sides, the home and `/persist/home/<user>`: at every switch
  impermanence copies the owner of the second to the first, and with the first alone the
  second switch gave the home to `root`: the VM test needs two.
- Both go when impermanence merges the fix, by the note at the top of `../README.md`, with
  the assertion below: the evaluation then stops (trial).
- An assertion refuses `home.persistence`, which impermanence adds to home-manager:
  home-manager then failed (trial).

## Rejected

| Option | Why not |
| --- | --- |
| The path of `/persist` in the disks slice | this slice uses it, so it owns it |
| `system.nixos-init.enable` | it runs no activation script, where impermanence makes its directories |
| No such script in the chroot | the same errors at the first boot |
| The accounts made before that script | a copy of `shadow` on the root of the installation |
| `0:0` in place of `root:root` | parents take it only from an internal option; a home has a name |

## Open points

- `README.md` wants the journal in memory only ("Volatile Logs"), and no slice sets it:
  `/var/log` is kept on the disk, on the workstation too.
- Each boot logs what a read-only `/etc` refuses; no unit fails (seen): `credstore`
  and `credstore.encrypted` of `systemd-tmpfiles`, `nixos` of nixpkgs' `prepare-root`.
- A directory removed from the list keeps its data on `@home`, out of sight.
