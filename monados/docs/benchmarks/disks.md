# Disks benchmark

Measured on 2027-01-02, at `a707c8d40bc6`, on `AMD EPYC 9V45 96-Core Processor`.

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
| Programs, written | more | 660 MiB/s | 521 MiB/s | −21% |
| Programs, first read | more | 1695 MiB/s | 1524 MiB/s | −10% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 466 MiB/s | 483 MiB/s | not clear |
| Game, first read | more | 695 MiB/s | 866 MiB/s | +25% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 745 MiB/s | 1900 MiB/s | +155% |
| Large file, written | more | 780 MiB/s | 791 MiB/s | not clear |
| Large file, read | more | 1665 MiB/s | 1547 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.96 s | 2.64 s | −11% |
| CPU to read 1 GiB | less | 1.44 s | 1.08 s | −25% |
| 4 KiB random reads | more | 14332 per second | 13936 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 5903 per second | 5934 per second | not clear |
| 4 KiB read, median of the whole wait | less | 82 µs | 81 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 660 MiB/s | 495 MiB/s | −25% |
| Programs, first read | more | 1695 MiB/s | 1542 MiB/s | not clear |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 466 MiB/s | 493 MiB/s | not clear |
| Game, first read | more | 695 MiB/s | 859 MiB/s | +24% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 745 MiB/s | 1916 MiB/s | +157% |
| Large file, written | more | 780 MiB/s | 758 MiB/s | not clear |
| Large file, read | more | 1665 MiB/s | 1573 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.96 s | 2.33 s | −21% |
| CPU to read 1 GiB | less | 1.44 s | 1.06 s | −26% |
| 4 KiB random reads | more | 14332 per second | 15055 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 5903 per second | 8907 per second | +51% |
| 4 KiB read, median of the whole wait | less | 82 µs | 80 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 131 MiB/s | 179 MiB/s | +37% |
| Programs, first read | more | 622 MiB/s | 974 MiB/s | +57% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 133 MiB/s | 129 MiB/s | not clear |
| Game, first read | more | 502 MiB/s | 535 MiB/s | not clear |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 463 MiB/s | 578 MiB/s | +25% |
| Large file, written | more | 432 MiB/s | 432 MiB/s | not clear |
| Large file, read | more | 581 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.53 s | 1.96 s | −23% |
| CPU to read 1 GiB | less | 1.13 s | 0.85 s | −25% |
| 4 KiB random reads | more | 10733 per second | 10978 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 3558 per second | 4240 per second | +19% |
| 4 KiB read, median of the whole wait | less | 153 µs | 144 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 88 MiB/s | 85 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2423 fragments | −38% |
| Game save, read after that | more | 7.94 MiB/s | 14 MiB/s | +82% |
| Large file, written | more | 163 MiB/s | 124 MiB/s | −24% |
| Large file, read | more | 196 MiB/s | 186 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.51 s | 2.25 s | −10% |
| CPU to read 1 GiB | less | 1.24 s | 0.97 s | −22% |
| 4 KiB random reads | more | 108 per second | 94 per second | −12% |
| 4 KiB random writes, one at a time through the cache | more | 122 per second | 122 per second | not clear |
| 4 KiB read, median of the whole wait | less | 8028 µs | 7963 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 540 MiB/s | 858 MiB/s | +59% |
| Programs, first read | more | 671 MiB/s | 1706 MiB/s | +154% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 504 MiB/s | 801 MiB/s | +59% |
| Game, first read | more | 350 MiB/s | 779 MiB/s | +123% |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 554 MiB/s | 2371 MiB/s | +328% |
| Large file, written | more | 619 MiB/s | 1409 MiB/s | +128% |
| Large file, read | more | 667 MiB/s | 1950 MiB/s | +193% |
| CPU to write 1 GiB | less | 6.01 s | 2.36 s | −61% |
| CPU to read 1 GiB | less | 5.68 s | 1.69 s | −70% |
| 4 KiB random reads | more | 15511 per second | 15956 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 6071 per second | 6858 per second | +13% |
| 4 KiB read, median of the whole wait | less | 94 µs | 73 µs | −22% |

Versions: Firefox written 162.0.2, Linux 6.18.71, NixOS 27.05.20261229.0a961f2, SuperTuxKart written 1.5, btrfs-progs 7.3, cryptsetup 2.8.9, machines ecefa396d764, measures 37a00467b0c9.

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

### 2027-01-02, `a707c8d40bc6`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Ruler:

- measures from `31ac12d637fd` to `37a00467b0c9`
- SuperTuxKart written set to `1.5`
- machines set to `ecefa396d764`

Settings:

- `btrfs.mountOptions.@cache` no longer `["noatime", "compress=zstd:1"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)
- `btrfs.mountOptions.@snapshots` no longer `["noatime", "compress=zstd:1", "nosuid", "nodev", "noexec"]` (Desktop, NVMe, Laptop, NVMe, SATA SSD, CPU without AES, NVMe)

Versions:

- NixOS from `27.05.20261228.c4761e9` to `27.05.20261229.0a961f2`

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
