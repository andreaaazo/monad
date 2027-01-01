# Disks benchmark

Measured on 2027-01-01, at `c2b199a6431c`, on `Intel(R) Xeon(R) 6973P-C`.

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
| Programs, written | more | 735 MiB/s | 565 MiB/s | −23% |
| Programs, first read | more | 998 MiB/s | 866 MiB/s | −13% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 537 MiB/s | 537 MiB/s | not clear |
| Game, first read | more | 477 MiB/s | 601 MiB/s | not clear |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 666 MiB/s | 1303 MiB/s | +96% |
| Large file, written | more | 961 MiB/s | 950 MiB/s | not clear |
| Large file, read | more | 1029 MiB/s | 1023 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.72 s | 2.65 s | not clear |
| CPU to read 1 GiB | less | 1.73 s | 1.59 s | not clear |
| 4 KiB random reads | more | 12100 per second | 11949 per second | not clear |
| 4 KiB random writes | more | 5515 per second | 5184 per second | not clear |
| 4 KiB read, median wait | less | 54 µs | 53 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 735 MiB/s | 507 MiB/s | −31% |
| Programs, first read | more | 998 MiB/s | 1045 MiB/s | not clear |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 537 MiB/s | 544 MiB/s | not clear |
| Game, first read | more | 477 MiB/s | 609 MiB/s | +28% |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 666 MiB/s | 1409 MiB/s | +112% |
| Large file, written | more | 961 MiB/s | 729 MiB/s | −24% |
| Large file, read | more | 1029 MiB/s | 1028 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.72 s | 2.67 s | not clear |
| CPU to read 1 GiB | less | 1.73 s | 1.62 s | not clear |
| 4 KiB random reads | more | 12100 per second | 11709 per second | not clear |
| 4 KiB random writes | more | 5515 per second | 8722 per second | +58% |
| 4 KiB read, median wait | less | 54 µs | 52 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 133 MiB/s | 185 MiB/s | +39% |
| Programs, first read | more | 603 MiB/s | 709 MiB/s | +18% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 133 MiB/s | 121 MiB/s | not clear |
| Game, first read | more | 274 MiB/s | 358 MiB/s | +31% |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 282 MiB/s | 573 MiB/s | +103% |
| Large file, written | more | 478 MiB/s | 476 MiB/s | not clear |
| Large file, read | more | 577 MiB/s | 560 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.66 s | 2.33 s | −12% |
| CPU to read 1 GiB | less | 2.86 s | 2.13 s | −26% |
| 4 KiB random reads | more | 7837 per second | 7610 per second | not clear |
| 4 KiB random writes | more | 3291 per second | 4136 per second | +26% |
| 4 KiB read, median wait | less | 134 µs | 140 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 82 MiB/s | 84 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2426 fragments | −38% |
| Game save, read after that | more | 7.94 MiB/s | 14 MiB/s | +75% |
| Large file, written | more | 176 MiB/s | 143 MiB/s | −19% |
| Large file, read | more | 174 MiB/s | 177 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.91 s | 3.25 s | +12% |
| CPU to read 1 GiB | less | 3.10 s | 2.86 s | not clear |
| 4 KiB random reads | more | 107 per second | 94 per second | −13% |
| 4 KiB random writes | more | 123 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 7897 µs | 7963 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 418 MiB/s | 553 MiB/s | +32% |
| Programs, first read | more | 505 MiB/s | 988 MiB/s | +96% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 386 MiB/s | 525 MiB/s | +36% |
| Game, first read | more | 227 MiB/s | 423 MiB/s | +87% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 437 MiB/s | 1411 MiB/s | +223% |
| Large file, written | more | 480 MiB/s | 914 MiB/s | +91% |
| Large file, read | more | 537 MiB/s | 1099 MiB/s | +105% |
| CPU to write 1 GiB | less | 7.61 s | 3.37 s | −56% |
| CPU to read 1 GiB | less | 7.04 s | 2.41 s | −66% |
| 4 KiB random reads | more | 13649 per second | 13496 per second | not clear |
| 4 KiB random writes | more | 5575 per second | 6283 per second | +13% |
| 4 KiB read, median wait | less | 77 µs | 45 µs | −42% |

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

### 2027-01-01, `c2b199a6431c`

Measured on `Intel(R) Xeon(R) 6973P-C` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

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
