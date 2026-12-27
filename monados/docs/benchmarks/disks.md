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
| Programs, written | more | 706 MiB/s | 413 MiB/s | −41% |
| Programs, first read | more | 919 MiB/s | 758 MiB/s | −17% |
| Game, written | more | 473 MiB/s | 444 MiB/s | not clear |
| Game, first read | more | 369 MiB/s | 448 MiB/s | +21% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 588 MiB/s | 990 MiB/s | +68% |
| Large file, written | more | 890 MiB/s | 843 MiB/s | not clear |
| Large file, read | more | 833 MiB/s | 758 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.22 s | 3.30 s | not clear |
| CPU to read 1 GiB | less | 2.24 s | 2.23 s | not clear |
| 4 KiB random reads | more | 9748 per second | 10722 per second | not clear |
| 4 KiB random writes | more | 4668 per second | 4499 per second | not clear |
| 4 KiB read, median wait | less | 62 µs | 62 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 706 MiB/s | 435 MiB/s | −38% |
| Programs, first read | more | 919 MiB/s | 638 MiB/s | −31% |
| Game, written | more | 473 MiB/s | 442 MiB/s | not clear |
| Game, first read | more | 369 MiB/s | 467 MiB/s | not clear |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 588 MiB/s | 1176 MiB/s | +100% |
| Large file, written | more | 890 MiB/s | 559 MiB/s | −37% |
| Large file, read | more | 833 MiB/s | 722 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.22 s | 3.28 s | not clear |
| CPU to read 1 GiB | less | 2.24 s | 2.23 s | not clear |
| 4 KiB random reads | more | 9748 per second | 10084 per second | not clear |
| 4 KiB random writes | more | 4668 per second | 7038 per second | +51% |
| 4 KiB read, median wait | less | 62 µs | 62 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 147 MiB/s | 185 MiB/s | +26% |
| Programs, first read | more | 579 MiB/s | 569 MiB/s | not clear |
| Game, written | more | 137 MiB/s | 107 MiB/s | not clear |
| Game, first read | more | 218 MiB/s | 285 MiB/s | +31% |
| Written by reading the game again | less | 6.76 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 225 MiB/s | 568 MiB/s | +153% |
| Large file, written | more | 460 MiB/s | 447 MiB/s | not clear |
| Large file, read | more | 532 MiB/s | 489 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.20 s | 2.88 s | −10% |
| CPU to read 1 GiB | less | 3.61 s | 2.87 s | −20% |
| 4 KiB random reads | more | 6909 per second | 6280 per second | not clear |
| 4 KiB random writes | more | 2713 per second | 3256 per second | +20% |
| 4 KiB read, median wait | less | 163 µs | 157 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 94 MiB/s | 84 MiB/s | not clear |
| Game, first read | more | 23 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.85 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2423 fragments | −38% |
| Game save, read after that | more | 7.94 MiB/s | 14 MiB/s | +82% |
| Large file, written | more | 156 MiB/s | 137 MiB/s | −12% |
| Large file, read | more | 190 MiB/s | 182 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.66 s | 3.82 s | not clear |
| CPU to read 1 GiB | less | 3.69 s | 3.26 s | not clear |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 123 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 7963 µs | 7963 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 323 MiB/s | 404 MiB/s | +25% |
| Programs, first read | more | 347 MiB/s | 636 MiB/s | +83% |
| Game, written | more | 270 MiB/s | 414 MiB/s | +53% |
| Game, first read | more | 158 MiB/s | 286 MiB/s | +81% |
| Written by reading the game again | less | 6.82 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 305 MiB/s | 1180 MiB/s | +287% |
| Large file, written | more | 359 MiB/s | 601 MiB/s | +67% |
| Large file, read | more | 373 MiB/s | 825 MiB/s | +121% |
| CPU to write 1 GiB | less | 11 s | 5.01 s | −53% |
| CPU to read 1 GiB | less | 10 s | 3.36 s | −67% |
| 4 KiB random reads | more | 10536 per second | 9910 per second | not clear |
| 4 KiB random writes | more | 4270 per second | 4720 per second | +11% |
| 4 KiB read, median wait | less | 90 µs | 56 µs | −38% |

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-27, `31ac12d637fd`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Settings:

- `btrfs.mountOptions.@gaming` with `x-systemd.after=systemd-cryptsetup@bulk.service` (HDD as the second disk)

No result moved clearly.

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
