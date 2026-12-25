<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# people

The data of each person, one folder `people/<name>/` each, written once for all their
machines (the user decided, ADR 0075): no logic (principle 12).

## What is here and what is in the host

- Of the person: what identifies them, `git` and `keyboards`, in `person.nix`. The rest is
  of the machine, in `hosts/` (`claude_docs/code/hosts.md`).
- Of the person too: `owner.pub`, which owns each `*.sops.json` of the folder (ADR 0076;
  `claude_docs/code/modules/secrets.md`). Their hosts say which of them they read.
- The folder is the login name, and the setting `user` of the workstation names it. A login
  apart, in each host, would be written each time.
- `keyboards` lists keyboards that go from machine to machine, never the built-in one of a
  laptop: another laptop can give its own the same name (ADR 0070 stays).

## How it works

- `contracts/person/` declares `monad.people`, a map of empty records, and `roles/people.nix`
  the fields, with the types and descriptions of the home slice: declarations merge.
- `flake-modules/hosts.nix` gives every host every person, with `_file` set to their
  `person.nix`, so an error names it. A role reads only the person that `user` names: the
  system holds nothing of another one (a test).
- `user` refuses a name with no folder, and its type keeps the pattern of a login in its
  description, for who reads the error.
- A missing field fails when a machine that reads it is built, not before: a person who only
  enters a server states no Git. `evaluate` of the tests, which reads the assertions alone,
  does not see it.
- What is stated is read whole by an assertion, also for a person nobody uses. It reads the
  definitions, not the value: reading the value would fail on each field left out. An empty
  group counts as a field, or an unknown one would pass.

## In the installer

- It asks for the host first, then for the person of a workstation: a run stopped between
  the two asks only the rest. Of the person of another role it asks nothing.
- For `user` it offers "someone new", then each folder of `people/`; it refuses a new name
  that is taken. A person who is complete is left as they are.
- "someone new" is the first, whoever is there: the test of the ISO answers by number, in a
  fork too. Its person is `tester`: a fork may have an `alice`, and the name of
  its host, `trial`, would hide a mix of the two.
- It says when a file is new: a mistyped `user` in `host.nix` shows.
- After `user` it asks `repository`, offering "another one" and those of the other
  workstations of that person, each once, with its hosts. None is taken without an answer:
  root's code comes from there (ADR 0075).
- Only a host that lacks its `repository` reads the others. One it cannot read, or with a
  malformed one, stops it by name: left out unsaid, it could be the right one. So the two
  questions come first, with no answer to lose.
- With real Nix only a trial saw that menu: in `task test:iso` the person is new.
- `schema.nix` reads a pattern in the type: `user` replaces the description, where it was.

## Changing the name

- Before the first install: the folder and the `user` of each host, together
  (`installer/README.md`).
- On an installed machine nobody could log in: `/var/lib/nixos` keeps the old account on the
  uid 1000, so userborn makes no new one (read in 1.0.1, not tried), and `root` is locked.
  The older version in the menu of GRUB brings it back.

## vader

- The placeholder of the owner, for the host of the same name: their real Git author and
  email, and no keyboard.

## Open points

- A mistyped email of the right shape passes: no test knows the right one.
- No test holds `_file`: without it an error on a person names `flake.nix`.
- A folder whose name cannot be a login (`Rossi`) passes until a host names it; the
  installer offers it, and fails at the check of the host.
- Nothing refuses a switch after a change of name: increment 4 of the design
  `claude_docs/reports/designs/2026-12-24-the-person-apart-from-the-machine.md`.
- The build message of `modules/home/desktop.nix` for a layout XKB lacks sends to the host
  for the list of keyboards too. It is part of the system, so it waits for that increment,
  the first that changes the system.
- The first role that reads `sshKeys` adds it to `roles/people.nix`; `schema.nix` of the
  installer throws on a list of text.
- The copy of the repository on a machine holds every person: open, for the first machine
  that strangers can reach.
