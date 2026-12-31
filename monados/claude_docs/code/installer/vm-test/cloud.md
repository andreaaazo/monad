<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The slice `cloud-uefi`

A cloud server from its provider's Linux to its first update, then the loss of its key, by the commands that the owner
reads. Under test: `claude_docs/code/installer/memory.md`, `program/internal/installation/cloud.md` and `mend.md`.

## Files

| File | What it holds |
| --- | --- |
| `installer/vm-test/cloud{,-copied}.nix` | the provider, its panel, and the PC with its repo |
| `installer/vm-test/cloud-host.nix` | a host of the same role: what the PC needs to build one offline |
| `installer/vm-test/cloud.py` | the steps |
| `installer/vm-test/test_cloud.py` | the end of the installation, the entry, a package that lacks |
| `tests/typed.py`, `tests/typed.exp` | what types the commands of a README: `claude_docs/code/modules/boot/remote.md` |

## The installation

- The provider is a NixOS with cloud-init, UEFI, 2 GiB and one virtio SCSI disk. Its panel gave it the owner's key, one of
  its own, a password and a script. The other machine is the PC, and gives one address by DHCP, tied to the MAC.
- The real `cloud` runs on the PC, in a repository with the layers and one person. The PC has no network but the machine,
  and builds by `installer/iso/closure.nix`. An impostor first: the provider answers with another identity, `reach` stops,
  and its journal has no login. Then another name typed, and nothing is sent. The command it prints enters.
- The system in memory runs whole, sees the disk and does not mount it, and has 1 GiB left. ssh accepts its new identity
  alone; it refuses the panel's key and offers no password; a port that listens, but for SSH's, does not answer.
- The power goes: the provider's Linux comes back whole.
- The commands of `installer/README.md`, word for word, on a terminal of the PC, with the role opened. The cable of
  the PC comes out while the system is copied: the command says that the disk is lost, and the same one, typed again,
  waits for a first run that holds the lock, then ends in "Done". The step reads on to `installer ended`, or it ends
  the next wait.
- From the memory to the lost key a false router speaks beside the PC (`answer_falsely`): `reach` asks for IPv4
  alone, and the server takes its address only when told to (`hear_the_router`).
- The server restarts by itself. On a machine with its disk, the panel's still attached, the last passphrase
  opens it. `ssh` shows the identity that the PC had said. One key opens the disk; the panel's key and script
  do nothing; no secret is on the two disks, in the log, or in the store of the PC.
- Its firmware starts the provider's kernel directly. It mounts the Nix store of the PC, so a `kexec` that is not static
  would start here: `size-test.nix` sees that.

## The first update

- The commands of `README.md`, "Update a Server" (ADR 0087), typed by a user of the PC. Only the repository differs: a
  clone on the PC in place of GitHub, whose addresses `update-remote` types.
- The new version changes the time zone and its commit, which `nixos-version` holds: 20 recipes, with the list of the
  programs, the units and D-Bus. What builds them, 220 MiB, a server takes from the public cache; here root takes it
  from the PC, unsigned. `tools` of `cloud.nix` reads it from
  these recipes; a new tool of the others is added by hand, and the failure names it.
- The server names each next command, also to who enters, starts again from its disk with the passphrase, and runs the
  new version once it is confirmed. No repository is in its store. How it goes back: `update-cloud`.
- `su` leaves its command in the PC's journal, where the last search looks for secrets: `typed.py` writes the password
  in hexadecimal.

## The lost key

- The provider's Linux starts again as its rescue system, the server's disk beside its own: not at the place that
  `host.nix` names.
- It opens that disk by the two commands of the README. The server was cut off: Btrfs replays its
  log, which a disk opened `--readonly` refuses.
- Then "Give a Server in the Cloud a New SSH Key": the memory refuses the lost key.
- After `cloud mend` the same passphrase opens the server. The new key and the new password serve; the lost key is refused,
  also after `nh os rollback`, which finds no version from before.
- The PC cannot build an image in memory: `cloud.nix` builds one for each key.

## Open points

- `cloud mend` cut within the copy, or in its last step: tried by hand alone.
- The update and the lost key, in a row: only in CI.
