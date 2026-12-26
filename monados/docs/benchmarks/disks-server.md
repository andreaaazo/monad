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
| Programs, written | more | 499 MiB/s | 338 MiB/s | −32% | 68% |
| Programs, first read | more | 1190 MiB/s | 838 MiB/s | −30% | 70% |
| Large file, written | more | 526 MiB/s | 254 MiB/s | −52% | 48% |
| Large file, read | more | 817 MiB/s | 746 MiB/s | not clear | 91% |
| CPU to write 1 GiB | less | 3.66 s | 6.04 s | +65% | 165% |
| CPU to read 1 GiB | less | 2.61 s | 2.84 s | not clear | 109% |
| 4 KiB random reads | more | 10312 per second | 9348 per second | not clear | 91% |
| 4 KiB random writes | more | 3563 per second | 3398 per second | not clear | 95% |
| 4 KiB read, median wait | less | 68 µs | 131 µs | +92% | 192% |
| 4 KiB writes, each synced | more | 766 per second | 617 per second | −20% | 80% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% (of −48%, −48%, −48%) | 52% |
| Programs, written | more | 499 MiB/s | 410 MiB/s | 301 MiB/s | −26% (of −26%, −26%, −27%) | 60% |
| Programs, first read | more | 1190 MiB/s | 1171 MiB/s | 911 MiB/s | −20% (of −20%, −18%, −28%) | 77% |
| Large file, written | more | 526 MiB/s | 507 MiB/s | 367 MiB/s | −26% (of not clear, −26%, −29%) | 70% |
| Large file, read | more | 817 MiB/s | 803 MiB/s | 766 MiB/s | not clear (of not clear, not clear, not clear) | 94% |
| CPU to write 1 GiB | less | 3.66 s | 4.83 s | 6.27 s | +28% (of not clear, +28%, +30%) | 171% |
| CPU to read 1 GiB | less | 2.61 s | 2.60 s | 2.84 s | not clear (of +10%, not clear, not clear) | 109% |
| 4 KiB random reads | more | 10312 per second | 9637 per second | 8449 per second | −14% (of −26%, not clear, −14%) | 82% |
| 4 KiB random writes | more | 3563 per second | 3151 per second | 3353 per second | not clear (of not clear, not clear, not clear) | 94% |
| 4 KiB read, median wait | less | 68 µs | 68 µs | 134 µs | +97% (of +100%, +97%, +94%) | 197% |
| 4 KiB writes, each synced | more | 766 per second | 717 per second | 515 per second | −28% (of −28%, −30%, −28%) | 67% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 526 MiB/s | 443 MiB/s | 490 MiB/s | +11% (of +11%, not clear, +13%) | 93% |
| Large file, read | more | 817 MiB/s | 827 MiB/s | 837 MiB/s | not clear (of not clear, not clear, not clear) | 102% |
| CPU to write 1 GiB | less | 3.66 s | 5.52 s | 4.01 s | −27% (of −28%, −24%, −27%) | 110% |
| CPU to read 1 GiB | less | 2.61 s | 2.57 s | 1.99 s | −22% (of −23%, −22%, −22%) | 76% |
| 4 KiB random reads | more | 10312 per second | 10592 per second | 10669 per second | not clear (of not clear, not clear, not clear) | 103% |
| 4 KiB random writes | more | 3563 per second | 3313 per second | 3317 per second | not clear (of not clear, not clear, not clear) | 93% |
| 4 KiB read, median wait | less | 68 µs | 68 µs | 67 µs | not clear (of not clear, not clear, not clear) | 98% |
| 4 KiB writes, each synced | more | 766 per second | 709 per second | 726 per second | not clear (of not clear, not clear, not clear) | 95% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 105 MiB/s | 109 MiB/s | 66 MiB/s | −40% | 63% |
| Programs, first read | more | 201 MiB/s | 1188 MiB/s | 853 MiB/s | −28% | 424% |
| Large file, written | more | 161 MiB/s | 138 MiB/s | 65 MiB/s | −53% | 40% |
| Large file, read | more | 201 MiB/s | 808 MiB/s | 773 MiB/s | not clear | 385% |
| CPU to write 1 GiB | less | 3.49 s | 4.38 s | 5.62 s | +28% | 161% |
| CPU to read 1 GiB | less | 2.81 s | 2.57 s | 2.81 s | not clear | 100% |
| 4 KiB random reads | more | 108 per second | 9771 per second | 9171 per second | not clear | 8514% |
| 4 KiB random writes | more | 123 per second | 122 per second | 3681 per second | +2910% | 2999% |
| 4 KiB read, median wait | less | 7897 µs | 69 µs | 131 µs | +89% | 2% |
| 4 KiB writes, each synced | more | 30 per second | 25 per second | 43 per second | +69% | 144% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 161 MiB/s | 95 MiB/s | 65 MiB/s | −32% | 40% |
| Large file, read | more | 201 MiB/s | 204 MiB/s | 199 MiB/s | not clear | 99% |
| CPU to write 1 GiB | less | 3.49 s | 5.54 s | 5.27 s | not clear | 151% |
| CPU to read 1 GiB | less | 2.81 s | 2.72 s | 1.83 s | −33% | 65% |
| 4 KiB random reads | more | 108 per second | 108 per second | 123 per second | not clear | 114% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | 7897 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 40 per second | 40 per second | not clear | 137% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS.

- One NVMe: Programs, written, −32%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −30%: a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −52%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +65%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +92%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −20%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −26% (of −26%, −26%, −27%): within its limit, 65% of the speed of plain NixOS, the common one: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −20% (of −20%, −18%, −28%): a bad block is repaired from the other copy
- Two NVMe, the system: Large file, written, −26% (of not clear, −26%, −29%): a bad block is repaired from the other copy
- Two NVMe, the system: CPU to write 1 GiB, +28% (of not clear, +28%, +30%): a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB random reads, −14% (of −26%, not clear, −14%): a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +97% (of +100%, +97%, +94%): a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −28% (of −28%, −30%, −28%): within its limit, 50% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −40%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −28%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −53%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +28%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +89%: a bad block is repaired from the other copy
- Three HDDs, the large data: Large file, written, −32%: a simulated HDD pays for each request, a real one for each seek

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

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
