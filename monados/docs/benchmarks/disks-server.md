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
| Programs, written | more | 687 MiB/s | 475 MiB/s | −31% | 69% |
| Programs, first read | more | 1777 MiB/s | 1199 MiB/s | −33% | 67% |
| Large file, written | more | 711 MiB/s | 337 MiB/s | −53% | 47% |
| Large file, read | more | 1573 MiB/s | 1360 MiB/s | −14% | 86% |
| CPU to write 1 GiB | less | 2.74 s | 4.45 s | +62% | 162% |
| CPU to read 1 GiB | less | 1.47 s | 1.67 s | +14% | 114% |
| 4 KiB random reads | more | 14118 per second | 14384 per second | not clear | 102% |
| 4 KiB random writes | more | 5749 per second | 5390 per second | not clear | 94% |
| 4 KiB read, median wait | less | 47 µs | 89 µs | +89% | 189% |
| 4 KiB writes, each synced | more | 1140 per second | 978 per second | −14% | 86% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 687 MiB/s | 540 MiB/s | 412 MiB/s | −24% | 60% |
| Programs, first read | more | 1777 MiB/s | 1583 MiB/s | 1259 MiB/s | −20% | 71% |
| Large file, written | more | 711 MiB/s | 598 MiB/s | 480 MiB/s | not clear | 68% |
| Large file, read | more | 1573 MiB/s | 1495 MiB/s | 1455 MiB/s | not clear | 92% |
| CPU to write 1 GiB | less | 2.74 s | 4.03 s | 4.86 s | not clear | 177% |
| CPU to read 1 GiB | less | 1.47 s | 1.53 s | 1.66 s | not clear | 113% |
| 4 KiB random reads | more | 14118 per second | 13724 per second | 13549 per second | not clear | 96% |
| 4 KiB random writes | more | 5749 per second | 5611 per second | 5832 per second | not clear | 101% |
| 4 KiB read, median wait | less | 47 µs | 46 µs | 89 µs | +91% | 189% |
| 4 KiB writes, each synced | more | 1140 per second | 1101 per second | 784 per second | −29% | 69% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 711 MiB/s | 622 MiB/s | 671 MiB/s | not clear | 94% |
| Large file, read | more | 1573 MiB/s | 1590 MiB/s | 1369 MiB/s | −14% | 87% |
| CPU to write 1 GiB | less | 2.74 s | 3.97 s | 2.86 s | −28% | 104% |
| CPU to read 1 GiB | less | 1.47 s | 1.49 s | 1.18 s | not clear | 80% |
| 4 KiB random reads | more | 14118 per second | 16643 per second | 16399 per second | not clear | 116% |
| 4 KiB random writes | more | 5749 per second | 5612 per second | 5450 per second | not clear | 95% |
| 4 KiB read, median wait | less | 47 µs | 46 µs | 46 µs | not clear | 99% |
| 4 KiB writes, each synced | more | 1140 per second | 1113 per second | 1140 per second | not clear | 100% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 88 MiB/s | 86 MiB/s | 63 MiB/s | −27% | 71% |
| Programs, first read | more | 197 MiB/s | 1736 MiB/s | 1309 MiB/s | −25% | 664% |
| Large file, written | more | 168 MiB/s | 144 MiB/s | 42 MiB/s | −71% | 25% |
| Large file, read | more | 199 MiB/s | 1533 MiB/s | 1416 MiB/s | not clear | 713% |
| CPU to write 1 GiB | less | 2.45 s | 3.04 s | 4.49 s | +48% | 183% |
| CPU to read 1 GiB | less | 1.31 s | 1.47 s | 1.68 s | not clear | 128% |
| 4 KiB random reads | more | 108 per second | 15112 per second | 14049 per second | not clear | 13042% |
| 4 KiB random writes | more | 123 per second | 123 per second | 5791 per second | +4627% | 4718% |
| 4 KiB read, median wait | less | 7897 µs | 47 µs | 87 µs | +85% | 1% |
| 4 KiB writes, each synced | more | 30 per second | 24 per second | 44 per second | +84% | 146% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 168 MiB/s | 99 MiB/s | 67 MiB/s | not clear | 40% |
| Large file, read | more | 199 MiB/s | 197 MiB/s | 199 MiB/s | not clear | 100% |
| CPU to write 1 GiB | less | 2.45 s | 3.74 s | 3.91 s | not clear | 160% |
| CPU to read 1 GiB | less | 1.31 s | 1.35 s | 1.06 s | −21% | 81% |
| 4 KiB random reads | more | 108 per second | 108 per second | 123 per second | +14% | 114% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | 7897 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 41 per second | 41 per second | not clear | 135% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS.

- One NVMe: Programs, written, −31%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −33%: a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −53%: a second disk of any kind joins with no reformat
- One NVMe: Large file, read, −14%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +62%: a second disk of any kind joins with no reformat
- One NVMe: CPU to read 1 GiB, +14%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +89%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −14%: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −24%: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −20%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +91%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −29%: a bad block is repaired from the other copy
- Two NVMe, the fast data: Large file, read, −14%: a reading varies this much, and no setting of ours explains it
- One NVMe and its partner, an HDD: Programs, written, −27%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −25%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −71%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +48%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +85%: a bad block is repaired from the other copy

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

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
