<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer replaces a file

`internal/installation/draft.go`: the new content goes in a file of its own, is synced, then takes the name. A disk with
no room, or a power cut, leaves the older one whole.

- `save`, for each file of the owner's folder that the program writes: `host.nix`, `person.nix`, `facter.json`,
  `key.pub`, `devices/<host>.json`, and what `repair` takes from the disks. The mode and the owner stay; the error names
  the file.
- Until then it is `.monad-folder-<path, with - for />`, at the top of the folder. What reads the folder leaves that name
  out: the history (`place.Draft` of `modules/folder/program/`), the copy on a stick, its state and the ISO, which look at
  the top for the files they name.
- Not beside the file: in `hosts/` a half one would go on the stick and in the ISO, and change the state, so that each
  command says for ever that the folder changed after the last copy.
- The name is fixed: what a cut left goes with the next write of the same file.
- A link in its place becomes a file; one that leads out of the folder is refused. A file made read-only is written too, and
  stays read-only; one whose owner or group cannot be kept is refused.
- `replace`, for the password and the addresses on the disk of a server: `<name>.new` beside it, and always its own mode.
- The name is not synced: a cut within seconds of "Wrote" may bring the older file back, whole. On the disks of a
  machine, the write of its start syncs it (`modules/boot/seal.sh`, `mirror.sh`).
- `os.WriteFile` is left to what replaces nothing of the owner's: the log, the copies of the firmware's keys, and what
  stays in RAM.

`draft_test.go` writes each file with room for 32 bytes. No test sees the sync.
