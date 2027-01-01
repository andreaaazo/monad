# Disks benchmark

Measured on 2027-01-01, at `b432b72be0e9`, on `Intel(R) Xeon(R) 6975P-C`.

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
| Programs, written | more | 942 MiB/s | 626 MiB/s | −34% |
| Programs, first read | more | 1697 MiB/s | 1431 MiB/s | −16% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 565 MiB/s | 574 MiB/s | not clear |
| Game, first read | more | 715 MiB/s | 801 MiB/s | +12% |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 823 MiB/s | 2000 MiB/s | +143% |
| Large file, written | more | 1016 MiB/s | 1003 MiB/s | not clear |
| Large file, read | more | 1420 MiB/s | 1369 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.45 s | 2.39 s | not clear |
| CPU to read 1 GiB | less | 1.33 s | 1.26 s | not clear |
| 4 KiB random reads | more | 9465 per second | 9239 per second | not clear |
| 4 KiB random writes | more | 5608 per second | 5460 per second | not clear |
| 4 KiB read, median wait | less | 38 µs | 38 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 942 MiB/s | 584 MiB/s | −38% |
| Programs, first read | more | 1697 MiB/s | 1442 MiB/s | −15% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 565 MiB/s | 632 MiB/s | +12% |
| Game, first read | more | 715 MiB/s | 805 MiB/s | +13% |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 823 MiB/s | 2011 MiB/s | +144% |
| Large file, written | more | 1016 MiB/s | 835 MiB/s | −18% |
| Large file, read | more | 1420 MiB/s | 1410 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.45 s | 2.03 s | −17% |
| CPU to read 1 GiB | less | 1.33 s | 1.26 s | not clear |
| 4 KiB random reads | more | 9465 per second | 8891 per second | not clear |
| 4 KiB random writes | more | 5608 per second | 9166 per second | +63% |
| 4 KiB read, median wait | less | 38 µs | 37 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 259 MiB/s | 510 MiB/s | +97% |
| Programs, first read | more | 618 MiB/s | 957 MiB/s | +55% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 182 MiB/s | 204 MiB/s | +12% |
| Game, first read | more | 498 MiB/s | 526 MiB/s | not clear |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 382 MiB/s | 578 MiB/s | +51% |
| Large file, written | more | 488 MiB/s | 488 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 1.83 s | 1.55 s | −15% |
| CPU to read 1 GiB | less | 1.36 s | 1.24 s | not clear |
| 4 KiB random reads | more | 7050 per second | 7320 per second | not clear |
| 4 KiB random writes | more | 3255 per second | 4307 per second | +32% |
| 4 KiB read, median wait | less | 100 µs | 107 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 110 MiB/s | 103 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 23 MiB/s | not clear |
| Written by reading the game again | less | 7.13 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2455 fragments | −37% |
| Game save, read after that | more | 7.95 MiB/s | 13 MiB/s | +66% |
| Large file, written | more | 188 MiB/s | 132 MiB/s | −30% |
| Large file, read | more | 183 MiB/s | 165 MiB/s | not clear |
| CPU to write 1 GiB | less | 1.90 s | 1.95 s | not clear |
| CPU to read 1 GiB | less | 1.44 s | 1.46 s | not clear |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 122 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 8028 µs | 8028 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 413 MiB/s | 571 MiB/s | +38% |
| Programs, first read | more | 504 MiB/s | 1170 MiB/s | +132% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 367 MiB/s | 514 MiB/s | +40% |
| Game, first read | more | 252 MiB/s | 558 MiB/s | +121% |
| Written by reading the game again | less | 6.82 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 419 MiB/s | 1755 MiB/s | +319% |
| Large file, written | more | 451 MiB/s | 927 MiB/s | +106% |
| Large file, read | more | 503 MiB/s | 1234 MiB/s | +145% |
| CPU to write 1 GiB | less | 8.18 s | 3.46 s | −58% |
| CPU to read 1 GiB | less | 7.65 s | 2.40 s | −69% |
| 4 KiB random reads | more | 9652 per second | 9392 per second | not clear |
| 4 KiB random writes | more | 5070 per second | 5679 per second | +12% |
| 4 KiB read, median wait | less | 73 µs | 35 µs | −53% |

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

### 2027-01-01, `b432b72be0e9`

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
