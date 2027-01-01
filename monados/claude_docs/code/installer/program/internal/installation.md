<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer installs a server

`internal/installation/`, for a `server`: what differs from
`claude_docs/code/installer.md`. By BIOS: `installation/bios.md`.

## Before the erase

| Step | What it does |
| --- | --- |
| the stick of the key (`stick.go`) | lists the USB disks, read again at each look; never the ISO's, by `/iso` or its volume label, nor a disk of the layout |
| what the disks share | as every role: `installation/shared.md` |
| the room | the system fits `systemSize` |
| the keyboard | asks the layout for this session, by the names of kbd, tried by `loadkeys`; a host says none |
| the recovery passphrase (`passphrase.go`) | shows 8 groups of 8 letters, clears the screen, asks two back; a wrong one shows it again |
| both ends of each disk | runs `monad.disks.readable` on the disks and the stick (ADR 0118) |
| the last screen (`server.go`) | each disk with its brand, size, place, number, content and use; what is not touched; what one death costs, and the time |


## The writes

- The stick first: one that fails costs itself alone. `sfdisk` writes its table with the
  PARTUUID of the layout, 4096 random bytes go to it, and are read back past the cache
  (`iflag=direct`) through the PARTUUID, as at the start. An old stick has it too: two stop it (`blkid`).
- The format gets the passphrase in `/tmp/recovery`; by `MONAD_RECOVERY_KEPT` the hook draws no other.
- `/persist/monad/hosts/` holds this host's folder alone.
- By the last screen, the other folder's secrets win over the ISO's, whatever their time.
- gpg's agent ends at each exit: it would keep `/mnt` from a second format.
- `ssh-keygen` writes the identity where `monad.ssh.hostKey` reads it, before the first start.

## The last words (`reach`)

- Each ending with a server that starts gives its identity, the MAC of each wired
  card, and the command that brings the host's files to the owner's folder: `claude_docs/code/modules/folder/carry.md`.
- No address: the installed server gets another.

## The copy between two disks (`copies.go`)

- md fills the partner's copy after the format, at 200 MB/s at most. Ctrl+C ends the wait
  after a last look. Two equal disks have none.
- `monad-boot-mirror` writes no start on a disk still filled: `findFilled` reads which ones before
  `nixos-install`, and a start missing there is no error. After the copy `nixos-install` runs again, every
  start must read, and the log is kept again; after Ctrl+C, the server writes it.
- A restart loses a sixteenth, or all (ADR 0132).
- An array that ended its copy is read past the cache (`array_state` says `broken` only of a clean one): if
  it does not read, or a member stays `spare` with the ISO's stick out, the disk to copy from died.
- md calls whole an array with blocks it could not copy (`bad_blocks`): an error.

## What it says when it stops

First the cause (`causes.go`): each chosen disk or stick whose `/dev` node is gone (udev removes its
link later), or that md calls faulty; the ISO's stick gone; memory that ran out (`oom_kill`, or no
room before the erase); the last two order a new start only when nothing is installed. Then what is left.
Once a start was read, a server's is judged anew (`findStarts`): the start of each living disk is read
past the cache (what Ctrl+C kills had not started: it runs again), or, with the stick out, as before:

| When | What it says |
| --- | --- |
| before the stick | no disk was touched |
| while it writes the stick | the disks of the server are whole |
| after the erase began | what they held may be lost; the next run shows another passphrase, the only one that opens them |
| a start reads | it is installed: which stick to take out, and `reboot`; not from each disk yet, when one has no start |
| a disk died in the copy, or in the second write | the row above, and that the copy goes on by itself |
| no living disk has one | not installed, begin again |

- After a power cut, the ISO's first screen explains each start.
- `installer enroll` and `open`: `installation/opened.md`.

## Open points

- The passphrase stays in RAM.
- Ctrl+C in the wait: Go alone.
- The boot's keys are made here and in `core/vm.nix`. One maker, of `boot`: 45 lines away, 35 more. To weigh once `sbsign` signs.
- A superblock is read here (`internal/mirror`) and in `disks`. One reader: 77 away, 100 more.
