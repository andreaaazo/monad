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
| the room | the system fits `systemSize` |
| the keyboard | asks the layout for this session, by the names of kbd, tried by `loadkeys`; a host says none |
| the recovery passphrase (`passphrase.go`) | shows 8 groups of 8 letters, clears the screen, asks two of them back, drawn by chance; a wrong one shows it again |

- After the word `erase` it asks nothing for hours.

## The writes

- The stick first: a stick that fails costs the stick alone. `sfdisk` writes its table with the
  PARTUUID of the layout, 4096 random bytes go to it, and are read back past the cache
  (`iflag=direct`) through the PARTUUID, as the start will find them. An old stick still plugged in
  has that PARTUUID too, and the link names only one: `blkid` counts them, and two stop it.
- The format gets the passphrase in `/tmp/recovery`, and `MONAD_RECOVERY_KEPT` says that the owner
  has it: the hook neither draws another nor waits for a key. Without the file it stops, never draws.
- `/persist/monad` holds the folder of this host alone: a server gets no other machine and no person.
- `ssh-keygen` writes the identity where `monad.ssh.hostKey` reads it, before the first start.

## What it says when it stops

| When | What it says |
| --- | --- |
| before the stick | no disk was touched |
| while it writes the stick | the disks of the server are whole |
| after the erase began | what they held may be lost; the next run shows another passphrase, the only one that opens them |
| once the start is read back | it is installed: which stick to take out, and `reboot` |

- `installer enroll` cannot open a server yet: a failed enrollment of the keys never names it.

## Open points

- The passphrase stays in the memory of the ISO until it turns off.
- The fingerprint and the address of the server are not shown yet.
