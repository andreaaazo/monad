<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The choices of the cloud server by BIOS, in full

The part of `claude_docs/reports/designs/2026-12-30-a-cloud-server-by-bios-with-static-addresses.md` that its
limit leaves out: every option, the runners-up, the risks. "Seen" is in `trials.md`, beside this file.

Weights: Resilient 5, Agnostic 4, Essential 4, Native 3, Verifiable 3.

## The providers

The providers, each from its own page unless said:

| Provider | Start | Address |
| --- | --- | --- |
| DigitalOcean | BIOS for custom images; for its own images no page says it | DHCP and no IPv6 for custom images; static on its own (`nixos-infect:434`) |
| Hetzner Cloud | UEFI by default on new types; BIOS on CX (users) | IPv4 by DHCP, gateway `172.31.1.1`; IPv6 static, gateway `fe80::1` |
| OVHcloud VPS | not said | IPv6 set by hand, `/128`, its gateway outside |

## 1. Who decides between BIOS and UEFI

| Option | Resilient | Agnostic | Essential |
| --- | --- | --- | --- |
| Status quo: UEFI only | – | no custom image of DigitalOcean (ADR 0086), no CX at Hetzner | nothing |
| An option of the host | a wrong answer does not start | yes | a question the PC can answer (ADR 0178) |
| The hardware report, `uefi.supported` | a server moved to the other kind does not start | yes | parts only where used |
| **Nobody: every cloud disk carries both** | starts on either | yes | 1007 KiB of a free gap, 2.4 MB of GRUB modules |

- Chosen: both, always. Partition 3, type EF02, label `monad-part3`, sectors 34 to 2047, the gap ADR 0097
  kept; partitions 1 and 2 do not move. The first partition stays the one GRUB reads, `gpt1`.
- Seen: a copy of a server mended by today's code, given this partition and a core made by our own
  `early.cfg` and module list, started by SeaBIOS on virtio block, then by UEFI from the same disk; SSH
  answered after 45 seconds each time.
- Runner-up: the report. Its case: evaluation knows the machine, and a UEFI server writes nothing it
  never reads. It loses because Hetzner has both kinds, and the report is a photo of the first day.
- The seal is ours because ADR 0095 chose it; systemd-boot has no BIOS, and Limine lost in ADR 0030.
- ADR 0183.

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `efibootmgr` stops the start's service and each update on BIOS (`seal.sh:623`, `mirror.sh:218`; the service failed in the trial) | where the seal has the step `bios` and `/sys/firmware/efi` is missing, both skip the firmware's entries; at home they still fail | `test-seal`, both ways |
| `$root` is the whole disk by BIOS, so `early.cfg` finds nothing and leaves (seen) | `--prefix='(,gpt1)/grub'` | `cloud-bios` |
| A disk with 4096-byte sectors does not start by BIOS (ADR 0097), and by UEFI its format would fail after the erase: partition 1 starts at sector 256 there | `cloud-server begin` reads `logical_block_size` of the disk it was given and refuses it before erasing, by either firmware | Go |
| Secure Boot is asked of a BIOS machine, which cannot answer | `needs.go` asks it by UEFI only; the firmware is printed as `uefi` or `bios`, nothing else passes | Go |
| The closure grows past its 5% | the `i386-pc` modules alone; the tools of `grub2_efi` build the same bytes from them (seen) | `tests/sizes.json` |

## 2. How the core is written

| Option | Resilient | Native | Verifiable |
| --- | --- | --- | --- |
| `grub-install` | in place; copies unsigned modules | yes | – |
| `grub-bios-setup`, in place | a cut leaves no start until `cloud mend` | yes | needs a real mounted disk: no unit test |
| Only at the installation | the core grows older than its menu | – | – |
| **Two halves, then the first sector** | the old one starts until the new one reads back | three numbers of GRUB set by us | on a plain file |

- Chosen: the halves, as the design of 2026-12-25 (choice 3) drew. A step `bios` of the seal, in the cloud
  only, run where and when `image` writes the GRUB of UEFI: build the core; if the half in use and the first
  440 bytes hold it already, stop. Otherwise write the other half, read it back, then write the first 440
  bytes, one sector, and read them back.
- With `--from` it does nothing. `monad-boot-align` calls the seal so at every start, from a unit that may
  only read disks (`menu.nix:66`): after a way back to a version with another GRUB it must not write. A
  damaged core is mended by the next switch, which compares it, or by `cloud mend`.
  A core of another version reads the menu and the slots of the ESP all the same; that its GRUB runs the
  `boot.cfg` of the other is inferred, and no test starts such a pair.
- The core goes to the device of partition 3, never to an offset of the disk, so a wrong number cannot
  reach the data. Only the 440 bytes go to the disk; the partition table begins after them.
- The three numbers are GRUB's own fields: `boot.img` bytes 92 to 99 (the sector of the core) and 102 to
  103 (trust the disk BIOS names), core bytes 500 to 507 (its second sector). The step refuses a GRUB
  whose fields do not hold their known defaults.
- It always fits: GRUB refuses a core past 480 KiB (`mkimage.c:1272`), a half holds 503, ours takes 284.
- Seen: a start from each half; a write to the disk while it is mounted; the 440 bytes survive the table that
  `systemd-repart` rewrites.
- Runner-up: `grub-bios-setup`. Its case: GRUB's own tool, and since ADR 0180 a cut has a cure. It loses
  because the seal promises that at every moment one signed set starts, and because its root device guess
  needs a mounted disk, so only a virtual machine could test it.

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A GRUB of a new lock works in SeaBIOS and not at the provider; no second core is tried | the old core stays in the other half; `cloud mend` | a hope, until a real server |
| Two things write the first sector: the seal, and `systemd-repart` (choice 4) | `repart` runs in the initrd, the seal after the start | the slice, updated after it grows |
| A cut inside the last sector | a sector is written whole (inferred) | none |

## 3. The static address

| Option | Agnostic | Essential | Native |
| --- | --- | --- | --- |
| Status quo: DHCP only | no DigitalOcean image, no IPv6 at Hetzner | – | – |
| Asked of the owner | yes | a fact the PC can read | – |
| The files of cloud-init or netplan | one format for each distribution | – | – |
| The metadata of the provider, at each start | a code for each; trusts the panel (C6) | – | – |
| `ip=` on the command line | two families do not fit well | – | yes |
| **`ip -json`, then a file of networkd** | any Linux | one file | as nixos-images does |

- Found: `cloud reach` reads `ip -json address`, `ip -json route` and `ip -6 -json route`: the second shows
  IPv4 alone. An address of global scope with no
  `dynamic` flag is static. It takes the one link that holds the default routes, and writes one file:

```ini
[Match]
MACAddress=…
[Network]
DHCP=yes
Address=…
[Route]
Gateway=…
GatewayOnLink=yes
[DHCPv4]
SendHostname=no
[DHCPv6]
SendHostname=no
```

- It refuses, by name: default routes on two links, and one with no gateway of its own family. `DHCP=yes`
  stays, for the family that has it and for an endless lease that looks static. The last four lines repeat
  `addresses.nix`, whose file this one replaces on that link.
- Carried: the credential `network.network.50-provider`, in the archive that carries the SSH identity.
  The memory image turns on `systemd-network-generator`. Once it answers, `reach` reads the same three
  commands there and stops unless every static address and gateway is the same: the PC enters by one
  family, so entering proves nothing of the other.
- Kept: `Begin` copies the credential to `/persist/etc/systemd/network/50-provider.network`, or leaves
  that file empty where there is none; one `environment.etc` link points there, where
  `monad.network.clients` is `anywhere`: the cloud alone, by a setting that exists. `Mend` rewrites the file
  when the machine shows a static address; when it shows none and the file holds one, it prints it and asks
  whether to keep it, since a rescue system by DHCP looks the same as a move to DHCP.
- Seen, each in a virtual machine: the archive carries both credentials, by BIOS too, through two kexec in a
  row; the credential becomes the file; both families answer through
  `172.31.1.1` and `fe80::1`; the link works with a read-only `/etc`; with no file networkd warns and goes
  on, with an empty one it says nothing.
- Runner-up: the credential on the installed system too. Its case: one road for both systems. It loses:
  `/etc/credstore` is in the read-only `/etc`.
- The address stays out of the repo and of the Nix store: the link is the same for everyone (ADR 0085).

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The network card gets another MAC (a rebuild, a snapshot): the file matches nothing | DHCP answers where there is one; else `cloud reach` and `cloud mend` | README step |
| A rescue system shows only one of the two families | `reach` prints the addresses it carries; the steps say to compare them with the panel | the owner; the question of `mend` |
| Text of the provider's Linux ends in a file | parsed as addresses and MAC, never copied | Go, hostile output |

## 4. The disk that grows

| Option | Resilient | Essential | Native |
| --- | --- | --- | --- |
| Status quo: steps by hand | the owner's hand on the table | – | C16 fails |
| `boot.growPartition` | wants `/` on a plain partition | one more tool | yes |
| `systemd-repart` after the start | the space comes only at the second restart (seen) | – | yes |
| **`systemd-repart` in the initrd, before the unlock** | one restart (seen) | one definition | yes |

- Chosen: `boot.initrd.systemd.repart`, `device` the label `monad-part2`, one definition of the type of
  LUKS, `discard = false` (C18), ordered before `systemd-cryptsetup@system`; and `autoResize` on `/`.
- Why before the unlock: once open, `crypt_resize` answers `EPERM`, because the key is in the kernel
  (`setup.c:3913` of cryptsetup 2.8.9); `systemd-growfs` only warns and goes on. Opened after, LUKS takes the
  whole partition by itself.
- Seen: 600 to 900 MiB in one restart; labels, identifiers and partitions 1 and 3 unchanged.
- Runner-up: after the start. Its case: no change to the initrd, and C16 is a should. It loses on silence:
  a green service, and no space.

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two red lines in the log at each start, from `systemd-growfs` 262 | gone in systemd 263, which compares the sizes first (read) | the next lock |
| A copy of the disk attached beside it has the same label | the unlock has the same open point: detach it (`claude_docs/code/roles/cloud.md`) | none |
| `repart` fails and the server does not ask its passphrase | nothing requires it: the unlock is only ordered after it | `cloud-bios`, with a broken definition |

## 5. btrfs takes the disk for a spinning one

Seen in the trial: QEMU says `rotational=1` of a virtio disk, and btrfs mounts with no `ssd`. C2 forbids it, and
`modules/disks/tests/virtual.nix` checks only `autodefrag`. The mounts of `virtual.nix` get `ssd`; it brings no
`discard` (seen), as C18 asks. The status quo
fails C2; a udev rule for `rotational` runs after the initrd has mounted.

## Sources

Read on 2026-12-30:

- nixpkgs `c4761e97`: `networkd.nix`, `systemd/repart.nix`, `grow-partition.nix`, `filesystems.nix`; disko
  `2e99380b`: `gpt.nix`.
- systemd 262.2: `growfs.c`, `repart.c`, `conf-files.c`, the units, the man pages; `growfs.c` of 263. cryptsetup
  2.8.9: `lib/setup.c`. GRUB 2.14: `util/setup.c`, `util/mkimage.c`, `partmap/gpt.c`, `i386/pc/boot.h`.
- nixos-images `00a22f2e`: `restore_routes.py`. nixos-infect `40f62a68`.
- DigitalOcean, "Custom Images Limits". Hetzner, "Static IP configuration", its FAQ and changelog; srvos issue
  732, December 2025 to August 2026. OVHcloud, "Configure IPv6" of its VPS.
- CI run 52828608270.
