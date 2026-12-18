<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Persistence

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `state.nix` | what always survives, the bind mounts of impermanence, the refusal of the paths that cannot be bound and of a root where nothing is mounted |
| `etc.nix` | the read-only `/etc`, the assertions on what it needs, and the machine id |
| `home.nix` | the workaround for the owners of the directories of a home, and the refusal of `home.persistence` |
| `crashes.nix` | the memory of a crashed program, which is not kept |
| `tests.nix` | the unit tests: each refused path, the root not mounted, `home.persistence`, the three assertions of `/etc`, the owners of both sides of a home |
| `vm-test/` | a machine with a persistent disk: the owners of the home at the first boot, after a reboot and after two switches; a file and the machine id kept across a reboot |

## How it works

- `modules/persistence/` is the only user of impermanence (pinned in `flake.lock`),
  through `environment.persistence.${root}` with `hideMounts`. The other slices say what
  survives a reboot through its options, so impermanence never runs with this slice off:
  `directories` and `files` (absolute paths) and `users.<name>.directories` (relative to
  the home; `lib.path.subpath.isValid` rejects `..`, which `pathWith { absolute = false;
  }` alone accepts).
- `monad.persistence.root` is `/persist`, read-only: the slice that uses the path owns it,
  and the disk layout only mounts there, as `boot.loader.efi.efiSysMountPoint` is declared
  by the boot loader that uses the ESP. The slice marks it `neededForBoot`, so it never
  reads the disks slice.
- When nothing is mounted there, the error names the slice and the path. It is a `throw`
  in `fsType` and not an assertion: NixOS reads the type of every file system before the
  assertions, and stopped on an option that names nothing of ours. `mkOptionDefault` is
  the lowest priority, so any layout replaces it; nixpkgs does the same in
  `transmission.nix`.
- With the slice on, `/etc` is read-only (`system.etc.overlay.mutable = false`), and
  userborn, which the perlless profile of `core/` turns on, keeps `passwd`, `group` and
  `shadow` in `/var/lib/nixos`, the default of `services.userborn.passwordFilesLocation`
  with a read-only `/etc`. Always kept: `/var/lib/nixos`, `/var/lib/systemd`, `/var/log`
  and `/etc/machine-id`.
- `Coredump.Storage = "none"`: by default systemd keeps the memory of every crashed
  program, with the passwords in it, in `/var/lib/systemd/coredump`, which survives a
  reboot. The journal still gets the stack trace (seen in a VM). systemd writes the memory
  to the disk for the moment it takes to read the trace (`coredump.conf(5)`). To debug
  one with `gdb`, set `external` and make it crash again.
- `/etc/machine-id` is bound by a systemd mount in the initrd, from a file under the root
  that starts as `uninitialized`, over the empty placeholder of nixpkgs
  (`etc-activation.nix`), and not by impermanence: its `mount-file.bash` runs `touch` on
  the target first, which fails on a read-only `/etc`, and the id changed at every boot.
  The release notes of NixOS 26.11 (`rl-2611.section.md`) give this method. The VM test
  checks that the id stays the same across a reboot.
- `directories` and `files` refuse a path in `/etc`, in `/nix` or under the root. A mount
  point cannot be created in a read-only `/etc`: the unit fails at boot and the switch
  exits 4 (seen in a VM with `/etc/NetworkManager/system-connections` and an SSH host
  key). A program that keeps state in `/etc` is pointed elsewhere by its own option.
  `/nix` and the root already survive.
- A read-only `/etc` needs `systemd-resolved` instead of resolvconf, a fixed
  `time.timeZone` and `users.mutableUsers = false` (the nixpkgs test
  `nixos/tests/activation/etc-overlay-immutable.nix`). None belongs to this slice, so it
  asserts them instead of setting them: `systemd-resolved` comes from the network slice,
  the time zone from the contract, `users.mutableUsers` from the users slice.
- A bind mount keeps the flags of its source mount (`clone_mnt` in the kernel), so a
  directory bound from `@persist` is `noexec`, `nosuid` and `nodev`, as the description of
  `directories` says. The directories of a home come from `@home`, which is not `noexec`.
- A bind needs no folder made before it: the mount units of impermanence have no `mkdir`,
  but systemd creates the missing source and its parents at 0755 (`DirectoryMode=`)
  before it mounts (`mount_enter_mounting`), once the file system that holds them is
  mounted (`mount_add_mount_dependencies`, both in `src/core/mount.c` of 262.2, the
  systemd of the initrd of `vader`). So a new installation finds `/persist/var/log` and
  `/persist/var/lib/nixos` at its first boot, also with #334, which turns off the
  activation that makes them in the chroot of `nixos-install`. Read on 2026-12-18, and
  reproduced with systemd 259; not seen in a boot at 262.2.
- Workaround, by principle 8: impermanence creates a missing persistent directory at
  activation, in the initrd, and gives it its owner with `chown` by name
  (`create-directories.bash`). userborn creates the accounts later, in stage 2, so on the
  first boot `chown` fails ("invalid user", even for `root:root`) and every directory of a
  home stays `root:root` for good: the user cannot write to `~/Dev`. The fixes upstream
  are open pull requests, unmerged on 2026-12-18 (nix-community/impermanence#223, #333,
  #334); pinning one of them would bring unreviewed code. So the slice adds a
  `systemd-tmpfiles` `d` line for each persisted directory of a home and for each of its
  parents (`persistence-users`), with the owner and no mode, so a mode set by the user is
  kept. `systemd-tmpfiles-setup` runs after `userborn.service` and `local-fs.target`.
  - The lines cover both sides, the home and `/persist/home/<user>`. At every switch
    impermanence copies the owner of the second to the first (`create-directories.bash`),
    and `systemd-tmpfiles-resetup` runs again only when its rules change. With the first
    side alone, the second switch without a reboot gave the home to `root`, and the user
    was locked out of it until the next boot.
  - Verified in a VM with a persistent disk: ten switches and a reboot, and the home
    stayed of the user. The VM test checks the first boot, a reboot and two switches: the
    first switch hides the fault, because its tmpfiles run again.
  - It goes when impermanence merges the fix, by the steps of the note at the top of
    `../README.md`: it is alone in `home.nix`, so the file goes with it, and so does the
    assertion below.
- An assertion refuses `home.persistence`, which impermanence adds to home-manager by
  itself: the lines above come from `monad.persistence.users` only. In a VM, with
  `.config/zen` in `home.persistence`, `.config` stayed of `root` and home-manager failed
  without writing a file. It is here and not in the home slice, because this slice is the
  only user of impermanence.

## Rejected

| Option | Why not |
| --- | --- |
| The path of `/persist` and its `neededForBoot` in the disks slice | the persistence slice uses the path, so it owns it; the layout only mounts there |
| `system.nixos-init.enable` | it runs no activation script, and impermanence makes its directories in one; to look at again when it does not |

## Open points

- With `/etc` read-only, `systemd-tmpfiles` logs at every boot that it cannot create
  `/etc/credstore` and `/etc/credstore.encrypted` (seen in a VM; the unit does not fail).
- A directory removed from the list keeps its data on `@home`, out of sight: nothing
  deletes it.
