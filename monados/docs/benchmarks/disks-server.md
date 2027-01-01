# Disks of a server benchmark

Measured on 2027-01-01, at `b9a9ba3ec004`, on `AMD EPYC 7763 64-Core Processor`.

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
| Programs, written | more | 492 MiB/s | 344 MiB/s | −30% | 70% |
| Programs, first read | more | 1266 MiB/s | 849 MiB/s | −33% | 67% |
| Large file, written | more | 468 MiB/s | 341 MiB/s | not clear | 73% |
| Large file, read | more | 837 MiB/s | 770 MiB/s | not clear | 92% |
| CPU to write 1 GiB | less | 3.93 s | 4.91 s | +25% | 125% |
| CPU to read 1 GiB | less | 2.55 s | 2.84 s | +11% | 111% |
| 4 KiB random reads | more | 9578 per second | 9404 per second | not clear | 98% |
| 4 KiB random writes | more | 3749 per second | 3574 per second | not clear | 95% |
| 4 KiB read, median wait | less | 66 µs | 126 µs | +91% | 191% |
| 4 KiB writes, each synced | more | 772 per second | 639 per second | −17% | 83% |

## Two NVMe, the system

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 492 MiB/s | 400 MiB/s | 303 MiB/s | −24% | 62% |
| Programs, first read | more | 1266 MiB/s | 1232 MiB/s | 899 MiB/s | −27% | 71% |
| Large file, written | more | 468 MiB/s | 511 MiB/s | 376 MiB/s | not clear | 80% |
| Large file, read | more | 837 MiB/s | 825 MiB/s | 778 MiB/s | not clear | 93% |
| CPU to write 1 GiB | less | 3.93 s | 4.79 s | 6.36 s | not clear | 162% |
| CPU to read 1 GiB | less | 2.55 s | 2.56 s | 2.80 s | not clear | 110% |
| 4 KiB random reads | more | 9578 per second | 9515 per second | 8500 per second | −11% | 89% |
| 4 KiB random writes | more | 3749 per second | 3189 per second | 3420 per second | not clear | 91% |
| 4 KiB read, median wait | less | 66 µs | 65 µs | 123 µs | +91% | 187% |
| 4 KiB writes, each synced | more | 772 per second | 741 per second | 532 per second | −28% | 69% |

## Two NVMe, the fast data

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 468 MiB/s | 439 MiB/s | 507 MiB/s | +16% | 108% |
| Large file, read | more | 837 MiB/s | 841 MiB/s | 857 MiB/s | not clear | 102% |
| CPU to write 1 GiB | less | 3.93 s | 5.58 s | 3.93 s | −30% | 100% |
| CPU to read 1 GiB | less | 2.55 s | 2.54 s | 1.99 s | −22% | 78% |
| 4 KiB random reads | more | 9578 per second | 10304 per second | 10689 per second | not clear | 112% |
| 4 KiB random writes | more | 3749 per second | 3410 per second | 3410 per second | not clear | 91% |
| 4 KiB read, median wait | less | 66 µs | 67 µs | 66 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 772 per second | 727 per second | 771 per second | not clear | 100% |

## One NVMe and its partner, an HDD

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 108 MiB/s | 116 MiB/s | 53 MiB/s | −54% | 49% |
| Programs, first read | more | 202 MiB/s | 1171 MiB/s | 899 MiB/s | −23% | 446% |
| Large file, written | more | 143 MiB/s | 141 MiB/s | 67 MiB/s | −52% | 47% |
| Large file, read | more | 204 MiB/s | 815 MiB/s | 776 MiB/s | not clear | 380% |
| CPU to write 1 GiB | less | 3.48 s | 4.67 s | 5.42 s | +16% | 156% |
| CPU to read 1 GiB | less | 2.52 s | 2.56 s | 2.76 s | not clear | 110% |
| 4 KiB random reads | more | 108 per second | 9696 per second | 9111 per second | not clear | 8456% |
| 4 KiB random writes | more | 123 per second | 122 per second | 3788 per second | +2998% | 3086% |
| 4 KiB read, median wait | less | 7963 µs | 66 µs | 126 µs | +91% | 2% |
| 4 KiB writes, each synced | more | 30 per second | 24 per second | 43 per second | +76% | 143% |

## Three HDDs, the large data

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 143 MiB/s | 76 MiB/s | 95 MiB/s | not clear | 66% |
| Large file, read | more | 204 MiB/s | 197 MiB/s | 203 MiB/s | not clear | 100% |
| CPU to write 1 GiB | less | 3.48 s | 5.43 s | 4.43 s | −18% | 127% |
| CPU to read 1 GiB | less | 2.52 s | 2.57 s | 1.82 s | −29% | 72% |
| 4 KiB random reads | more | 108 per second | 108 per second | 123 per second | not clear | 114% |
| 4 KiB random writes | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median wait | less | 7963 µs | 7897 µs | 7963 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 30 per second | 41 per second | 40 per second | not clear | 134% |

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS. On a
processor whose generation has too few runs to set its limits, it fails only on
that space.

- One NVMe: Programs, written, −30%: the programs take about half the space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −33%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +25%: a second disk of any kind joins with no reformat
- One NVMe: CPU to read 1 GiB, +11%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median wait, +91%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −17%: within its limit, 75% of the speed of plain NixOS, the common one: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −24%: within its limit, 65% of the speed of plain NixOS, the common one: the programs take about half the space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −27%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB random reads, −11%: within its limit, 80% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB read, median wait, +91%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −28%: within its limit, 50% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −54%: the programs take about half the space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −23%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −52%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +16%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median wait, +91%: a bad block is repaired from the other copy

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

### 2027-01-01, `b9a9ba3ec004`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz`: the speeds are not compared.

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
