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
- That option refuses every package that needs Perl at runtime, as git, Firefox and GNOME.
  Lists concatenate, so only a priority can empty it: `lib.mkForce [ ]` (principle 6).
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
- NixOS does not check that a well formed time zone exists (`Europe/Zurigo` does not): a
  derivation of `system.checks` does, as only a build sees `tzdata`, so first in `test:host`.

## The virtual machine

- `vm.nix` is the whole machine on virtual disks, with its partitions, its encryption,
  GRUB, Plymouth and the login, so `task run` tries the host itself (the user decided).
- Rejected: `vmWithDisko` of disko, which starts the kernel directly, without GRUB, and
  reads the programs of the PC; and a host made only for the VM, a copy to keep in line.
- It belongs to no role: it reads `disko.devices` and `users.users`.
- `diskoImagesScript` of disko installs the host, and QEMU starts it. What differs from
  the machine: disks of 1 TB in qcow2, the drivers of QEMU (`profiles/qemu-guest.nix`),
  and the password `disko` for the disks and every account with a `hashedPasswordFile`.
- The hash has a fixed salt, so the script is the same at every build (principle 5); it
  protects nothing.
- The disks live in `${XDG_CACHE_HOME:-$HOME/.cache}/monados/vm/<host>`, with the
  install log, and are installed again only when the script of disko changes. A lock
  (`flock`) makes a second start wait for the install of the first.
- QEMU runs with `-snapshot`: what the VM writes survives its reboot, not its stop, so every
  start is a first boot.
- For the image, disko makes each `device` `/dev/vda`, `/dev/vdb`…, by order of name
  (`lib/tests.nix`), but the text of a hook keeps its `by-id` name. So a udev rule of the VM
  alone gives each disk and partition its name in the host, read there: disko replaces those
  of the guest too (trial).
- The install runs as the user, not as a Nix build (`diskoImages`): the builders may lack
  `/dev/kvm`, and each change would leave its disks in the store.
- Three workarounds (principle 8) rest on internals of disko: that rule, held by the unit
  tests, and two that an update stops with an error.
- `testMode`, marked internal, gives LUKS the password `disko` without asking; the supported
  way, another key in its settings (`imageBuilder.extraConfig`), is not the layout of the machine.
- `efivars.fd`, of disko's build, stays with the disks: the boot slice writes its entry there.
- With the boot slice on, it makes throwaway keys of the boot once, in `keys/` beside the
  disks, which disko copies to `monad.boot.keys`: the VM signs its boot as a machine does.

## Open points

- Without KVM, `task run` falls back to emulation (`accel=kvm:tcg`), slowly and in
  silence (principle 11): `scripts/run` does not check `/dev/kvm`.
- The VM of a server lacks its stick (`by-partuuid`) and, in the initrd, the names of its
  disks: no format, no start (read, not tried).
