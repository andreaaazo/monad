<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A new key stick

`sudo monad-disks stick /dev/disk/by-id/usb-…`, `program/internal/sets/stick.go`: when the stick that lets a server start
alone breaks or is lost, it makes another, on the server in use. Design:
`claude_docs/reports/designs/2026-12-30-a-new-key-stick-for-a-server.md`.

## How it works

- `host.nix` stays: the new stick has the same PARTUUID, `monad.disks.server.stick`.
- In this order, and each step stops the ones after it:
  1. the refusals below, then each disk that is out, before the question: the stick named may be the one that opens it;
  2. when the stick has that PARTUUID already, it opens the system with it: if it opens, nothing is written;
  3. the recovery passphrase, tried on the system: whatever happens after, that way in is there;
  4. what the stick holds, by `lsblk`, with the name of its partitions, as the key of another server has no FSTYPE; then
     `erase`, typed after the question;
  5. the partition and the key are written, and the key is read back past the cache;
  6. `luksAddKey` takes the key from the stick itself: no file holds it;
  7. the system opens with the words of a start (`Layout.key`, which `look` uses too).
- The key goes on the stick before it goes in LUKS: a stick that lies changes nothing on the disks, and a cut leaves a stick
  that opens nothing, which the next run writes again. The other order, that of `rekey.go` in the installer, would leave a
  slot whose key nobody has.
- `--new-keyfile-size 4096`: with the whole partition as key, a start, which reads 4096 bytes, would not open (trial).
- From the first write it ends without its terminal, Ctrl+C too.
- **No key leaves the system**: the older sticks still open it, and the last words say so.
- The header is in the array, so md copies it on each disk in use. A disk that is out keeps the older one, and `keep`,
  which may bring it back, says to run `stick` again.

- The guide keeps it apart, at the end of a cable: who takes both reads the data (ADR 0037). The start finds
  it by its PARTUUID, at any port.

## What it refuses

- A name that is not `usb-…`, whose drivers the start has; a part of a stick; a disk of the layout, by any of its names; one
  in use, or that does not read (`unread.md`).
- Another partition with the same PARTUUID, on another device: a start could take that one. It reads the `uevent` of each
  partition, where the kernel writes the PARTUUID (`block/partitions/core.c`, 6.18.68), as `/dev/disk/by-partuuid` shows
  one alone.
- No terminal, as `keep`.
- It never asks for a blank stick: one from a shop holds FAT, and raw data pass for blank (trial).

## With the other commands

- It keeps for `status` whether the stick opened the system (`try.md`), a fault while it writes included.
- It takes the turn of `join` (`turn.md`): no update runs beside it. It does not ask whether a version is on trial, as they
  do: that server may restart by itself, and needs the stick then.
- `installer repair` writes the stick too, when a key of a person leaves (`installation/repair.md`).

## Tests

- `stick_test.go`: the order, each refusal, a fault and a closed session at each write, a stick that gives back something
  else.
- `disks-stick`: a server whose stick is gone starts by its passphrase; a FAT stick on USB becomes the new one, and the next
  start asks nothing. Another device with the same PARTUUID stops it. The older key stays.
  - Limit 20 minutes; its four functions took 4 on the PC of the user (2026-12-30).
  - Red, the product: after the last start the log says `Starting password query`, then `Guest root shell did not produce any
    data yet` until the limit (tried, with a stick that holds no key). A failed `mkfs.vfat`, `losetup` or `sgdisk` is the
    test.

## Open points

- Next, once the user says yes: `stick` closes the older keys (increment 2, one-way). Until then a lost stick opens the
  disks of the server, and each run takes one more slot of LUKS, 32 at most.
- Not tried: a real stick, a long cable.
