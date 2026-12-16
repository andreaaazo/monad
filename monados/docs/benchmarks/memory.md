# Memory benchmark

Written by `task bench:memory`. In a virtual machine with 2 GiB of RAM a
program keeps 2560 MiB of data, and reads or changes 4 KiB
500000 times, 9 out of 10 in the same fifth. The swap disk is held at
550 MiB/s, as a SATA SSD. Each value is of one run: a small difference between
two waits has no meaning.

## With a swap disk, as with hibernation

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | 167 µs | 75 µs |
| Data that shrinks to a third, written to the disk | 1133 MiB | 1 MiB |
| Data that does not shrink, 99 reads of 100 under | 183 µs | 167 µs |
| Data that does not shrink, written to the disk | 1374 MiB | 1054 MiB |
| RAM of the kernel tables, with the memory still free | 28 MiB | 28 MiB |

## Without a swap disk

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | killed | 61 µs |
| Data that does not shrink, 99 reads of 100 under | killed | killed |
| RAM of the kernel tables, with the memory still free | 22 MiB | 32 MiB |

Versions: Linux 6.18.67, NixOS 27.05.20261213.39b5f66, fio 3.42.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-14, `c1e4c3883542`

The first result kept.
