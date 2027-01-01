<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What each column of `disks-server` guarantees

Read from the disko scripts that the flake evaluates (`modules/disks/benchmark/server.nix`), so that a loss is not given to
the wrong cause. A part of `claude_docs/code/modules/disks.md`.

- In every column: LUKS2 with AES-XTS, the queues of dm-crypt as the kernel sets them, btrfs, one quick key.
- In every plain column: LUKS sectors as the simulated disks announce (cryptsetup, `utils_device.c`), crc32c, `relatime`; no
  compression, no discard, no dm-integrity. A bitmap of md is in both: disko says yes to mdadm.
- An HDD announces 4096 bytes, as real ones, so plain has our sectors there, in the mirror with the partner too. The NVMe announces
  512, as many real ones: there our 4096 is a gain. Rejected: 4096 on it, which would hide that gain.
- In every column of ours: sectors of 4096, `xxhash`, `noatime`.

| Table | Ours has more | Against |
| --- | --- | --- |
| One NVMe | dm-integrity with its journal, md RAID1 of one leg, zstd on the programs, discard | C: alone, integrity repairs nothing; the loss pays the disk that joins later |
| Two NVMe, the system | dm-integrity on both legs, zstd, discard | B, plain weaker: its two copies do not tell which one is right |
| Two NVMe, the fast data | discard | B: the only table with equal guarantees |
| One NVMe and its partner, an HDD | as the system, and the HDD write-mostly | B, plain weaker |
| Three HDDs, the large data | a third copy of the metadata (`raid1c3`), `autodefrag` | B, ours stronger |

## What the tables cannot say

- Which setting costs what: in each table several move at once.
- The speed of a real system: its partition is 2560 MiB here, so a journal is 20 MiB and not 64, but on two NVMe
  (`claude_docs/code/modules/disks/server.md`).
- What write-mostly gains: the NVMe in memory answers at once, so md reads from it in plain too.
- The random reads of three HDDs, so they are not measured: btrfs picks a copy by the number of the process (`volumes.c`), and fio
  gets 94 or 123 by chance.
- The random writes of an HDD partner, thirty times plain's: the journal answers from memory and writes large requests, and the
  throttle counts requests, not seeks.
- A loss of 10% turns the run red one time in twelve, one of 20% one in three (simulated on the kept runs).
