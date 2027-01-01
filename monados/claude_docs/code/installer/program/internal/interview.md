<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the installer asks

`internal/interview/` asks what a file does not say (`claude_docs/code/installer.md`). For a
server the disks are one question, `role.server.disks`, whose answer is worked out
(`claude_docs/code/installer/program/internal/layout.md`). The ISO leaves out the role cloud, by `elsewhere` of
`schema.nix`.

The role is asked first, since what the machine must have and who may be offered depend on it; then `user`,
another machine of theirs, the settings of the role and `timeZone`. A question has the path of its field for title.
A zone, or a layout, is a file of its `folders`: a folder there is none.
A `role` in the file that is not one known name with its settings is refused before any question (`settleRole`): read as
no server, it would let in who has no key.

## What another machine of the person has (`choices.go`)

- One question in place of six (ADR 0237): a line for each set, then "ask me each".
- A set gives only what `host.nix` does not say and the role has. One with an unknown value is left out; so is one
  that answers less than another.
- Those of a machine with a battery like this one come first.
- When one answer is all they give, no list comes: a text says what Enter alone takes, and what the others have.
- Only an ISO holds them. A host with a value missing or wrong is left out with a warning; a file that is no Nix stops
  the ISO.

## What a server needs (`needs.go`)

- Once the role is a server, before its first question, all that the machine lacks is said at
  once, beside what was found (H14), and the installer stops; also with a whole
  `host.nix`:

  | Part | Least |
  | --- | --- |
  | processor | Intel or AMD, 2 threads |
  | memory | 4 GB installed: more than 2.5 GiB of `MemTotal`, as graphics can keep up to one, and Linux some |
  | disk | one of 40 GB (`layout.Least`) |
  | network | one card for a cable, with a driver |

- By BIOS a disk that it may start too, and a workstation is refused: `installation/bios.md`.
- A disk controller with no driver is named beside the disks left out, for a workstation too:
  its disks are missing from the list, not from the machine.

## Who enters a server (`entrant.go`)

- Only a real person with an SSH key is offered, each key by the number that `ssh-keygen -l` gives,
  which the owner compares on their own computer: a wrong key locks them out, or lets someone
  else in.
- Who is already in `host.nix` is shown with the same numbers, and nothing is asked.
- Nobody left, no key, or one that cannot be read, stops it before the disks, with the steps: the key in
  `person.nix`, a new ISO. The program writes no key: typed by hand, one would be wrong.

## The disk of a cloud server (`cloud.go`)

- `role.cloud.disk` is asked by the place of the disk, `/dev/disk/by-path/pci-…`, the longest name that the
  contract takes: a serial number would name the machine. No kind is asked.
- One under 40 GB, or with no place of its own on the PCI bus, is named beside the list.
- A place in `host.nix` stays while such a disk is there. Else the provider moved it: the screen says so, and asks.
- Who enters is asked as for a server; with nobody, the last step is the same command again, not a new ISO.

## The kind of a disk (`facts.go`)

- Each chosen disk whose kind Linux cannot be sure of has its question, hard disk or SSD, with what
  it says of itself and how a person tells. No answer by Enter alone: it would be a guess. For a
  workstation too.
- A `type` already written for such a disk is the owner's answer, and is kept. A disk chosen
  again loses the one of the disk before.

## The disks already in `host.nix` (`written.go`)

- A layout already written is the owner's, and is kept when this machine can hold it. No disk at all,
  or one that is missing, named twice, of another kind than the machine is sure of, or with no room: the screen
  says which, and all the disks are chosen again, since each one decides what the others hold. A key that no layout
  has stops the installer: without the disks in the file it works them out again (ADR 0259).

## The disks (`server.go`)

- The owner chooses the disks, says the kinds in doubt, then chooses between speed and room when
  there are two ways (ADR 0138), then reads what each disk will hold and says yes, or chooses
  again.
