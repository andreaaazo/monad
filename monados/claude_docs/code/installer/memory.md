<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer/memory

The *system in memory*: the small NixOS that installs a cloud server. The PC sends it to the machine by SSH, *kexec*, the
call by which a running Linux starts another, starts it, and it lives in RAM, so the disk is free (ADR 0163).

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the modules, three of them of the ISO: network, Nix, `mksquashfs` |
| `image.nix` | nixpkgs' netboot image, and `system.build.memory`, the four files to send, and `keys`, which `cloud reach` shows |
| `hardware.nix` | nixos-facter; `lsblk`, `udevadm` and `pvs` are NixOS's |
| `login.nix` | who enters, and with which identity it answers |
| `network.nix` | the static addresses of the provider, and Quad9 for names |
| `tests.nix`, `size-test.nix` | who enters, in nix-unit; its four files, their size and a static `kexec`, in `test:unit` |

## What is sent

- `bzImage`, `initrd.gz` and `kexec-boot` are nixpkgs' `kexecTree`; `kexec` is of `pkgsStatic`, since the provider's
  Linux may have none, nor its libraries. `kexec-boot` finds it on the `PATH`.
- `kexec-boot` goes on after a load that failed: run it by `bash -e`. When it works, the ssh that ran it hangs for ever
  (trial): give it `ServerAliveInterval`.
- 349 MiB, by `zstd` at level 6, built in 25 seconds (not a benchmark). Past 450 MiB `test-installer-memory` fails: the
  installation of a server of 2 GB had 480 MiB free at the least (trial), and each MiB more is taken from there.
- Of the tools of the installation it has those that read the hardware, and `nixos-install`; `cloud install` sends the
  others, 231 MiB. No firmware: virtual cards need none.
- It speaks on the screen and on `ttyS0`: a provider's console shows one or the other. Its word `gpt` lets `cloud mend`
  see a disk whose table was cut halfway: `claude_docs/code/modules/disks/growth.md`.

## Who enters

- `flake-modules/installer.nix` gives `inMemory <person> <people>`, a system whose root has the `sshKeys` of that person,
  typed by the contract. With no key, or with invented data (`placeholder`), it does not evaluate.
- `lib.machines` gives `lib.inMemory.<person>`, that system for each person of an owner's folder: `cloud reach` builds it.
- No password, no key from the home, no socket of systemd for SSH: as `claude_docs/code/modules/ssh.md`. A dead
  connection ends within a minute, and with it what it ran.
- Its own key is made by the PC, one a run, and never in the Nix store, which everyone reads. It is the system credential
  `ssh.identity`, the file `/.extra/system_credentials/ssh.identity.cred` of a small cpio archive. Without it `sshd` does
  not start.
- That archive goes **before** the initrd: after it, the kernel drops it for its alignment (trial).
- It takes ICMP redirects: with a pinned key a moved route can only stop it (ADR 0224).

## Its static addresses

- `network.go` of `internal/remote` reads them by `ip -json`, of the one card with a default route and a global address
  not of DHCP. What it parsed it writes again, and copies nothing. Two such cards are refused, and a static address with
  no default route, or one with no gateway of its family.
- Only the gateways of a family with a static address go in the file, reached by `GatewayOnLink`, since many are outside
  its network. DHCP stays on for the other family, and for a lease with no end, which looks static.
- The memory must show each within 30 seconds, no longer `tentative`: the PC enters by one family, which says nothing of
  the other. Otherwise `reach` restarts the machine, so that no installation follows, and its Linux comes back.
- The credential `network.network.50-provider`, in the same archive: `systemd-network-generator` makes a file of
  systemd-networkd of it. NixOS runs that unit in the initrd alone, so `network.nix` adds it. With none, DHCP.
- `cloud-server` keeps it as `/persist/etc/systemd/network/50-provider.network`, before the server starts from its disk.
- A static network names no DNS server, and resolved would then ask Cloudflare and Google: it asks Quad9.

Its test, the slice `cloud-uefi`: `claude_docs/code/installer/vm-test/cloud.md`.

## Open points

- A provider whose DHCP goes by the client's identifier, not by the MAC, may give it another address: not tried.
- A static address on a VLAN card, or by a second table of routes beside a default route of DHCP, reads as none or as
  one of the card below: `cloud reach` shows it, and the owner compares.
- systemd takes a credential of the same name from the firmware too, so the provider can give one: it is the owner of
  that machine and of its network.
- Not tried: a real provider.
