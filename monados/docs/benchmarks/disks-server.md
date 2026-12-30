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
| Space of the programs | less | 411 MiB | 277 MiB | −33% | 67% |
| Programs, written | more | 635 MiB/s | 388 MiB/s | −39% | 61% |
| Programs, first read | more | 911 MiB/s | 825 MiB/s | not clear | 91% |
| Large file, written | more | 789 MiB/s | 396 MiB/s | −50% | 50% |
| Large file, read | more | 798 MiB/s | 861 MiB/s | not clear | 108% |
| CPU to write 1 GiB | less | 2.63 s | 4.50 s | +71% | 171% |
| CPU to read 1 GiB | less | 2.35 s | 2.69 s | not clear | 114% |
| 4 KiB random reads | more | 12334 per second | 10269 per second | −17% | 83% |
| 4 KiB random writes | more | 5073 per second | 4377 per second | −14% | 86% |
| 4 KiB read, median wait | less | 53 µs | 94 µs | +77% | 177% |
| 4 KiB writes, each synced | more | 1043 per second | 753 per second | −28% | 72% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 277 MiB | −33% | 67% |
| Programs, written | more | 635 MiB/s | 485 MiB/s | 312 MiB/s | −36% | 49% |
| Programs, first read | more | 911 MiB/s | 843 MiB/s | 750 MiB/s | −11% | 82% |
| Large file, written | more | 789 MiB/s | 576 MiB/s | 431 MiB/s | not clear | 55% |
| Large file, read | more | 798 MiB/s | 845 MiB/s | 809 MiB/s | not clear | 101% |
| CPU to write 1 GiB | less | 2.63 s | 4.18 s | 6.08 s | not clear | 231% |
| CPU to read 1 GiB | less | 2.35 s | 2.28 s | 2.88 s | +26% | 123% |
| 4 KiB random reads | more | 12334 per second | 11182 per second | 9836 per second | not clear | 80% |
| 4 KiB random writes | more | 5073 per second | 4620 per second | 4670 per second | not clear | 92% |
| 4 KiB read, median wait | less | 53 µs | 53 µs | 91 µs | +71% | 171% |
| 4 KiB writes, each synced | more | 1043 per second | 883 per second | 350 per second | −60% | 34% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 789 MiB/s | 664 MiB/s | 717 MiB/s | not clear | 91% |
| Large file, read | more | 798 MiB/s | 867 MiB/s | 738 MiB/s | −15% | 92% |
| CPU to write 1 GiB | less | 2.63 s | 4.14 s | 3.35 s | −19% | 127% |
| CPU to read 1 GiB | less | 2.35 s | 2.23 s | 2.22 s | not clear | 94% |
| 4 KiB random reads | more | 12334 per second | 11449 per second | 10965 per second | not clear | 89% |
| 4 KiB random writes | more | 5073 per second | 4529 per second | 4445 per second | not clear | 88% |
| 4 KiB read, median wait | less | 53 µs | 54 µs | 52 µs | not clear | 99% |
| 4 KiB writes, each synced | more | 1043 per second | 865 per second | 997 per second | +15% | 95% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 277 MiB | −33% | 67% |
| Programs, written | more | 120 MiB/s | 111 MiB/s | 52 MiB/s | −53% | 43% |
| Programs, first read | more | 191 MiB/s | 790 MiB/s | 701 MiB/s | not clear | 366% |
| Large file, written | more | 162 MiB/s | 137 MiB/s | 50 MiB/s | −63% | 31% |
| Large file, read | more | 194 MiB/s | 799 MiB/s | 861 MiB/s | not clear | 444% |
| CPU to write 1 GiB | less | 3.87 s | 8.13 s | 10 s | +27% | 267% |
| CPU to read 1 GiB | less | 3.68 s | 2.41 s | 2.71 s | +12% | 74% |
| 4 KiB random reads | more | 108 per second | 11131 per second | 10241 per second | not clear | 9510% |
| 4 KiB random writes | more | 123 per second | 122 per second | 4718 per second | +3764% | 3849% |
| 4 KiB read, median wait | less | 7963 µs | 53 µs | 89 µs | +67% | 1% |
| 4 KiB writes, each synced | more | 27 per second | 24 per second | 40 per second | +63% | 148% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 162 MiB/s | 75 MiB/s | 83 MiB/s | not clear | 51% |
| Large file, read | more | 194 MiB/s | 187 MiB/s | 194 MiB/s | not clear | 100% |
| CPU to write 1 GiB | less | 3.87 s | 14 s | 15 s | not clear | 383% |
| CPU to read 1 GiB | less | 3.68 s | 3.88 s | 3.29 s | not clear | 89% |
| 4 KiB random reads | more | 108 per second | 107 per second | 94 per second | −12% | 87% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7963 µs | 7963 µs | 7897 µs | not clear | 99% |
| 4 KiB writes, each synced | more | 27 per second | 35 per second | 34 per second | not clear | 126% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS. On a
processor whose generation has too few runs to set its limits, it fails only on
that space.

- Speed not judged: CPU family 6, model 106, has fewer than the 3 runs that set its limits
- One NVMe: Programs, written, −39%: not judged: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −50%: not judged: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +71%: not judged: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB random reads, −17%: not judged: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB random writes, −14%: not judged: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +77%: not judged: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −28%: not judged, past the common limit, 75%: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −36%: not judged, past the common limit, 65%: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −11%: not judged: a bad block is repaired from the other copy
- Two NVMe, the system: CPU to read 1 GiB, +26%: not judged: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +71%: not judged: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −60%: not judged, past the common limit, 50%: a bad block is repaired from the other copy
- Two NVMe, the fast data: Large file, read, −15%: not judged: a reading varies this much, and no setting of ours explains it
- One NVMe and its partner, an HDD: Programs, written, −53%: not judged: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −63%: not judged: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +27%: not judged: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to read 1 GiB, +12%: not judged: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +67%: not judged: a bad block is repaired from the other copy
- Three HDDs, the large data: 4 KiB random reads, −12%: not judged: longer checksums are read once: with time the loss goes

Versions: Linux 6.18.71, NixOS 27.05.20261228.c4761e9, btrfs-progs 7.3, cryptsetup 2.8.9, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-30, `4557a01fce27`

Measured on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

Versions:

- Linux from `6.18.68` to `6.18.71`
- NixOS from `27.05.20261216.23bf328` to `27.05.20261228.c4761e9`
- cryptsetup from `2.8.8` to `2.8.9`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| One NVMe: Space of the programs | monados | 209 MiB | 277 MiB | worse |
| Two NVMe, the system: Space of the programs | monados | 209 MiB | 277 MiB | worse |
| One NVMe and its partner, an HDD: Space of the programs | monados | 209 MiB | 277 MiB | worse |

### 2026-12-27, `31ac12d637fd`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

Settings:

- `mounts./persist/fast` with `x-systemd.after=unlock-fast-0.service`, with `x-systemd.after=unlock-fast-1.service` (Two NVMe, the system, Two NVMe, the fast data)
- `mounts./persist/large` with `x-systemd.after=unlock-large-1.service`, with `x-systemd.after=unlock-large-2.service`, with `x-systemd.after=unlock-large-3.service` (One NVMe and its partner, an HDD, Three HDDs, the large data)

No result moved clearly.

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
