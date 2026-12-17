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
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 540 MiB/s | 357 MiB/s | −34% |
| Programs, first read | more | 1280 MiB/s | 1017 MiB/s | −21% |
| Game, written | more | 319 MiB/s | 335 MiB/s | not clear |
| Game, first read | more | 440 MiB/s | 523 MiB/s | not clear |
| Written by reading the game again | less | 6.76 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 550 MiB/s | 1530 MiB/s | +178% |
| Large file, written | more | 580 MiB/s | 560 MiB/s | not clear |
| Large file, read | more | 833 MiB/s | 830 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.23 s | 3.88 s | not clear |
| CPU to read 1 GiB | less | 2.52 s | 1.99 s | −21% |
| 4 KiB random reads | more | 9964 per second | 9529 per second | not clear |
| 4 KiB random writes | more | 3668 per second | 3744 per second | not clear |
| 4 KiB read, median wait | less | 66 µs | 65 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 540 MiB/s | 349 MiB/s | −35% |
| Programs, first read | more | 1280 MiB/s | 995 MiB/s | −22% |
| Game, written | more | 319 MiB/s | 329 MiB/s | not clear |
| Game, first read | more | 440 MiB/s | 527 MiB/s | +20% |
| Written by reading the game again | less | 6.76 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 550 MiB/s | 1537 MiB/s | +179% |
| Large file, written | more | 580 MiB/s | 567 MiB/s | not clear |
| Large file, read | more | 833 MiB/s | 837 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.23 s | 3.39 s | not clear |
| CPU to read 1 GiB | less | 2.52 s | 1.98 s | −21% |
| 4 KiB random reads | more | 9964 per second | 10330 per second | not clear |
| 4 KiB random writes | more | 3668 per second | 5212 per second | +42% |
| 4 KiB read, median wait | less | 66 µs | 65 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 209 MiB/s | 291 MiB/s | +39% |
| Programs, first read | more | 614 MiB/s | 999 MiB/s | +63% |
| Game, written | more | 185 MiB/s | 181 MiB/s | not clear |
| Game, first read | more | 323 MiB/s | 393 MiB/s | +22% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 324 MiB/s | 577 MiB/s | +78% |
| Large file, written | more | 400 MiB/s | 397 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 579 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.51 s | 2.64 s | −25% |
| CPU to read 1 GiB | less | 2.45 s | 1.61 s | −34% |
| 4 KiB random reads | more | 6201 per second | 6088 per second | not clear |
| 4 KiB random writes | more | 2138 per second | 2481 per second | +16% |
| 4 KiB read, median wait | less | 214 µs | 200 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 109 MiB/s | 108 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 7.07 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2402 fragments | −39% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +78% |
| Large file, written | more | 150 MiB/s | 124 MiB/s | −17% |
| Large file, read | more | 204 MiB/s | 199 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.78 s | 2.94 s | −22% |
| CPU to read 1 GiB | less | 2.59 s | 1.88 s | −27% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 122 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 346 MiB/s | 490 MiB/s | +42% |
| Programs, first read | more | 379 MiB/s | 976 MiB/s | +157% |
| Game, written | more | 284 MiB/s | 472 MiB/s | +66% |
| Game, first read | more | 201 MiB/s | 467 MiB/s | +133% |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 333 MiB/s | 1621 MiB/s | +387% |
| Large file, written | more | 363 MiB/s | 784 MiB/s | +116% |
| Large file, read | more | 395 MiB/s | 1291 MiB/s | +227% |
| CPU to write 1 GiB | less | 10 s | 3.96 s | −62% |
| CPU to read 1 GiB | less | 9.80 s | 2.53 s | −74% |
| 4 KiB random reads | more | 9999 per second | 10914 per second | not clear |
| 4 KiB random writes | more | 3523 per second | 3872 per second | not clear |
| 4 KiB read, median wait | less | 103 µs | 80 µs | −22% |

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-17, `9bd173202ea6`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Versions:

- Linux from `6.18.67` to `6.18.68`
- NixOS from `27.05.20261209.a349d4b` to `27.05.20261216.23bf328`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Desktop, NVMe: Space of the programs | monados | 269 MiB | 209 MiB | better |
| Laptop, NVMe: Space of the programs | monados | 269 MiB | 209 MiB | better |
| SATA SSD: Space of the programs | monados | 269 MiB | 209 MiB | better |
| CPU without AES, NVMe: Space of the programs | monados | 269 MiB | 209 MiB | better |

### 2026-12-14, `dca72a4411ff`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `not recorded`: the speeds are not compared.

Settings:

- `btrfs.mountOptions.@monad` set to `["noatime", "compress=zstd:1", "nosuid", "nodev"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)
- `btrfs.mountOptions.@root` set to `["noatime", "compress=zstd:1", "nosuid", "nodev"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)

No result moved clearly.

### 2026-12-13, `383c6d5039c2`

The first result kept.
