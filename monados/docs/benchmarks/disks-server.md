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
| Programs, written | more | 662 MiB/s | 390 MiB/s | −41% | 59% |
| Programs, first read | more | 1701 MiB/s | 1055 MiB/s | −38% | 62% |
| Large file, written | more | 728 MiB/s | 372 MiB/s | not clear | 51% |
| Large file, read | more | 1325 MiB/s | 1174 MiB/s | −11% | 89% |
| CPU to write 1 GiB | less | 2.73 s | 4.30 s | +58% | 158% |
| CPU to read 1 GiB | less | 1.64 s | 1.86 s | +13% | 113% |
| 4 KiB random reads | more | 14417 per second | 13149 per second | not clear | 91% |
| 4 KiB random writes | more | 5281 per second | 5034 per second | not clear | 95% |
| 4 KiB read, median wait | less | 48 µs | 90 µs | +87% | 187% |
| 4 KiB writes, each synced | more | 1072 per second | 912 per second | −15% | 85% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 662 MiB/s | 508 MiB/s | 380 MiB/s | −25% | 57% |
| Programs, first read | more | 1701 MiB/s | 1537 MiB/s | 1157 MiB/s | −25% | 68% |
| Large file, written | more | 728 MiB/s | 668 MiB/s | 459 MiB/s | not clear | 63% |
| Large file, read | more | 1325 MiB/s | 1344 MiB/s | 1235 MiB/s | not clear | 93% |
| CPU to write 1 GiB | less | 2.73 s | 3.49 s | 5.18 s | not clear | 190% |
| CPU to read 1 GiB | less | 1.64 s | 1.60 s | 1.84 s | +15% | 112% |
| 4 KiB random reads | more | 14417 per second | 14681 per second | 13172 per second | −10% | 91% |
| 4 KiB random writes | more | 5281 per second | 5007 per second | 5439 per second | not clear | 103% |
| 4 KiB read, median wait | less | 48 µs | 48 µs | 87 µs | +81% | 181% |
| 4 KiB writes, each synced | more | 1072 per second | 1054 per second | 706 per second | −33% | 66% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 728 MiB/s | 606 MiB/s | 645 MiB/s | not clear | 89% |
| Large file, read | more | 1325 MiB/s | 1395 MiB/s | 1244 MiB/s | not clear | 94% |
| CPU to write 1 GiB | less | 2.73 s | 3.94 s | 3.15 s | −20% | 115% |
| CPU to read 1 GiB | less | 1.64 s | 1.59 s | 1.42 s | −11% | 87% |
| 4 KiB random reads | more | 14417 per second | 13979 per second | 14335 per second | not clear | 99% |
| 4 KiB random writes | more | 5281 per second | 4933 per second | 4979 per second | not clear | 94% |
| 4 KiB read, median wait | less | 48 µs | 48 µs | 47 µs | not clear | 98% |
| 4 KiB writes, each synced | more | 1072 per second | 1015 per second | 1070 per second | not clear | 100% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 84 MiB/s | 82 MiB/s | 52 MiB/s | −37% | 62% |
| Programs, first read | more | 195 MiB/s | 1645 MiB/s | 1158 MiB/s | −30% | 593% |
| Large file, written | more | 159 MiB/s | 149 MiB/s | 59 MiB/s | −60% | 37% |
| Large file, read | more | 191 MiB/s | 1391 MiB/s | 1299 MiB/s | not clear | 679% |
| CPU to write 1 GiB | less | 2.48 s | 3.29 s | 4.33 s | +32% | 175% |
| CPU to read 1 GiB | less | 1.64 s | 1.56 s | 1.80 s | +15% | 110% |
| 4 KiB random reads | more | 108 per second | 13564 per second | 13583 per second | not clear | 12606% |
| 4 KiB random writes | more | 123 per second | 123 per second | 5526 per second | +4411% | 4501% |
| 4 KiB read, median wait | less | 7963 µs | 48 µs | 90 µs | +87% | 1% |
| 4 KiB writes, each synced | more | 30 per second | 26 per second | 43 per second | +67% | 142% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 159 MiB/s | 83 MiB/s | 78 MiB/s | not clear | 49% |
| Large file, read | more | 191 MiB/s | 197 MiB/s | 203 MiB/s | not clear | 106% |
| CPU to write 1 GiB | less | 2.48 s | 4.26 s | 3.82 s | −10% | 154% |
| CPU to read 1 GiB | less | 1.64 s | 1.76 s | 1.21 s | −31% | 74% |
| 4 KiB random reads | more | 108 per second | 108 per second | 123 per second | +14% | 114% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7963 µs | 7963 µs | 7963 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 41 per second | 40 per second | not clear | 134% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS.

- One NVMe: Programs, written, −41%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −38%: a second disk of any kind joins with no reformat
- One NVMe: Large file, read, −11%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +58%: a second disk of any kind joins with no reformat
- One NVMe: CPU to read 1 GiB, +13%: within its limit, 75% of the speed of plain NixOS, that of any processor but a Xeon: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +87%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −15%: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −25%: within its limit, 65% of the speed of plain NixOS, that of any processor but a Xeon: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −25%: a bad block is repaired from the other copy
- Two NVMe, the system: CPU to read 1 GiB, +15%: within its limit, 75% of the speed of plain NixOS, that of any processor but a Xeon: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB random reads, −10%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +81%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −33%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −37%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −30%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −60%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +32%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to read 1 GiB, +15%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +87%: a bad block is repaired from the other copy

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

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
