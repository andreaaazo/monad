<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The public key of a server that is repaired

`key.go`: which `hosts/<host>/key.pub` the new version of a repair names, at home (`repair.md`) and in the cloud (`mend.md`).
What reads it: `claude_docs/code/modules/secrets.md`.

## One origin

- It comes from the private key that the server holds, by `age-keygen -y`, each time. The files of the owner may hold an older
  one, or none after a stopped `install`.
- With none that reads (exit 1, or not one line `age1pq1`) the version names none: `nixos-install` runs the checks before a
  switch, and `monad-secrets-key` would stop it after the yes. Any other end of `age-keygen` stops the repair before it.

## At home

- The ISO holds a photo of the folder (`image.Data`), and `/root/monad` what this start of the ISO did to it: the key of the server
  is compared with the first. When it has another, or none, the screen says so before the yes, and the last words send to
  "Bring the Files of a Server into Your Folder" of `installer/README.md`, since the key has 1959 letters: its command takes
  `/etc/monad` of the server, and keeps what it replaces.
- An ISO with no files of the host says nothing of the key: the folder lacks them all.

## In the cloud

- The PC builds before the disk opens, with the `key.pub` of the folder, which the order carries (`named`). `Unlock` compares it
  with that of the server before the yes, and leaves the right one in its memory, empty for none.
- When they differ, the PC writes it in the folder after the yes, then evaluates, builds and sends again, with the disk open.
  The server alone is believed: the owner compares the end of that key at the next `sync`.
- A file of the folder that is not one key stops the command before it evaluates.
- With no private key that reads and one in the folder, it stops before the yes: the PC never takes a file out of the folder.
- The folder takes only one line `age1pq1` from a server, at an installation too, and of 4096 bytes at most: Nix overflows
  its stack on a long one and names no file (trial).

## The secrets

- Sealed for another key, they wait, with no failed unit: the version declares only those that list its `key.pub`. So both ways
  say to seal them again, by `sync`, and then to update.

## Tests

- `key_test.go`, both ways: each state of the folder and of the key of the server.
- `installer-repair`: the version carries the key of the server, which its folder no longer names; `cloud-uefi`: the folder names
  another key before the mend, and the right one after it.
- The command that the last words at home send to: `installer/test_lost_pc.py`, never after a repair on a machine.
