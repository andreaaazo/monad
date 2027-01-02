# Disks of a server benchmark

Measured on 2027-01-02, at `a707c8d40bc6`, on `AMD EPYC 9V74 80-Core Processor`.

Written by `task bench:disks-server`. Each server is formatted by the disko
script of `modules/disks/server.nix`. "Plain NixOS" is disko with the same
encryption and copies, and no options; "One NVMe" and "One HDD" are disko with
LUKS and btrfs on that disk alone. In every table ours encrypts by 4096 bytes,
for less CPU where the disk says 512; checks its data by xxhash, a longer
checksum; writes nothing when it reads; tells an NVMe which blocks are free; and
compresses the programs, for less space. The line under each title says what
else it adds.

The disks are simulated in a virtual machine: the NVMe are in memory. While it
is measured, not while it is formatted, each
HDD is held at 200 MiB/s and 120 operations per second.
What else differs from a real server:

- Each encrypted volume has one quick key: a key only opens its volume.
- To empty the cache of a disk costs nothing here, and time on a real one: a
  layout that does it more often looks better than it is, most of all in the
  synced writes.
- An NVMe says that its blocks are of 512 bytes, as many real ones do, and an
  HDD of 4096: plain NixOS encrypts by that size, the larger in a mirror of
  both.

Only the difference has a meaning. With no HDD, each layout runs once before the
runs that count: a disk in memory is slower when it is new. Each value is the
median of 3 runs, which read the large file 3 times each, and a difference
counts only when it is at least 10% and the 3 runs of a layout are all better or
all worse than those of the other. When a table would fail, its two layouts are
measured twice more: a value is then the median of 9 runs, and a difference that
of the 3 measures, shown beside it, where one not clear is none. The design
wants, of one disk, 90% of the reads, and 90% of the writes, or 45% where the
journal of dm-integrity writes each block twice.

## One NVMe

Ours adds md with one leg and dm-integrity, so that a second disk joins with no new format, and then repairs a damaged block.

| Measure | Better | One NVMe | monados | Against One NVMe | Share of one disk |
| --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 691 MiB/s | 465 MiB/s | −33% | 67% |
| Programs, first read | more | 1844 MiB/s | 1248 MiB/s | −32% | 68% |
| Large file, written | more | 772 MiB/s | 642 MiB/s | −17% | 83% |
| Large file, read | more | 1665 MiB/s | 1463 MiB/s | −12% | 88% |
| CPU to write 1 GiB | less | 2.35 s | 2.86 s | +22% | 122% |
| CPU to read 1 GiB | less | 1.35 s | 1.34 s | not clear | 99% |
| 4 KiB random reads | more | 67110 per second | 46935 per second | −30% | 70% |
| 4 KiB random writes, one at a time through the cache | more | 10688 per second | 9404 per second | −12% | 88% |
| 4 KiB read, median of the whole wait | less | 39 µs | 47 µs | +23% | 123% |
| 4 KiB writes, each synced | more | 1786 per second | 1347 per second | −25% | 75% |

## Two NVMe, the system

Ours adds dm-integrity under each copy, so that a damaged block is repaired from the other: md alone cannot tell which is right.

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 691 MiB/s | 620 MiB/s | 432 MiB/s | −30% | 63% |
| Programs, first read | more | 1844 MiB/s | 1708 MiB/s | 1304 MiB/s | −24% | 71% |
| Large file, written | more | 772 MiB/s | 796 MiB/s | 598 MiB/s | −25% | 77% |
| Large file, read | more | 1665 MiB/s | 1568 MiB/s | 1452 MiB/s | not clear | 87% |
| CPU to write 1 GiB | less | 2.35 s | 2.71 s | 3.82 s | +41% | 163% |
| CPU to read 1 GiB | less | 1.35 s | 1.40 s | 1.24 s | −11% | 92% |
| 4 KiB random reads | more | 67110 per second | 62977 per second | 49850 per second | −21% | 74% |
| 4 KiB random writes, one at a time through the cache | more | 10688 per second | 9414 per second | 9800 per second | not clear | 92% |
| 4 KiB read, median of the whole wait | less | 39 µs | 40 µs | 36 µs | not clear | 93% |
| 4 KiB writes, each synced | more | 1786 per second | 1713 per second | 1052 per second | −39% | 59% |

## Two NVMe, the fast data

The guarantees are equal, in this table alone: a difference is what our settings gain or cost.

| Measure | Better | One NVMe | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 772 MiB/s | 697 MiB/s | 707 MiB/s | not clear | 92% |
| Large file, read | more | 1665 MiB/s | 1662 MiB/s | 1561 MiB/s | not clear | 94% |
| CPU to write 1 GiB | less | 2.35 s | 3.46 s | 2.85 s | −18% | 121% |
| CPU to read 1 GiB | less | 1.35 s | 1.36 s | 1.11 s | −18% | 82% |
| 4 KiB random reads | more | 67110 per second | 67270 per second | 65315 per second | not clear | 97% |
| 4 KiB random writes, one at a time through the cache | more | 10688 per second | 8911 per second | 8893 per second | not clear | 83% |
| 4 KiB read, median of the whole wait | less | 39 µs | 39 µs | 37 µs | not clear | 96% |
| 4 KiB writes, each synced | more | 1786 per second | 1672 per second | 1798 per second | not clear | 101% |

## One NVMe and its partner, an HDD

Ours adds dm-integrity under each copy, so that a damaged block is repaired from the other: md alone cannot tell which is right.

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Space of the programs | less | 411 MiB | 411 MiB | 276 MiB | −33% | 67% |
| Programs, written | more | 88 MiB/s | 82 MiB/s | 49 MiB/s | −40% | 56% |
| Programs, first read | more | 200 MiB/s | 1770 MiB/s | 1380 MiB/s | −22% | 690% |
| Large file, written | more | 166 MiB/s | 142 MiB/s | 49 MiB/s | −65% | 30% |
| Large file, read | more | 199 MiB/s | 1540 MiB/s | 1552 MiB/s | not clear | 781% |
| CPU to write 1 GiB | less | 1.89 s | 2.23 s | 3.43 s | +54% | 181% |
| CPU to read 1 GiB | less | 0.83 s | 1.03 s | 1.29 s | +25% | 155% |
| 4 KiB random reads | more | 108 per second | 55236 per second | 47923 per second | −13% | 44477% |
| 4 KiB random writes, one at a time through the cache | more | 123 per second | 123 per second | 8954 per second | +7207% | 7293% |
| 4 KiB read, median of the whole wait | less | 8028 µs | 37 µs | 46 µs | +25% | 1% |
| 4 KiB writes, each synced | more | 31 per second | 27 per second | 43 per second | +62% | 141% |

- 4 KiB random writes, one at a time through the cache: plain NixOS waits for a request to the HDD at each block. Ours answers once the block is in the journal of dm-integrity, still in memory, and writes it later in large requests. A real HDD has a cache of its own, which likely narrows this.
- One HDD: its large file read, and its 4 KiB rows but the synced writes, are the limit of the simulated disk, not a speed.

## Three HDDs, the large data

Ours adds a third copy of the metadata, which outlives two lost disks, and autodefrag, which keeps in few pieces a file rewritten in parts.

| Measure | Better | One HDD | Plain NixOS | monados | Against Plain NixOS | Share of one disk |
| --- | --- | --- | --- | --- | --- | --- |
| Large file, written | more | 166 MiB/s | 89 MiB/s | 84 MiB/s | not clear | 51% |
| Large file, read | more | 199 MiB/s | 188 MiB/s | 195 MiB/s | not clear | 98% |
| CPU to write 1 GiB | less | 1.89 s | 2.22 s | 2.67 s | +20% | 141% |
| CPU to read 1 GiB | less | 0.83 s | 0.87 s | 1.06 s | not clear | 128% |
| 4 KiB random writes, one at a time through the cache | more | 123 per second | 123 per second | 123 per second | not clear | 100% |
| 4 KiB read, median of the whole wait | less | 8028 µs | 8028 µs | 8028 µs | not clear | 100% |
| 4 KiB writes, each synced | more | 31 per second | 40 per second | 40 per second | not clear | 129% |

- Large file, read; 4 KiB random writes, one at a time through the cache; 4 KiB read, median of the whole wait: the limit of the simulated disk, not a speed.

## Losses

What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, when the fast data
no longer take less CPU to write, and when the programs take more than 80% of
the space they take on plain NixOS. On a processor whose generation has too few
runs to set its limits, it fails only on that space.

- One NVMe: Programs, written, −33%: the programs take a third less space, and a second disk of any kind joins with no reformat
- One NVMe: Programs, first read, −32%: a second disk of any kind joins with no reformat
- One NVMe: Large file, written, −17%: a second disk of any kind joins with no reformat
- One NVMe: Large file, read, −12%: a second disk of any kind joins with no reformat
- One NVMe: CPU to write 1 GiB, +22%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB random reads, −30%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB random writes, one at a time through the cache, −12%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB read, median of the whole wait, +23%: a second disk of any kind joins with no reformat
- One NVMe: 4 KiB writes, each synced, −25%: a second disk of any kind joins with no reformat
- Two NVMe, the system: Programs, written, −30%: within its limit, 65% of the speed of plain NixOS, the common one: the programs take a third less space, and a bad block is repaired from the other copy
- Two NVMe, the system: Programs, first read, −24%: a bad block is repaired from the other copy
- Two NVMe, the system: Large file, written, −25%: a bad block is repaired from the other copy
- Two NVMe, the system: CPU to write 1 GiB, +41%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB random reads, −21%: a bad block is repaired from the other copy
- Two NVMe, the system: 4 KiB writes, each synced, −39%: within its limit, 55% of the speed of plain NixOS, the common one: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, written, −40%: the programs take a third less space, and the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Programs, first read, −22%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: Large file, written, −65%: the journal writes each block twice, and a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to write 1 GiB, +54%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: CPU to read 1 GiB, +25%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB random reads, −13%: a bad block is repaired from the other copy
- One NVMe and its partner, an HDD: 4 KiB read, median of the whole wait, +25%: a bad block is repaired from the other copy
- Three HDDs, the large data: CPU to write 1 GiB, +20%: three simulated HDDs cost more CPU on a Xeon, ours most: cause unknown

Versions: Firefox written 162.0.2, Linux 6.18.71, NixOS 27.05.20261229.0a961f2, btrfs-progs 7.3, cryptsetup 2.8.9, machines 6efcdc7f7ccb, mdadm 4.6, measures 602a64b6bc98.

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

### 2027-01-02, `a707c8d40bc6`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz`: the speeds are not compared.

Ruler:

- measures from `0aa6684370ca` to `602a64b6bc98`
- machines set to `6efcdc7f7ccb`

Settings:

- `format` without `udevadm settle --timeout=120`, with `wipefs --all /dev/disk/by-id/nvme-0-part1 /dev/disk/by-id/nvme-0-part2 /dev/disk/by-id/nvme-0-part3` (One NVMe)
- `mounts./.snapshots` no longer `["noatime", "compress=zstd:1", "nosuid", "nodev", "noexec", "subvol=@snapshots"]`
- `mounts./persist/cache` no longer `["noatime", "compress=zstd:1", "subvol=@cache"]`
- `format` without `udevadm settle --timeout=120`, without `integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-0-part2`, without `udevadm settle --timeout=120`, without `integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-1-part2`, with `wipefs --all /dev/disk/by-id/nvme-0-part1 /dev/disk/by-id/nvme-0-part2 /dev/disk/by-id/nvme-0-part3`, with `integritysetup format --batch-mode --journal-size 8M --sector-size 4096 /dev/disk/by-id/nvme-0-part2`, with `wipefs --all /dev/disk/by-id/nvme-1-part1 /dev/disk/by-id/nvme-1-part2 /dev/disk/by-id/nvme-1-part3`, with `integritysetup format --batch-mode --journal-size 8M --sector-size 4096 /dev/disk/by-id/nvme-1-part2` (Two NVMe, the system, Two NVMe, the fast data)
- `format` without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, without `udevadm settle --timeout=120`, with `wipefs --all /dev/disk/by-id/nvme-0-part1 /dev/disk/by-id/nvme-0-part2 /dev/disk/by-id/nvme-0-part3`, with `wipefs --all /dev/disk/by-id/virtio-hdd-0-part1 /dev/disk/by-id/virtio-hdd-0-part2 /dev/disk/by-id/virtio-hdd-0-part3 /dev/disk/by-id/virtio-hdd-0-part4`, with `wipefs --all /dev/disk/by-id/virtio-hdd-1-part1 /dev/disk/by-id/virtio-hdd-1-part2 /dev/disk/by-id/virtio-hdd-1-part3`, with `wipefs --all /dev/disk/by-id/virtio-hdd-2-part1 /dev/disk/by-id/virtio-hdd-2-part2 /dev/disk/by-id/virtio-hdd-2-part3` (One NVMe and its partner, an HDD, Three HDDs, the large data)

Versions:

- NixOS from `27.05.20261228.c4761e9` to `27.05.20261229.0a961f2`

New measures:

- One NVMe: 4 KiB random writes, one at a time through the cache
- One NVMe: 4 KiB read, median of the whole wait
- Two NVMe, the system: 4 KiB random writes, one at a time through the cache
- Two NVMe, the system: 4 KiB read, median of the whole wait
- Two NVMe, the fast data: 4 KiB random writes, one at a time through the cache
- Two NVMe, the fast data: 4 KiB read, median of the whole wait
- One NVMe and its partner, an HDD: 4 KiB random writes, one at a time through the cache
- One NVMe and its partner, an HDD: 4 KiB read, median of the whole wait
- Three HDDs, the large data: 4 KiB random writes, one at a time through the cache
- Three HDDs, the large data: 4 KiB read, median of the whole wait

Measures removed:

- One NVMe: 4 KiB random writes
- One NVMe: 4 KiB read, median wait
- Two NVMe, the system: 4 KiB random writes
- Two NVMe, the system: 4 KiB read, median wait
- Two NVMe, the fast data: 4 KiB random writes
- Two NVMe, the fast data: 4 KiB read, median wait
- One NVMe and its partner, an HDD: 4 KiB random writes
- One NVMe and its partner, an HDD: 4 KiB read, median wait
- Three HDDs, the large data: 4 KiB random reads
- Three HDDs, the large data: 4 KiB random writes
- Three HDDs, the large data: 4 KiB read, median wait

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
