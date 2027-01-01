# Disks benchmark

Measured on 2027-01-01, at `b9a9ba3ec004`, on `Intel(R) Xeon(R) 6975P-C`.

Written by `task bench:disks`. Each disk is formatted by the disko script of
`modules/disks/layout.nix`, and by disko with LUKS and btrfs without options.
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
| Programs, written | more | 996 MiB/s | 644 MiB/s | −35% |
| Programs, first read | more | 1734 MiB/s | 1457 MiB/s | −16% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 573 MiB/s | 585 MiB/s | not clear |
| Game, first read | more | 746 MiB/s | 823 MiB/s | +10% |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 839 MiB/s | 2056 MiB/s | +145% |
| Large file, written | more | 1032 MiB/s | 1007 MiB/s | not clear |
| Large file, read | more | 1461 MiB/s | 1444 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.34 s | 2.41 s | not clear |
| CPU to read 1 GiB | less | 1.30 s | 1.21 s | not clear |
| 4 KiB random reads | more | 8879 per second | 9449 per second | not clear |
| 4 KiB random writes | more | 5504 per second | 5461 per second | not clear |
| 4 KiB read, median wait | less | 38 µs | 36 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 996 MiB/s | 597 MiB/s | −40% |
| Programs, first read | more | 1734 MiB/s | 1437 MiB/s | −17% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 573 MiB/s | 588 MiB/s | not clear |
| Game, first read | more | 746 MiB/s | 823 MiB/s | +10% |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 839 MiB/s | 2081 MiB/s | +148% |
| Large file, written | more | 1032 MiB/s | 851 MiB/s | −18% |
| Large file, read | more | 1461 MiB/s | 1444 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.34 s | 2.02 s | −14% |
| CPU to read 1 GiB | less | 1.30 s | 1.22 s | not clear |
| 4 KiB random reads | more | 8879 per second | 9030 per second | not clear |
| 4 KiB random writes | more | 5504 per second | 9110 per second | +66% |
| 4 KiB read, median wait | less | 38 µs | 38 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 259 MiB/s | 517 MiB/s | +100% |
| Programs, first read | more | 618 MiB/s | 967 MiB/s | +56% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 180 MiB/s | 203 MiB/s | +13% |
| Game, first read | more | 500 MiB/s | 527 MiB/s | not clear |
| Written by reading the game again | less | 7.04 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 377 MiB/s | 578 MiB/s | +53% |
| Large file, written | more | 489 MiB/s | 486 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 1.87 s | 1.56 s | −17% |
| CPU to read 1 GiB | less | 1.23 s | 1.19 s | not clear |
| 4 KiB random reads | more | 7088 per second | 7390 per second | not clear |
| 4 KiB random writes | more | 3231 per second | 4367 per second | +35% |
| 4 KiB read, median wait | less | 102 µs | 109 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 111 MiB/s | 105 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 7.07 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2435 fragments | −38% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +73% |
| Large file, written | more | 187 MiB/s | 129 MiB/s | −31% |
| Large file, read | more | 176 MiB/s | 177 MiB/s | not clear |
| CPU to write 1 GiB | less | 1.99 s | 2.02 s | not clear |
| CPU to read 1 GiB | less | 1.40 s | 1.42 s | not clear |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 123 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 8028 µs | 8028 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 415 MiB/s | 583 MiB/s | +41% |
| Programs, first read | more | 500 MiB/s | 1180 MiB/s | +136% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 363 MiB/s | 523 MiB/s | +44% |
| Game, first read | more | 251 MiB/s | 561 MiB/s | +123% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 424 MiB/s | 1755 MiB/s | +314% |
| Large file, written | more | 456 MiB/s | 940 MiB/s | +106% |
| Large file, read | more | 513 MiB/s | 1323 MiB/s | +158% |
| CPU to write 1 GiB | less | 8.10 s | 3.35 s | −59% |
| CPU to read 1 GiB | less | 7.55 s | 2.32 s | −69% |
| 4 KiB random reads | more | 9450 per second | 9435 per second | not clear |
| 4 KiB random writes | more | 5046 per second | 5594 per second | +11% |
| 4 KiB read, median wait | less | 71 µs | 56 µs | −22% |

Versions: Firefox written 162.0.2, Linux 6.18.71, NixOS 27.05.20261229.0a961f2, SuperTuxKart written 1.5, btrfs-progs 7.3, cryptsetup 2.8.9, machines ecefa396d764, measures d5bc20ee2e94.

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

### 2027-01-01, `b9a9ba3ec004`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Ruler:

- measures from `31ac12d637fd` to `d5bc20ee2e94`
- SuperTuxKart written set to `1.5`
- machines set to `ecefa396d764`

Versions:

- NixOS from `27.05.20261228.c4761e9` to `27.05.20261229.0a961f2`

New measures:

- Desktop, NVMe: Game left uncompressed
- Laptop, NVMe: Game left uncompressed
- SATA SSD: Game left uncompressed
- HDD as the second disk: Game left uncompressed
- CPU without AES, NVMe: Game left uncompressed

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
