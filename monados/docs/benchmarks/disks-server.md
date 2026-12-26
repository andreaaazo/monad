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
| Programs, written | more | 612 MiB/s | 378 MiB/s | −38% | 62% |
| Programs, first read | more | 692 MiB/s | 636 MiB/s | not clear | 92% |
| Large file, written | more | 813 MiB/s | 355 MiB/s | −56% | 44% |
| Large file, read | more | 783 MiB/s | 884 MiB/s | +13% | 113% |
| CPU to write 1 GiB | less | 2.67 s | 4.99 s | +87% | 187% |
| CPU to read 1 GiB | less | 2.33 s | 2.66 s | +14% | 114% |
| 4 KiB random reads | more | 8226 per second | 8087 per second | not clear | 98% |
| 4 KiB random writes | more | 3954 per second | 4000 per second | not clear | 101% |
| 4 KiB read, median wait | less | 72 µs | 124 µs | +72% | 172% |
| 4 KiB writes, each synced | more | 822 per second | 617 per second | −25% | 75% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 612 MiB/s | 484 MiB/s | 344 MiB/s | −29% | 56% |
| Programs, first read | more | 692 MiB/s | 848 MiB/s | 783 MiB/s | not clear | 113% |
| Large file, written | more | 813 MiB/s | 510 MiB/s | 411 MiB/s | not clear | 51% |
| Large file, read | more | 783 MiB/s | 784 MiB/s | 954 MiB/s | +22% | 122% |
| CPU to write 1 GiB | less | 2.67 s | 4.58 s | 6.25 s | not clear | 234% |
| CPU to read 1 GiB | less | 2.33 s | 2.32 s | 2.65 s | +14% | 114% |
| 4 KiB random reads | more | 8226 per second | 8779 per second | 7582 per second | −14% | 92% |
| 4 KiB random writes | more | 3954 per second | 3633 per second | 3842 per second | not clear | 97% |
| 4 KiB read, median wait | less | 72 µs | 72 µs | 125 µs | +74% | 174% |
| 4 KiB writes, each synced | more | 822 per second | 760 per second | 336 per second | −56% | 41% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 813 MiB/s | 666 MiB/s | 712 MiB/s | not clear | 88% |
| Large file, read | more | 783 MiB/s | 869 MiB/s | 780 MiB/s | −10% | 100% |
| CPU to write 1 GiB | less | 2.67 s | 4.23 s | 3.45 s | −18% | 129% |
| CPU to read 1 GiB | less | 2.33 s | 2.19 s | 2.15 s | not clear | 92% |
| 4 KiB random reads | more | 8226 per second | 8782 per second | 7844 per second | not clear | 95% |
| 4 KiB random writes | more | 3954 per second | 3636 per second | 3661 per second | not clear | 93% |
| 4 KiB read, median wait | less | 72 µs | 72 µs | 73 µs | not clear | 101% |
| 4 KiB writes, each synced | more | 822 per second | 799 per second | 806 per second | not clear | 98% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 88 MiB/s | 83 MiB/s | 61 MiB/s | −27% | 69% |
| Programs, first read | more | 195 MiB/s | 750 MiB/s | 671 MiB/s | not clear | 344% |
| Large file, written | more | 161 MiB/s | 131 MiB/s | 54 MiB/s | −59% | 34% |
| Large file, read | more | 191 MiB/s | 765 MiB/s | 914 MiB/s | +19% | 478% |
| CPU to write 1 GiB | less | 3.43 s | 7.06 s | 9.71 s | +38% | 283% |
| CPU to read 1 GiB | less | 3.61 s | 2.48 s | 2.66 s | not clear | 74% |
| 4 KiB random reads | more | 108 per second | 8759 per second | 8044 per second | not clear | 7469% |
| 4 KiB random writes | more | 123 per second | 122 per second | 4120 per second | +3271% | 3361% |
| 4 KiB read, median wait | less | 7897 µs | 73 µs | 116 µs | +59% | 1% |
| 4 KiB writes, each synced | more | 26 per second | 24 per second | 43 per second | +75% | 166% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 161 MiB/s | 86 MiB/s | 63 MiB/s | not clear | 39% |
| Large file, read | more | 191 MiB/s | 195 MiB/s | 198 MiB/s | not clear | 104% |
| CPU to write 1 GiB | less | 3.43 s | 12 s | 12 s | not clear | 350% |
| CPU to read 1 GiB | less | 3.61 s | 3.38 s | 2.80 s | −17% | 78% |
| 4 KiB random reads | more | 108 per second | 107 per second | 123 per second | not clear | 114% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | 7897 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 26 per second | 35 per second | 35 per second | not clear | 137% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS.

- One NVMe: Programs, written, −38%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −56%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +87%: a second disk of any kind joins with no reformat
- One NVMe: CPU to read 1 GiB, +14%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +72%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −25%: within its limit, 60% of the speed of plain NixOS, that of the generation of 8573C, which lost more: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −29%: within its limit, 65% of the speed of plain NixOS, the common one: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: CPU to read 1 GiB, +14%: within its limit, 75% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB random reads, −14%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +74%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −56%: within its limit, 25% of the speed of plain NixOS, that of the generation of 8573C, which lost more, and past the common one, 50%: a bad block is repaired from the other copy
- Two NVMe, the fast data: Large file, read, −10%: a reading varies this much, and no setting of ours explains it
- One NVMe and its partner, an HDD: Programs, written, −27%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −59%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +38%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +59%: a bad block is repaired from the other copy

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-26, `8bb692d5ae19`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Settings:

- `mounts./persist/fast` with `x-systemd.requires=systemd-cryptsetup@fast.service` (One NVMe, One NVMe and its partner, an HDD, Three HDDs, the large data)

No result moved clearly.

### 2026-12-26, `bfc65e432d2d`

Settings:

- `md.system.settings.crypttabExtraOpts` without `x-systemd.device-timeout=120`, with `x-systemd.device-timeout=150`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Two NVMe, the system: Large file, written | monados | 360 MiB/s (−21%) | 367 MiB/s (−30%) | worse |
| Two NVMe, the fast data: Large file, written | Plain NixOS | 447 MiB/s (−2%) | 443 MiB/s (−16%) | worse |
| Two NVMe, the fast data: Large file, written | monados | 500 MiB/s (+9%) | 490 MiB/s (−7%) | worse |
| Two NVMe, the fast data: CPU to write 1 GiB | monados | 3.93 s (−1%) | 4.01 s (+10%) | worse |
| Three HDDs, the large data: CPU to write 1 GiB | monados | 4.56 s (+31%) | 5.27 s (+51%) | worse |
| Three HDDs, the large data: CPU to read 1 GiB | monados | 1.93 s (−25%) | 1.83 s (−35%) | better |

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
