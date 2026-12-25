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
those of the other. The design wants, of one disk, 90% of the reads, and 90% of
the writes, or 45% where the journal of dm-integrity writes each block twice.

## One NVMe

| Measure | Better | One NVMe | monados | Against One NVMe | Share of one disk |
| --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 496 MiB/s | 334 MiB/s | −33% | 67% |
| Programs, first read | more | 1272 MiB/s | 896 MiB/s | −30% | 70% |
| Large file, written | more | 541 MiB/s | 271 MiB/s | not clear | 50% |
| Large file, read | more | 839 MiB/s | 765 MiB/s | not clear | 91% |
| CPU to write 1 GiB | less | 3.53 s | 5.81 s | +65% | 165% |
| CPU to read 1 GiB | less | 2.54 s | 2.79 s | not clear | 110% |
| 4 KiB random reads | more | 10301 per second | 9508 per second | not clear | 92% |
| 4 KiB random writes | more | 3653 per second | 3480 per second | not clear | 95% |
| 4 KiB read, median wait | less | 68 µs | 132 µs | +94% | 194% |
| 4 KiB writes, each synced | more | 775 per second | 631 per second | −19% | 81% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 496 MiB/s | 420 MiB/s | 312 MiB/s | −26% | 63% |
| Programs, first read | more | 1272 MiB/s | 1132 MiB/s | 912 MiB/s | not clear | 72% |
| Large file, written | more | 541 MiB/s | 472 MiB/s | 370 MiB/s | not clear | 68% |
| Large file, read | more | 839 MiB/s | 822 MiB/s | 778 MiB/s | not clear | 93% |
| CPU to write 1 GiB | less | 3.53 s | 4.92 s | 6.08 s | not clear | 172% |
| CPU to read 1 GiB | less | 2.54 s | 2.57 s | 2.78 s | not clear | 109% |
| 4 KiB random reads | more | 10301 per second | 10016 per second | 8794 per second | −12% | 85% |
| 4 KiB random writes | more | 3653 per second | 3405 per second | 2974 per second | not clear | 81% |
| 4 KiB read, median wait | less | 68 µs | 67 µs | 136 µs | +103% | 200% |
| 4 KiB writes, each synced | more | 775 per second | 738 per second | 525 per second | −29% | 68% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 541 MiB/s | 461 MiB/s | 510 MiB/s | +11% | 94% |
| Large file, read | more | 839 MiB/s | 848 MiB/s | 850 MiB/s | not clear | 101% |
| CPU to write 1 GiB | less | 3.53 s | 5.40 s | 3.86 s | −29% | 109% |
| CPU to read 1 GiB | less | 2.54 s | 2.51 s | 1.98 s | −21% | 78% |
| 4 KiB random reads | more | 10301 per second | 9670 per second | 10609 per second | not clear | 103% |
| 4 KiB random writes | more | 3653 per second | 3409 per second | 3393 per second | not clear | 93% |
| 4 KiB read, median wait | less | 68 µs | 68 µs | 66 µs | not clear | 97% |
| 4 KiB writes, each synced | more | 775 per second | 624 per second | 764 per second | +22% | 99% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 400 MiB | 400 MiB | 209 MiB | −48% | 52% |
| Programs, written | more | 96 MiB/s | 110 MiB/s | 66 MiB/s | −40% | 69% |
| Programs, first read | more | 198 MiB/s | 1217 MiB/s | 880 MiB/s | −28% | 444% |
| Large file, written | more | 148 MiB/s | 142 MiB/s | 58 MiB/s | −59% | 39% |
| Large file, read | more | 203 MiB/s | 808 MiB/s | 783 MiB/s | not clear | 385% |
| CPU to write 1 GiB | less | 3.44 s | 4.12 s | 5.46 s | +33% | 159% |
| CPU to read 1 GiB | less | 2.52 s | 2.57 s | 2.76 s | not clear | 110% |
| 4 KiB random reads | more | 108 per second | 9833 per second | 9401 per second | not clear | 8725% |
| 4 KiB random writes | more | 123 per second | 122 per second | 3755 per second | +2971% | 3059% |
| 4 KiB read, median wait | less | 7897 µs | 68 µs | 127 µs | +87% | 2% |
| 4 KiB writes, each synced | more | 30 per second | 24 per second | 43 per second | +80% | 145% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 148 MiB/s | 77 MiB/s | 74 MiB/s | not clear | 50% |
| Large file, read | more | 203 MiB/s | 202 MiB/s | 203 MiB/s | not clear | 100% |
| CPU to write 1 GiB | less | 3.44 s | 5.13 s | 4.52 s | −12% | 131% |
| CPU to read 1 GiB | less | 2.52 s | 2.55 s | 1.65 s | −35% | 65% |
| 4 KiB random reads | more | 108 per second | 108 per second | 94 per second | not clear | 87% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7897 µs | 7963 µs | 7897 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 41 per second | 40 per second | not clear | 135% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS.

- One NVMe: Programs, written, −33%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −30%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +65%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +94%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −19%: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −26%: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB random reads, −12%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +103%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −29%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −40%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −28%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −59%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +33%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +87%: a bad block is repaired from the other copy

Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, btrfs-progs 7.3, cryptsetup 2.8.8, mdadm 4.6.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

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
