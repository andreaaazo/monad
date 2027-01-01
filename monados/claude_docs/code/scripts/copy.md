<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The copy of the folder on a stick

`nix run path:.#copy -- <stick>`, in the folder of an owner (ADRs 0195, 0227, 0239): `scripts/copy`, given by `lib.machines`; a
workstation runs it by itself: `claude_docs/code/modules/folder/stick.md`. The owner's
steps: "Copy Your Folder to a Stick" of `installer/README.md`. How it comes back:
`claude_docs/code/installer/steps/lost-pc.md`.

## Files

| File | What it holds |
| --- | --- |
| `scripts/copy` | the command |
| `scripts/folder.bash` | that the current folder is one of an owner, with no private key in it; the command of the secrets sources it too |
| `flake-modules/copy.nix` | `copyOf`: the app, the state, and the warning |
| `scripts/test_copy.py` | real age, on a terminal |

## The order

1. It refuses all it can before it writes: another folder, monad's own code, a private key in the folder, and a stick that is none:
   its source, by `findmnt`, starts with `/dev/`, and is neither that of the folder nor that of `/`: by device, two subvolumes of
   one btrfs have two. A place not mounted would take the copy, and silence the warning.
2. What it copies: with a history (`claude_docs/code/modules/folder/program.md`) the last change given, taken out beside the folder, so half
   an edit, or a machine deleted by mistake, never replaces a good copy; and the file of the stick, which joins the history after. An edit
   left out is said, but for the links of a build. With none: as it is.
3. Nix gives its state, before the archive: `tar --compare` sees no later file.
4. The key of the stick, `machines.key.age`. `devices/stick-<uuid>.json` holds its public half and the hash of the file. Both equal: nothing
   is asked, with no terminal, unless a device has another key since. No key: one is made, closed by the passphrase, and opened by it. A key
   not known here: the passphrase gives its public half. With a history the key lists the devices that are in and the change that says so,
   and each copy holds that history: `claude_docs/code/modules/folder/restore.md`. There that file is a commit by hand, under its hold,
   `held`.
5. `tar` to `age`, for the key of the stick and one of a single use, in a draft on the stick, then `sync --file-system`.
6. `dd iflag=nocache count=0` drops its pages, which it does only after a `sync` (trial, `fincore`): the comparison, by the key of a single
   use, reads the stick.
7. The name `machines-<day>-<change>.age`, with the day of the change, which a restore compares with a server's; with no history, the day of
   the copy alone. `sync` again. One of that day already there first gets 16 digits after the day, a form that `restore` reads, and the
   newest keeps the day alone, as the guide says. A time would need the same zeros.
8. The copies whose change the history follows go. With no history, those of the day or before are named, with the `rm` for once the folder
   holds what they do, as a machine deleted by mistake. Any other may be newer, of a PC not heard yet or lost: named, to be kept.
9. The state goes in `copied`.

- A stop takes the draft away, and the copies of before stay. One that a pull left goes at the next.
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

- `test_copy.py`: the two commands of the guide, then each way they stop, with the stick and the folder as they were. A restore,
  then the next copy.
- `test_folder.py`: the state, the warning, the app that starts.
- A test resets HUP and INT in the child: under `nohup` it hung.

## Open points

- No real stick tried, nor a corrupt one.
- By hand a second disk passes for one.
- A link of a build inside `hosts/` or `people/` keeps the warning.
- The guide takes the newest copy by its day, which may be of a PC that was behind.
- On a stick with permissions its user alone opens it, or `sudo`.
- `nix run nixpkgs#age` is the age of that day.
