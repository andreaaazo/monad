# Disks of a server benchmark

Written by `task bench:disks-server`. Each server is formatted by the disko
script of `modules/disks/server.nix`. "Plain NixOS" is disko with the same
encryption and copies, and no options; "One NVMe" and "One HDD" are disko with
LUKS and btrfs on that disk alone. The disks are simulated in a virtual machine:
the NVMe are in memory. While it is measured, not while it is formatted, each
HDD is held at 200 MiB/s and 120 operations per second.
Each encrypted volume has one quick key, as no real server has: a key only opens
its volume.
To empty the cache of a disk costs nothing here, and time on a real one: a
layout that does it more often looks better than it is, most of all in the
synced writes. Only the difference has a meaning. Each value is the median of 3
runs, which read the large file 3 times each, and a difference counts only when
it is at least 10% and the 3 runs of a layout are all better or all worse than
those of the other. When a table would fail, its two layouts are measured twice
more: a value is then the median of 9 runs, and a difference that of the 3
measures, shown beside it, where one not clear is none. The design wants, of one
disk, 90% of the reads, and 90% of the writes, or 45% where the journal of
dm-integrity writes each block twice.

## One NVMe

| Measure | Better | One NVMe | monados | Against One NVMe | Share of one disk |
| --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 480 MiB/s | 331 MiB/s | −31% | 69% |
| Programs, first read | more | 1258 MiB/s | 825 MiB/s | −34% | 66% |
| Large file, written | more | 458 MiB/s | 294 MiB/s | −36% | 64% |
| Large file, read | more | 816 MiB/s | 759 MiB/s | not clear | 93% |
| CPU to write 1 GiB | less | 3.98 s | 5.43 s | +36% | 136% |
| CPU to read 1 GiB | less | 2.55 s | 2.81 s | +10% | 110% |
| 4 KiB random reads | more | 10256 per second | 9298 per second | not clear | 91% |
| 4 KiB random writes | more | 3689 per second | 3461 per second | not clear | 94% |
| 4 KiB read, median wait | less | 65 µs | 123 µs | +89% | 189% |
| 4 KiB writes, each synced | more | 771 per second | 639 per second | −17% | 83% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 480 MiB/s | 406 MiB/s | 301 MiB/s | −26% | 63% |
| Programs, first read | more | 1258 MiB/s | 1123 MiB/s | 831 MiB/s | −26% | 66% |
| Large file, written | more | 458 MiB/s | 500 MiB/s | 360 MiB/s | not clear | 79% |
| Large file, read | more | 816 MiB/s | 804 MiB/s | 776 MiB/s | not clear | 95% |
| CPU to write 1 GiB | less | 3.98 s | 4.80 s | 6.23 s | not clear | 157% |
| CPU to read 1 GiB | less | 2.55 s | 2.58 s | 2.83 s | not clear | 111% |
| 4 KiB random reads | more | 10256 per second | 10491 per second | 8773 per second | −16% | 86% |
| 4 KiB random writes | more | 3689 per second | 3498 per second | 3375 per second | not clear | 91% |
| 4 KiB read, median wait | less | 65 µs | 66 µs | 123 µs | +87% | 189% |
| 4 KiB writes, each synced | more | 771 per second | 741 per second | 520 per second | −30% | 67% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 458 MiB/s | 447 MiB/s | 500 MiB/s | +12% | 109% |
| Large file, read | more | 816 MiB/s | 835 MiB/s | 817 MiB/s | not clear | 100% |
| CPU to write 1 GiB | less | 3.98 s | 5.53 s | 3.93 s | −29% | 99% |
| CPU to read 1 GiB | less | 2.55 s | 2.55 s | 2.05 s | −20% | 80% |
| 4 KiB random reads | more | 10256 per second | 10886 per second | 11032 per second | not clear | 108% |
| 4 KiB random writes | more | 3689 per second | 3444 per second | 3389 per second | not clear | 92% |
| 4 KiB read, median wait | less | 65 µs | 67 µs | 65 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 771 per second | 721 per second | 746 per second | not clear | 97% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 109 MiB/s | 113 MiB/s | 64 MiB/s | −43% | 58% |
| Programs, first read | more | 200 MiB/s | 1212 MiB/s | 851 MiB/s | −30% | 425% |
| Large file, written | more | 160 MiB/s | 136 MiB/s | 66 MiB/s | −51% | 41% |
| Large file, read | more | 204 MiB/s | 811 MiB/s | 785 MiB/s | not clear | 385% |
| CPU to write 1 GiB | less | 3.49 s | 4.64 s | 5.44 s | +17% | 156% |
| CPU to read 1 GiB | less | 2.57 s | 2.57 s | 2.79 s | not clear | 109% |
| 4 KiB random reads | more | 108 per second | 10336 per second | 9147 per second | −12% | 8490% |
| 4 KiB random writes | more | 123 per second | 122 per second | 3755 per second | +2971% | 3059% |
| 4 KiB read, median wait | less | 7963 µs | 65 µs | 125 µs | +92% | 2% |
| 4 KiB writes, each synced | more | 30 per second | 25 per second | 41 per second | +64% | 136% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 160 MiB/s | 74 MiB/s | 68 MiB/s | not clear | 42% |
| Large file, read | more | 204 MiB/s | 203 MiB/s | 200 MiB/s | not clear | 98% |
| CPU to write 1 GiB | less | 3.49 s | 5.26 s | 4.56 s | −13% | 131% |
| CPU to read 1 GiB | less | 2.57 s | 2.51 s | 1.93 s | −23% | 75% |
| 4 KiB random reads | more | 108 per second | 108 per second | 94 per second | not clear | 87% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7963 µs | 7963 µs | 7963 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 40 per second | 41 per second | not clear | 134% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS.

- One NVMe: Programs, written, −31%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −34%: a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −36%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +36%: a second disk of any kind joins with no reformat
- One NVMe: CPU to read 1 GiB, +10%: within its limit, 75% of the speed of plain NixOS, that of any processor but a Xeon: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +89%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −17%: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −26%: within its limit, 65% of the speed of plain NixOS, that of any processor but a Xeon: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −26%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB random reads, −16%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +87%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −30%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −43%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −30%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −51%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +17%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB random reads, −12%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +92%: a bad block is repaired from the other copy

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-26, `c9df5593ae52`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Settings:

- `mounts./persist/fast` with `x-systemd.device-timeout=180` (One NVMe, One NVMe and its partner, an HDD, Three HDDs, the large data)

No result moved clearly.

### 2026-12-26, `f0e1c14e2ebd`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

Settings:

- `md.system.settings.crypttabExtraOpts` with `x-systemd.device-timeout=120`

No result moved clearly.

### 2026-12-25, `cd997183863a`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Settings:

- `md.system.settings.crypttabExtraOpts` set to `["tries=0"]`

No result moved clearly.

### 2026-12-25, `0aa6684370ca`

Measures removed:

- Three HDDs, the large data on RAID5: Large file, written
- Three HDDs, the large data on RAID5: Large file, read
- Three HDDs, the large data on RAID5: CPU to write 1 GiB
- Three HDDs, the large data on RAID5: CPU to read 1 GiB
- Three HDDs, the large data on RAID5: 4 KiB random reads
- Three HDDs, the large data on RAID5: 4 KiB random writes
- Three HDDs, the large data on RAID5: 4 KiB read, median wait
- Three HDDs, the large data on RAID5: 4 KiB writes, each synced

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Two NVMe, the system: Large file, written | monados | 366 MiB/s (−10%) | 370 MiB/s (−32%) | worse |
| Two NVMe, the system: CPU to write 1 GiB | monados | 6.21 s (+47%) | 6.08 s (+72%) | worse |
| Two NVMe, the system: 4 KiB random writes | monados | 3688 per second (+3%) | 2974 per second (−19%) | worse |
| Two NVMe, the fast data: Large file, written | Plain NixOS | 450 MiB/s (+10%) | 462 MiB/s (−15%) | worse |
| Two NVMe, the fast data: Large file, written | monados | 505 MiB/s (+23%) | 510 MiB/s (−6%) | worse |
| Two NVMe, the fast data: CPU to write 1 GiB | Plain NixOS | 5.45 s (+29%) | 5.40 s (+53%) | worse |
| Two NVMe, the fast data: CPU to write 1 GiB | monados | 3.92 s (−7%) | 3.86 s (+9%) | worse |
| One NVMe and its partner, an HDD: Programs, written | Plain NixOS | 108 MiB/s (+4%) | 110 MiB/s (+15%) | better |
| One NVMe and its partner, an HDD: CPU to write 1 GiB | Plain NixOS | 4.68 s (+34%) | 4.12 s (+20%) | better |
| Three HDDs, the large data: CPU to write 1 GiB | Plain NixOS | 6.33 s (+81%) | 5.13 s (+49%) | better |
| Three HDDs, the large data: CPU to read 1 GiB | monados | 2.27 s (−11%) | 1.65 s (−35%) | better |

### 2026-12-25, `5163b24fadef`

The first result kept.
