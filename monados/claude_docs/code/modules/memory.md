<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Memory

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch, and `compressed` |
| `compression.nix` | zswap on a machine with a swap file, zram on one without |
| `tests.nix` | the unit tests of both cases, and of the table at 1 TiB |

## How it works

- `monad.memory.enable`, turned on for every role. The slice reads `swapDevices`, so
  the host chooses nothing and the disks slice is not named; a swap file exists only with
  `hibernation = true` (`claude_docs/code/modules/disks.md`).
- With a swap file, zswap compresses cold pages in at most 25% of the RAM (the default
  `maxPoolPercent`), and the oldest go to the file. Without one, zram is a compressed
  swap in the RAM.
- zswap with a disk, zram without, is the rule of Chris Down
  ([March 2026](https://chrisdown.name/2026/03/24/zswap-vs-zram-when-to-use-what.html));
  zram in front of a swap file would send the pages in use to the disk.
- The swap file stays, because zram cannot hibernate: systemd skips it (pinned source,
  `hibernate-util.c`).
- `memoryPercent = 100`, not the default 50: zram accepts that much data before the
  compression, and at 50 the program of the benchmark was killed (trial).
- `compressed`, 32 GiB on the servers, none on a workstation: the table is made whole at the start,
  16 bytes for each 4 KiB, so 1 TiB of RAM would lose 4 GiB, where the server's spec gives the whole
  role 256 MiB: 32 takes half. The loss, past 32 GiB of RAM: a program that fills RAM and zram is
  killed sooner (not measured).
- The gain is in `docs/benchmarks/memory.md`; data that do not shrink, as films or
  encrypted files, gain little from zswap and are not saved by zram.
- zram, zswap with a swap file on btrfs in LUKS, and a hibernation with pages in zswap
  gave the data back intact (trial).

## Benchmark

- `task bench:memory`, about 4 minutes: four machines of 2 GiB, with a swap disk and without, each by default and with the slice.
- The program is fio on a tmpfs of 2560 MiB, which the kernel swaps like the memory of a
  program; the wait is the 99th percentile of the reads. It runs in `program.service`, in
  `system.slice`.
- 2560 MiB kill the program with zram at 50% and still fit in zswap; 2800 fill zswap
  (trial).
- The machines without a swap disk run only data that shrink to a third (ADR 0019): a
  tmpfs is freed when its unit exits, not at the kill, so the kernel goes on to kill
  other processes (pinned source, `mm/oom_kill.c`).
- After each run `kernel_faults` reads `dmesg`, not `journalctl -k`, which may lack the last
  lines, and fails on each `oom-kill:` whose `task_memcg` is not
  `/system.slice/program.service`, and when systemd reports a kill that no line names.
- `SHELL_TIMEOUT`, 300 seconds on the shell of the driver: a command whose shell is gone
  fails then, not at the 20 minutes of the test, which names no command (ADR 0020).
- It is a workaround, noted in the root `README.md` with NixOS/nixpkgs#604564, until the
  driver has a timeout of its own. Only `QemuMachine` has `shell`, which ty checks only
  in CI.
- The swap is a disk of its own, held to the speed of a SATA SSD. A NixOS test turns
  every swap off with `mkOverride 10`, so the benchmark sets it with `mkOverride 5`.
- `vm.panic_on_oom = 0`, where a NixOS test sets 2 and stops at the first kill: here a
  kill is a result, and the check of the kernel log or the shell timeout fails any other
  one.
- The limits, seen to fail with zswap off and zram at 50%: with data that shrink to a
  third, the swap disk gets at most half of the writes of the default, and the program
  runs without a swap disk.
- The program must run with a swap disk too, since a killed one writes little.
- Data that do not shrink have no limit: their writes move too much between runs.
- An entry of the history opens when the writes with data that shrink move by 500 MiB or
  more, or a program is killed or no longer is (`claude_docs/code/benchmarks.md`).

## Open points

- `systemd-oomd` watches nothing (evaluated): only the kernel stops a runaway.
- Real hardware is not tested.
- The shell timeout never fires in CI: a green run shows only that 300 seconds are
  enough. The pinned driver raised `TimeoutError` on a socket that does not answer
  (trial).
- Why the program sometimes takes about 50 seconds to exit after its kill is not proven.
- Hibernation with more data than 1.3 times the RAM is not tried.
