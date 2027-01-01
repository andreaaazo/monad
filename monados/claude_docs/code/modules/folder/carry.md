<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a server carries the folder

Each workstation leaves its history on each server, sealed for the others, and takes theirs. The server reads none of it (ADR 0236).

| Part | What it holds |
| --- | --- |
| `server.nix` | on a server: the account, what the machine carries of `devices/`, the command `monad-files` |
| `carry.nix` | on a PC: the key that opens, the round |
| `door.nix` | the account and the port, for both |
| `program/internal/meet/` | `carry.go` the round, `server.go` one server, `seal.go` the file, `gather.go` what a restore asks |
| `program/internal/history/sealed.go` | a history in one file, and back |

## On a server

- `monad.folder.carry`, on by `roles/base.nix`. With no device there is no account.
- The account `monad-folder` has SFTP alone, by the same `sshd`, in a chroot: no link, no shell, no forward, no session (`visit.md`). It
  enters by the Ed25519 half of each device and the keys of the person, each after `restrict`, by which a repair tells them.
- `monad.folder.signers`: those halves alone, sorted, which `lib.machines` reads in `devices/`. The part of the server
  holds each in `devices/<number>.json`: no name, no key to seal, none of the tunnel.
- A new device enters, and one that went out does not, from its next update.

## How a PC finds it

- `devices/<server>.json`: `address`, a number, and `identity`, its SSH key. It comes with no question, unless it takes the place of a device, or
  holds one thing more, which Nix might read and the program does not.
- `cloud install` and `cloud mend` write it. At home `monad-files` gives it with the files of the host, by the address of who enters (`SSH_CONNECTION`). The
  `tar` on the PC names what it takes: a server writes no other file there.

## A round

1. The look asks for one, in `/run/monad-folder/carry.json`: a change, a device that comes or goes, a start, or ten minutes. With no way to a server no
   packet leaves.
2. The file: a `git bundle` under a note, a change that this device signs over the last one. age seals it for the `opens` of every other
   device and stick. A new one each day says that the device is there.
3. Its name is a hash of the key, then of the file: one listing says what is new, and tells no name.
4. It goes up under another name, synced, then renamed; then the older ones go. One of a device that is not in the folder goes after a day: it
   may be new, and this PC back after weeks.
5. Each new file is taken, three times from each server if it does not open. A server that stands still has its share of the nine minutes; one
   that floods has 256 names of devices, 256 of nobody, and 1 MiB.

## A taking, in order

1. `prlimit` stops a file past 256 MiB, and the program keeps 64 KiB of what a server complains.
2. The hash in the name, or it was cut.
3. age opens it.
4. Git reads the bundle in a history apart, with 512 MiB and two minutes of processor: a file of 300 KiB asks for 300 MiB (trial). In one
   thread: with 32, each with room of its own, it did not start (trial).
5. The note must be signed by the device that the name says. Whoever was in the folder can seal, so a seal proves nothing.
6. No object past 256 MiB: each later look would read it whole.
7. Only then `refs/devices/<name>`, unless it already holds that change.

## No name that another can change

- `/persist/keys/folder_age`: `monad-folder-opens.service`, root, makes it and shows its public half in a folder of its own: in one of the
  person, a link of theirs would lead root elsewhere.
- systemd hands it to the round already open (`OpenFile`), which gives it to age alone, as its input (Go test).
- On the server the folder of the account is in one of root, and no unit of root reads inside.

## The PC is lost

The key of the stick opens what the servers hold: `Gather` finds them in a state of the folder, takes each file as above, and gives the last
change of each device to `restore` (`claude_docs/code/modules/folder/restore.md`).

## Rejected

| Option | Why not |
| --- | --- |
| `LoadCredential` | each program of the person reads it while the round runs |
| Steps by hand | they check no signature |

## Open points

- A device that went out fills the disk of a server, or deletes, until its update.
