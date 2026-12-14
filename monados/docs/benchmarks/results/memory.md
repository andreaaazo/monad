# Memory benchmark

Written by `task bench:memory`. In a virtual machine with 2 GiB of RAM a
program keeps 2560 MiB of data, and reads or changes 4 KiB
500000 times, 9 out of 10 in the same fifth. The swap disk is held at
550 MiB/s, as a SATA SSD. Each value is of one run: a small difference between
two waits has no meaning.

## With a swap disk, as with hibernation

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | 104 µs | 51 µs |
| Data that shrinks to a third, written to the disk | 1386 MiB | 3 MiB |
| Data that does not shrink, 99 reads of 100 under | 99 µs | 102 µs |
| Data that does not shrink, written to the disk | 1036 MiB | 1122 MiB |
| RAM of the kernel tables, with the memory still free | 28 MiB | 27 MiB |

## Without a swap disk

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | killed | 58 µs |
| Data that does not shrink, 99 reads of 100 under | killed | killed |
| RAM of the kernel tables, with the memory still free | 22 MiB | 31 MiB |

Versions: Linux 6.18.67, NixOS 27.05.20261209.a349d4b, fio 3.42.
