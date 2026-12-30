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
- It speaks on the screen and on `ttyS0`: a provider's console shows one or the other.

## Who enters

- `flake-modules/installer.nix` gives `inMemory <person> <people>`, a system whose root has the `sshKeys` of that person,
  typed by the contract. With no key, or with invented data (`placeholder`), it does not evaluate.
- `lib.inMemory.<person>` is that system for each folder of `people/`: `cloud reach` builds it.
- No password, no key from the home, no socket of systemd for SSH: as `claude_docs/code/modules/ssh.md`. A dead
  connection ends within a minute, and with it what it ran.
- Its own key is made by the PC, one a run, and never in the Nix store, which everyone reads. It is the system credential
  `ssh.identity`, the file `/.extra/system_credentials/ssh.identity.cred` of a small cpio archive. Without it `sshd` does
  not start.
- That archive goes **before** the initrd: after it, the kernel drops it for its alignment (trial).

## Its test, `cloud-uefi`

- The provider is a NixOS with cloud-init, UEFI, 2 GiB and one virtio SCSI disk. Its panel gave it the owner's key, one of
  its own, a password and a script. The other machine is the PC, and gives one address by DHCP, tied to the MAC.
- The real `cloud` runs on the PC, in a repository with the layers and one person. The PC has no network but the machine,
  and builds by `installer/iso/closure.nix`. An impostor first: the provider answers with another identity, `reach` stops,
  and the provider's journal has no login. Then another name typed, and nothing is sent. The command it prints enters.
- The system in memory runs whole, sees the disk and does not mount it, and has 1 GiB left. ssh accepts its new identity
  alone; it refuses the panel's key and offers no password; a port that listens, but for SSH's, does not answer.
- Then the power goes, as from the panel: the provider's Linux is back, with its files and its identity.
- Now the commands of `installer/README.md`, word for word, on a terminal of the PC, with the role opened. The cable of
  the PC comes out while the system is copied: the command says that the disk is lost, and the same one, typed again,
  waits for a first run that holds the lock, then ends in "Done".
- The server restarts by itself. On a machine with its disk, the panel's still attached, the last passphrase, typed by
  key codes, opens it. `ssh` shows the identity that the PC had said. One key opens the disk; the panel's key and script
  do nothing; no secret is on the two disks, in the log, or in the store of the PC.
- Its firmware starts the provider's kernel directly, not from the disk. It mounts the Nix store of the PC, so a `kexec`
  that is not static would start here, and on no real provider: `size-test.nix` sees that.

## Open points

- A provider whose DHCP goes by the client's identifier, not by the MAC, may give it another address: not tried.
- Not tried: a real provider.
