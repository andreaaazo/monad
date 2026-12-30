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
| `ramdisk.nix` | the workaround for the image that nixpkgs does not build |
| `tests.nix`, `size-test.nix` | who enters, in nix-unit; its four files, their size and a static `kexec`, in `test:unit` |

## What is sent

- `bzImage`, `initrd.gz` and `kexec-boot` are nixpkgs' `kexecTree`; `kexec` is of `pkgsStatic`, since the provider's
  Linux may have none, nor its libraries. `kexec-boot` finds it on the `PATH`.
- `kexec-boot` goes on after a load that failed: run it by `bash -e`. When it works, the ssh that ran it hangs for ever
  (trial): give it `ServerAliveInterval`.
- 349 MiB, by `zstd` at level 6, built in 25 seconds (not a benchmark). Past 450 MiB `test-installer-memory` fails: the
  format of a server of 2 GB had 608 MiB free at the least (trial), and each MiB more is taken from there.
- Of the tools of the installation it has those that read the hardware, and `nixos-install`. No firmware: the cards of a virtual machine need none (inferred).
- It speaks on the screen and on `ttyS0`: a provider's console shows one or the other.

## Who enters

- `flake-modules/installer.nix` gives `inMemory <person> <people>`, a system whose root has the `sshKeys` of that person,
  typed by the contract. With no key, or with invented data (`placeholder`), it does not evaluate.
- `lib.inMemory.<person>` is that system for each folder of `people/`: `cloud reach` builds it.
- No password, no key from the home, no socket of systemd for SSH: as `claude_docs/code/modules/ssh.md`.
- Its own key is made by the PC, one a run, and never in the Nix store, which everyone reads. It is the system credential
  `ssh.identity`, the file `/.extra/system_credentials/ssh.identity.cred` of a small cpio archive. Without it `sshd` does
  not start.
- That archive goes **before** the initrd: after it, the kernel drops it for its alignment (trial).

## Its test, `cloud-uefi`

- The provider is a NixOS with cloud-init, UEFI and 2 GiB, whose panel gave it, on a virtio SCSI disk, the owner's key,
  one of its own and a password. The other machine is the PC, and gives one address by DHCP, tied to the MAC.
- The real `cloud` runs on the PC, in a repository with the layers and one person, with no network but the machine
  (`claude_docs/code/installer/program/internal/remote.md`). An impostor first: the provider answers with another
  identity, `reach` stops, and the provider's journal has no login. Then another name typed, and nothing is sent.
  The command it prints at the end enters.
- The system in memory runs whole, sees the two disks and mounts none, and has 1 GiB left. ssh accepts its new identity
  alone; it refuses the panel's key and offers no password; a port that listens, but for SSH's, does not answer.
- `cloud prepare`, with the role opened, writes and builds a host
  (`claude_docs/code/installer/program/internal/installation/cloud.md`).
- Then the power goes, as from the panel: the provider's Linux is back, with its files and its identity.
- Its firmware starts the provider's kernel directly, not from the disk. It mounts the Nix store of the PC, so a `kexec`
  that is not static would start here, and on no real provider: `size-test.nix` sees that.

## Workaround

- The pinned nixpkgs cannot build `netbootRamdisk`: `callPackage` fills `symlinks` with the package of that name.
  `ramdisk.nix` gives it empty; `../README.md` says until when.

## Open points

- A provider whose DHCP goes by the client's identifier, not by the MAC, may give it another address: not tried.
- Not tried: a real provider.
