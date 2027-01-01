<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The stick that holds the key of a server

`stick.go`, which chooses and writes it in an installation, and `rekey.go`, which gives it a new key in a repair (ADR 0156).

## Which stick

- The question lists the USB disks, read again at each look, each with its name in `/dev/disk/by-id`, which tells two equal
  ones apart; never the one of the ISO (`machine.md`), nor a disk of the layout.
- Any other left out has its reason there (`Why` of `internal/machine`), and is under NOT TOUCHED on the last screen: one
  under 1 GiB, one whose name another has too. Two equal sticks with no serial number share their name (read); with its twin
  out, a stick has it for itself. The ISO's twin has words of its own: who pulls the ISO out stops the installer.

## The first key

- `sfdisk` writes its table with the PARTUUID of the layout, 4096 random bytes go to it, and are read back past the cache
  (`iflag=direct`) through the PARTUUID, as at the start.

## One stick alone

- A start takes the stick that udev links by that PARTUUID, whichever it is. So two with the name stop an installation
  before the key is written, and a repair before the yes, then again before the key is added: in between the system is
  written, which takes minutes.
- `countKeys` asks `blkid`, which ends with 2 when nothing has the name: no stick is no fault of a repair, whose screen says
  what the disk that is out still does. One that goes away after the yes stops it.
- The stick left in gets the new key, whichever of the two it was.

## The new key

- Add, write, read back, then drop every other key. With the stick out `nocreat` stops `dd`, which would write memory
  (trial). After a cut the passphrase opens, and the next run writes the stick again.

## Tests

- `stick_test.go`: what is offered, what is named, a stick that lies or has a twin.
- `rekey_test.go`: two sticks and none, before the yes and after, the stick pulled out, a cut at each write of the keys.

## Open points

- Two equal sticks were never tried on a real PC.
- With the ISO in memory, two sticks with its label are both left out, and nothing says so: which is its own is not known.
- A stick that says 0 bytes, as a broken one, is taken for the empty slot of a card reader, and is not named.
