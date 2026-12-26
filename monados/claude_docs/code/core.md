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
| `placeholder.nix` | refuses a placeholder's repository elsewhere (ADR 0117) |
| `vm.nix` | `system.build.vm`, the machine of `task run` and `task test:host` |
| `vm-server.nix` | what that machine changes in a server |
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
- `services.userborn.importLegacyState = false` drops what imports the accounts of the old Perl
  script.
- No hardening beyond NixOS's, whose kernel restricts `dmesg`, kernel pointers, BPF, `ptrace`
  and `userfaultfd` (trial); nixpkgs removed its `hardened` profile.
- Left out: `protectKernelImage`, which adds `nohibernate`; `lockKernelModules`, which leaves a
  device plugged in later without a driver; kernel settings from guides; AppArmor, 52 MiB for
  four services; USBGuard, which can refuse the keyboard.

## The identity

- `hardware.nix` points NixOS at `monad.host.facter`, which it reads itself
  (`claude_docs/code/hosts.md`).
- `identity.nix` maps the contract to `networking.hostName`, `system.stateVersion` and
  `time.timeZone`.
- A time zone that does not exist (`Europe/Zurigo`) is caught by a derivation of
  `system.checks`: only a build sees `tzdata`, so `test:host` is the first task that does.

## The virtual machine

- `vm.nix` is the whole machine on virtual disks, with its partitions, its encryption,
  GRUB, Plymouth and the login: `task run` tries the host itself (the user decided).
- Rejected: `vmWithDisko` of disko, which starts the kernel without GRUB and reads the
  programs of the PC; a host made only for the VM, a copy to keep in line.
- It reads `disko.devices` and `users.users`: it works for every host.
- `diskoImagesScript` of disko installs the host, and QEMU starts it. What differs from
  the machine: disks of 1 TB in qcow2, the drivers of QEMU (`profiles/qemu-guest.nix`),
  and the password `disko` for the disks and every account with a `hashedPasswordFile`.
- The hash has a fixed salt: the same script at every build (principle 5).
- The disks live in `${XDG_CACHE_HOME:-$HOME/.cache}/monados/vm/<host>`, with the install
  log, and are installed again only when the script of disko changes. A lock (`flock`) makes a
  second start wait for the first.
- QEMU runs with `-snapshot`: what the VM writes survives a reboot, not a stop, so every start
  is a first boot.
- The install runs as the user, not as a Nix build (`diskoImages`), which may lack
  `/dev/kvm` and would leave its disks in the store.
- For the image, disko makes each `device` `/dev/vda`, `/dev/vdb`…, by order of name
  (`lib/tests.nix`), but a hook keeps its `by-id` name. So a udev rule of the VM alone gives
  each disk and partition its name, read in the host: disko replaces the guest's (trial).
- Three workarounds (principle 8) rest on internals of disko: that rule, held by the unit
  tests, and two whose change stops the command.
- `testMode`, marked internal, gives LUKS the password `disko` without asking; the supported
  way, another key in its settings, is not the layout of the machine.
- `efivars.fd`, of disko's build, stays with the disks: it has the entry of the boot.
- With the boot slice on, it makes throwaway keys of the boot once, in `keys/` beside the
  disks, which disko copies to `monad.boot.keys`: the VM signs its boot as a machine does.
- With ssh, also a machine key.

### A server

- The names are in its initrd too.
- One disk more has the partition that `stick` names, all zeros: the server starts alone.
- The system is 4 GiB, twice what it needs: dm-integrity writes it whole at format, faster with
  four processors than with disko's one (measured).
- `btrfs` is loaded first, or a set of two disks does not mount (trial).

## Open points

- Without KVM, `task run` falls back to emulation (`accel=kvm:tcg`), slowly and in
  silence (principle 11): `scripts/run` does not check `/dev/kvm`.
