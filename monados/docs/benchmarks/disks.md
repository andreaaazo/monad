# Disks benchmark

Written by `task bench:disks`. Each disk is formatted by the disko script of
`modules/disks/workstation.nix`, and by disko with LUKS and btrfs without
options.
The disks are simulated in a virtual machine: the NVMe is in memory, the SATA
SSD is held at 550 MiB/s and the HDD at 200 MiB/s and 120 operations per
second. Only the difference has a meaning. Each value is the median of 3 runs,
and a difference is shown only when it is at least 10% and the 3 runs of a
layout are all better or all worse than those of the other.

## Desktop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 277 MiB | −33% |
| Programs, written | more | 556 MiB/s | 379 MiB/s | −32% |
| Programs, first read | more | 1294 MiB/s | 1059 MiB/s | −18% |
| Game, written | more | 327 MiB/s | 336 MiB/s | not clear |
| Game, first read | more | 461 MiB/s | 559 MiB/s | +21% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 571 MiB/s | 1591 MiB/s | +179% |
| Large file, written | more | 599 MiB/s | 636 MiB/s | not clear |
| Large file, read | more | 1152 MiB/s | 1158 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.01 s | 3.73 s | not clear |
| CPU to read 1 GiB | less | 2.09 s | 1.61 s | −23% |
| 4 KiB random reads | more | 11433 per second | 11163 per second | not clear |
| 4 KiB random writes | more | 4060 per second | 4075 per second | not clear |
| 4 KiB read, median wait | less | 62 µs | 60 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 277 MiB | −33% |
| Programs, written | more | 556 MiB/s | 364 MiB/s | −34% |
| Programs, first read | more | 1294 MiB/s | 1067 MiB/s | −18% |
| Game, written | more | 327 MiB/s | 336 MiB/s | not clear |
| Game, first read | more | 461 MiB/s | 560 MiB/s | +21% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 571 MiB/s | 1575 MiB/s | +176% |
| Large file, written | more | 599 MiB/s | 581 MiB/s | not clear |
| Large file, read | more | 1152 MiB/s | 1161 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.01 s | 3.34 s | −17% |
| CPU to read 1 GiB | less | 2.09 s | 1.61 s | −23% |
| 4 KiB random reads | more | 11433 per second | 11338 per second | not clear |
| 4 KiB random writes | more | 4060 per second | 5802 per second | +43% |
| 4 KiB read, median wait | less | 62 µs | 61 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 277 MiB | −33% |
| Programs, written | more | 207 MiB/s | 254 MiB/s | +23% |
| Programs, first read | more | 613 MiB/s | 836 MiB/s | +36% |
| Game, written | more | 186 MiB/s | 182 MiB/s | not clear |
| Game, first read | more | 341 MiB/s | 404 MiB/s | +18% |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 336 MiB/s | 577 MiB/s | +72% |
| Large file, written | more | 400 MiB/s | 400 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.36 s | 2.98 s | −11% |
| CPU to read 1 GiB | less | 2.09 s | 1.36 s | −35% |
| 4 KiB random reads | more | 7173 per second | 7055 per second | not clear |
| 4 KiB random writes | more | 2275 per second | 2551 per second | +12% |
| 4 KiB read, median wait | less | 194 µs | 185 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 108 MiB/s | 100 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2433 fragments | −38% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +74% |
| Large file, written | more | 157 MiB/s | 123 MiB/s | −22% |
| Large file, read | more | 189 MiB/s | 189 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.50 s | 2.96 s | −15% |
| CPU to read 1 GiB | less | 2.12 s | 1.64 s | −23% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 123 per second | 123 per second | not clear |
| 4 KiB read, median wait | less | 7963 µs | 7897 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 277 MiB | −33% |
| Programs, written | more | 328 MiB/s | 501 MiB/s | +53% |
| Programs, first read | more | 356 MiB/s | 1037 MiB/s | +191% |
| Game, written | more | 277 MiB/s | 475 MiB/s | +71% |
| Game, first read | more | 193 MiB/s | 476 MiB/s | +147% |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 308 MiB/s | 1526 MiB/s | +395% |
| Large file, written | more | 335 MiB/s | 660 MiB/s | +97% |
| Large file, read | more | 367 MiB/s | 1252 MiB/s | +241% |
| CPU to write 1 GiB | less | 11 s | 4.26 s | −61% |
| CPU to read 1 GiB | less | 11 s | 2.65 s | −75% |
| 4 KiB random reads | more | 11549 per second | 11874 per second | not clear |
| 4 KiB random writes | more | 3751 per second | 4290 per second | +14% |
| 4 KiB read, median wait | less | 101 µs | 64 µs | −37% |

Versions: Linux 6.18.71, NixOS 27.05.20261228.c4761e9, btrfs-progs 7.3, cryptsetup 2.8.9.

## History

An entry is added when a setting, the list of the measures or the ruler changes,
or when a result that does not depend on the speed of the machine moves by at
least 10%. The ruler is the code that measures, the machines it runs on with the
NixOS beside monados, and the programs it writes: when it changes, no result is
called better or worse.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

A run out of a limit gets an entry too, when the one before is within them or
when it differs, and no run is ever compared with it: each stands against the
last one within the limits. A loss of speed within them is told to nobody:
monadOS Compare measures one that is suspected.

### 2026-12-30, `4557a01fce27`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

Ruler:

- Firefox written from `162.0.1` to `162.0.2`

Versions:

- Linux from `6.18.68` to `6.18.71`
- NixOS from `27.05.20261216.23bf328` to `27.05.20261228.c4761e9`
- cryptsetup from `2.8.8` to `2.8.9`

The ruler changed: nothing here is called better or worse.

### 2026-12-27, `31ac12d637fd`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Ruler:

- measures from `dca72a4411ff` to `31ac12d637fd`

Settings:

- `btrfs.mountOptions.@gaming` with `x-systemd.after=systemd-cryptsetup@bulk.service` (HDD as the second disk)

The ruler changed: nothing here is called better or worse.

### 2026-12-17, `9bd173202ea6`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Ruler:

- Firefox written from `162.0` to `162.0.1`

Versions:

- Linux from `6.18.67` to `6.18.68`
- NixOS from `27.05.20261209.a349d4b` to `27.05.20261216.23bf328`

The ruler changed: nothing here is called better or worse.

### 2026-12-14, `dca72a4411ff`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `not recorded`: the speeds are not compared.

Ruler:

- measures from `383c6d5039c2` to `dca72a4411ff`

Settings:

- `btrfs.mountOptions.@monad` set to `["noatime", "compress=zstd:1", "nosuid", "nodev"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)
- `btrfs.mountOptions.@root` set to `["noatime", "compress=zstd:1", "nosuid", "nodev"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)

The ruler changed: nothing here is called better or worse.

### 2026-12-13, `383c6d5039c2`

The first result kept.
