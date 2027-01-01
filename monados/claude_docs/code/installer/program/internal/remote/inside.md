<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The programs of the installer, for a server in memory

`Inside` (`inside.go`) stands where the installer expects the machine it runs on: the code that reads the disks and the
hardware of a machine reads those of a server, once `cloud reach` has started the system in memory there.

- `lsblk`, `udevadm`, `pvs`, `partx` and `nixos-facter` run in the system in memory, as its root, by the identity that
  `reach` kept: a lost connection or another identity says to run `reach` again. They pass through a shell with no quotes:
  each word is one that it leaves as it is, as the tests of `internal/machine` ask.
- The rest runs on the PC. `nix` is the PC's, with flakes turned on for that command.
- `cat` and `ssh-keygen` run there too, for the two public things that the installation reads back.
- What the installation does there is in `install.go`. The person works on the server through `ssh -t`, and the PC keeps
  none of what passes. The copies are `nix copy` to `ssh-ng://`, compressed, and unsigned, since root enters: to the store in
  memory, then, by `remote-program` and `remote-store`, to that of the new disk, through the command that holds the lock.
  It adds the store in memory to the sources of the disk, as `nixos-install` does: Nix takes the lowest `priority` first, 0
  there and 40 of cache.nixos.org (pinned source, `store-registration.cc`), and compares each hash as it writes
  (`local-store.cc`).
- What the server prints is data: read up to 1 MiB, never run, and made text of one line before anything uses it
  (`plain.go`), by `cloud-server` too (`PlainDisks`). The model of a disk can hold what clears a screen, writes the clipboard, or passes for a choice of a menu.

## Its test

- Go: what goes by ssh and what stays on the PC, the words of each failure, and hostile words in each program's output.
- nix-unit: `testHoldsTheProgramsThatReadTheHardware` keeps these programs in the system in memory; `cloud-uefi` has
  them answer from there.
