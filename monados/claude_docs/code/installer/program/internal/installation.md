<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer installs a server

`internal/installation/`, on a host whose role is `server`: what differs from the steps of
`claude_docs/code/installer.md`. The plan carries the layout as `host.nix` writes it: the program
never works out a second one.

## Before the erase

| Step | What it does |
| --- | --- |
| the stick of the key (`stick.go`) | lists the USB disks, read again at each look; never the ISO's, by `/iso` or its volume label, nor a disk of the layout |
| what the disks share | stops when a disk to erase, or the stick, holds a part of a btrfs, ZFS, RAID or LVM set that one not chosen holds too |
| the room | the system fits `systemSize` |
| the keyboard | asks the layout for this session, by the names of kbd, tried by `loadkeys`; a host says none |
| the recovery passphrase (`passphrase.go`) | shows 8 groups of 8 letters, clears the screen, asks two of them back, drawn by chance; a wrong one shows it again |
| both ends of each disk | runs `monad.disks.readable` on the disks and the stick (ADR 0118) |
| the last screen (`server.go`) | each disk with its brand, size, place, number, what it holds and what it becomes; what is not touched; what one death costs, and the time |

- After the word `erase` it asks nothing for hours.
- A disk not chosen is on the last screen too: an owner sees that it stays.
- Locked files (LUKS, dm-integrity) hide their set: when a disk to erase, or the stick, and one not
  touched both hold some, the screen says what is lost if the two worked together.
- The words on the losses are those of the layout they accepted (`Ends`), measured again on these
  disks.

## The writes

- The stick first: a stick that fails costs the stick alone. `sfdisk` writes its table with the
  PARTUUID of the layout, 4096 random bytes go to it, and are read back past the cache
  (`iflag=direct`) through the PARTUUID, as the start will find them. An old stick still plugged in
  has that PARTUUID too, and the link names only one: `blkid` counts them, and two stop it.
- The format gets the passphrase in `/tmp/recovery`, and `MONAD_RECOVERY_KEPT` says that the owner
  has it: the hook neither draws another nor waits for a key. Without the file it stops, never draws.
- `/persist/monad` holds the folder of this host alone: a server gets no other machine and no person.
- `ssh-keygen` writes the identity where `monad.ssh.hostKey` reads it, before the first start.

## The copy between two disks

- md fills the partner's copy after the format, at most at 200 MB/s: hours for a large disk. The
  installer waits and says how far each array is.
- A restart loses at most a sixteenth of it, which is how often md notes where it is: cut at 33%,
  the copy was at 36% twenty seconds into the start (trial). It begins again only for a disk that the
  start does not find in time (ADR 0132). The screen promises that it goes on, true in both.
- Waiting is the default all the same: who has left finds two copies. Ctrl+C ends the wait, not the
  installation; the screen says that until then the death of one disk can lose all.
- An array that lacks a copy and copies nothing, or has blocks md could not copy (`bad_blocks`, which
  md calls whole all the same), is an error.
- Two equal disks have no copy to wait for: the format writes both.

## What it says when it stops

| When | What it says |
| --- | --- |
| before the stick | no disk was touched |
| while it writes the stick | the disks of the server are whole |
| after the erase began | what they held may be lost; the next run shows another passphrase, the only one that opens them |
| once the start is read back | it is installed: which stick to take out, and `reboot` |
| the copy stopped | it holds one copy: check the cables, install again, then replace the disk |

- `installer enroll` cannot open a server yet: a failed enrollment of the keys never names it.

## Open points

- The passphrase stays in the memory of the ISO until it turns off.
- A set whose other disk shows nothing at all (it did not read) is not seen.
- The fingerprint and the address of the server are not shown yet.
