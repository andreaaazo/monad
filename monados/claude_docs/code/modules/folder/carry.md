<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a server carries the folder

Each workstation leaves its history on each server, sealed for the others (ADR 0236).

| Part | What it holds |
| --- | --- |
| `server.nix` | on a server: the account, what the machine carries of `devices/`, the command `monad-files` |
| `carry.nix` | on a PC: the key that opens, the round |
| `door.nix` | the account and the port |
| `program/internal/meet/` | `carry.go` the round, `server.go` one server, `seal.go` the file, `gather.go` what a restore asks |
| `program/internal/history/sealed.go` | a history in a file |

## On a server

- `monad.folder.carry`, on by `roles/base.nix`. With no device the account stays: a restore enters it by the second key.
- The account `monad-folder` has SFTP alone, by the same `sshd`, in a chroot: no link, no shell, no forward, no login (`visit.md`). It
  enters by each device's Ed25519 half and the person's keys, after `restrict`, which a repair reads.
- `monad.folder.signers`: those halves alone, which `lib.machines` reads in `devices/`. The part of the server
  holds each in `devices/<number>.json`: no name, no key to seal, none of the tunnel.
- A new device enters, and one that went out does not, from its next update.

## How a PC finds it

- `devices/<server>.json`: `address`, a number, and `identity`, its SSH key. It comes with no question, unless it replaces a device, or
  holds one thing more, which Nix might read.
- `cloud install` and `cloud mend` write it. At home `monad-files` gives it with the files of the host, by the address of who enters (`SSH_CONNECTION`). The
  `tar` on the PC keeps what it replaces.

## A round

1. The look asks for one, in `/run/monad-folder/carry.json`: a change, a device that comes or goes, a start, ten minutes. With no way to one
   nothing leaves.
2. The file: a `git bundle` under a note, a change signed over the last one. age seals it for the `opens` of every other
   device and stick. A new one each day says: it is there.
3. Its name is a hash of the key, then of the file: a listing tells what is new.
4. It goes up under another name, synced, then renamed; then older ones go. Its last one goes once nobody else opens it, one of no device after
   a day; neither, as it may be the last copy, with the history gone or while a file of `devices/` does not read.
5. Each new file is taken. One that does not open has three tries a day from each server. What this PC lacks, a
   key, room in the history or 1 GiB on the disk, is told from facts, never by a program's words; once mended, each has its tries again.
6. What fails is the server's, but a file that `sftp` cannot write: it ends with 1 then, with 255 when one goes (trial). One that
   stands still has its share of nine minutes; one that floods, 256 names of devices, 256 of nobody, 1 MiB.

## A taking, in order

1. `prlimit` stops a file past 256 MiB, and the program keeps 64 KiB of its complaints.
2. The hash in the name, or it was cut.
3. age opens it.
4. Git reads the bundle in a history apart, with 512 MiB and two minutes of processor: a file of 300 KiB asks for 300 MiB. In one
   thread: with 32 it did not start.
5. The note must be signed by the device that the name says. Whoever was in the folder can seal.
6. No object past 256 MiB: each look reads it.
7. Only then `refs/devices/<name>`, unless it holds that change.

## No name that another can change

- `/persist/keys/folder_age`: `monad-folder-opens.service`, root, makes it and shows its public half in a folder of its own: in the
  person's, a link would lead root.
- systemd hands it to the round open (`OpenFile`), for age alone.
- On the server the account's folder is in one of root, and no unit of root reads inside.

## The PC is lost

The key of the stick opens what the servers hold: `Gather` takes each file as above (`restore.md`).

## Rejected

| Option | Why not |
| --- | --- |
| `LoadCredential` | the person's programs read it during the round |
| Steps by hand | no signature checked |

## Open points

- A device that went out fills the disk of a server, or deletes, until its update.
- A program killed for memory uses a try, for a day.
- A device whose file does not read opens no newer copy, and the older goes: nothing is lost while this PC or another is there.
