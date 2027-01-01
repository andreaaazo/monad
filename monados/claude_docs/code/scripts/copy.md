<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The copy of the folder on a stick

`nix run path:.#copy -- <stick>`, in the folder of an owner (ADRs 0195, 0227): `scripts/copy`, given by `lib.machines`. The owner's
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
   its source, by `findmnt`, starts with `/dev/`, and is neither the one of the folder nor the one of `/`. By source and not by
   device: two subvolumes of one btrfs have two. A place not mounted would take the copy, and silence the warning.
   With a key inside, whoever guesses the passphrase would enter each server.
2. Nix gives the state of the folder: before the archive, since `tar --compare` does not see a file that comes after.
3. `tar` to `age --encrypt --passphrase`, in a draft on the stick, then `sync --file-system`.
4. `dd iflag=nocache count=0` drops its pages, which it does only after a `sync` (trial, `fincore`): the comparison reads the stick, not
   the memory. The draft is opened by the passphrase typed again.
5. The name `machines-<day>.age`, and `sync` again. One of the same day goes only now.
6. The state goes in `copied`, in the folder.

- A stop at any point takes the draft away, and the copies of before stay.
- The programs are the pinned ones, but `findmnt`. `TAR_OPTIONS` is unset: it could leave files out without a word.
- A key is looked for anywhere in a line, but `BEGIN AGE ENCRYPTED FILE` at its start alone: every `*.sops.json` holds it inside one.

## The state

- A hash of `hosts/`, `people/` and `flake.nix`, by `builtins.path`: the names of the three in the store.
- Not of `flake.lock`, which each update moves: a warning that is always there is not read. The copy holds it.
- The warning is on `nixosConfigurations` alone, and changes no `.drv` (test). With no `copied` it is silent: a server evaluates its own
  part, which has none, and so does a folder just taken back, since the copy leaves `copied` out.

## Tests

- `test_copy.py`: the command as the guide gives it, then each way it stops, with the stick and the folder as they were. The
  command of the guide that opens the copy: whole, a file already there wins, a wrong passphrase writes nothing.
- `test_folder.py`: the state, the warning that comes and goes, the app that starts.
- A test that sends HUP or INT resets them in the child first: under `nohup` they are ignored, and it hung.

## Open points

- No real stick tried, nor FAT or exFAT, nor one that corrupts: the test holds the order alone, and a stand-in answers for `findmnt`.
- A second disk of the PC passes for a stick.
- On a stick with permissions the copy is of the user of the old PC alone: another one opens it by `sudo`.
- A copy left inside the folder, or a note that quotes a key, is refused as "a key".
- `nix run nixpkgs#age`, which opens it, takes the age of that day: the test uses the pinned one.
