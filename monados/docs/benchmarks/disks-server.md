# Disks of a server benchmark

Written by `task bench:disks-server`. Each server is formatted by the disko
script of `modules/disks/server.nix`. "Plain NixOS" is disko with the same
encryption and copies, and no options; "One NVMe" and "One HDD" are disko with
LUKS and btrfs on that disk alone. The disks are simulated in a virtual machine:
the NVMe are in memory. While it is measured, not while it is formatted, each
HDD is held at 200 MiB/s and 120 operations per second.
Each encrypted volume has one quick key, as no real server has: a key only opens
its volume.
To empty the cache of a disk costs nothing here, and time on a real one: a
layout that does it more often looks better than it is, most of all in the
synced writes. Only the difference has a meaning. Each value is the median of 3
runs, and a difference counts only when it is at least 10% and the 3 runs of a
layout are all better or all worse than those of the other.

## One NVMe

| Measure | Better | One NVMe | monados | Against One NVMe | Share of one disk |
| --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 494 MiB/s | 331 MiB/s | −33% | 67% |
| Programs, first read | more | 1293 MiB/s | 852 MiB/s | −34% | 66% |
| Large file, written | more | 409 MiB/s | 302 MiB/s | not clear | 74% |
| Large file, read | more | 810 MiB/s | 743 MiB/s | not clear | 92% |
| CPU to write 1 GiB | less | 4.23 s | 5.39 s | not clear | 127% |
| CPU to read 1 GiB | less | 2.58 s | 2.86 s | +11% | 111% |
| 4 KiB random reads | more | 9755 per second | 9100 per second | not clear | 93% |
| 4 KiB random writes | more | 3598 per second | 3397 per second | not clear | 94% |
| 4 KiB read, median wait | less | 70 µs | 130 µs | +85% | 185% |
| 4 KiB writes, each synced | more | 758 per second | 622 per second | −18% | 82% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 494 MiB/s | 420 MiB/s | 310 MiB/s | −26% | 63% |
| Programs, first read | more | 1293 MiB/s | 1146 MiB/s | 890 MiB/s | −22% | 69% |
| Large file, written | more | 409 MiB/s | 492 MiB/s | 366 MiB/s | not clear | 90% |
| Large file, read | more | 810 MiB/s | 791 MiB/s | 740 MiB/s | not clear | 91% |
| CPU to write 1 GiB | less | 4.23 s | 4.77 s | 6.21 s | not clear | 147% |
| CPU to read 1 GiB | less | 2.58 s | 2.64 s | 2.90 s | not clear | 112% |
| 4 KiB random reads | more | 9755 per second | 9888 per second | 9021 per second | not clear | 92% |
| 4 KiB random writes | more | 3598 per second | 3289 per second | 3688 per second | +12% | 102% |
| 4 KiB read, median wait | less | 70 µs | 68 µs | 132 µs | +94% | 188% |
| 4 KiB writes, each synced | more | 758 per second | 714 per second | 522 per second | −27% | 69% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 409 MiB/s | 450 MiB/s | 505 MiB/s | +12% | 123% |
| Large file, read | more | 810 MiB/s | 827 MiB/s | 823 MiB/s | not clear | 102% |
| CPU to write 1 GiB | less | 4.23 s | 5.45 s | 3.92 s | −28% | 93% |
| CPU to read 1 GiB | less | 2.58 s | 2.57 s | 2.01 s | −22% | 78% |
| 4 KiB random reads | more | 9755 per second | 9807 per second | 10265 per second | not clear | 105% |
| 4 KiB random writes | more | 3598 per second | 3348 per second | 3449 per second | not clear | 96% |
| 4 KiB read, median wait | less | 70 µs | 69 µs | 68 µs | not clear | 97% |
| 4 KiB writes, each synced | more | 758 per second | 726 per second | 752 per second | not clear | 99% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 104 MiB/s | 108 MiB/s | 63 MiB/s | −42% | 61% |
| Programs, first read | more | 200 MiB/s | 1153 MiB/s | 862 MiB/s | −25% | 431% |
| Large file, written | more | 151 MiB/s | 137 MiB/s | 62 MiB/s | −55% | 41% |
| Large file, read | more | 198 MiB/s | 806 MiB/s | 788 MiB/s | not clear | 399% |
| CPU to write 1 GiB | less | 3.50 s | 4.68 s | 5.44 s | +16% | 155% |
| CPU to read 1 GiB | less | 2.56 s | 2.58 s | 2.79 s | not clear | 109% |
| 4 KiB random reads | more | 108 per second | 10481 per second | 9213 per second | −12% | 8551% |
| 4 KiB random writes | more | 123 per second | 122 per second | 3763 per second | +2984% | 3072% |
| 4 KiB read, median wait | less | 7963 µs | 68 µs | 134 µs | +97% | 2% |
| 4 KiB writes, each synced | more | 30 per second | 24 per second | 43 per second | +79% | 146% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 151 MiB/s | 83 MiB/s | 75 MiB/s | not clear | 49% |
| Large file, read | more | 198 MiB/s | 204 MiB/s | 204 MiB/s | not clear | 103% |
| CPU to write 1 GiB | less | 3.50 s | 6.33 s | 4.78 s | −24% | 137% |
| CPU to read 1 GiB | less | 2.56 s | 2.52 s | 2.27 s | not clear | 89% |
| 4 KiB random reads | more | 108 per second | 108 per second | 94 per second | −12% | 87% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7963 µs | 7963 µs | 7897 µs | not clear | 99% |
| 4 KiB writes, each synced | more | 30 per second | 41 per second | 41 per second | not clear | 137% |

## Three HDDs, the large data on RAID5

| Measure | Better | One HDD | monados | RAID5 | Against monados | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 151 MiB/s | 75 MiB/s | 9.17 MiB/s | −88% | 6% |
| Large file, read | more | 198 MiB/s | 204 MiB/s | 45 MiB/s | −78% | 23% |
| CPU to write 1 GiB | less | 3.50 s | 4.78 s | 12 s | +159% | 354% |
| CPU to read 1 GiB | less | 2.56 s | 2.27 s | 3.25 s | +43% | 127% |
| 4 KiB random reads | more | 108 per second | 94 per second | 317 per second | +237% | 294% |
| 4 KiB random writes | more | 123 per second | 123 per second | 54 per second | −56% | 44% |
| 4 KiB read, median wait | less | 7963 µs | 7897 µs | 4882 µs | −38% | 61% |
| 4 KiB writes, each synced | more | 30 per second | 41 per second | 7.41 per second | −82% | 25% |

## Losses

What is 10% or more worse than plain NixOS, and what is below its share of the
speed of one disk: 90% of its reads, and 90% of its writes, or 45% where the
journal of dm-integrity writes each block twice. Space, CPU and waits have no
share.

- One NVMe: Programs, written, −33% against plain NixOS
- One NVMe: Programs, first read, −34% against plain NixOS
- One NVMe: CPU to read 1 GiB, +11% against plain NixOS
- One NVMe: 4 KiB read, median wait, +85% against plain NixOS
- One NVMe: 4 KiB writes, each synced, −18% against plain NixOS
- One NVMe: Programs, first read, 66% of one disk, below 90%
- Two NVMe, the system: Programs, written, −26% against plain NixOS
- Two NVMe, the system: Programs, first read, −22% against plain NixOS
- Two NVMe, the system: 4 KiB read, median wait, +94% against plain NixOS
- Two NVMe, the system: 4 KiB writes, each synced, −27% against plain NixOS
- Two NVMe, the system: Programs, first read, 69% of one disk, below 90%
- One NVMe and its partner, an HDD: Programs, written, −42% against plain NixOS
- One NVMe and its partner, an HDD: Programs, first read, −25% against plain NixOS
- One NVMe and its partner, an HDD: Large file, written, −55% against plain NixOS
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +16% against plain NixOS
- One NVMe and its partner, an HDD: 4 KiB random reads, −12% against plain NixOS
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +97% against plain NixOS
- One NVMe and its partner, an HDD: Large file, written, 41% of one disk, below 45%
- Three HDDs, the large data: 4 KiB random reads, −12% against plain NixOS
- Three HDDs, the large data: Large file, written, 49% of one disk, below 90%
- Three HDDs, the large data: 4 KiB random reads, 87% of one disk, below 90%

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-25, `5163b24fadef`

The first result kept.
