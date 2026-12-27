<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer installs a server

`internal/installation/`, for a `server`: what differs from the steps of
`claude_docs/code/installer.md`.

## Before the erase

| Step | What it does |
| --- | --- |
| the stick of the key (`stick.go`) | lists the USB disks, read again at each look; never the ISO's, by `/iso` or its volume label, nor a disk of the layout |
| what the disks share | stops when a disk to erase, or the stick, holds a part of a btrfs, ZFS, RAID or LVM set that one not chosen holds too |
| the room | the system fits `systemSize` |
| the keyboard | asks the layout for this session, by the names of kbd, tried by `loadkeys`; a host says none |
| the recovery passphrase (`passphrase.go`) | shows 8 groups of 8 letters, clears the screen, asks two back, by chance; a wrong one shows it again |
| both ends of each disk | runs `monad.disks.readable` on the disks and the stick (ADR 0118) |
| the last screen (`server.go`) | each disk with its brand, size, place, number, content and use; what is not touched; what one death costs, and the time |

- LUKS and dm-integrity hide their set: with some on a disk to erase and on another, the screen says it.

## The writes

- The stick first: one that fails costs itself alone. `sfdisk` writes its table with the
  PARTUUID of the layout, 4096 random bytes go to it, and are read back past the cache
  (`iflag=direct`) through the PARTUUID, as at the start. An old stick still plugged in has it too:
  `blkid` counts them, and two stop it.
- The format gets the passphrase in `/tmp/recovery`; by `MONAD_RECOVERY_KEPT` the hook draws no other.
- `/persist/monad` holds this host's folder alone.
- `ssh-keygen` writes the identity where `monad.ssh.hostKey` reads it, before the first start.

## The last words (`reach`)

- Each ending with a server that starts gives, before the restart, its identity, the MAC of each wired
  card, and the `scp` that brings the host's folder to the PC, for a pull request with no key of the
  forge on the server. `secrets:check` reads what Git tracks, so `git add` comes first.
- No address: the installed server gets another.

## The copy between two disks (`copies.go`)

- md fills the partner's copy after the format, at 200 MB/s at most: hours for a large disk. Ctrl+C
  ends the wait, not the installation. Two equal disks have none.
- `monad-boot-mirror` writes no start on a disk still filled: `findFilled` reads which ones before
  `nixos-install`, and a start missing there is no error. After the copy `nixos-install` runs again, every
  start must read, and the log is kept again; after Ctrl+C, the server writes it.
- A restart loses a sixteenth, or all (ADR 0132).
- An array that ended its copy is read past the cache, as `array_state` says `broken` only of a clean one:
  if it does not read, the disk to copy from died, and nothing is installed. A member left `spare` says the
  same, with the ISO's stick out.
- md calls whole an array with blocks it could not copy (`bad_blocks`): an error.

## What it says when it stops

First the cause (`causes.go`): each chosen disk or stick whose `/dev` node is gone (udev removes its
link later), or that md calls faulty; the ISO's stick gone; memory that ran out (`oom_kill`, or no
room before the erase). Then what is left:

| When | What it says |
| --- | --- |
| before the stick | no disk was touched |
| while it writes the stick | the disks of the server are whole |
| after the erase began | what they held may be lost; the next run shows another passphrase, the only one that opens them |
| once a start is read back | it is installed: which stick to take out, and `reboot`; not from each disk yet, when one has no start |
| a disk died in the copy, or in the second write | the row above, and that the copy goes on by itself; begin again, when no disk that answers has a start |

- After a power cut, the ISO's first screen explains each start.
- `installer enroll`: `installation/opened.md`, beside this doc.

## Open points

- The passphrase stays in memory until power off.
- Ctrl+C in the wait: a unit test alone.
- A set whose other disk did not read goes unseen.
- A power cut in a disk's own cache is not tried: QEMU keeps each write it acknowledged.
