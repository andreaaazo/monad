<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# people

The data of each person, one folder `people/<name>/` each, written once for all their
machines (the user decided, ADR 0075): no logic (principle 12). Here they are invented
("Kept invented" of `claude_docs/code/hosts.md`).

## What is here and what is in the host

- Of the person: what identifies them, `git`, `keyboards` and `sshKeys`, in `person.nix`. The rest is
  of the machine, in `hosts/` (`claude_docs/code/hosts.md`).
- Of the person too: `owner.pub`, which owns each `*.sops.json` of the folder (ADR 0076;
  `claude_docs/code/modules/secrets.md`). Their hosts say which of them they read.
- The folder is the login name, and `user` of the host names it. A login apart, in each
  host, would be written each time.
- `sshKeys` names the devices they enter a server from, each with its public key, Ed25519
  only (ADR 0099): a lost one goes out by its name.
- `keyboards` lists keyboards that go from machine to machine, never the built-in one of a
  laptop: another laptop can give its own the same name (ADR 0070 stays).

## How it works

- `contracts/person/` declares `monad.people`, a map of records that hold `placeholder` alone, and `roles/people.nix`
  the fields, with the types and descriptions of the home slice: declarations merge.
- `flake-modules/hosts.nix` gives every host every person, with `_file` set to their
  `person.nix`, so an error names it. A role reads only the person that `user` names: the
  system holds nothing of another one (a test), and a server carries `sshKeys` alone
  (`claude_docs/code/modules/nix/part.md`).
- `user` refuses a name with no folder, and its type keeps the pattern of a login in its
  description, for who reads the error.
- A missing field fails when a machine that reads it is built, not before: a person who only
  enters a server states no Git. `evaluate` of the tests, which reads the assertions alone,
  does not see it.
- What is stated is read whole by an assertion, by `whole.nix`, also for a person nobody uses. It reads the
  definitions, not the value: reading the value would fail on each field left out. An empty
  group counts as a field, or an unknown one would pass.

## In the installer

- It asks for the host first, then for the person of a workstation: a run stopped between
  the two asks only the rest. Of the person of another role it asks nothing.
- For `user` it offers each real person, then "someone new", or with nobody real asks the
  name at once; it refuses a new name that is taken, by an invented one too. A person who is
  complete is left as they are.
- For a server only real people with a key, never someone new
  (`claude_docs/code/installer/program/internal/interview.md`).
- The test of the ISO types `tester` at once, as its folder has nobody. `test:unit` reads that from
  the ISO with Nix, as the installer does, and tries the list with `alice`.
- It says when a file is new: a mistyped `user` in `host.nix` shows.
- The ISO of a folder is not built with a wrong person in it: `installer/iso/people.nix` reads each `person.nix` by
  `whole.nix`, an invented one too, and the name of each folder by the type of `monad.users.name`. A file or a field that is missing
  passes: the installer asks it, or says who has no key.
- It reads no other host: the ISO says what the machines of a person chose, for one more to take at once
  (ADR 0237, `claude_docs/code/installer/program/internal/interview.md`).
- `schema.nix` reads a pattern in the type: `user` replaces the description, where it was.

## Changing the name

- Before the first install: the folder and the `user` of each host, together
  (`installer/README.md`).
- On an installed machine the switch is refused (`claude_docs/code/modules/users.md`), since
  nobody could log in: `/var/lib/nixos` keeps the old account on the uid 1000, so userborn
  1.0.1 makes no new one and locks the old one (trial), and `root` is locked.
- `nh os boot` and `nixos-rebuild` set the profile before the check: their version enters
  GRUB's menu at the next switch. An older one unlocks the account by its password file
  (trial).

## vader

- The person of `vader`, invented as `luke`, whose key they have.

## luke

- The person of `r2d2`, invented: `placeholder` says so. Their SSH key reads "placeholder: nobody has this key", no
  point of the curve: no signature passes. A `user` with no folder or key is told what to
  write (tests).

## Open points

- A mistyped email of the right shape passes: no test knows the right one.
- The folder on a workstation, and the stick of its ISO, hold every person: open, for the first machine
  that strangers can reach.
