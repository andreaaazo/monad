<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The part of the folder that a machine carries

`/etc/monad` of each machine that `lib.machines` makes: what it is built from, so that it updates alone when the PC is lost
(ADR 0195).

## What is in it

| Place | What it holds |
| --- | --- |
| `flake.nix`, `flake.lock`, `hosts/<name>/facter.json` | the file |
| `hosts/<name>/key.pub` | the file, once it exists: the first version is built before it |
| `hosts/<name>/host.nix` | its value |
| `people/<user>/person.nix` | its value: on a workstation whole, on a server `sshKeys` alone |

- `flake-modules/hosts.nix` names each file, never a folder: a note, a secret or a file that the owner leaves there stays on the
  PC.
- `owner.pub` stays there too: the warning of the secrets judges only a person whose `owner.pub` is there, and in a part, as on an
  ISO, the keys of the other machines are missing.
- A value, by `lib.generators.toPretty`, holds no comment, which may name another machine, and what the file imports, which
  would be missing. `flake.nix` goes as it is, comments too.
- `monad.nix.part.fields` says which fields of the person a role reads: a new one stays off a server until its role names it. It
  has no default, or a role that forgot it would carry them all (`emptyValue` of `nullOr`).

## No machine without the lock

- A folder with no `flake.lock`, or no `flake.nix`, makes no machine (test): the error gives the command of the lock. Nix writes the lock, then evaluates the copy of
  the folder made before (trial), so the first machine would carry none. The same command typed again passes (trial).
- After a change of an input in `flake.nix` the first evaluation carries the lock of before, with no error, and the next one
  makes another recipe: `nix flake lock path:.` comes first. `--update` of nh writes it before the build.

## How it works

- `modules/nix/part.nix` gives each file a `mode`, 0444, so that `/etc` holds a real file: behind a link Nix refuses to read
  the flake (trial). From the files in the image of `/etc` of a server comes the recipe of the folder (trial).
- `builtins.path` takes the file alone: `lib.machines self`, unlike `./.`, gives texts that would bring the whole folder to each
  server (test).
- The part goes back with its version: after a rollback it is the older one.
- Every user of the machine reads it: disks, hardware, public halves of keys.
- The hosts of this repo have one too, by the same function, but nothing evaluates from it: their `flake.nix` needs
  `flake-modules/`.

## Tests

- `scripts/test_folder.py`, for each role: the files of the part, whole, and from them alone the same recipe. For a server, no
  word of another machine or person in all that its recipe brings.
- Its fixture writes a word of the others in each place that must not travel: a comment, an imported file, a note, a secret.
- `modules/nix/tests.nix`: values and fields, a field that the person lacks, a missing lock.

## Open points

- `/etc/monad` cannot take a new `flake.lock`. A copy keeps 0444, and Nix cannot write it (trial): the steps of the lost PC need
  `cp --recursive --no-preserve=mode`.
- The `person.nix` of a server, put over the whole one of the stick, takes `git` and `keyboards` away: those steps bring in
  `sshKeys` alone.
- A value that names a `*.sops.json` of the folder brings that file in the part, with the increment that lets a host name one: as
  text, since a path in `host.nix` would become one of the store of the PC.
- The lock of before, above: `update-remote`, once it updates from the folder, compares `/etc/monad/flake.lock` with the one there.
- `update-remote` makes its server without `lib.machines`, so no machine shows the part. `REPOSITORY` of `tests/typed.py` sees a
  `host.nix` in a folder of the store, never a lone `<hash>-host.nix`.
