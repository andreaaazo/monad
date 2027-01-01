# Disks benchmark

Measured on 2027-01-01, at `9343766f1606`, on `AMD EPYC 7763 64-Core Processor`.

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
| Programs, written | more | 484 MiB/s | 380 MiB/s | −22% |
| Programs, first read | more | 1249 MiB/s | 1072 MiB/s | −14% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 319 MiB/s | 332 MiB/s | not clear |
| Game, first read | more | 444 MiB/s | 546 MiB/s | +23% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 547 MiB/s | 1541 MiB/s | +182% |
| Large file, written | more | 583 MiB/s | 622 MiB/s | not clear |
| Large file, read | more | 841 MiB/s | 845 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.13 s | 3.36 s | −19% |
| CPU to read 1 GiB | less | 2.51 s | 1.98 s | −21% |
| 4 KiB random reads | more | 10390 per second | 10689 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 3734 per second | 3732 per second | not clear |
| 4 KiB read, median of the whole wait | less | 120 µs | 120 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 484 MiB/s | 365 MiB/s | −25% |
| Programs, first read | more | 1249 MiB/s | 1067 MiB/s | −15% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 319 MiB/s | 324 MiB/s | not clear |
| Game, first read | more | 444 MiB/s | 533 MiB/s | +20% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 547 MiB/s | 1540 MiB/s | +182% |
| Large file, written | more | 583 MiB/s | 544 MiB/s | not clear |
| Large file, read | more | 841 MiB/s | 846 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.13 s | 3.11 s | −25% |
| CPU to read 1 GiB | less | 2.51 s | 1.97 s | −22% |
| 4 KiB random reads | more | 10390 per second | 10282 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 3734 per second | 5340 per second | +43% |
| 4 KiB read, median of the whole wait | less | 120 µs | 115 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 211 MiB/s | 253 MiB/s | +20% |
| Programs, first read | more | 612 MiB/s | 883 MiB/s | +44% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 180 MiB/s | 179 MiB/s | not clear |
| Game, first read | more | 324 MiB/s | 388 MiB/s | +20% |
| Written by reading the game again | less | 7.01 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 324 MiB/s | 577 MiB/s | +78% |
| Large file, written | more | 401 MiB/s | 400 MiB/s | not clear |
| Large file, read | more | 580 MiB/s | 580 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.63 s | 2.55 s | −30% |
| CPU to read 1 GiB | less | 2.47 s | 1.58 s | −36% |
| 4 KiB random reads | more | 6097 per second | 6095 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 2121 per second | 2432 per second | +15% |
| 4 KiB read, median of the whole wait | less | 281 µs | 268 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 114 MiB/s | 101 MiB/s | −12% |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.98 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2425 fragments | −38% |
| Game save, read after that | more | 7.95 MiB/s | 14 MiB/s | +72% |
| Large file, written | more | 163 MiB/s | 128 MiB/s | −22% |
| Large file, read | more | 191 MiB/s | 188 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.54 s | 2.90 s | −18% |
| CPU to read 1 GiB | less | 2.43 s | 1.68 s | −31% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes, one at a time through the cache | more | 123 per second | 122 per second | not clear |
| 4 KiB read, median of the whole wait | less | 8028 µs | 8028 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% |
| Programs, written | more | 328 MiB/s | 507 MiB/s | +54% |
| Programs, first read | more | 383 MiB/s | 1082 MiB/s | +182% |
| Game left uncompressed | more | 100 % | 100 % | not clear |
| Game, written | more | 287 MiB/s | 460 MiB/s | +61% |
| Game, first read | more | 199 MiB/s | 461 MiB/s | +131% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −99% |
| VM image, read after that | more | 329 MiB/s | 1622 MiB/s | +393% |
| Large file, written | more | 359 MiB/s | 900 MiB/s | +151% |
| Large file, read | more | 395 MiB/s | 1315 MiB/s | +233% |
| CPU to write 1 GiB | less | 10 s | 3.52 s | −66% |
| CPU to read 1 GiB | less | 9.84 s | 2.50 s | −75% |
| 4 KiB random reads | more | 10997 per second | 11326 per second | not clear |
| 4 KiB random writes, one at a time through the cache | more | 3557 per second | 3888 per second | not clear |
| 4 KiB read, median of the whole wait | less | 157 µs | 125 µs | −20% |

Versions: Firefox written 162.0.2, Linux 6.18.71, NixOS 27.05.20261229.0a961f2, SuperTuxKart written 1.5, btrfs-progs 7.3, cryptsetup 2.8.9, machines ecefa396d764, measures 36228e2346a7.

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

### 2027-01-01, `9343766f1606`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Ruler:

- measures from `31ac12d637fd` to `36228e2346a7`
- SuperTuxKart written set to `1.5`
- machines set to `ecefa396d764`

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
