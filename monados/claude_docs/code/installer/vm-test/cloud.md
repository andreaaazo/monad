<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The slice `cloud-uefi`

A cloud server from its provider's Linux to its first update, by the commands that the owner reads. The code under test:
`claude_docs/code/installer/memory.md`, `claude_docs/code/installer/program/internal/installation/cloud.md`.

## Files

| File | What it holds |
| --- | --- |
| `installer/vm-test/cloud.nix` | the provider, its panel, and the PC |
| `installer/vm-test/cloud-host.nix` | a host of the same role: what the PC needs to build one offline |
| `installer/vm-test/cloud.py` | the steps |
| `installer/vm-test/test_cloud.py` | the end of the installation, then the entry, on a false console |
| `tests/typed.py`, `tests/typed.exp` | what types the commands of a README: `claude_docs/code/modules/boot/remote.md` |

## The installation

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
  waits for a first run that holds the lock, then ends in "Done". The step reads on to `installer ended`: left
  there, that line ends the wait of the entry, which types on the same console.
- The server restarts by itself. On a machine with its disk, the panel's still attached, the last passphrase, typed by
  key codes, opens it. `ssh` shows the identity that the PC had said. One key opens the disk; the panel's key and script
  do nothing; no secret is on the two disks, in the log, or in the store of the PC.
- Then its first update, below.
- Its firmware starts the provider's kernel directly, not from the disk. It mounts the Nix store of the PC, so a `kexec`
  that is not static would start here, and on no real provider: `size-test.nix` sees that.

## The first update

- The commands of `README.md`, "Update a Server", word for word, typed by a user of the PC, on the server that
  `cloud install` left (ADR 0087). Only the repository differs: a clone on the PC in place of GitHub, whose addresses
  `update-remote` types.
- The new version changes the time zone alone, as an owner would in `host.nix`: the server builds 14 recipes. The
  tools that build them, which it would take from the public cache, come from the PC before, some 160 MiB: the root of
  the server takes them by `nix-store --import`, which asks no signature, in this test alone. A tool that nixpkgs adds to
  those recipes goes into `tools` of `cloud.nix`, or the server tries to download it.
- The server names each next command, also to who enters, starts again from its disk with the passphrase, and runs the
  new version once it is confirmed. No repository is in its store. How it goes back when nobody says yes: `update-cloud`.

## Open points

- The first update was never run whole outside CI: the build on the server, the switch and the confirm wait for a green
  `cloud-uefi`.
