<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The day the PC is lost

"Start Again on a New PC" of `installer/README.md`. The copy that it starts from:
`claude_docs/code/scripts/copy.md`. What each machine carries: `claude_docs/code/modules/nix/part.md`.

## The new PC

- The newer wins. `--skip-old-files` keeps what an installation just wrote in `/persist/monad`. Then the day of the last version
  of each server, which its profile holds, against that of the copy: a server not older gives its lock, its host and its
  secrets by one `tar` through `ssh`. `--backup=numbered` keeps what they replace: a change copied and never sent to a server, which
  then updated alone, would be lost. Rejected: a `diff`, which always speaks, since a server carries the value of `host.nix`, in another form.
- **Never the whole `person.nix` of a server**: it has the keys alone, and `git` and `keyboards` would go. The owner writes in
  their own the keys that the server shows, less the lost one, plus the one of the new PC.
- Never the files of a server that someone got into: who was `root` there wrote them. The extraction names what it takes.
- A lost PC with monadOS stays a reader of the secrets: the steps of a stolen server take it out.
- A first version has no `key.pub`, built before the key: one of the copy may be of an installation before. So each server
  prints its own.
- The servers know the second key alone until the first update from this PC: `ssh-add` lends it to `ssh` and `nh`.

## Tests

- `scripts/test_copy.py` types the command that opens the copy; `scripts/test_lost_pc.py` runs the `tar`, on files like those of a
  server, a secret too.

## Open points

- The other steps were never typed, nor on a real machine: a virtual machine that types them, and the update of a server
  without the PC from its own files, come next. Until then that section sends here.
- The person is edited by hand: a lost key left there enters again. The steps show the keys of the server first.
