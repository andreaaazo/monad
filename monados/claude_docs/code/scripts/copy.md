<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The copy of the folder on a stick

`nix run path:.#copy -- <stick>`, in the folder of an owner (ADRs 0195, 0227, 0239, 0265): `scripts/copy`, given by `lib.machines`; on a
workstation by itself: `claude_docs/code/modules/folder/stick.md`. The owner's
steps: "Copy Your Folder to a Stick" of `installer/README.md`. How it comes back:
`claude_docs/code/installer/steps/lost-pc.md`.

## Files

| File | What it holds |
| --- | --- |
| `scripts/copy` | the command |
| `scripts/folder.bash` | that the folder is an owner's, with no private key in it; `find_disks`, `settle`; the secrets source it too |
| `flake-modules/copy.nix` | `copyOf`: the app, the state, and the warning |
| `scripts/test_copy.py` | real age, on a terminal |

## The order

1. It refuses before it writes: another folder, monad's own code, a private key in the folder, and a stick that is none:
   its source, by `findmnt`, starts with `/dev/`, and no disk below it, by `lsblk --inverse`, is below the folder or `/`, so a partition of the
   PC's is none. Only a disk, ZFS and a server count: another, as an image file, stops it. One not mounted would
   silence the warning.
2. What it copies: with a history (`claude_docs/code/modules/folder/program.md`) the last change given, taken out beside the folder, so half
   an edit, or a machine deleted by mistake, replaces no good copy; and the file of the stick, which joins the history after. An edit
   left out is said, but for the links of a build. With none: as it is; one lost, or
   that does not read, stops it, or the stick's key would lose its devices.
3. Nix gives its state, before the archive: `tar --compare` sees no later file.
4. The key of the stick, `machines.key.age`. `devices/stick-<uuid>.json` holds its public half and the hash of the file; the stick, in
   `machines.key.sum`, the hash of that half, since any device writes the folder. All equal: nothing is asked, unless a device has another
   key since. No key: one is made, closed and opened by the passphrase (left empty: ten words of age). Else both are written from the key
   that it opens. With a history the key lists the devices that are in and the change that says so, and each copy holds that history:
   `claude_docs/code/modules/folder/restore.md`. That file is a commit by hand, under `held`.
5. `tar` to `age`, for the key of the stick and one of a single use, in a draft on the stick, then `sync --file-system`.
6. `dd iflag=nocache count=0` drops its pages, which it does only after a `sync` (trial): the comparison, by the key of a single
   use, reads the stick.
7. The name `machines-<day>-<change>.age`, with the day of the change, which a restore compares with a server's; with no history, the day of
   the copy alone. `sync` again. One already there first gets 16 digits after the day, a form that `restore` reads, and the
   newest keeps the day alone.
8. The copies whose change the history follows go. With no history, those of the day or before are named, with the `rm` for once the folder
   holds what they do. Any other may be newer, of a PC not heard yet: named, kept.
9. The state goes in `copied`.

- A stop, or the next copy, takes the draft away: older copies stay.
- Left out: `copied`, the `.git` file, and what a copy taken back left.
- The programs are pinned, but `findmnt`, `lsblk` and `flock`. `TAR_OPTIONS`, each `GIT_*` and the configuration of Git are not
  read.
- A key is looked for anywhere in a line, `BEGIN AGE ENCRYPTED FILE` at its start alone: each `*.sops.json` holds it.

## The state

- A hash of `hosts/`, `people/` and `flake.nix`, by `builtins.path`: the names of the three in the store.
- Not of `flake.lock`, which each update moves: a warning always there is not read.
- The warning is on `nixosConfigurations` alone, and changes no `.drv`. With no `copied`, as in the part of a server or a
  folder just taken back, it is silent.

## Tests

- `test_copy.py`: both commands of the guide, and each way they stop.
- `tests/test_template.py`: the state, the warning, the app that starts.
- Tests reset HUP and INT in the child, for `nohup`.

## Open points

- No real or corrupt stick tried.
- A second disk of btrfs or ZFS, or a server's second name, passes.
- A link of a build inside `hosts/` or `people/` keeps the warning.
- The guide takes the newest copy by its day, which may be of a PC that was behind. A stop between the two renames leaves numbered ones
  alone, and their numbers give no order.
- On a stick with permissions its user alone opens it, or `sudo`.
