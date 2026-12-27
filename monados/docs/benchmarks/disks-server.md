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
| Programs, written | more | 970 MiB/s | 518 MiB/s | −47% | 53% |
| Programs, first read | more | 1681 MiB/s | 1166 MiB/s | −31% | 69% |
| Large file, written | more | 1105 MiB/s | 413 MiB/s | −63% | 37% |
| Large file, read | more | 1308 MiB/s | 1278 MiB/s | not clear | 98% |
| CPU to write 1 GiB | less | 1.91 s | 3.91 s | +105% | 205% |
| CPU to read 1 GiB | less | 1.42 s | 1.86 s | +31% | 131% |
| 4 KiB random reads | more | 9772 per second | 9135 per second | not clear | 93% |
| 4 KiB random writes | more | 5479 per second | 5897 per second | not clear | 108% |
| 4 KiB read, median wait | less | 36 µs | 39 µs | not clear | 109% |
| 4 KiB writes, each synced | more | 1172 per second | 941 per second | −20% | 80% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 970 MiB/s | 624 MiB/s | 471 MiB/s | −24% | 49% |
| Programs, first read | more | 1681 MiB/s | 1604 MiB/s | 1221 MiB/s | −24% | 73% |
| Large file, written | more | 1105 MiB/s | 703 MiB/s | 524 MiB/s | not clear | 47% |
| Large file, read | more | 1308 MiB/s | 1325 MiB/s | 1358 MiB/s | not clear | 104% |
| CPU to write 1 GiB | less | 1.91 s | 3.32 s | 4.61 s | not clear | 241% |
| CPU to read 1 GiB | less | 1.42 s | 1.41 s | 1.88 s | +33% | 132% |
| 4 KiB random reads | more | 9772 per second | 8839 per second | 9038 per second | not clear | 92% |
| 4 KiB random writes | more | 5479 per second | 5437 per second | 6322 per second | +16% | 115% |
| 4 KiB read, median wait | less | 36 µs | 36 µs | 37 µs | not clear | 103% |
| 4 KiB writes, each synced | more | 1172 per second | 1086 per second | 731 per second | −33% | 62% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 1105 MiB/s | 863 MiB/s | 909 MiB/s | not clear | 82% |
| Large file, read | more | 1308 MiB/s | 1389 MiB/s | 1351 MiB/s | not clear | 103% |
| CPU to write 1 GiB | less | 1.91 s | 3.27 s | 2.71 s | −17% | 142% |
| CPU to read 1 GiB | less | 1.42 s | 1.37 s | 1.32 s | not clear | 93% |
| 4 KiB random reads | more | 9772 per second | 10756 per second | 10215 per second | not clear | 105% |
| 4 KiB random writes | more | 5479 per second | 4872 per second | 4855 per second | not clear | 89% |
| 4 KiB read, median wait | less | 36 µs | 36 µs | 36 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 1172 per second | 1076 per second | 1088 per second | not clear | 93% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 147 MiB/s | 132 MiB/s | 57 MiB/s | −57% | 39% |
| Programs, first read | more | 191 MiB/s | 1680 MiB/s | 1181 MiB/s | −30% | 617% |
| Large file, written | more | 189 MiB/s | 137 MiB/s | 45 MiB/s | −67% | 24% |
| Large file, read | more | 191 MiB/s | 1326 MiB/s | 1365 MiB/s | not clear | 714% |
| CPU to write 1 GiB | less | 1.78 s | 2.74 s | 4.60 s | +68% | 258% |
| CPU to read 1 GiB | less | 1.48 s | 1.37 s | 1.84 s | +34% | 124% |
| 4 KiB random reads | more | 108 per second | 9347 per second | 9104 per second | not clear | 8450% |
| 4 KiB random writes | more | 123 per second | 122 per second | 6023 per second | +4826% | 4907% |
| 4 KiB read, median wait | less | 8028 µs | 36 µs | 37 µs | not clear | 0% |
| 4 KiB writes, each synced | more | 30 per second | 29 per second | 44 per second | +48% | 146% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 189 MiB/s | 111 MiB/s | 74 MiB/s | not clear | 39% |
| Large file, read | more | 191 MiB/s | 179 MiB/s | 198 MiB/s | +11% | 104% |
| CPU to write 1 GiB | less | 1.78 s | 2.81 s | 3.37 s | not clear | 189% |
| CPU to read 1 GiB | less | 1.48 s | 1.48 s | 1.36 s | not clear | 92% |
| 4 KiB random reads | more | 108 per second | 107 per second | 123 per second | +14% | 114% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 8028 µs | 8028 µs | 8028 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 40 per second | 41 per second | not clear | 136% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS. On a
processor whose generation has too few runs to set its limits, it fails only on
that space.

- One NVMe: Programs, written, −47%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −31%: a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −63%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +105%: a second disk of any kind joins with no reformat
- One NVMe: CPU to read 1 GiB, +31%: within its limit, 60% of the speed of plain NixOS, that of its generation, which lost more: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −20%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −24%: within its limit, 50% of the speed of plain NixOS, that of its generation, which lost more: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −24%: a bad block is repaired from the other copy
- Two NVMe, the system: CPU to read 1 GiB, +33%: within its limit, 50% of the speed of plain NixOS, that of its generation, which lost more: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −33%: within its limit, 35% of the speed of plain NixOS, that of its generation, which lost more: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −57%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −30%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −67%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +68%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to read 1 GiB, +34%: a bad block is repaired from the other copy

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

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
