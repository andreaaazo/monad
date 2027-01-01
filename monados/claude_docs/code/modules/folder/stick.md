<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The stick that is written by itself

`modules/folder/stick.nix` (ADR 0239): a stick that the folder knows, plugged in, gets the newest copy. The copy itself is the command of
the owner: `claude_docs/code/scripts/copy.md`.

## From the plug to the line

1. A udev rule starts `monad-folder-stick@<partition>.service` for each FAT or exFAT of USB, also one that is in at the start.
2. `known`: its UUID has a file in `devices/`, or nothing is mounted and nothing is said. The UUID is read when it is plugged in, not when
   the machine is built: a new stick needs no `nh os switch`. A disk that holds a partition is left to it: `mkfs.vfat` writes a table that
   gives the same file system twice (VM test).
3. `systemd-mount`, in `/run/media/`: nothing runs from it, and it is of the person alone. By systemd, since what a step of a confined unit
   mounts itself no later step sees, `+` or not (systemd 262, trial).
4. `copies`, as the person: the command, with no terminal, so it asks nothing. It ends in five minutes.
5. `systemd-umount`, then the last word, once nothing mounts that partition any more: only then is it true to say to take it out. A copy that
   this PC does not know is named, to be kept.
6. The unit stays until the stick is out, and its line with it.

- The unit never fails for systemd: a failed one loses its line, and makes a switch exit 4 (`claude_docs/code/modules/folder.md`). The reason
  is in the terminal and in the journal, one of a copy that was killed or of a stick still mounted too.
- The line is `line.txt` in `/run/monad-folder-stick/<partition>/`. What it takes from the command, as the name of a file, has no letter
  that a terminal obeys.
- `DevicePolicy` closes every device but the stick. No capability: systemd mounts.

## The command in the machine

- `monad.folder.copy`, given by `flake-modules/nixos-modules.nix`: a slice reads nothing outside its folder. `copyOn` packs the scripts with
  the tools of the machine in place of those that Nix would fetch, so it works with no network; its build fails for a tool it lacks.

## Tests

- `folder-stick`, in CI: FAT and exFAT, introduced by hand, then by itself; the copy opened by the passphrase; a restore from it, beside a copy of a stranger; a
  stick unknown stays as it was, byte for byte; a private key in the folder is said. QEMU's stick, not a real one.
- `stick-test.nix`: which stick is known, and what a terminal says after each end of the copy. `tests.nix`: the unit, whole, and the rule.

## Open points

- The copy reads `lib.copy.state` by Nix: with no network and the sources of the lock gone from the store, it fails, and says so.
- A stick left in is written at each start alone: a later change waits for the next plug.
- A stick pulled while it is written leaves no line: the owner read "leave it in" before. The older copy is still there.
- `copied` is of each PC: one that did not write the stick still says that the folder changed.
- The second key of a server is on the same stick: while it is copied, a program of the person can read that file, closed by its
  passphrase.
- An SD card is not USB to udev, and other file systems have owners of their own: by hand alone, as the command says of the second.
