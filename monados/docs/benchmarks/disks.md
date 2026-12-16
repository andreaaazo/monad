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
| Space of the programs | less | 399 MiB | 271 MiB | −32% |
| Programs, written | more | 684 MiB/s | 482 MiB/s | −30% |
| Programs, first read | more | 1635 MiB/s | 1295 MiB/s | −21% |
| Game, written | more | 422 MiB/s | 430 MiB/s | not clear |
| Game, first read | more | 629 MiB/s | 729 MiB/s | +16% |
| Written by reading the game again | less | 6.82 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 700 MiB/s | 2006 MiB/s | +186% |
| Large file, written | more | 767 MiB/s | 794 MiB/s | not clear |
| Large file, read | more | 1332 MiB/s | 1246 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.05 s | 2.94 s | not clear |
| CPU to read 1 GiB | less | 1.60 s | 1.40 s | −13% |
| 4 KiB random reads | more | 15463 per second | 13890 per second | not clear |
| 4 KiB random writes | more | 5302 per second | 5234 per second | not clear |
| 4 KiB read, median wait | less | 48 µs | 47 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 271 MiB | −32% |
| Programs, written | more | 684 MiB/s | 455 MiB/s | −33% |
| Programs, first read | more | 1635 MiB/s | 1284 MiB/s | −21% |
| Game, written | more | 422 MiB/s | 425 MiB/s | not clear |
| Game, first read | more | 629 MiB/s | 733 MiB/s | +17% |
| Written by reading the game again | less | 6.82 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 700 MiB/s | 1952 MiB/s | +179% |
| Large file, written | more | 767 MiB/s | 752 MiB/s | not clear |
| Large file, read | more | 1332 MiB/s | 1288 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.05 s | 2.60 s | −15% |
| CPU to read 1 GiB | less | 1.60 s | 1.35 s | −16% |
| 4 KiB random reads | more | 15463 per second | 14010 per second | not clear |
| 4 KiB random writes | more | 5302 per second | 7608 per second | +43% |
| 4 KiB read, median wait | less | 48 µs | 47 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 271 MiB | −32% |
| Programs, written | more | 159 MiB/s | 168 MiB/s | not clear |
| Programs, first read | more | 619 MiB/s | 930 MiB/s | +50% |
| Game, written | more | 154 MiB/s | 122 MiB/s | −21% |
| Game, first read | more | 444 MiB/s | 492 MiB/s | +11% |
| Written by reading the game again | less | 6.79 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 438 MiB/s | 578 MiB/s | +32% |
| Large file, written | more | 430 MiB/s | 427 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.49 s | 2.08 s | −16% |
| CPU to read 1 GiB | less | 1.59 s | 1.11 s | −30% |
| 4 KiB random reads | more | 9398 per second | 9305 per second | not clear |
| 4 KiB random writes | more | 2981 per second | 3362 per second | +13% |
| 4 KiB read, median wait | less | 140 µs | 134 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 93 MiB/s | 100 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2405 fragments | −38% |
| Game save, read after that | more | 7.94 MiB/s | 14 MiB/s | +78% |
| Large file, written | more | 171 MiB/s | 121 MiB/s | −29% |
| Large file, read | more | 203 MiB/s | 197 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.68 s | 2.60 s | not clear |
| CPU to read 1 GiB | less | 1.59 s | 1.37 s | −14% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 123 per second | 123 per second | not clear |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 271 MiB | −32% |
| Programs, written | more | 434 MiB/s | 642 MiB/s | +48% |
| Programs, first read | more | 469 MiB/s | 1303 MiB/s | +178% |
| Game, written | more | 361 MiB/s | 617 MiB/s | +71% |
| Game, first read | more | 253 MiB/s | 625 MiB/s | +147% |
| Written by reading the game again | less | 6.73 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 401 MiB/s | 2100 MiB/s | +423% |
| Large file, written | more | 450 MiB/s | 1103 MiB/s | +145% |
| Large file, read | more | 476 MiB/s | 1585 MiB/s | +233% |
| CPU to write 1 GiB | less | 8.48 s | 3.06 s | −64% |
| CPU to read 1 GiB | less | 8.05 s | 2.06 s | −74% |
| 4 KiB random reads | more | 15929 per second | 17315 per second | not clear |
| 4 KiB random writes | more | 5049 per second | 5654 per second | +12% |
| 4 KiB read, median wait | less | 77 µs | 48 µs | −37% |

Versions: Linux 6.18.67, NixOS 27.05.20261213.39b5f66, btrfs-progs 7.3, cryptsetup 2.8.8.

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
