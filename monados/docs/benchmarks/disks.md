# Disks benchmark

Measured on 2027-01-02, at `c5a2ddcb7f06`, on `AMD EPYC 9V45 96-Core Processor`.

Written by `task bench:disks`. Each disk is formatted by the disko script of
`modules/disks/workstation.nix`, and by disko with LUKS and btrfs without
options.
The disks are simulated in a virtual machine: the NVMe is in memory, the SATA
SSD is held at 550 MiB/s and the HDD at 200 MiB/s and 120 operations per
second. Only the difference has a meaning, and that of a speed changes with the
processor. Each value is the median of 3 runs, and a difference is shown only
when it is at least 10% and the 3 runs of a layout are all better or all worse
than those of the other.

The simulated HDD has no head to move: a speed below its 200 MiB/s tells how
many requests a layout makes, not how far apart they are. The VM image of
monadOS has no checksums to verify, and that of the default has. The 4 KiB
random writes pass through the cache, one at a time.

## Desktop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 715 MiB/s | 582 MiB/s | −19% |
| Programs, first read | more | 1939 MiB/s | 1652 MiB/s | −15% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 511 MiB/s | 529 MiB/s | not clear |
| Game, first read | more | 750 MiB/s | 928 MiB/s | +24% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 828 MiB/s | 2147 MiB/s | +159% |
| Large file, written | more | 871 MiB/s | 895 MiB/s | not clear |
| Large file, read | more | 1819 MiB/s | 1744 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.75 s | 2.31 s | −16% |
| CPU to read 1 GiB | less | 1.31 s | 0.98 s | −25% |
| 4 KiB random reads | more | 16962 per second | 15986 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 6435 per second | 6506 per second | not clear |
| 4 KiB read, median of the whole wait | less | 75 µs | 75 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 715 MiB/s | 557 MiB/s | −22% |
| Programs, first read | more | 1939 MiB/s | 1614 MiB/s | −17% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 511 MiB/s | 515 MiB/s | not clear |
| Game, first read | more | 750 MiB/s | 943 MiB/s | +26% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 828 MiB/s | 2139 MiB/s | +158% |
| Large file, written | more | 871 MiB/s | 791 MiB/s | not clear |
| Large file, read | more | 1819 MiB/s | 1739 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.75 s | 2.19 s | −20% |
| CPU to read 1 GiB | less | 1.31 s | 0.97 s | −26% |
| 4 KiB random reads | more | 16962 per second | 16469 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 6435 per second | 9797 per second | +52% |
| 4 KiB read, median of the whole wait | less | 75 µs | 75 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 132 MiB/s | 185 MiB/s | +40% |
| Programs, first read | more | 621 MiB/s | 975 MiB/s | +57% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 136 MiB/s | 130 MiB/s | not clear |
| Game, first read | more | 519 MiB/s | 550 MiB/s | not clear |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 497 MiB/s | 579 MiB/s | +16% |
| Large file, written | more | 436 MiB/s | 438 MiB/s | not clear |
| Large file, read | more | 581 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.40 s | 1.82 s | −24% |
| CPU to read 1 GiB | less | 1.42 s | 0.73 s | −49% |
| 4 KiB random reads | more | 11572 per second | 11695 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 3955 per second | 4607 per second | +16% |
| 4 KiB read, median of the whole wait | less | 142 µs | 138 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 84 MiB/s | 86 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2428 fragments | −38% |
| Game save, read after that | more | 7.94 MiB/s | 14 MiB/s | +79% |
| Large file, written | more | 173 MiB/s | 133 MiB/s | −23% |
| Large file, read | more | 184 MiB/s | 185 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.36 s | 2.06 s | −13% |
| CPU to read 1 GiB | less | 1.53 s | 1.06 s | −31% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes, one at a time through the cache | more | 122 per second | 122 per second | not clear |
| 4 KiB read, median of the whole wait | less | 8028 µs | 7963 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 582 MiB/s | 918 MiB/s | +58% |
| Programs, first read | more | 705 MiB/s | 1802 MiB/s | +156% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 526 MiB/s | 883 MiB/s | +68% |
| Game, first read | more | 361 MiB/s | 836 MiB/s | +132% |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 598 MiB/s | 2471 MiB/s | +314% |
| Large file, written | more | 657 MiB/s | 1526 MiB/s | +132% |
| Large file, read | more | 717 MiB/s | 2103 MiB/s | +193% |
| CPU to write 1 GiB | less | 5.69 s | 2.17 s | −62% |
| CPU to read 1 GiB | less | 5.33 s | 1.57 s | −71% |
| 4 KiB random reads | more | 17762 per second | 16561 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 6526 per second | 7141 per second | not clear |
| 4 KiB read, median of the whole wait | less | 89 µs | 71 µs | −20% |

Versions: Firefox written 162.0.2, Linux 6.18.71, NixOS 27.05.20261231.11059ad, SuperTuxKart written 1.5, btrfs-progs 7.3, cryptsetup 2.8.9, machines ecefa396d764, measures 37a00467b0c9.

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

### 2027-01-02, `c5a2ddcb7f06`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Ruler:

- measures from `31ac12d637fd` to `37a00467b0c9`
- SuperTuxKart written set to `1.5`
- machines set to `ecefa396d764`

Settings:

- `btrfs.mountOptions.@cache` no longer `["noatime", "compress=zstd:1"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)
- `btrfs.mountOptions.@snapshots` no longer `["noatime", "compress=zstd:1", "nosuid", "nodev", "noexec"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)

Versions:

- NixOS from `27.05.20261228.c4761e9` to `27.05.20261231.11059ad`

New measures:

- Desktop, NVMe: Game left uncompressed
- Desktop, NVMe: 4 KiB random writes, one at a time through the cache
- Desktop, NVMe: 4 KiB read, median of the whole wait
- Laptop, NVMe: Game left uncompressed
- Laptop, NVMe: 4 KiB random writes, one at a time through the cache
- Laptop, NVMe: 4 KiB read, median of the whole wait
- SATA SSD: Game left uncompressed
- SATA SSD: 4 KiB random writes, one at a time through the cache
- SATA SSD: 4 KiB read, median of the whole wait
- HDD as the second disk: Game left uncompressed
- HDD as the second disk: 4 KiB random writes, one at a time through the cache
- HDD as the second disk: 4 KiB read, median of the whole wait
- CPU without AES, NVMe: Game left uncompressed
- CPU without AES, NVMe: 4 KiB random writes, one at a time through the cache
- CPU without AES, NVMe: 4 KiB read, median of the whole wait

Measures removed:

- Desktop, NVMe: 4 KiB random writes
- Desktop, NVMe: 4 KiB read, median wait
- Laptop, NVMe: 4 KiB random writes
- Laptop, NVMe: 4 KiB read, median wait
- SATA SSD: 4 KiB random writes
- SATA SSD: 4 KiB read, median wait
- HDD as the second disk: 4 KiB random writes
- HDD as the second disk: 4 KiB read, median wait
- CPU without AES, NVMe: 4 KiB random writes
- CPU without AES, NVMe: 4 KiB read, median wait

The ruler changed: nothing here is called better or worse.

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
