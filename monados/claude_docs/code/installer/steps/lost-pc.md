<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The day the PC is lost

Five sections of `installer/README.md`. The copy that they start from: `claude_docs/code/scripts/copy.md`. What each machine carries:
`claude_docs/code/modules/nix/part.md`.

## The server alone

The reserve of ADR 0195, typed on the server, from a computer that the owner trusts: it sees the password of `sudo`.

- The folder is a copy of `/etc/monad`, whose files are read-only: `--no-preserve=mode`, or Nix cannot write the lock.
  `--no-target-directory`, so that to begin again is the same command. The restart takes it away.
- First the account of the sealed copies is shut (`claude_docs/code/modules/folder/servers.md`), and nothing deleted: the newest copy of the
  folder may be there, in the last file of the lost PC too.
- `nh` takes the host from the name of the machine (`get_hostname`, nh 4.5.2).
- The `person.nix` of a server is written by a program, a key a line, so `sed` takes one out. The owner edits theirs.
- `devices/` goes whole, as it names nobody. The next update brings back who is in.
- The owner enters again between the test and the yes: `monad-boot confirm` takes only a connection opened after the version ran
  (`claude_docs/code/modules/boot/confirm.md`).
- The version before still lets the lost key in, and comes back by itself: `monad-boot retire`, then the generations, as
  `installer repair` does (`claude_docs/code/modules/boot/retire.md`). Only when someone may have the PC: it leaves nothing to
  go back to.

## The new PC

- The newer wins. `--skip-old-files` keeps what an installation just wrote in `/persist/monad`. Then the day of the last version
  of each server against that of the copy: one not older gives its files.
- What came back is an edit until a commit by hand: before, no copy holds it.
- The `person.nix` of a server has the keys alone: the owner writes in their own those that it shows, less the lost one, plus the
  one of the new PC.
- Never the files of a server that someone got into. A restart empties the home that the lost key wrote in (`update-alone`).
- A lost PC with monadOS reads the secrets until the steps of a stolen server take it out.
- A first version has no `key.pub`, built before the key: one of the copy may be of an installation before. So each server
  prints its own, by an `age` for which it fetches nixpkgs whole (trial).
- The servers know the second key alone until the first update from this PC: `ssh-add` lends it to `ssh` and `nh`.

## The files of a server

For an installation, a lost PC, a repair from a plain `iso`.

- **Its host alone**, by `--to-command`, which makes no link (ADR 0257). `--backup=numbered` keeps what it replaces, as a change
  never sent there, or a machine of the same name.
- First `monad-files`: where the server is, and its `key.pub`, which the first version lacks. All else from `/etc/monad`, which root owns:
  `/persist/monad` is of whoever enters as the person. By name, as older servers give all of it.

## The files on the disk of a cloud server

For a server that does not start, with the copy lost or older than it: the last version holds them in `etc/monad`. Its links
are absolute, so the `tar` of that same version reads those of the host in a `chroot`, less the notes of mode and owner that
NixOS puts beside each file (`etc.nix`). The rescue system has another identity at the address of the server: kept in
`known_hosts`, it would shut the server out after the mend. `installer repair` does the same at home:
`claude_docs/code/installer/program/internal/installation/repair.md`.

## No menu

- An older GRUB is in an older release: the owner names it by its tag, which holds its day, with
  `nix flake lock --override-input`, in a second folder, for that server alone. `flake update` undoes it.
- Rejected: the lock of an older copy; the two versions on the disk, both too new
  (`claude_docs/code/modules/boot/bios.md`).

## Tests

- `update-alone` types the first three sections, on a server just installed: `claude_docs/code/modules/boot/remote.md`. It makes the
  folder, starts the agent, writes the person, and leaves `monad-files` to `folder-carry`. `test_remote.py` holds what it
  types of the second and third.
- `scripts/test_copy.py` types the command that opens the copy; `installer/test_lost_pc.py` the three `tar`, on true
  files and on false ones.
- `cloud-uefi` types the fourth, then mends with those files: `claude_docs/code/installer/vm-test/cloud.md`.
- `iso` of nix-unit: the commands of the server alone, in order.

## Open points

- Never tried on a real machine, nor from macOS. With no menu, steps 2 and 3 ran in a virtual machine (`cloud-mended`).
- The person is edited by hand: a lost key left there enters again. The steps show the keys of the server first.
