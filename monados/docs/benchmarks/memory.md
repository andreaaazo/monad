# Memory benchmark

Written by `task bench:memory`. In a virtual machine with 2 GiB of RAM a
program keeps 2560 MiB of data, and reads or changes 4 KiB
500000 times, 9 out of 10 in the same fifth. The swap disk is held at
550 MiB/s, as a SATA SSD. Each value is of one run: a small difference between
two waits has no meaning.

## With a swap disk, as with hibernation

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | 289 µs | 102 µs |
| Data that shrinks to a third, written to the disk | 1361 MiB | 1 MiB |
| Data that does not shrink, 99 reads of 100 under | 297 µs | 264 µs |
| Data that does not shrink, written to the disk | 1342 MiB | 1223 MiB |
| RAM of the kernel tables, with the memory still free | 27 MiB | 28 MiB |

## Without a swap disk

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | killed | 97 µs |
| RAM of the kernel tables, with the memory still free | 21 MiB | 31 MiB |

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, fio 3.42.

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

### 2026-12-19, `0d22db9926dc`

Versions:

- Linux from `6.18.67` to `6.18.68`
- NixOS from `27.05.20261209.a349d4b` to `27.05.20261216.23bf328`

Measures removed:

- Without a swap disk: Data that does not shrink, the program is not killed

No result moved clearly.

### 2026-12-14, `c1e4c3883542`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| With a swap disk, as with hibernation: Data that does not shrink, 99 reads of 100 under | monados | 264 µs (+9%) | 232 µs (−5%) | better |

### 2026-12-14, `dca72a4411ff`

The first result kept.
