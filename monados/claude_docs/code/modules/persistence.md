<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Persistence

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `state.nix` | what always survives, the bind mounts of impermanence, the refusal of the paths that cannot be bound and of a root that is not mounted |
| `etc.nix` | the read-only `/etc`, the assertions on what it needs, and the machine id |
| `home.nix` | the workaround for the owners of the directories of a home, and the assertion that nothing goes through `home.persistence` |
| `crashes.nix` | the memory of a crashed program, which is not kept |

## How it works

- `modules/persistence/` is the only user of impermanence (pinned in
  `flake.lock`), through `environment.persistence.${root}` with
  `hideMounts`. Other slices say what survives a reboot through its
  options: `directories` and `files` (absolute paths) and
  `users.<name>.directories` (relative to the home; `lib.path.subpath.isValid`
  rejects `..`, which `pathWith { absolute = false; }` alone accepts).
- `monad.persistence.root` is `/persist`, read-only: the slice that uses
  the path owns it, and the disk layout mounts there, as
  `boot.loader.efi.efiSysMountPoint` is declared by the boot loader that
  uses the ESP. The slice marks it `neededForBoot`, so it never reads the
  disks slice.
- When nothing is mounted there, the error names the slice and the path. It is
  a `throw` in `fsType` and not an assertion: NixOS reads the type of every
  file system before the assertions, and stopped on an option that names
  nothing of ours. `mkOptionDefault` is the lowest priority, so any layout
  replaces it; nixpkgs does the same in `transmission.nix`.
- With the slice on, `/etc` is read-only (`system.etc.overlay.mutable =
  false`), and userborn keeps `passwd`, `group` and `shadow` in
  `/var/lib/nixos` (`services.userborn.passwordFilesLocation`). Always
  persisted: `/var/lib/nixos`, `/var/lib/systemd`, `/var/log` and
  `/etc/machine-id`.
- `Coredump.Storage = "none"`: by default systemd keeps the memory of every
  crashed program, with the passwords in it, in `/var/lib/systemd/coredump`,
  which survives a reboot. The journal still gets the stack trace (seen in a
  VM). systemd writes the memory to the disk for the moment it takes to read
  the trace (`coredump.conf(5)`). To debug one with `gdb`, set `external` and
  make it crash again.
- `/etc/machine-id` is bound by a systemd mount in the initrd, over the
  empty placeholder of nixpkgs (`etc-activation.nix`), and not by
  impermanence: its `mount-file.bash` runs `touch` on the target first,
  which fails on a read-only `/etc`, and the id changed at every boot. The
  release notes of NixOS 26.11 give this method. Verified in a VM with a
  persistent disk and a reboot: the id stays the same. `vm-test/` checks it.
- `directories` and `files` refuse a path in `/etc`, in `/nix` or under
  `monad.persistence.root`. A mount point cannot be created in a read-only
  `/etc`: the unit fails at boot and the switch exits 4 (seen in a VM with
  `/etc/NetworkManager/system-connections` and an SSH host key). A program
  that keeps state in `/etc` is pointed elsewhere by its own option.
- A read-only `/etc` needs `systemd-resolved` instead of resolvconf, a
  fixed `time.timeZone` and `users.mutableUsers = false` (the nixpkgs test
  `nixos/tests/activation/etc-overlay-immutable.nix`). None belongs to this
  slice, so it asserts them instead of setting them: `systemd-resolved`
  comes from the network slice, the time zone from the contract,
  `users.mutableUsers` from the users slice.
- A bind mount keeps the flags of its source mount (`clone_mnt` in the
  kernel), so a directory bound from `@persist` is `noexec`, `nosuid` and
  `nodev`. The directories of a home come from `@home`, which is not
  `noexec`.
- Workaround, by principle 8: impermanence creates a missing persistent
  directory at activation, in the initrd, and gives it its owner with
  `chown` by name. userborn creates the accounts later, in stage 2, so on
  the first boot `chown` fails ("invalid user", even for `root:root`) and
  every directory of a home stays `root:root` for good: the user cannot
  write to `~/Dev`. The fix upstream is open and unmerged
  (nix-community/impermanence#223, #333, #334). The slice adds a
  `systemd-tmpfiles` `d` line for each persisted directory of a home and
  for each of its parents (`persistence-users`), with the owner and no
  mode, so a mode set by the user is kept. `systemd-tmpfiles-setup` runs
  after `userborn.service` and `local-fs.target`.
  - The lines cover both sides, the home and `/persist/home/<user>`. At every
    switch impermanence copies the owner of the second to the first
    (`create-directories.bash`), and `systemd-tmpfiles-resetup` runs again only
    when its rules change. With the first side alone, the second switch without
    a reboot gave the home to `root`, and the user was locked out of it until
    the next boot.
  - Verified in a VM with a persistent disk: ten switches and a reboot, and the
    home stays of the user. `vm-test/` checks the first boot, a reboot and two
    switches: the first one hides the fault, because its tmpfiles run again.

  It goes when impermanence merges the fix, by the steps of the
  note at the top of the root `README.md`: it is alone in `home.nix`, so
  the file goes with it, and so does the assertion below.
- An assertion refuses `home.persistence`, which impermanence adds to
  home-manager by itself: the lines above come from
  `monad.persistence.users` only. In a VM, with `.config/zen` in
  `home.persistence`, `.config` stayed of `root` and home-manager failed
  without writing a file. It is here and not in the home slice, because this
  slice is the only user of impermanence.

## Open points

- With `/etc` read-only, `systemd-tmpfiles` logs at every boot that it
  cannot create `/etc/credstore` and `/etc/credstore.encrypted` (seen in
  the VM; the unit does not fail).
- A directory removed from the list keeps its data on `@home`, out of
  sight: nothing deletes it.
