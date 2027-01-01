<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a server carries the folder

Each workstation leaves its history on each server, sealed for the others, and takes theirs. The server reads none of it (ADR 0236). No unit starts a round yet, and no server lets a PC in.

| Part | What it holds |
| --- | --- |
| `carry.nix` | the key that opens |
| `door.nix` | the account and the port, for both |
| `program/internal/meet/` | `carry.go` the round, `server.go` one server, `seal.go` the file |
| `program/internal/history/sealed.go` | a history in one file, and back |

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

## Rejected

| Option | Why not |
| --- | --- |
| `LoadCredential` | each program of the person reads it while the round runs |
| Steps by hand | they check no signature |

## Open points

- A device that went out fills the disk of a server, or deletes, until its update.
