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
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 723 MiB/s | 475 MiB/s | −34% |
| Programs, first read | more | 1583 MiB/s | 1286 MiB/s | −19% |
| Game, written | more | 414 MiB/s | 432 MiB/s | not clear |
| Game, first read | more | 618 MiB/s | 721 MiB/s | +17% |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 684 MiB/s | 1981 MiB/s | +190% |
| Large file, written | more | 768 MiB/s | 729 MiB/s | not clear |
| Large file, read | more | 1346 MiB/s | 1278 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.14 s | 3.03 s | not clear |
| CPU to read 1 GiB | less | 1.62 s | 1.36 s | not clear |
| 4 KiB random reads | more | 13945 per second | 14267 per second | not clear |
| 4 KiB random writes | more | 5195 per second | 5173 per second | not clear |
| 4 KiB read, median wait | less | 49 µs | 48 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 723 MiB/s | 454 MiB/s | −37% |
| Programs, first read | more | 1583 MiB/s | 1274 MiB/s | −20% |
| Game, written | more | 414 MiB/s | 431 MiB/s | not clear |
| Game, first read | more | 618 MiB/s | 727 MiB/s | +18% |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 684 MiB/s | 1970 MiB/s | +188% |
| Large file, written | more | 768 MiB/s | 753 MiB/s | not clear |
| Large file, read | more | 1346 MiB/s | 1315 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.14 s | 2.58 s | −18% |
| CPU to read 1 GiB | less | 1.62 s | 1.32 s | −19% |
| 4 KiB random reads | more | 13945 per second | 14988 per second | not clear |
| 4 KiB random writes | more | 5195 per second | 7401 per second | +42% |
| 4 KiB read, median wait | less | 49 µs | 49 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 156 MiB/s | 175 MiB/s | +12% |
| Programs, first read | more | 617 MiB/s | 927 MiB/s | +50% |
| Game, written | more | 158 MiB/s | 119 MiB/s | not clear |
| Game, first read | more | 448 MiB/s | 488 MiB/s | not clear |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 421 MiB/s | 578 MiB/s | +37% |
| Large file, written | more | 428 MiB/s | 429 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.53 s | 2.25 s | −11% |
| CPU to read 1 GiB | less | 1.63 s | 1.13 s | −31% |
| 4 KiB random reads | more | 9175 per second | 9080 per second | not clear |
| 4 KiB random writes | more | 2878 per second | 3268 per second | +14% |
| 4 KiB read, median wait | less | 146 µs | 138 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 95 MiB/s | 100 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.85 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2402 fragments | −39% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +78% |
| Large file, written | more | 167 MiB/s | 126 MiB/s | −24% |
| Large file, read | more | 204 MiB/s | 199 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.69 s | 2.56 s | not clear |
| CPU to read 1 GiB | less | 1.34 s | 1.19 s | −11% |
| 4 KiB random reads | more | 108 per second | 94 per second | −13% |
| 4 KiB random writes | more | 123 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 443 MiB/s | 651 MiB/s | +47% |
| Programs, first read | more | 463 MiB/s | 1307 MiB/s | +182% |
| Game, written | more | 363 MiB/s | 632 MiB/s | +74% |
| Game, first read | more | 251 MiB/s | 616 MiB/s | +145% |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 402 MiB/s | 1933 MiB/s | +381% |
| Large file, written | more | 453 MiB/s | 980 MiB/s | +116% |
| Large file, read | more | 482 MiB/s | 1535 MiB/s | +219% |
| CPU to write 1 GiB | less | 8.41 s | 3.19 s | −62% |
| CPU to read 1 GiB | less | 8.03 s | 2.09 s | −74% |
| 4 KiB random reads | more | 14090 per second | 14282 per second | not clear |
| 4 KiB random writes | more | 4994 per second | 5542 per second | +11% |
| 4 KiB read, median wait | less | 78 µs | 49 µs | −37% |

Versions: Linux 6.18.67, NixOS 27.05.20261209.a349d4b, btrfs-progs 7.3, cryptsetup 2.8.8.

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
