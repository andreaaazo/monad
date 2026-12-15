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
| Programs, written | more | 706 MiB/s | 477 MiB/s | −32% |
| Programs, first read | more | 1591 MiB/s | 1317 MiB/s | −17% |
| Game, written | more | 425 MiB/s | 433 MiB/s | not clear |
| Game, first read | more | 631 MiB/s | 741 MiB/s | +17% |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 705 MiB/s | 1905 MiB/s | +170% |
| Large file, written | more | 814 MiB/s | 813 MiB/s | not clear |
| Large file, read | more | 1428 MiB/s | 1283 MiB/s | −10% |
| CPU to write 1 GiB | less | 2.98 s | 2.84 s | not clear |
| CPU to read 1 GiB | less | 1.57 s | 1.35 s | −14% |
| 4 KiB random reads | more | 15266 per second | 15525 per second | not clear |
| 4 KiB random writes | more | 5362 per second | 5319 per second | not clear |
| 4 KiB read, median wait | less | 48 µs | 47 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 706 MiB/s | 461 MiB/s | −35% |
| Programs, first read | more | 1591 MiB/s | 1255 MiB/s | −21% |
| Game, written | more | 425 MiB/s | 425 MiB/s | not clear |
| Game, first read | more | 631 MiB/s | 741 MiB/s | +17% |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 705 MiB/s | 1922 MiB/s | +173% |
| Large file, written | more | 814 MiB/s | 741 MiB/s | not clear |
| Large file, read | more | 1428 MiB/s | 1360 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.98 s | 2.68 s | −10% |
| CPU to read 1 GiB | less | 1.57 s | 1.31 s | −17% |
| 4 KiB random reads | more | 15266 per second | 15004 per second | not clear |
| 4 KiB random writes | more | 5362 per second | 7750 per second | +45% |
| 4 KiB read, median wait | less | 48 µs | 47 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 142 MiB/s | 168 MiB/s | +19% |
| Programs, first read | more | 622 MiB/s | 950 MiB/s | +53% |
| Game, written | more | 134 MiB/s | 119 MiB/s | −12% |
| Game, first read | more | 448 MiB/s | 506 MiB/s | +13% |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 431 MiB/s | 578 MiB/s | +34% |
| Large file, written | more | 428 MiB/s | 430 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.57 s | 2.14 s | −17% |
| CPU to read 1 GiB | less | 1.67 s | 1.08 s | −35% |
| 4 KiB random reads | more | 9256 per second | 9274 per second | not clear |
| 4 KiB random writes | more | 2965 per second | 3395 per second | +14% |
| 4 KiB read, median wait | less | 140 µs | 134 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 79 MiB/s | 85 MiB/s | not clear |
| Game, first read | more | 23 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 7.02 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2405 fragments | −38% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +78% |
| Large file, written | more | 168 MiB/s | 131 MiB/s | −22% |
| Large file, read | more | 201 MiB/s | 194 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.54 s | 2.48 s | not clear |
| CPU to read 1 GiB | less | 1.83 s | 1.21 s | −34% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 122 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 422 MiB/s | 632 MiB/s | +50% |
| Programs, first read | more | 463 MiB/s | 1317 MiB/s | +184% |
| Game, written | more | 349 MiB/s | 590 MiB/s | +69% |
| Game, first read | more | 256 MiB/s | 630 MiB/s | +146% |
| Written by reading the game again | less | 6.85 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 405 MiB/s | 2003 MiB/s | +394% |
| Large file, written | more | 448 MiB/s | 1078 MiB/s | +141% |
| Large file, read | more | 476 MiB/s | 1547 MiB/s | +225% |
| CPU to write 1 GiB | less | 8.40 s | 3.09 s | −63% |
| CPU to read 1 GiB | less | 8.09 s | 2.05 s | −75% |
| 4 KiB random reads | more | 14874 per second | 14410 per second | not clear |
| 4 KiB random writes | more | 5115 per second | 5588 per second | not clear |
| 4 KiB read, median wait | less | 77 µs | 48 µs | −38% |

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
