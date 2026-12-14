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
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 715 MiB/s | 498 MiB/s | −30% |
| Programs, first read | more | 1634 MiB/s | 1307 MiB/s | −20% |
| Game, written | more | 433 MiB/s | 446 MiB/s | not clear |
| Game, first read | more | 632 MiB/s | 742 MiB/s | +17% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 716 MiB/s | 1987 MiB/s | +178% |
| Large file, written | more | 783 MiB/s | 817 MiB/s | not clear |
| Large file, read | more | 1414 MiB/s | 1358 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.02 s | 2.84 s | not clear |
| CPU to read 1 GiB | less | 1.56 s | 1.31 s | −16% |
| 4 KiB random reads | more | 14817 per second | 13733 per second | not clear |
| 4 KiB random writes | more | 5408 per second | 5403 per second | not clear |
| 4 KiB read, median wait | less | 48 µs | 48 µs | not clear |

## Laptop, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 715 MiB/s | 456 MiB/s | −36% |
| Programs, first read | more | 1634 MiB/s | 1269 MiB/s | −22% |
| Game, written | more | 433 MiB/s | 440 MiB/s | not clear |
| Game, first read | more | 632 MiB/s | 736 MiB/s | +17% |
| Written by reading the game again | less | 6.88 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 716 MiB/s | 1991 MiB/s | +178% |
| Large file, written | more | 783 MiB/s | 724 MiB/s | not clear |
| Large file, read | more | 1414 MiB/s | 1333 MiB/s | not clear |
| CPU to write 1 GiB | less | 3.02 s | 2.51 s | −17% |
| CPU to read 1 GiB | less | 1.56 s | 1.28 s | −18% |
| 4 KiB random reads | more | 14817 per second | 14231 per second | not clear |
| 4 KiB random writes | more | 5408 per second | 7716 per second | +43% |
| 4 KiB read, median wait | less | 48 µs | 47 µs | not clear |

## SATA SSD

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 148 MiB/s | 173 MiB/s | +17% |
| Programs, first read | more | 620 MiB/s | 926 MiB/s | +49% |
| Game, written | more | 161 MiB/s | 122 MiB/s | not clear |
| Game, first read | more | 453 MiB/s | 510 MiB/s | +13% |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 441 MiB/s | 578 MiB/s | +31% |
| Large file, written | more | 434 MiB/s | 430 MiB/s | not clear |
| Large file, read | more | 581 MiB/s | 579 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.49 s | 2.21 s | −11% |
| CPU to read 1 GiB | less | 1.41 s | 1.06 s | −25% |
| 4 KiB random reads | more | 9339 per second | 9383 per second | not clear |
| 4 KiB random writes | more | 3015 per second | 3381 per second | +12% |
| 4 KiB read, median wait | less | 136 µs | 130 µs | not clear |

## HDD as the second disk

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Game, written | more | 96 MiB/s | 97 MiB/s | not clear |
| Game, first read | more | 24 MiB/s | 24 MiB/s | not clear |
| Written by reading the game again | less | 6.91 MiB | 0.00 MiB | −100% |
| Game save after random writes | less | 3907 fragments | 2402 fragments | −39% |
| Game save, read after that | more | 7.94 MiB/s | 14 MiB/s | +78% |
| Large file, written | more | 163 MiB/s | 129 MiB/s | not clear |
| Large file, read | more | 204 MiB/s | 199 MiB/s | not clear |
| CPU to write 1 GiB | less | 2.71 s | 2.33 s | −14% |
| CPU to read 1 GiB | less | 1.34 s | 1.11 s | −17% |
| 4 KiB random reads | more | 107 per second | 94 per second | −12% |
| 4 KiB random writes | more | 122 per second | 122 per second | not clear |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | not clear |

## CPU without AES, NVMe

| Measure | Better | disko default | monados | Difference |
| --- | --- | --- | --- | --- |
| Space of the programs | less | 399 MiB | 269 MiB | −33% |
| Programs, written | more | 428 MiB/s | 643 MiB/s | +50% |
| Programs, first read | more | 468 MiB/s | 1370 MiB/s | +192% |
| Game, written | more | 369 MiB/s | 630 MiB/s | +71% |
| Game, first read | more | 258 MiB/s | 635 MiB/s | +146% |
| Written by reading the game again | less | 7.01 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 411 MiB/s | 2091 MiB/s | +409% |
| Large file, written | more | 459 MiB/s | 911 MiB/s | +98% |
| Large file, read | more | 484 MiB/s | 1590 MiB/s | +229% |
| CPU to write 1 GiB | less | 8.35 s | 3.23 s | −61% |
| CPU to read 1 GiB | less | 7.95 s | 2.06 s | −74% |
| 4 KiB random reads | more | 15656 per second | 15901 per second | not clear |
| 4 KiB random writes | more | 5068 per second | 5779 per second | +14% |
| 4 KiB read, median wait | less | 77 µs | 48 µs | −38% |

Versions: Linux 6.18.67, NixOS 27.05.20261209.a349d4b, btrfs-progs 7.3, cryptsetup 2.8.8.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-13, `383c6d5039c2`

The first result kept.
