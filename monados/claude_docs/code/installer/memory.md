<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer/memory

The *system in memory*: the small NixOS that installs a cloud server. The PC sends it by SSH, and *kexec*, by which a
running Linux starts another, starts it in RAM: the disk is free (ADR 0163).

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the modules, three of them of the ISO: network, Nix, `mksquashfs` |
| `image.nix` | nixpkgs' netboot image; `system.build.memory`: what is sent, and `keys`, for `cloud reach` |
| `hardware.nix` | nixos-facter, bcache off; NixOS's `lsblk`, `udevadm`, `pvs` |
| `login.nix` | who enters, and with which identity it answers |
| `network.nix` | the network of the provider, and Quad9 for names |
| `tests.nix`, `size-test.nix` | who enters, in nix-unit; its four files, their size and a static `kexec`, in `test:unit` |

## What is sent

- `bzImage`, `initrd.gz` and `kexec-boot` are nixpkgs' `kexecTree`; `kexec` is of `pkgsStatic`, since the provider's
  Linux may have none, nor its libraries. `kexec-boot` finds it on the `PATH`.
- `kexec-boot` goes on after a load that failed: run it by `bash -e`. When it works, the ssh that ran it hangs for ever
  (trial): give it `ServerAliveInterval`.
- 342 MiB, by `zstd` 6; no TPM nor disk driver in its initrd. Past 450 MiB `test-installer-memory` fails. On 2 GiB
  at least 501 stay free (trial).
- Of the tools of the installation it has those that read the hardware, and `nixos-install`; `cloud install` sends the
  others, 215 MiB. No firmware: virtual cards need none.
- Both share 643 MiB with the disk's system. They go there unsigned, their hash compared: `nix store verify` wants
  `--no-trust`.
- It speaks on the screen and on `ttyS0`: a provider's console shows one or the other. Its word `gpt` lets `cloud mend`
  see a disk whose table was cut halfway: `claude_docs/code/modules/disks/growth.md`.

## Who enters

- `flake-modules/installer.nix` gives `inMemory <person> <people>`, a system whose root has the `sshKeys` of that person,
  typed by the contract. With no key, or with invented data (`placeholder`), it does not evaluate.
- `lib.machines` gives `lib.inMemory.<person>`, that system for each person of an owner's folder: `cloud reach` builds it.
- No password, no key from the home, no socket of systemd for SSH (`claude_docs/code/modules/ssh.md`). A dead
  connection ends within a minute, with what it ran.
- Its own key is made by the PC, one a run, and never in the Nix store, which everyone reads. It is the system credential
  `ssh.identity`, the file `/.extra/system_credentials/ssh.identity.cred` of a small cpio archive. Without it `sshd` does
  not start.
- That archive goes **before** the initrd: after it, the kernel drops it for its alignment (trial).
- It takes ICMP redirects: with a pinned key they can only stop it (ADR 0224).

## Its network

- `network.go` of `internal/remote` reads it by `ip -json`, of the one card with a default route and a static global
  address, or else a lease. What it parsed it writes again. Two such cards are refused, and a static address
  with no default route or no gateway of its family.
- Only the gateways of a family with a static address go in the file, reached by `GatewayOnLink`, since many are outside
  its network: those by hand, or with none those that DHCP or a router gave (`protocol` of `ip`).
- Whoever answers first as DHCP or a router takes a server that asks off the Internet (trial). It asks only for a family
  that the network gave: IPv4 with a lease; IPv6 whose addresses all end, since a router gives one to who asks nothing;
  one whose ways out are all given, as a lease with no end, which looks static.
- The memory must show each static one in 30 seconds, not `tentative`: the PC enters by one family, which
  says nothing of the other. Otherwise `reach` restarts the machine, and its Linux comes back.
- The credential `network.network.50-provider`: `systemd-network-generator` makes a file of
  systemd-networkd. NixOS runs that unit in the initrd alone, so `network.nix` adds it.
- `cloud-server` keeps it as `/persist/etc/systemd/network/50-provider.network`.
- A static network names no DNS server, and resolved would then ask Cloudflare and Google: it asks Quad9.

Its tests: `claude_docs/code/installer/vm-test/cloud{,-bios}.md`.

## Open points

- DHCP by the client's identifier, not the MAC, may give another: not tried.
- A static address on a VLAN card, or by a second table of routes beside a default route of DHCP, reads as none or as
  one of the card below: the owner compares.
- systemd takes a credential of that name from the firmware too: that machine and its network are the provider's.
- A lease that marks neither address nor route, as busybox's, looks static: nothing renews it.
- A second card still asks, by networkd's `99-`: the role is for one.
- No real provider tried.
