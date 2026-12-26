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
| `home.nix` | the workaround for the owners of a home, and the refusal of `home.persistence` |
| `crashes.nix` | the memory of a crashed program, which is not kept |
| `tests.nix` | the unit tests of each refusal, the assertions of `/etc`, crashes, the owners of both sides of a home |
| `vm-test/` | the owners of the home across the first boot, a reboot and two switches; a file and the machine id kept |

## How it works

- `modules/persistence/` is the only user of impermanence, through
  `environment.persistence.${root}` with `hideMounts`: the other slices say what survives
  through its options, so impermanence never runs with this slice off.
- The options: `directories` and `files`, absolute paths, and `users.<name>.directories`,
  relative to the home, with no `..`.
- `monad.persistence.root` is `/persist`, read-only, marked `neededForBoot` here: the
  disks slice only mounts there.
- When nothing is mounted there, a `throw` in `fsType`, not an assertion, names the slice
  and the path: NixOS reads the file system types first. `mkOptionDefault` lets any
  layout replace it.
- With the slice on, `/etc` is read-only (`system.etc.overlay.mutable = false`), and
  userborn, which the perlless profile of `core/` turns on, keeps `passwd`, `group` and
  `shadow` in `/var/lib/nixos`.
- Always kept: `/var/lib/nixos`, `/var/lib/systemd`, `/var/log` and `/etc/machine-id`. A
  slice adds its own: on a server `/var/lib/btrfs` and `/var/lib/monad-disks`, the results of
  monthly scrubs and checks, and `/var/lib/monad-boot`. Their timers' stamps are in
  `/var/lib/systemd`, so one missed while the machine was off starts at the next boot.
- `Coredump.Storage = "none"`: the memory of a crashed program holds passwords, and by
  default survives a reboot. The journal still gets the stack trace (trial); to debug
  with `gdb`, set `external` and crash it again.
- `/etc/machine-id` is bound by a systemd mount in the initrd, from a file under the root
  that is `uninitialized` until `systemd-machine-id-commit.service` ends: a reboot before
  it changes the id (trial).
- impermanence cannot bind it: its `touch` fails on a read-only `/etc`: the id changed at
  every boot.
- `directories` and `files` refuse a path in `/etc`, in `/nix` or under the root: in a
  read-only `/etc` the mount unit fails at boot and the switch exits 4 (trial); `/nix`
  and the root already survive.
- A program that keeps state in `/etc` is pointed elsewhere by its own option.
- A read-only `/etc` needs `systemd-resolved`, a fixed `time.timeZone` and
  `users.mutableUsers = false` (pinned source, `etc-overlay-immutable.nix`). The slice
  asserts them: they belong to the network slice, the contract and the users slice.
- A bind mount keeps the flags of its source, so a directory bound from `@persist`
  is `noexec`, `nosuid` and `nodev`; the directories of a home come from `@home`, which
  is not `noexec`.
- A bind needs no folder made before it, also with impermanence#334: systemd creates the
  missing source and its parents at 0755 before it mounts (pinned source,
  `src/core/mount.c`; not seen in a boot at 262.2).
- Workaround, by principle 8: impermanence gives a new persistent directory its owner
  with `chown` by name, in the initrd; userborn creates the accounts later, so on the
  first boot every directory of a home stays `root:root` for good.
- The fixes upstream are open pull requests (nix-community/impermanence#223, #333, #334):
  pinning one would bring unreviewed code.
- So the slice adds a `systemd-tmpfiles` `d` line (`persistence-users`) for each
  persisted directory of a home and its parents, with the owner and no mode, so a mode of
  the user is kept; it runs after `userborn.service`.
- The lines cover both sides, the home and `/persist/home/<user>`: at every switch
  impermanence copies the owner of the second to the first, and with the first alone the
  second switch gave the home to `root` until the next boot.
- The VM test needs two switches: the first hides the fault, because its tmpfiles run
  again.
- The workaround goes when impermanence merges the fix, by the note at the top of
  `../README.md`: `home.nix` goes with it, and so does the assertion below.
- An assertion refuses `home.persistence`, which impermanence adds to home-manager by
  itself: with it `.config` stayed of `root` and home-manager failed (trial).

## Rejected

| Option | Why not |
| --- | --- |
| The path of `/persist` and its `neededForBoot` in the disks slice | the persistence slice uses the path, so it owns it; the layout only mounts there |
| `system.nixos-init.enable` | it runs no activation script, and impermanence makes its directories in one; to look at again when it does not |

## Open points

- `README.md` wants the journal in memory only ("Volatile Logs"), and no slice sets it:
  `/var/log` is kept on the disk, on the workstation too. A work of its own.
- With `/etc` read-only, `systemd-tmpfiles` logs at every boot that it cannot create
  `/etc/credstore` and `/etc/credstore.encrypted` (trial; the unit does not fail).
- A directory removed from the list keeps its data on `@home`, out of sight: nothing
  deletes it.
