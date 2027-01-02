<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What was measured, and how to run it again

Runs of monadOS Compare on the branch `trial/perf-server`, whose code is `trial.patch` beside this file: `git apply` it, then
`task compare:run` or the workflow with the commit as both sides. A ratio is taken inside a run; "a (b to c)" is its median over
the runs, then the lowest and the highest. A *leg* is the part of an array on one disk.

## The rows of the final table

| Scenario | Before | After | Equivalent reference | Change | Uncertainty | Residual cost | Guarantee kept | Run again |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Memory of the journals, 2, 4, 8 legs of 64 GiB | 130, 260, 520 MiB | 17, 34, 68 | 0: btrfs RAID1 has no journal | −87% | four runs within 5 MiB, single steps within 8; the size of 8 measured on one leg, the rest by its number | 8 MiB a leg, spares too | no block half written, a copy repaired | `benchmark-rest`, run 53134931056 |
| Two legs of one slow disk open again after a cut, 64 and 90 GiB: under btrfs | 21 to 29 s | 3 to 4 | not measured | −87% | four runs; a model: each request waits 8 ms, none together | none near the 90 s of a start | 0 of 40 cuts with a fault at each size, without a journal 40 of 40 (`benchmark-cuts`, run 53134927978) | `benchmark-reopen`, run 53153816412 |
| The same, under small writes scattered by hand | 49 to 384 s | 11 to 25 | not measured | – | the same; no service writes so | – | the same | the same |
| Small read alone, system on two disks, whole wait | 130 µs | 120 | 115 | ratio 0.91 (0.89 to 0.94) | twelve runs, five processors, a gain on each | 1 to 4% over plain NixOS | every block checked by dm-integrity and by btrfs | `benchmark-layers-decide`, run 53141334433 |
| Its 99th | 214 µs | 163 | 159 | 0.82 (0.65 to 0.97) | the same | – | the same | the same |
| Large file read, two disks | 1238 MiB/s | 1224 | 1181 | 0.96 (0.88 to 1.12) | noise of a large read 14% | 4% of speed; one disk alone 3% | the same | the same |
| Processor to read 1 GiB | 1.87 s | 1.74 | 1.33 | 0.90 (0.83 to 1.01) | the same | 0.4 s over the reference | the same | the same |
| Large file written, two disks | 352 MiB/s | 358 | 552 | 1.02 (0.93 to 1.12) | twelve runs; no difference | 16 to 21% under plain NixOS, 32% under btrfs RAID1: each block is written twice | a block is whole or old | `benchmark-layers-decide`, run 53141334433; the 21% in `disks-server`, by the work that filled the memory |
| Large file written, one disk | 494 MiB/s | 500 | 610: LUKS and btrfs | 0.98 (0.95 to 1.11) | the same | 21% under a disk with no mirror | a second disk joins with no new format | the same |
| Large file written, NVMe with a hard disk as partner | 78 MiB/s | 46 | plain md 164 | 0.65 (0.53 to 0.85) | two EPYC, six runs; a disk that counts requests, not seeks; the figure of before moves from 52 to 93 | 72% under plain NixOS | the same | `benchmark-layers-hdd`, run 53141337564 |
| Synced 4 KiB, two disks | 805 a second | 747 | 994 | 0.96 (0.84 to 0.99) | noise 12%; two populations: −7% to plain on four processors, half on a Xeon 8573C | 575 KiB written on each disk for each, against 78 | the last write is there after a cut | `benchmark-layers-decide` |
| A synced 4 KiB after a silence | 2355 KiB a leg | the same | 51 | – | two machines, one value | each flush closes a section of the journal, 196 KiB, at any size of it | the same | `benchmark-layers-upkeep`, run 53143648188, its log |
| Written at rest, no service, all disks summed | 3.8 MiB a minute (2.1 to 4.8) | 3.9 (3.1 to 4.9) | 0.03: plain NixOS | none | two pairs, two processors; with the guard stopped no less | 0.5 to 1.3 TB a year on each of the two disks in use, and a hard disk there never rests | the same | runs 53153804916 and 53138662960, of the work on the base of both roles |
| Reads from four jobs at once | 78350 a second | 78195 | 105350 | 1.00 (0.99 to 1.02) | one EPYC, four runs | 25% under plain NixOS at one job and at four | the same | `benchmark-layers-cores`, run 53143662982 |

## What was tried and refused

| Option | Measured | Why not |
| --- | --- | --- |
| Journal of 16 MiB | with a hard disk as partner a large file at 0.86 (0.63 to 1.26), synced writes at 0.95; two NVMe at 1.11, one at 1.01 (two Xeons) | on eight disks the role takes 292 MiB of its 256 |
| 8 MiB on the NVMe and a larger one on its partner, a hard disk; against 64 on both (run 53160985859, three pairs) | 32: a large file at 0.89 (0.80 to 1.01), synced writes at 0.95 (0.86 to 1.03); 64: 1.00 (0.93 to 1.10) and 1.02; 8: 0.57 (0.52 to 0.69) and 0.81 | 32 is under the 0.90 written before; 64 passes the memory from three disks on, by count |
| Journal of 4 MiB | there at 0.57 (0.45 to 0.74), synced writes at 0.70; one NVMe alone at 0.93 | slower or equal everywhere |
| Journal of 32 MiB | 246 MiB on eight disks; a large file as with 64 | the memory |
| Bitmap in place of the journal | 65 MiB a leg; with one sector of 512 bytes left old, a block half written and no error; synced writes at 0.82 (0.70 to 1.26) | the guarantee moves |
| Write queue off | large file at 1.04 (0.98 to 1.13) over a mirror and 0.61 (0.53 to 0.63) over btrfs RAID1; random writes at 1.02 and 1.22 | no gain over a mirror, and a loss where it gains |
| Both queues of the encryption on again on two SATA SSDs, over btrfs RAID1 | with both off, as today, synced writes at 1.29 to 1.30, random ones at 1.15 to 1.23, a large file at 0.98 to 1.05, processor to write at 0.89 (run 53153820017, two EPYC, four runs; the disks held at 550 MiB/s) | today's is better |
| md's cap ten times higher | a rebuild from 20.5 to 3.5 and 4.8 s; the 99th of a small write from 0.6 and 1.1 ms to 5.6 and 7.8 | the wait may not double |
| crc32c in place of xxhash | large file at 1.02 (0.96 to 1.09), processor to write at 0.95 (0.90 to 0.97) | a shorter checksum for 5% of processor |

## What the clock hid

The same stacks on one runner, by the clock of the tests, `acpi_pm`, and by `tsc`; then with a processor that never sleeps, where
only the software is left. Runs 53143651975 and 53143659367; two disks against plain NixOS.

| | `acpi_pm` | `tsc` | `tsc`, awake |
| --- | --- | --- | --- |
| The wait without its submission, as the page had it | 1.86 to 2.11 | 1.68 to 1.84 | 1.97 |
| The whole wait | 1.28 to 1.47 | 1.21 to 1.28 | 1.27: 19 µs against 15 |
| Small reads, 32 at once | 0.84 to 0.93 | 0.73 to 0.83 | 0.70 |

So the software adds 4 µs to a read, 2.4 without the queue; a real NVMe takes some 70 by itself.

## Where the processor goes

One run of `benchmark-layers-cpu` (53143655649), `perf` at 1999 Hz, clock `tsc`, milliseconds for 1 GiB written and read.

| Stack | Written | of it: disk in memory, dm-integrity, btrfs, xxhash or crc32c, cipher | Read |
| --- | --- | --- | --- |
| One disk, plain with our sectors | 2648 | 363, 0, 1112, 72, 201 | 1371 |
| One disk, ours | 3762 | 773, 533, 1094, 159, 219 | 1853 |
| Two disks, plain | 3289 | 656, 0, 1020, 71, 280 | 1688 |
| Two disks, ours | 5046 | 1543, 1048, 1075, 158, 187 | 1672 |

The disk in memory copies each block by the processor; a real one does not. Memory first touched: the first round of a write took
11.3 s, the second 5.0, and 4.2 once all of it was touched.

## The journal of each leg with a hard disk as partner

Run 53210090940, `layers-programs`, two pairs, four runs (EPYC 7763, Xeon 6973P-C). Programs are copied with zstd to the system, a large file to the fast
data; the NVMe is in memory, the hard disk held at the speed of a real one. Over 64 and 64, the median of the ratios inside each run, then the lowest and the highest.

| NVMe and hard disk, MiB | Programs | Large file | Synced writes |
| --- | --- | --- | --- |
| 8 and 8 | 0.51 (0.47 to 0.53) | 0.72 (0.60 to 0.79) | 0.79 (0.76 to 0.87) |
| 8 and 20 | 0.71 (0.68 to 0.77) | 0.86 (0.62 to 0.95) | 0.91 (0.88 to 0.99) |
| 8 and 32 | 0.82 (0.77 to 0.89) | 0.88 (0.76 to 1.00) | 0.97 (0.95 to 1.02) |
| 20 and 32 | 0.82 (0.77 to 0.89) | 0.81 (0.76 to 1.00) | 0.96 (0.91 to 1.00) |
| 32 and 32 | 0.86 (0.64 to 0.91) | 0.91 (0.57 to 0.99) | 0.92 (0.92 to 1.02) |
| 8 and 64 | 0.99 (0.96 to 1.01) | 1.01 (0.99 to 1.02) | 0.99 (0.92 to 1.01) |
| 64 and 64 | 1.00 (1.00 to 1.00) | 1.00 (1.00 to 1.00) | 1.00 (1.00 to 1.00) |

Noise, one commit twice on one runner: programs and a large file differ by up to 28% with 20 on both, 4% with 64 on the hard disk.
With and without the read queue: no difference seen in what is written.

## The journal on slow disks

Run 53219529146, `layers-slow`, two pairs, four runs (EPYC 7763, Xeon 6975P-C). The hard disks held at 200 MiB/s and 120 requests a second, the SSD at 550 MiB/s and
90000. Over the same disks with 64 MiB on each slow one.

| Disks | MiB | Programs | Large file | Synced writes |
| --- | --- | --- | --- | --- |
| hard disk and hard disk | 8 and 8 | 0.60 (0.58 to 0.67) | 0.63 (0.55 to 0.70) | 1.01 (0.94 to 1.03) |
| hard disk and hard disk | 32 and 32 | 0.86 (0.76 to 0.99) | 0.79 (0.72 to 1.07) | 1.13 (1.07 to 1.19) |
| NVMe and hard disk | 8 and 32 | 0.83 (0.71 to 1.25) | 0.93 (0.78 to 1.62) | 0.95 (0.89 to 0.97) |
| NVMe and hard disk | 8 and 48 | 0.94 (0.89 to 1.40) | 0.99 (0.88 to 1.64) | 0.99 (0.88 to 1.03) |
| NVMe and hard disk | 8 and 56 | 1.02 (0.86 to 1.47) | 1.00 (0.99 to 1.63) | 0.99 (0.97 to 1.07) |
| SATA SSD and hard disk | 8 and 64 | 1.03 (0.95 to 1.09) | 1.04 (0.89 to 1.35) | 0.99 (0.97 to 1.13) |
| SATA SSD | 8 | 1.14 (1.08 to 1.20) | 1.00 (1.00 to 1.00) | 0.98 (0.96 to 0.99) |

In one run of the four the NVMe and hard disk at 64 wrote at two thirds of the others, so its ratios, the highest of each NVMe row, say little. The line written before asked that 32
stay under 0.90 there: it does for the programs, not for the large file, so 56 is not proved for that one.

## The rule on the real module

Run 53218480254, `disks-server`, three pairs, a707c8d40 against 4f465a2e, whose benchmark is the same derivation as the last rule (EPYC 7763, twice EPYC 9V45). Ours after over
ours before, run by run. With a partner: programs 0.93, 1.06, 0.83; a large file written 0.99, 1.02, 1.00, read 0.93, 0.97, 1.00; synced writes 0.97, 0.98, 1.00; the wait of a small read
0.82, 0.80, 0.79. One NVMe alone: programs 1.01, 0.97, 1.03; a large file written 0.98, 0.99, 1.01, read 0.91, 1.00, 0.96; the wait 0.88, 0.77, 0.76.

Against plain NixOS no cell is past a limit that judges it. On the EPYC 9V45, with no limits of its own, one run read a large file at 0.794 with one NVMe, past the common 0.80; on the
code before, one read it at 0.841 with two, past 0.85.

## The read queue with one NVMe alone

Run 53141334433, twelve runs, five processors: the same stack with the queue off over itself with the queue on, the journal unchanged.

| Journal, MiB | Wait of a small read | Large file read |
| --- | --- | --- |
| 8 | 0.90 (0.86 to 0.99) | 0.93 (0.83 to 1.00) |
| 4 | 0.91 (0.88 to 1.01) | 0.96 (0.91 to 1.08) |

The journal alone, 8 over 64 with the queue on: 1.00 (0.99 to 1.02) and 0.99 (0.93 to 1.05). Both changes together over 64 with the queue: 0.90 (0.85 to 0.98) and 0.90 (0.78 to
1.05). On the real module only both together were run.
