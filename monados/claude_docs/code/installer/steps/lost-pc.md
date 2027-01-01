<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The day the PC is lost

Four sections of `installer/README.md`: the server alone, the new PC, the files on the disk of a cloud server, the
server with no menu. The copy that they start from: `claude_docs/code/scripts/copy.md`. What each machine carries:
`claude_docs/code/modules/nix/part.md`.

## The server alone

The reserve of ADR 0195, typed on the server, from a computer that the owner trusts: it sees the password of `sudo`.

- The folder is a copy of `/etc/monad`, whose files are read-only: `--no-preserve=mode`, or Nix cannot write the lock.
  `--no-target-directory`, so that a second copy goes over the first, not inside it: to begin again, also after a lock
  left empty by a power cut (ADR 0225), is the same command. The restart takes it away: a server keeps no home.
- `nh` takes the host from the name of the machine (`get_hostname`, nh 4.5.2).
- The `person.nix` of a server is written by a program, a key a line, so `sed` takes one out. The owner's may have any form: they
  edit it.
- The owner enters again between the test and the yes: `monad-boot confirm` takes only a connection opened after the version ran
  (`claude_docs/code/modules/boot/confirm.md`).
- The version before still lets the lost key in, and comes back by itself: `monad-boot retire`, then the generations, as
  `installer repair` does (`claude_docs/code/modules/boot/retire.md`). Only when someone may have the PC: it leaves nothing to
  go back to.
- It fetches the code of monad, which the weekly cleanup takes away.

## The new PC

- The newer wins. `--skip-old-files` keeps what an installation just wrote in `/persist/monad`. Then the day of the last version
  of each server against that of the copy: one not older gives its lock, host and secrets by one `tar` through `ssh`.
  `--backup=numbered` keeps what they replace: a change never sent to a server, which then updated alone, would be lost.
- What came back is an edit until a commit by hand says that it is theirs: before, no copy holds it.
- **Never the whole `person.nix` of a server**: it has the keys alone, and `git` and `keyboards` would go. The owner writes in
  their own the keys that the server shows, less the lost one, plus the one of the new PC.
- Never the files of a server that someone got into: who was `root` there wrote them. The extraction names what it takes.
- A lost PC with monadOS stays a reader of the secrets: the steps of a stolen server take it out.
- A first version has no `key.pub`, built before the key: one of the copy may be of an installation before. So each server
  prints its own, by an `age` for which it fetches nixpkgs whole (trial).
- The servers know the second key alone until the first update from this PC: `ssh-add` lends it to `ssh` and `nh`.

## The files on the disk of a cloud server

For a server that does not start, with the copy lost or older than it: the last version holds them in `etc/monad`. Its links
are absolute, so the `tar` of that same version reads them in a `chroot`, less the person and the notes of mode and owner that
NixOS puts beside each file (`etc.nix`). The rescue system has another identity at the address of the server: kept in
`known_hosts`, it would shut the server out after the mend. `installer repair` does the same at home by itself:
`claude_docs/code/installer/program/internal/installation/repair.md`.

## No menu

- An older GRUB is in an older release: the owner names it by its tag, which holds its day, with
  `nix flake lock --override-input`, in a second folder, for that server alone. `flake update` would undo it.
- Rejected: the lock of an older copy, of any day; the two versions on the disk, both too new
  (`claude_docs/code/modules/boot/bios.md`).

## Tests

- `update-alone` types the first two sections, on a server just installed: `claude_docs/code/modules/boot/remote.md`. It makes the
  folder, starts the agent and writes the person itself. `test_remote.py` holds what it types of the second.
- `scripts/test_copy.py` types the command that opens the copy; `installer/test_lost_pc.py` the two `tar`, on files like those of a
  server and of a disk, a secret too.
- `cloud-uefi` types the third, then mends with those files: `claude_docs/code/installer/vm-test/cloud.md`.
- `iso` of nix-unit: the commands of the server alone, word for word and in order.

## Open points

- Nothing here ran on a real machine, nor from macOS.
- With no menu, steps 2 and 3 ran in a virtual machine (`cloud-mended`), and `nix flake lock` with a tag on a PC (trial).
- The person is edited by hand: a lost key left there enters again. The steps show the keys of the server first.
