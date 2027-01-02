<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The passphrase of the disks of a workstation

`askPassphrase` in `passphrase.go`, and `eraseDisks`. The one of a server at home: `claude_docs/code/installer/program/internal/installation.md`;
in the cloud: `cloud.md`.

## What the installer asks

- After the layout of the host is loaded and the password is given, before the disks are shown: one too short
  costs nothing.
- It suggests 20 letters in five groups of four, 80 bits, by the draw and the alphabet of a server's, whose letters are on the
  same keys of seven layouts (`letters-test.nix`). Rejected: words, for a list more on the ISO.
- Another of 15 letters and digits or more is taken, spaces aside: the floor of a cloud server's password
  (`leastPassword`). A shorter one is asked again, with the same suggestion.
- No other key: with no table of `Compose` in the initrd Plymouth drops a dead key, as `^` on a Swiss keyboard, and an arrow
  (`ply-input-device.c`, `main.c`, read), so a passphrase taken here would open nothing at a start. Rejected: the table in
  the initrd, for a list more to keep.
- A start takes the passphrase as it is typed. So the suggested one is kept with no space and in small letters, however it was
  typed here, and another exactly as typed; the screen then says which of the two a start wants, and is cleared first.
- One for both disks of a PC with two, and the screen says so. A start types it for the first alone: `bulk.key` opens the other.

## How the format gets it

- In `/tmp/recovery`, in RAM, 0600, as for a server. It is written just before disko's script and removed as that ends, well, in
  error or by Ctrl+C. It is in no argument, variable or log.
- `passwordFile` of each LUKS (`modules/disks/workstation.nix`) names that file, so disko asks nothing. cryptsetup gets the same
  `--key-file` as when disko asked, with its own PBKDF, and each disk still shows a recovery key (`lib/types/luks.nix`).
- With no file cryptsetup refuses the empty key (trial), once the table is written: who formats by hand writes it first.
- An installed workstation reads nothing of this: `passwordFile` reaches no setting of NixOS (read, `_config` of `luks.nix`).

## Tests

- Go: each way to type the suggested one; another with spaces; 14 characters and 15, with and without spaces; each kind of
  key refused; the place of the question; the file at each of the three ends; nothing erased when it cannot be written.
- nix-unit: what disko gets of each LUKS, and the file in the plan and in the virtual machine of `task run`.
- Only CI: `installer-workstation` and `test:iso` refuse a short one, install, and open the disks with the other;
  `test:iso` then looks for the file and for the words in the log.

## Open points

- Nothing refuses a long passphrase that many use.
- The same one typed once with the spaces and once without is "different", and asked again.
