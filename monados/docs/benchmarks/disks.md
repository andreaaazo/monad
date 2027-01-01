# Disks benchmark

Measured on 2027-01-01, at `e17fc0dd7379`, on `INTEL(R) XEON(R) PLATINUM 8573C`.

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
| Programs, written | more | 670 MiB/s | 470 MiB/s | −30% |
| Programs, first read | more | 686 MiB/s | 797 MiB/s | not clear |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 492 MiB/s | 476 MiB/s | not clear |
| Game, first read | more | 463 MiB/s | 471 MiB/s | not clear |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 574 MiB/s | 1124 MiB/s | +96% |
| Large file, written | more | 864 MiB/s | 889 MiB/s | not clear |
| Large file, read | more | 756 MiB/s | 753 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.18 s | 2.82 s | not clear |
| CPU to read 1 GiB | less | 2.27 s | 2.12 s | not clear |
| 4 KiB random reads | more | 11350 per second | 11802 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 5239 per second | 5324 per second | not clear |
| 4 KiB read, median of the whole wait | less | 99 µs | 97 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 670 MiB/s | 427 MiB/s | −36% |
| Programs, first read | more | 686 MiB/s | 874 MiB/s | not clear |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 492 MiB/s | 437 MiB/s | not clear |
| Game, first read | more | 463 MiB/s | 501 MiB/s | not clear |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 574 MiB/s | 1142 MiB/s | +99% |
| Large file, written | more | 864 MiB/s | 667 MiB/s | −23% |
| Large file, read | more | 756 MiB/s | 809 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.18 s | 2.82 s | −11% |
| CPU to read 1 GiB | less | 2.27 s | 2.09 s | not clear |
| 4 KiB random reads | more | 11350 per second | 11049 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 5239 per second | 8081 per second | +54% |
| 4 KiB read, median of the whole wait | less | 99 µs | 100 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 143 MiB/s | 165 MiB/s | +16% |
| Programs, first read | more | 578 MiB/s | 595 MiB/s | not clear |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 138 MiB/s | 110 MiB/s | −21% |
| Game, first read | more | 228 MiB/s | 308 MiB/s | +35% |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 230 MiB/s | 563 MiB/s | +145% |
| Large file, written | more | 440 MiB/s | 463 MiB/s | not clear |
| Large file, read | more | 563 MiB/s | 520 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.46 s | 2.51 s | −27% |
| CPU to read 1 GiB | less | 3.15 s | 2.57 s | −18% |
| 4 KiB random reads | more | 7060 per second | 6523 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 2861 per second | 3237 per second | +13% |
| 4 KiB read, median of the whole wait | less | 204 µs | 204 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 80 MiB/s | 80 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 7.04 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2423 fragments | −38% |
| Game save, read after that | more | 7.93 MiB/s | 14 MiB/s | +82% |
| Large file, written | more | 166 MiB/s | 142 MiB/s | −14% |
| Large file, read | more | 180 MiB/s | 173 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.68 s | 3.85 s | not clear |
| CPU to read 1 GiB | less | 3.84 s | 3.58 s | not clear |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes, one at a time through the cache | more | 122 per second | 122 per second | not clear |
| 4 KiB read, median of the whole wait | less | 7963 µs | 7963 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 312 MiB/s | 436 MiB/s | +40% |
| Programs, first read | more | 375 MiB/s | 715 MiB/s | +91% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 289 MiB/s | 440 MiB/s | +52% |
| Game, first read | more | 168 MiB/s | 336 MiB/s | +100% |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 319 MiB/s | 1252 MiB/s | +292% |
| Large file, written | more | 358 MiB/s | 776 MiB/s | +117% |
| Large file, read | more | 389 MiB/s | 893 MiB/s | +129% |
| CPU to write 1 GiB | less | 10 s | 4.12 s | −59% |
| CPU to read 1 GiB | less | 9.82 s | 3.20 s | −67% |
| 4 KiB random reads | more | 11477 per second | 11329 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 4608 per second | 5212 per second | +13% |
| 4 KiB read, median of the whole wait | less | 129 µs | 97 µs | −25% |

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

### 2027-01-01, `e17fc0dd7379`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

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
