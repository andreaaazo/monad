<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# core

What every machine needs, whatever its role: always on, behind no option.

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the list of the files, by hand |
| `profiles.nix` | the `minimal` and `perlless` profiles of nixpkgs |
| `hardware.nix` | the report of the host, `hardware.facter.reportPath` |
| `identity.nix` | the name, `stateVersion` and time zone of the host, from the contract |
| `vm.nix` | `system.build.vm`, the machine of `task run` and `task test:host` |
| `tests.nix` | its unit tests |
| `vm-test/` | `test:host`: `machines.nix` and `steps.py` (`claude_docs/code/tests.md`) |

## The profiles

- `minimal` turns every documentation off, man pages included, and the defaults that a
  slice turns on again when needed, all with `mkDefault` (pinned source).
- `perlless` keeps Perl out of the system: it turns GRUB off (`modules/boot/` turns its
  own on), turns userborn and the overlay of `/etc` on, and sets
  `system.forbiddenDependenciesRegexes = [ "perl" ]`.
- That option refuses every package that needs Perl at runtime, git, Firefox and GNOME
  among them. It is a list, and lists concatenate, so only a priority can empty it:
  `lib.mkForce [ ]` is the point (principle 6).
- `services.userborn.importLegacyState = false` drops the service and the package that
  import the accounts of the old Perl script, which no machine of monados ever ran.
- No hardening beyond what NixOS does. Its kernel already restricts `dmesg`, kernel
  pointers, BPF, `ptrace` and `userfaultfd` (trial), and nixpkgs removed its `hardened`
  profile and kernel in 26.05 (pinned source, `rl-2605.section.md`).
- Left out: `protectKernelImage`, which adds `nohibernate`; `lockKernelModules`, for
  servers, which leaves a device plugged in after the boot without a driver; kernel
  settings from guides.
- Also AppArmor, 52 MiB, with a policy for four services of nixpkgs only, and USBGuard,
  for machines strangers can reach, which can refuse the keyboard.

## The identity

- `hardware.nix` points NixOS at `monad.host.facter`: it replaces
  `hardware-configuration.nix`, and NixOS reads the report itself
  (`claude_docs/code/hosts.md`).
- `identity.nix` maps the contract to `networking.hostName`, `system.stateVersion` and
  `time.timeZone`.
- A time zone that is well formed but does not exist (`Europe/Zurigo`) is caught by a
  derivation of `system.checks`, when the toplevel is built: NixOS does not check it,
  and only a build can see the files of `tzdata`.
- `flake:check` builds nothing, so `test:host` is the first task that catches it.

## The virtual machine

- `vm.nix` is the whole machine on virtual disks, with its partitions, its encryption,
  GRUB, Plymouth and the login, so `task run` tries the host itself (the user decided).
- Rejected: `vmWithDisko` of disko, which starts the kernel directly, without GRUB, and
  reads the programs of the PC; and a host made only for the VM, a copy to keep in line.
- It belongs to no role: it reads the disks from `disko.devices` and the accounts from
  `users.users`, so it works for every host that has a layout.
- `diskoImagesScript` of disko installs the host, and QEMU starts it. What differs from
  the machine: disks of 1 TB in qcow2, the drivers of QEMU (`profiles/qemu-guest.nix`),
  and the password `disko` for the disks and every account with a `hashedPasswordFile`.
- The hash has a fixed salt, so the script is the same at every build (principle 5); it
  protects nothing.
- The disks live in `${XDG_CACHE_HOME:-$HOME/.cache}/monados/vm/<host>`, with the log of
  the install, and are installed again only when the script of disko changes. A lock
  (`flock`) makes a second start wait for the install of the first.
- QEMU runs with `-snapshot`: what the VM writes survives a reboot inside it, and is lost
  when it stops, so every start is a first boot.
- The install runs as the user, not as a Nix build (`diskoImages`): the builders of Nix
  may lack the access to `/dev/kvm`, and each change would leave its disks in the store.
- Two workarounds (principle 8) rest on internals of disko; an update that changes them
  stops the command with an error.
- `testMode`, an option marked internal, gives LUKS the password `disko` without asking;
  the supported way is another key in the LUKS settings (`imageBuilder.extraConfig`), so
  not the layout of the machine.
- `efivars.fd`, a file of the build of disko, is kept with the disks: the entry of GRUB
  is written there; the documented way is `efiInstallAsRemovable`, so not the GRUB of
  the machine.
- `test:host` starts it for every host after each merge, so an update that breaks it is
  seen before a release (`claude_docs/code/tests.md`).

## Open points

- The VM asks QEMU for `accel=kvm:tcg`: without KVM, `task run` falls back to emulation,
  slowly and without a word (principle 11), and `scripts/run` does not check `/dev/kvm`
  as the scripts of the tests do.
