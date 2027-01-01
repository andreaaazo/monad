# Disks of a server benchmark

Measured on 2027-01-01, at `c2b199a6431c`, on `AMD EPYC 9V45 96-Core Processor`.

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
| Programs, written | more | 670 MiB/s | 436 MiB/s | −35% | 65% |
| Programs, first read | more | 1710 MiB/s | 1194 MiB/s | −30% | 70% |
| Large file, written | more | 683 MiB/s | 474 MiB/s | −31% | 69% |
| Large file, read | more | 1524 MiB/s | 1293 MiB/s | not clear | 85% |
| CPU to write 1 GiB | less | 2.72 s | 3.61 s | +33% | 133% |
| CPU to read 1 GiB | less | 1.52 s | 1.63 s | not clear | 107% |
| 4 KiB random reads | more | 14062 per second | 13626 per second | not clear | 97% |
| 4 KiB random writes | more | 5617 per second | 5354 per second | not clear | 95% |
| 4 KiB read, median wait | less | 47 µs | 92 µs | +94% | 194% |
| 4 KiB writes, each synced | more | 1109 per second | 933 per second | −16% | 84% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 670 MiB/s | 535 MiB/s | 407 MiB/s | −24% | 61% |
| Programs, first read | more | 1710 MiB/s | 1612 MiB/s | 1259 MiB/s | −22% | 74% |
| Large file, written | more | 683 MiB/s | 642 MiB/s | 490 MiB/s | not clear | 72% |
| Large file, read | more | 1524 MiB/s | 1469 MiB/s | 1364 MiB/s | not clear | 89% |
| CPU to write 1 GiB | less | 2.72 s | 3.61 s | 4.89 s | not clear | 180% |
| CPU to read 1 GiB | less | 1.52 s | 1.54 s | 1.68 s | not clear | 111% |
| 4 KiB random reads | more | 14062 per second | 13457 per second | 13813 per second | not clear | 98% |
| 4 KiB random writes | more | 5617 per second | 5392 per second | 5813 per second | not clear | 103% |
| 4 KiB read, median wait | less | 47 µs | 47 µs | 93 µs | +96% | 196% |
| 4 KiB writes, each synced | more | 1109 per second | 1054 per second | 773 per second | −27% | 70% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 683 MiB/s | 604 MiB/s | 650 MiB/s | not clear | 95% |
| Large file, read | more | 1524 MiB/s | 1670 MiB/s | 1209 MiB/s | −28% | 79% |
| CPU to write 1 GiB | less | 2.72 s | 3.94 s | 3.02 s | −23% | 111% |
| CPU to read 1 GiB | less | 1.52 s | 1.46 s | 1.29 s | not clear | 85% |
| 4 KiB random reads | more | 14062 per second | 14553 per second | 14520 per second | not clear | 103% |
| 4 KiB random writes | more | 5617 per second | 5136 per second | 5318 per second | not clear | 95% |
| 4 KiB read, median wait | less | 47 µs | 48 µs | 47 µs | not clear | 99% |
| 4 KiB writes, each synced | more | 1109 per second | 1018 per second | 1096 per second | not clear | 99% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 87 MiB/s | 86 MiB/s | 53 MiB/s | −38% | 60% |
| Programs, first read | more | 197 MiB/s | 1705 MiB/s | 1294 MiB/s | −24% | 656% |
| Large file, written | more | 161 MiB/s | 148 MiB/s | 57 MiB/s | −61% | 36% |
| Large file, read | more | 198 MiB/s | 1499 MiB/s | 1391 MiB/s | not clear | 704% |
| CPU to write 1 GiB | less | 2.53 s | 3.10 s | 4.20 s | +35% | 166% |
| CPU to read 1 GiB | less | 1.27 s | 1.52 s | 1.61 s | not clear | 127% |
| 4 KiB random reads | more | 108 per second | 14631 per second | 14389 per second | not clear | 13354% |
| 4 KiB random writes | more | 123 per second | 123 per second | 5979 per second | +4780% | 4871% |
| 4 KiB read, median wait | less | 7897 µs | 46 µs | 90 µs | +93% | 1% |
| 4 KiB writes, each synced | more | 30 per second | 23 per second | 40 per second | +74% | 133% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 161 MiB/s | 95 MiB/s | 89 MiB/s | not clear | 55% |
| Large file, read | more | 198 MiB/s | 197 MiB/s | 204 MiB/s | not clear | 103% |
| CPU to write 1 GiB | less | 2.53 s | 3.72 s | 3.34 s | −10% | 132% |
| CPU to read 1 GiB | less | 1.27 s | 1.25 s | 1.05 s | −16% | 83% |
| 4 KiB random reads | more | 108 per second | 108 per second | 123 per second | not clear | 114% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7897 µs | 7897 µs | 7897 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 41 per second | 40 per second | not clear | 134% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS. On a
processor whose generation has too few runs to set its limits, it fails only on
that space.

- One NVMe: Programs, written, −35%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −30%: a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −31%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +33%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +94%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −16%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −24%: within its limit, 65% of the speed of plain NixOS, the common one: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −22%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +96%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −27%: within its limit, 50% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- Two NVMe, the fast data: Large file, read, −28%: a reading varies this much, and no setting of ours explains it
- One NVMe and its partner, an HDD: Programs, written, −38%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −24%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −61%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +35%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +93%: a bad block is repaired from the other copy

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

### 2027-01-01, `c2b199a6431c`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz`: the speeds are not compared.

Ruler:

- measures from `0aa6684370ca` to `8332a8f2ee5c`
- machines set to `e46825de310e`

Settings:

- `format` without `udevadm settle --timeout=120`, with `wipefs --all /dev/disk/by-id/nvme-0-part1 /dev/disk/by-id/nvme-0-part2 /dev/disk/by-id/nvme-0-part3` (One NVMe)
- `format` without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, with `wipefs --all /dev/disk/by-id/nvme-0-part1 /dev/disk/by-id/nvme-0-part2 /dev/disk/by-id/nvme-0-part3`, with `wipefs --all /dev/disk/by-id/nvme-1-part1 /dev/disk/by-id/nvme-1-part2 /dev/disk/by-id/nvme-1-part3` (Two NVMe, the system, Two NVMe, the fast data)
- `format` without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, with `wipefs --all /dev/disk/by-id/nvme-0-part1 /dev/disk/by-id/nvme-0-part2 /dev/disk/by-id/nvme-0-part3`, with `wipefs --all /dev/disk/by-id/virtio-hdd-0-part1 /dev/disk/by-id/virtio-hdd-0-part2 /dev/disk/by-id/virtio-hdd-0-part3 /dev/disk/by-id/virtio-hdd-0-part4`, with `wipefs --all /dev/disk/by-id/virtio-hdd-1-part1 /dev/disk/by-id/virtio-hdd-1-part2 /dev/disk/by-id/virtio-hdd-1-part3`, with `wipefs --all /dev/disk/by-id/virtio-hdd-2-part1 /dev/disk/by-id/virtio-hdd-2-part2 /dev/disk/by-id/virtio-hdd-2-part3` (One NVMe and its partner, an HDD, Three HDDs, the large data)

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
