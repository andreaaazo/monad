# Disks benchmark

Written by `task bench:disks`. Each disk is formatted by the disko script of
`modules/disks/layout.nix`, and by disko with LUKS and btrfs without options.
The disks are simulated in a virtual machine: the NVMe is in memory, the SATA
SSD is held at 550 MiB/s and the HDD at 200 MiB/s and 120 operations per
second. Only the difference has a meaning. Each value is the median of 3 runs,
and a difference is shown only when it is at least 10% and the 3 runs of a
layout are all better or all worse than those of the other.

## Desktop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 269 MiB | −33% |
| Programs, written | more | 963 MiB/s | 633 MiB/s | −34% |
| Programs, first read | more | 1752 MiB/s | 1467 MiB/s | −16% |
| Game, written | more | 579 MiB/s | 597 MiB/s | not clear |
| Game, first read | more | 745 MiB/s | 826 MiB/s | +11% |
| Written by reading the game again | less | 6.82 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 847 MiB/s | 2073 MiB/s | +145% |
| Large file, written | more | 1140 MiB/s | 843 MiB/s | −26% |
| Large file, read | more | 1484 MiB/s | 1228 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.51 s | 2.59 s | not clear |
| CPU to read 1 GiB | less | 1.28 s | 1.31 s | not clear |
| 4 KiB random reads | more | 9636 per second | 8906 per second | not clear |
| 4 KiB random writes | more | 5797 per second | 5694 per second | not clear |
| 4 KiB read, median wait | less | 36 µs | 36 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 269 MiB | −33% |
| Programs, written | more | 963 MiB/s | 604 MiB/s | −37% |
| Programs, first read | more | 1752 MiB/s | 1469 MiB/s | −16% |
| Game, written | more | 579 MiB/s | 605 MiB/s | not clear |
| Game, first read | more | 745 MiB/s | 830 MiB/s | +11% |
| Written by reading the game again | less | 6.82 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 847 MiB/s | 2068 MiB/s | +144% |
| Large file, written | more | 1140 MiB/s | 736 MiB/s | −35% |
| Large file, read | more | 1484 MiB/s | 1450 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.51 s | 2.36 s | not clear |
| CPU to read 1 GiB | less | 1.28 s | 1.21 s | not clear |
| 4 KiB random reads | more | 9636 per second | 9883 per second | not clear |
| 4 KiB random writes | more | 5797 per second | 9132 per second | +58% |
| 4 KiB read, median wait | less | 36 µs | 36 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 269 MiB | −33% |
| Programs, written | more | 270 MiB/s | 473 MiB/s | +76% |
| Programs, first read | more | 620 MiB/s | 964 MiB/s | +55% |
| Game, written | more | 183 MiB/s | 203 MiB/s | +11% |
| Game, first read | more | 477 MiB/s | 512 MiB/s | not clear |
| Written by reading the game again | less | 7.04 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 385 MiB/s | 578 MiB/s | +50% |
| Large file, written | more | 488 MiB/s | 487 MiB/s | not clear |
| Large file, read | more | 581 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 1.80 s | 1.64 s | not clear |
| CPU to read 1 GiB | less | 1.33 s | 1.03 s | −23% |
| 4 KiB random reads | more | 7010 per second | 7337 per second | not clear |
| 4 KiB random writes | more | 3318 per second | 4396 per second | +32% |
| 4 KiB read, median wait | less | 101 µs | 109 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 114 MiB/s | 103 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 7.10 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2395 fragments | −39% |
| Game save, read after that | more | 7.96 MiB/s | 14 MiB/s | +82% |
| Large file, written | more | 181 MiB/s | 143 MiB/s | −21% |
| Large file, read | more | 200 MiB/s | 190 MiB/s | not clear |
| CPU to write 1 GiB | less | 1.90 s | 1.97 s | not clear |
| CPU to read 1 GiB | less | 1.58 s | 1.42 s | not clear |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 123 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 8028 µs | 8028 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 269 MiB | −33% |
| Programs, written | more | 438 MiB/s | 599 MiB/s | +37% |
| Programs, first read | more | 508 MiB/s | 1254 MiB/s | +147% |
| Game, written | more | 363 MiB/s | 526 MiB/s | +45% |
| Game, first read | more | 255 MiB/s | 569 MiB/s | +123% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 424 MiB/s | 1792 MiB/s | +323% |
| Large file, written | more | 466 MiB/s | 786 MiB/s | not clear |
| Large file, read | more | 524 MiB/s | 1304 MiB/s | +149% |
| CPU to write 1 GiB | less | 7.99 s | 3.85 s | −52% |
| CPU to read 1 GiB | less | 7.43 s | 2.26 s | −70% |
| 4 KiB random reads | more | 9412 per second | 9546 per second | not clear |
| 4 KiB random writes | more | 5159 per second | 5641 per second | not clear |
| 4 KiB read, median wait | less | 76 µs | 35 µs | −54% |

Versions: Linux 6.18.68, NixOS 27.05.20261215.0e38b80, btrfs-progs 7.3, cryptsetup 2.8.8.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-14, `dca72a4411ff`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `not recorded`: the speeds are not compared.

Settings:

- `btrfs.mountOptions.@monad` set to `["noatime", "compress=zstd:1", "nosuid", "nodev"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)
- `btrfs.mountOptions.@root` set to `["noatime", "compress=zstd:1", "nosuid", "nodev"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)

No result moved clearly.

### 2026-12-13, `383c6d5039c2`

The first result kept.
