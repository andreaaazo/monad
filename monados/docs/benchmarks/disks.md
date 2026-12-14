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
| Programs, written | more | 532 MiB/s | 387 MiB/s | −27% |
| Programs, first read | more | 1314 MiB/s | 1054 MiB/s | −20% |
| Game, written | more | 324 MiB/s | 337 MiB/s | not clear |
| Game, first read | more | 454 MiB/s | 546 MiB/s | +20% |
| Written by reading the game again | less | 6.79 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 564 MiB/s | 1526 MiB/s | +171% |
| Large file, written | more | 578 MiB/s | 660 MiB/s | not clear |
| Large file, read | more | 830 MiB/s | 845 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.19 s | 3.61 s | not clear |
| CPU to read 1 GiB | less | 2.53 s | 1.92 s | −24% |
| 4 KiB random reads | more | 9953 per second | 9773 per second | not clear |
| 4 KiB random writes | more | 3854 per second | 3845 per second | not clear |
| 4 KiB read, median wait | less | 65 µs | 65 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 532 MiB/s | 373 MiB/s | −30% |
| Programs, first read | more | 1314 MiB/s | 1028 MiB/s | −22% |
| Game, written | more | 324 MiB/s | 330 MiB/s | not clear |
| Game, first read | more | 454 MiB/s | 550 MiB/s | +21% |
| Written by reading the game again | less | 6.79 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 564 MiB/s | 1572 MiB/s | +179% |
| Large file, written | more | 578 MiB/s | 591 MiB/s | not clear |
| Large file, read | more | 830 MiB/s | 848 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.19 s | 3.25 s | −22% |
| CPU to read 1 GiB | less | 2.53 s | 1.96 s | −23% |
| 4 KiB random reads | more | 9953 per second | 9506 per second | not clear |
| 4 KiB random writes | more | 3854 per second | 5406 per second | +40% |
| 4 KiB read, median wait | less | 65 µs | 64 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 211 MiB/s | 271 MiB/s | +29% |
| Programs, first read | more | 614 MiB/s | 876 MiB/s | +43% |
| Game, written | more | 180 MiB/s | 180 MiB/s | not clear |
| Game, first read | more | 334 MiB/s | 401 MiB/s | +20% |
| Written by reading the game again | less | 6.82 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 326 MiB/s | 577 MiB/s | +77% |
| Large file, written | more | 403 MiB/s | 405 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 578 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.50 s | 2.55 s | −27% |
| CPU to read 1 GiB | less | 2.45 s | 1.59 s | −35% |
| 4 KiB random reads | more | 6409 per second | 6340 per second | not clear |
| 4 KiB random writes | more | 2193 per second | 2559 per second | +17% |
| 4 KiB read, median wait | less | 206 µs | 196 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 108 MiB/s | 108 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.76 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2402 fragments | −39% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +78% |
| Large file, written | more | 155 MiB/s | 123 MiB/s | −21% |
| Large file, read | more | 203 MiB/s | 194 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.61 s | 2.96 s | −18% |
| CPU to read 1 GiB | less | 2.55 s | 2.24 s | −12% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 123 per second | 123 per second | not clear |
| 4 KiB read, median wait | less | 7963 µs | 7963 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 320 MiB/s | 546 MiB/s | +70% |
| Programs, first read | more | 379 MiB/s | 1106 MiB/s | +192% |
| Game, written | more | 282 MiB/s | 483 MiB/s | +71% |
| Game, first read | more | 204 MiB/s | 482 MiB/s | +137% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 330 MiB/s | 1594 MiB/s | +383% |
| Large file, written | more | 364 MiB/s | 610 MiB/s | +68% |
| Large file, read | more | 395 MiB/s | 1299 MiB/s | +229% |
| CPU to write 1 GiB | less | 10 s | 4.30 s | −58% |
| CPU to read 1 GiB | less | 9.69 s | 2.50 s | −74% |
| 4 KiB random reads | more | 11762 per second | 12963 per second | not clear |
| 4 KiB random writes | more | 3626 per second | 3966 per second | not clear |
| 4 KiB read, median wait | less | 105 µs | 67 µs | −36% |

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
