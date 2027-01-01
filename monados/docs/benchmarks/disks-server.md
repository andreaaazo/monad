# Disks of a server benchmark

Measured on 2027-01-01, at `b432b72be0e9`, on `AMD EPYC 9V74 80-Core Processor`.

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
| Space of the programs | less | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 655 MiB/s | 422 MiB/s | −35% | 65% |
| Programs, first read | more | 1803 MiB/s | 1107 MiB/s | −39% | 61% |
| Large file, written | more | 728 MiB/s | 453 MiB/s | −38% | 62% |
| Large file, read | more | 1480 MiB/s | 1323 MiB/s | −11% | 89% |
| CPU to write 1 GiB | less | 2.52 s | 3.79 s | +50% | 150% |
| CPU to read 1 GiB | less | 1.51 s | 1.78 s | +18% | 118% |
| 4 KiB random reads | more | 15154 per second | 13339 per second | −12% | 88% |
| 4 KiB random writes | more | 5394 per second | 5081 per second | not clear | 94% |
| 4 KiB read, median wait | less | 48 µs | 91 µs | +89% | 189% |
| 4 KiB writes, each synced | more | 1094 per second | 918 per second | −16% | 84% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 655 MiB/s | 527 MiB/s | 373 MiB/s | −29% | 57% |
| Programs, first read | more | 1803 MiB/s | 1642 MiB/s | 1167 MiB/s | −29% | 65% |
| Large file, written | more | 728 MiB/s | 673 MiB/s | 491 MiB/s | not clear | 67% |
| Large file, read | more | 1480 MiB/s | 1371 MiB/s | 1318 MiB/s | not clear | 89% |
| CPU to write 1 GiB | less | 2.52 s | 3.49 s | 4.85 s | not clear | 192% |
| CPU to read 1 GiB | less | 1.51 s | 1.59 s | 1.82 s | +14% | 121% |
| 4 KiB random reads | more | 15154 per second | 13717 per second | 13150 per second | not clear | 87% |
| 4 KiB random writes | more | 5394 per second | 5208 per second | 5483 per second | not clear | 102% |
| 4 KiB read, median wait | less | 48 µs | 48 µs | 92 µs | +91% | 191% |
| 4 KiB writes, each synced | more | 1094 per second | 1081 per second | 748 per second | −31% | 68% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 728 MiB/s | 612 MiB/s | 675 MiB/s | +10% | 93% |
| Large file, read | more | 1480 MiB/s | 1482 MiB/s | 1364 MiB/s | not clear | 92% |
| CPU to write 1 GiB | less | 2.52 s | 3.91 s | 3.09 s | −21% | 123% |
| CPU to read 1 GiB | less | 1.51 s | 1.52 s | 1.29 s | −15% | 85% |
| 4 KiB random reads | more | 15154 per second | 14015 per second | 14076 per second | not clear | 93% |
| 4 KiB random writes | more | 5394 per second | 4878 per second | 5087 per second | not clear | 94% |
| 4 KiB read, median wait | less | 48 µs | 48 µs | 48 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 1094 per second | 1028 per second | 1072 per second | not clear | 98% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 80 MiB/s | 81 MiB/s | 52 MiB/s | −35% | 65% |
| Programs, first read | more | 190 MiB/s | 1690 MiB/s | 1162 MiB/s | −31% | 611% |
| Large file, written | more | 165 MiB/s | 144 MiB/s | 63 MiB/s | −57% | 38% |
| Large file, read | more | 195 MiB/s | 1442 MiB/s | 1326 MiB/s | not clear | 678% |
| CPU to write 1 GiB | less | 2.44 s | 3.47 s | 4.31 s | +24% | 177% |
| CPU to read 1 GiB | less | 1.62 s | 1.54 s | 1.76 s | +14% | 109% |
| 4 KiB random reads | more | 108 per second | 14115 per second | 13593 per second | not clear | 12616% |
| 4 KiB random writes | more | 123 per second | 123 per second | 5449 per second | +4348% | 4439% |
| 4 KiB read, median wait | less | 7963 µs | 48 µs | 93 µs | +94% | 1% |
| 4 KiB writes, each synced | more | 29 per second | 24 per second | 43 per second | +77% | 145% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 165 MiB/s | 91 MiB/s | 74 MiB/s | not clear | 45% |
| Large file, read | more | 195 MiB/s | 195 MiB/s | 198 MiB/s | not clear | 101% |
| CPU to write 1 GiB | less | 2.44 s | 5.20 s | 3.78 s | −27% | 155% |
| CPU to read 1 GiB | less | 1.62 s | 1.60 s | 1.51 s | not clear | 93% |
| 4 KiB random reads | more | 108 per second | 108 per second | 94 per second | not clear | 87% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7963 µs | 7963 µs | 7963 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 29 per second | 40 per second | 41 per second | not clear | 138% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS. On a
processor whose generation has too few runs to set its limits, it fails only on
that space.

- One NVMe: Programs, written, −35%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −39%: a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −38%: a second disk of any kind joins with no reformat
- One NVMe: Large file, read, −11%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +50%: a second disk of any kind joins with no reformat
- One NVMe: CPU to read 1 GiB, +18%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB random reads, −12%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +89%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −16%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −29%: within its limit, 65% of the speed of plain NixOS, the common one: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −29%: a bad block is repaired from the other copy
- Two NVMe, the system: CPU to read 1 GiB, +14%: within its limit, 75% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +91%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −31%: within its limit, 50% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −35%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −31%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −57%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +24%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to read 1 GiB, +14%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +94%: a bad block is repaired from the other copy

Versions: Firefox written 162.0.2, Linux 6.18.71, NixOS 27.05.20261229.0a961f2, btrfs-progs 7.3, cryptsetup 2.8.9, machines e46825de310e, mdadm 4.6, measures 8332a8f2ee5c.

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

### 2027-01-01, `b432b72be0e9`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz`: the speeds are not compared.

Ruler:

- measures from `0aa6684370ca` to `8332a8f2ee5c`
- machines set to `e46825de310e`

Settings:

- `format` without `udevadm settle --timeout=120` (One NVMe)
- `format` without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120` (Two NVMe, the system, Two NVMe, the fast data)
- `format` without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120` (One NVMe and its partner, an HDD, Three HDDs, the large data)

Versions:

- NixOS from `27.05.20261228.c4761e9` to `27.05.20261229.0a961f2`

The ruler changed: nothing here is called better or worse.

### 2026-12-30, `4557a01fce27`

Measured on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

Ruler:

- Firefox written from `162.0.1` to `162.0.2`

Versions:

- Linux from `6.18.68` to `6.18.71`
- NixOS from `27.05.20261216.23bf328` to `27.05.20261228.c4761e9`
- cryptsetup from `2.8.8` to `2.8.9`

The ruler changed: nothing here is called better or worse.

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

Ruler:

- measures from `5163b24fadef` to `0aa6684370ca`

Measures removed:

- Three HDDs, the large data on RAID5: Large file, written
- Three HDDs, the large data on RAID5: Large file, read
- Three HDDs, the large data on RAID5: CPU to write 1 GiB
- Three HDDs, the large data on RAID5: CPU to read 1 GiB
- Three HDDs, the large data on RAID5: 4 KiB random reads
- Three HDDs, the large data on RAID5: 4 KiB random writes
- Three HDDs, the large data on RAID5: 4 KiB read, median wait
- Three HDDs, the large data on RAID5: 4 KiB writes, each synced

The ruler changed: nothing here is called better or worse.

### 2026-12-25, `5163b24fadef`

The first result kept.
