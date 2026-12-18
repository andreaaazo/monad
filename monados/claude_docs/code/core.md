<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# core

What every machine needs, whatever its role: always on, behind no option.

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the list of the files below, by hand |
| `profiles.nix` | the `minimal` and `perlless` profiles of nixpkgs |
| `hardware.nix` | the report of the host, `hardware.facter.reportPath` |
| `identity.nix` | the name, `stateVersion` and time zone of the host, from the contract |
| `vm.nix` | `system.build.vm`, the machine of `task run` and `task test:host` |
| `tests.nix` | its unit tests |
| `vm-test/` | `test:host`: `machines.nix` and `steps.py` (`claude_docs/code/tests.md`) |

## The profiles

- `minimal` turns every documentation off, man pages included, and the defaults that a
  slice turns on again when it needs them (all with `mkDefault`, read on the pinned
  nixpkgs on 2026-12-18).
- `perlless` keeps Perl out of the system. It also turns GRUB off, the default boot loader
  of NixOS (`modules/boot/` turns its own on), turns userborn and the overlay of `/etc`
  on, and sets `system.forbiddenDependenciesRegexes = [ "perl" ]`, which refuses every
  package that needs Perl at runtime, git, Firefox and GNOME among them.
- That option is a list, and lists concatenate, so only a priority can empty it:
  `lib.mkForce [ ]` is there for this, and is the point (principle 6).
- `services.userborn.importLegacyState = false` drops the service and the package that
  import the accounts of the old Perl script, which no machine of monados ever ran.
- No hardening beyond what NixOS does: no list of kernel settings from guides, no
  `protectKernelImage`, no `lockKernelModules`, no AppArmor, no USBGuard. Read in a VM
  on 2026-12-13, the kernel of NixOS already restricts `dmesg`, kernel pointers, BPF,
  `ptrace` and `userfaultfd`; nixpkgs removed its `hardened` profile and kernel in 26.05
  (lines 214 and 244 of `rl-2605.section.md` of the pinned nixpkgs).
  `protectKernelImage` adds `nohibernate` (`nixos/modules/security/misc.nix`);
  `lockKernelModules` leaves a device plugged in after the boot without a driver, and is
  for servers; AppArmor weighed 52 MiB on 2026-12-13, and four services of nixpkgs bring
  a policy; USBGuard can refuse the keyboard, and is for machines that strangers can
  reach.

## The identity

- `hardware.nix` points NixOS at `monad.host.facter`: it replaces
  `hardware-configuration.nix`, and NixOS reads the report itself
  (`claude_docs/code/hosts.md`).
- `identity.nix` maps the contract to `networking.hostName`, `system.stateVersion` and
  `time.timeZone`.
- A time zone that is well formed but does not exist (`Europe/Zurigo`) is caught by a
  derivation of `system.checks`, so when the toplevel is built: NixOS does not check it,
  and `/etc/localtime` would point at nothing. Only a build can see the files of
  `tzdata`: reading them at evaluation would build during the evaluation. `flake:check`
  builds nothing, so `test:host` is the first task that catches it.

## The virtual machine

- `vm.nix` is the whole machine on virtual disks, with its partitions, its encryption,
  GRUB, Plymouth and the login, so `task run` tries the host itself (the user decided).
  Rejected: `vmWithDisko` of disko, which starts the kernel directly, without GRUB, and
  reads the programs of the PC; and a host made only for the VM, a copy to keep in line.
- It belongs to no role: it reads the disks from `disko.devices` and the accounts from
  `users.users`, so it works for every host that has a layout.
- `diskoImagesScript` of disko installs the host, with its own format script, and QEMU
  starts it. What differs from the machine: disks of 1 TB in qcow2, which take only the
  space they use; the drivers of QEMU (`profiles/qemu-guest.nix`); and the password of
  the disks and of every account with a `hashedPasswordFile`, `disko` for both. The hash
  has a fixed salt, so the script is the same at every build (principle 5); it protects
  nothing.
- The disks live in `${XDG_CACHE_HOME:-$HOME/.cache}/monados/vm/<host>`, and are
  installed again only when the script of disko changes, so when anything in the host
  does; the log of the install is there too. A lock (`flock`) makes a second start wait
  for the install of the first: without it, one of the two failed (tried on 2026-12-13).
- QEMU runs with `-snapshot`: what the VM writes survives a reboot inside it, and is lost
  when it stops, so every start is a first boot.
- The install runs as the user, not as a Nix build (`diskoImages`): the builders of Nix
  may lack the access to `/dev/kvm`, as on the PC monados is developed on, where it then
  took almost 8 minutes (seen on 2026-12-14); and each change would leave its disks in
  the store.
- Two workarounds (principle 8) rest on internals of disko; an update that changes them
  stops the command with an error:
  - `testMode`, an option marked internal, gives LUKS the password `disko` without asking.
    The supported way is another key in the LUKS settings (`imageBuilder.extraConfig`),
    so not the layout of the machine;
  - `efivars.fd`, a file of the build of disko, is kept with the disks: the entry of GRUB
    is written there. The documented way is `efiInstallAsRemovable`, so not the GRUB of
    the machine.
- `test:host` starts it for every host after each merge, so an update that breaks it is
  seen before a release (`claude_docs/code/tests.md`). The unit tests check that it
  installs every disk and gives the password to every account.

## Open points

- The VM asks QEMU for `accel=kvm:tcg`: without KVM, `task run` falls back to emulation,
  slowly and without a word (principle 11), and `scripts/run` does not check `/dev/kvm`
  as the scripts of the tests do.
