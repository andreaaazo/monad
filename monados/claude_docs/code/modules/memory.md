<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Memory

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch, `compressed` and `endsThrashing` |
| `compression.nix` | zswap on a machine with a swap file, zram on one without |
| `runaway.nix` | what ends a program that takes memory without end |
| `tests.nix` | its unit tests |

## How it works

- On for every role. The slice reads `swapDevices`, so the host chooses nothing; a swap file exists only with
  `hibernation = true` (`claude_docs/code/modules/disks.md`).
- With a swap file, zswap compresses cold pages in at most 25% of the RAM (the default
  `maxPoolPercent`), and the oldest go to the file. Without one, zram is a compressed
  swap in the RAM.
- zswap with a disk, zram without, is the rule of
  [Chris Down](https://chrisdown.name/2026/03/24/zswap-vs-zram-when-to-use-what.html): zram
  before a swap file would send the pages in use to the disk.
- The swap file stays: systemd does not hibernate to zram (`hibernate-util.c`).
- `memoryPercent = 100`, not the default 50: zram accepts that much data before the
  compression, and at 50 the program of the benchmark was killed (trial).
- `compressed`, 16 GiB on the servers, none on a workstation: zram and `swapon` take 19.2 bytes for each 4 KiB from the
  start (`zram_drv.h`, `swapfile.c`, `swap_cgroup.c`), 4.7 MiB a GiB (CI, a cap of 4 to 12 GiB), of the 256
  that the spec gives the role. Given up at 32 GiB: about 10 GiB of room for data that shrink to a third (computed).
- Data that do not shrink, as films, gain little from zswap, nothing from zram (`docs/benchmarks/memory.md`).
- zram, zswap with a swap file on btrfs in LUKS, and a hibernation with pages in zswap
  gave the data back intact (trial).

## A program that takes memory without end

- `endsThrashing`, on @@WHERE@@ (ADR 0280), is `min_ttl_ms` of the multi-gen LRU: it keeps no page, but the kernel kills the largest
  program once all it could throw away was used in the last second, not after a minute of files read again.
- systemd-tmpfiles writes it, silent when the file is missing: `test:host` reads it. A version without it leaves the value until the
  next start. `systemd-oomd`, which had nothing to watch, is off.

## Benchmark

- `task bench:memory`, about 6 minutes: machines of 2 GiB, with a swap disk and without, by default and with the slice.
- The program is fio on a tmpfs of 2560 MiB, which the kernel swaps like the memory of a
  program; the wait is the 99th percentile of the reads, kept where the default is killed too.
- 2560 MiB kill the program with zram at 50% (trial), and do not always fit in zswap: 16 of 87 runs wrote 111 to 494 MiB.
- The machines without a swap disk run only data that shrink to a third (ADR 0019): a tmpfs is freed when its unit
  exits, not at the kill, so the kernel goes on to kill others (`mm/oom_kill.c`).
- After each run `kernel_faults` reads `dmesg`, since `journalctl -k` may lack the last lines, and fails on each
  `oom-kill:` of another unit, and on a kill that only systemd reports.
- `SHELL_TIMEOUT`: a command whose shell is gone fails after 300 seconds, by name (ADR 0020), a workaround until the
  driver has its own (root `README.md`, NixOS/nixpkgs#604564).
- The swap is a disk of its own, held to the speed of a SATA SSD. A NixOS test turns
  every swap off with `mkOverride 10`, so the benchmark sets it with `mkOverride 5`.
- `vm.panic_on_oom = 0`, where a NixOS test sets 2: here a kill is a result, and the kernel log or the shell timeout
  fails any other.
- The limits, seen to fail with zswap off and zram at 50%, with data that shrink to a third: the swap disk gets at
  most half of the writes of the default, and the program runs with it and without.

## Open points

- No limit on the wait without a swap disk: set it from its first ten runs, twice the worst. Nor on data that do not
  shrink, whose writes move too much.
- The p99 falls to 0.46 where the whole work takes 0.91: the sum of the waits, with a true clock, once a choice leans on it.
- A leak still shuts the owner out for 31 to 50 s on a hard disk (ADR 0252 wants 20). No benchmark holds the gain.
- Untested: real hardware.
- The shell timeout never fires in CI, but on a silent socket (trial).
- Not proven: why the program at times takes 50 seconds to exit once killed.
- Hibernation with more data than 1.3 times the RAM is not tried.
