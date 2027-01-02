# Disks benchmark

Measured on 2027-01-02, at `1edff82c552a`, on `AMD EPYC 9V74 80-Core Processor`.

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
| Programs, written | more | 635 MiB/s | 473 MiB/s | −26% |
| Programs, first read | more | 1692 MiB/s | 1321 MiB/s | −22% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 427 MiB/s | 444 MiB/s | not clear |
| Game, first read | more | 621 MiB/s | 710 MiB/s | +14% |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 707 MiB/s | 1970 MiB/s | +179% |
| Large file, written | more | 790 MiB/s | 821 MiB/s | not clear |
| Large file, read | more | 1442 MiB/s | 1407 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.11 s | 2.71 s | −13% |
| CPU to read 1 GiB | less | 1.53 s | 1.29 s | −16% |
| 4 KiB random reads | more | 15081 per second | 15148 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 5312 per second | 5221 per second | not clear |
| 4 KiB read, median of the whole wait | less | 86 µs | 87 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 635 MiB/s | 469 MiB/s | −26% |
| Programs, first read | more | 1692 MiB/s | 1345 MiB/s | −20% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 427 MiB/s | 441 MiB/s | not clear |
| Game, first read | more | 621 MiB/s | 735 MiB/s | +18% |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 707 MiB/s | 1945 MiB/s | +175% |
| Large file, written | more | 790 MiB/s | 758 MiB/s | not clear |
| Large file, read | more | 1442 MiB/s | 1321 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.11 s | 2.45 s | −21% |
| CPU to read 1 GiB | less | 1.53 s | 1.32 s | −14% |
| 4 KiB random reads | more | 15081 per second | 13381 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 5312 per second | 7687 per second | +45% |
| 4 KiB read, median of the whole wait | less | 86 µs | 88 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 129 MiB/s | 175 MiB/s | +35% |
| Programs, first read | more | 616 MiB/s | 931 MiB/s | +51% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 130 MiB/s | 122 MiB/s | not clear |
| Game, first read | more | 456 MiB/s | 509 MiB/s | +12% |
| Written by reading the game again | less | 7.01 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 439 MiB/s | 578 MiB/s | +32% |
| Large file, written | more | 431 MiB/s | 431 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.49 s | 1.95 s | −22% |
| CPU to read 1 GiB | less | 1.65 s | 1.04 s | −37% |
| 4 KiB random reads | more | 9202 per second | 9080 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 2970 per second | 3374 per second | +14% |
| 4 KiB read, median of the whole wait | less | 198 µs | 181 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 87 MiB/s | 86 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.95 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2423 fragments | −38% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +78% |
| Large file, written | more | 161 MiB/s | 120 MiB/s | −26% |
| Large file, read | more | 191 MiB/s | 194 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.47 s | 2.34 s | not clear |
| CPU to read 1 GiB | less | 1.77 s | 1.65 s | not clear |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes, one at a time through the cache | more | 123 per second | 122 per second | not clear |
| 4 KiB read, median of the whole wait | less | 7963 µs | 7963 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 399 MiB/s | 649 MiB/s | +63% |
| Programs, first read | more | 482 MiB/s | 1363 MiB/s | +182% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 366 MiB/s | 631 MiB/s | +73% |
| Game, first read | more | 255 MiB/s | 625 MiB/s | +145% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 404 MiB/s | 2042 MiB/s | +405% |
| Large file, written | more | 443 MiB/s | 1128 MiB/s | +154% |
| Large file, read | more | 482 MiB/s | 1549 MiB/s | +221% |
| CPU to write 1 GiB | less | 8.40 s | 2.94 s | −65% |
| CPU to read 1 GiB | less | 8.01 s | 2.05 s | −74% |
| 4 KiB random reads | more | 14604 per second | 14792 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 5043 per second | 5731 per second | +14% |
| 4 KiB read, median of the whole wait | less | 111 µs | 81 µs | −27% |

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

### 2027-01-02, `1edff82c552a`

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
