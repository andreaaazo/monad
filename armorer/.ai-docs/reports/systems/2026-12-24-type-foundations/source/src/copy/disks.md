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
| Space of the programs | less | 400 MiB | 209 MiB | −48% |
| Programs, written | more | 540 MiB/s | 357 MiB/s | −34% |
| Programs, first read | more | 1280 MiB/s | 1017 MiB/s | −21% |
| Game, written | more | 319 MiB/s | 335 MiB/s | not clear |
| Game, first read | more | 440 MiB/s | 523 MiB/s | not clear |
| Written by reading the game again | less | 6.76 MiB | 0.00 MiB | −100% |
| VM image after random writes | less | 86778 fragments | 2.00 fragments | −100% |
| VM image, read after that | more | 550 MiB/s | 1530 MiB/s | +178% |
| Large file, written | more | 580 MiB/s | 560 MiB/s | not clear |
| Large file, read | more | 833 MiB/s | 830 MiB/s | not clear |
| CPU to write 1 GiB | less | 4.23 s | 3.88 s | not clear |
| CPU to read 1 GiB | less | 2.52 s | 1.99 s | −21% |
| 4 KiB random reads | more | 9964 per second | 9529 per second | not clear |
| 4 KiB random writes | more | 3668 per second | 3744 per second | not clear |
| 4 KiB read, median wait | less | 66 µs | 65 µs | not clear |
