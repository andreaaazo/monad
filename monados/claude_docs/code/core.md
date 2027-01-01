<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# core

What every machine needs, with no option.

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the list of the files, by hand |
| `profiles.nix` | the `minimal` and `perlless` profiles of nixpkgs |
| `hardware.nix` | the report of the host, `hardware.facter.reportPath` |
| `identity.nix` | the name, `stateVersion` and time zone of the host, from the contract |
| `vm.nix` | `system.build.vm`, the machine of `task run` and `task test:host` |
| `vm-server.nix`, `vm-names.nix` | what it changes in a server; the names of its disks |
| `true-keys.nix` | refuses a format that weakens a key (ADR 0143) |
| `tests.nix`, `identity-test.nix` | its unit tests |
| `vm-test/` | `test:host`: `machines.nix` and `steps.py` (`claude_docs/code/tests/vm.md`) |

## The profiles

- `minimal` turns every documentation off, man pages included, and the defaults that a
  slice turns on again when needed, all with `mkDefault` (pinned source).
- `perlless` keeps Perl out of the system: it turns GRUB off (`modules/boot/` turns its
  own on), and userborn and the overlay of `/etc` on.
- A system that takes Perl in does not build (ADR 0095), but with NixOS's GRUB, which runs it: a
  workstation. Ours, by `lib.mkForce`, since nixpkgs' `"perl"` refuses a person `perla` and
  a server `paperless` (trial). It adds `closureInfo`, so `jq.dev` where a system is built offline.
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
- A time zone that does not exist (`Europe/Zurigo`) is caught by a derivation of
  `system.checks` (`test-time-zone`): only a build sees `tzdata`, so `test:host` is the
  first that does.

## The virtual machine

- `vm.nix` is the whole machine on virtual disks, with its partitions, encryption,
  GRUB, Plymouth and login: `task run` tries the host (the user decided).
- Rejected: `vmWithDisko` of disko, which starts the kernel without GRUB, on the PC's programs; a host for the VM alone.
- `diskoImagesScript` of disko installs the host, and QEMU starts it. Unlike the machine: disks of 1 TB in qcow2, the QEMU drivers (`profiles/qemu-guest.nix`, but in
  the cloud), and the password `disko` for the disks and each account with one: the cloud's disk takes 64 letters,
  none a key of GRUB's menu.
- The hash has a fixed salt (principle 5).
- The disks live in `${XDG_CACHE_HOME:-$HOME/.cache}/monados/vm/<host>`, with the install
  log, installed again only when disko's script changes. A lock makes a
  second start wait for the first.
- QEMU runs with `-snapshot`: what the VM writes survives a reboot, not a stop: each start
  is a first boot.
- QEMU starts and installs on KVM alone, or nixpkgs would emulate in silence; `scripts/run` refuses first.
- The install runs as the user, not as a Nix build (`diskoImages`), which may lack
  `/dev/kvm` and would leave its disks in the store.
- For the image, disko makes each `device` `/dev/vda`, `/dev/vdb`…, by order of name
  (`lib/tests.nix`), but a hook keeps its `by-id` name. So udev rules of the VM alone,
  in its initrd too, give each disk and partition its name, read in the host, as disko replaces the guest's
  (trial): by the serial of its drive, since a server mixes the letters, or by letter with
  none, as at the install. The cloud's are systemd's.
- Three workarounds (principle 8) rest on internals of disko: that rule, held by the unit
  tests, and two whose change stops the command.
- `testMode`, marked internal, gives LUKS the password `disko` without asking; the supported
  way, another key in its settings, is not the layout of the machine. The cloud's reads a file,
  given by `--pre-format-files`.
- `efivars.fd`, of disko's build, stays with the disks: it has the entry of the boot.
- With the boot slice, it makes throwaway boot keys once, in `keys/` beside the
  disks, which disko copies to `monad.boot.keys`: the VM signs its boot as a machine does.
  With ssh, also a machine key.

### A server

- One disk more has the partition that `stick` names, all zeros: the server starts alone.
- The system is 4 GiB, twice what it needs: dm-integrity writes it whole at format, faster with
  four processors than disko's one (measured).
- `btrfs` is loaded first, or a set of two disks does not mount (trial).

## Open points

- None.
