# Memory benchmark

Measured on 2027-01-02, at `c5a2ddcb7f06`, on `AMD EPYC 9V74 80-Core Processor`.

Written by `task bench:memory`. In a virtual machine with 2 GiB of RAM a
program keeps 2560 MiB of data, and reads or changes 4 KiB
500000 times, 9 out of 10 in the same fifth. The swap disk is held at
550 MiB/s, as a SATA SSD, but waits less than one. Each value is of one run: a
small difference between two waits has no meaning. The wait is that of the
slowest reads, not the time of the whole work, which changes less, and the
processor works more to compress. Data that shrink to a third only just fit in
what zswap may take: in some runs they do not, and hundreds of MiB are written.

## With a swap disk, as with hibernation

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | 187 µs | 75 µs |
| Data that shrinks to a third, written to the disk | 1291 MiB | 0 MiB |
| Data that does not shrink, 99 reads of 100 under | 198 µs | 167 µs |
| Data that does not shrink, written to the disk | 1354 MiB | 1071 MiB |
| Memory the kernel takes before the program starts | 27 MiB | 28 MiB |

## Without a swap disk

| Measure | NixOS default | monados |
| --- | --- | --- |
| Data that shrinks to a third, 99 reads of 100 under | killed | 60 µs |
| Memory the kernel takes before the program starts | 22 MiB | 31 MiB |

Versions: Linux 6.18.71, NixOS 27.05.20261231.11059ad, fio 3.42, machines b99435f581dd, measures c8ece383a3a6.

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

### 2027-01-02, `c5a2ddcb7f06`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Ruler:

- machines set to `b99435f581dd`
- measures set to `c8ece383a3a6`

Versions:

- Linux from `6.18.68` to `6.18.71`
- NixOS from `27.05.20261216.23bf328` to `27.05.20261231.11059ad`

New measures:

- With a swap disk, as with hibernation: Memory the kernel takes before the program starts
- Without a swap disk: Memory the kernel takes before the program starts
- Without a swap disk: Data that shrinks to a third, 99 reads of 100 under

Measures removed:

- With a swap disk, as with hibernation: RAM of the kernel tables
- Without a swap disk: RAM of the kernel tables

The ruler changed: nothing here is called better or worse.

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
