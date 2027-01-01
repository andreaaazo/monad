<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The room of a start partition

2 GiB on every layout, `bootSize` of `modules/disks/shared.nix` (ADR 0254). FAT32 wants 257 MiB or more on sectors of
4096 bytes: 256 give 65376 clusters, under its 65525 (`mkfs.vfat` 4.2, trial).

## What it holds at once

| Machine | Versions | When |
| --- | --- | --- |
| a PC | 7: three of the menu, the one that starts when it is older, the new one, two slots | an update after a rollback |
| a server, the cloud | 4: two slots, the one on trial, the copy that `--align` writes beside | a disk that comes back during a trial |

- Seven, by NixOS's own `install-grub.pl` and our seal: with versions of 4.3 MiB, 36 MiB pass and 35 do not (trial).
  `install-grub.pl` copies the new kernel first and deletes the old ones last; a slot is deleted, then written.
- A version is the kernel, its initrd and, on a server, the guard, each with its signature.
- Beside them: GRUB's image, three times while it is replaced, its font and the background, 7 MiB. No key is there.
  Windows may put its files there, when its setup finds it: Microsoft asks for 300 MB at most (learn.microsoft.com,
  "UEFI/GPT-based hard drive partitions"). `BESIDE` of `tests/sizes.py` counts 300 MiB.

## How large a version is

| Start, 2027-01-01 | MiB |
| --- | --- |
| `lando`, the cloud | 42.3 |
| `vader`, a PC | 48.2 |
| `r2d2`, a server | 54.0 |
| a PC with an Intel processor | 63.8 |
| a server with an Intel processor | 69.6 |
| the largest: a PC with Intel, and the driver and firmware of every disk card | 73.9 |

- The largest needs 817 MiB: 7 of 73.9, and 300.
- An NVIDIA card adds no module to the initrd (evaluated): `modules/graphics/initrd.nix` keeps each driver out.

## How it grows

In MiB, as NixOS shipped them (its cache):

| NixOS | Kernel | Intel's microcode | A start |
| --- | --- | --- | --- |
| 22.11, Linux 5.15, 2023-06 | 7.7 | 6.9 | 41.2 |
| 23.11, Linux 6.1, 2024-07 | 8.6 | 7.7 | not built |
| the pinned one, Linux 6.18, 2026-12 | 13.3 | 16.0 | between 63.8 and 73.9 |

- That start has systemd, LUKS, btrfs, Plymouth, the microcode and nine drivers of disk cards: built today it lies between
  the two of the table above. So 13 to 18% a year.
- At that pace 2 GiB fill in 7 to 10 years for the largest, 8 to 11 for a PC with Intel, 12 to 16 for a server.

## The check

- `test:host` builds the largest start of the role of each host, every disk card and Intel's microcode added, and is
  red when as many as above, and 300 MiB, pass the partition (`tests/sizes.{nix,py}`). The cloud is weighed as it
  is: its cards are virtual.
- A red means: take out of the start what it does not need. A larger `bootSize` serves only the disks formatted later.

## When it is full

What starts today still starts (`seal-test/room.nix`). Trials, the real programs in a small `/boot`:

| Where the room ends | What the switch says | What is left |
| --- | --- | --- |
| a PC, the new kernel | `cannot copy`, `No space left on device` | the signed menu and both slots, as before; but its half copy, `kernels/*.tmp`, stays, and each later update fails too, a smaller one as well, until it is deleted by hand |
| a PC, the slot | 70, from the seal | the new version starts from the signed menu; the older slot is gone |
| a server, on trial | 70 | nothing is lost; the half trial stays, and never starts |
| a server, for good | 70, each disk `failed`, with `No space left on device` above | the newest slot starts; the older one is gone from each disk, and `monad-boot-align` fails until the next switch |

## Open points

- Nothing measures the room before it writes: the older version goes first.
- A larger partition on a formatted PC, in use: btrfs, LUKS and partition 2 shrunk from the end, partition 1 made again
  after them. Tried in a virtual machine up to a clean scrub, not to a start; not on a server, where md and dm-integrity
  hold the end.
- Not counted: extra profiles of NixOS and specialisations, which no role makes.
