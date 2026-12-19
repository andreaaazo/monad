<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Memory

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch only |
| `compression.nix` | zswap on a machine with a swap file, zram on one without |
| `tests.nix` | the unit tests of both cases |

## How it works

- `modules/memory/`: `monad.memory.enable`, turned on by the workstation. The host chooses
  nothing: the slice reads `swapDevices`, so it works with any layout and does not name
  the disks slice. On the workstation there is a swap file only with `hibernation =
  true`, whatever the disk (`claude_docs/code/modules/disks.md`).
- When the RAM fills up, the kernel moves out the pages that no program has used for a
  while. Without this slice they go to the swap file as they are, and on a machine
  without one a program is killed.
- With a swap file, zswap compresses them in the RAM first, in at most 25% of it (the
  default `maxPoolPercent` of NixOS), and the oldest go to the file. Without one, zram is
  a compressed swap in the RAM. Chris Down, who works on the swap of the kernel, gives the
  same rule: zswap with a disk, zram without
  ([March 2026](https://chrisdown.name/2026/03/24/zswap-vs-zram-when-to-use-what.html)).
  zram in front of the swap file would do the opposite of zswap: the oldest pages stay in
  zram and those in use go to the disk.
- The swap file stays, because zram cannot hibernate: the RAM is lost when the machine
  turns off, and systemd 262.2, the pinned one, skips zram (`hibernate-util.c`).
- `memoryPercent = 100` instead of 50, the default of NixOS: it is how much data zram
  accepts, before the compression. In a VM with 2 GiB of RAM a program with 2560 MiB of
  data that shrink to a third was killed at 50 and ran at 100.
- What it gains is in `docs/benchmarks/memory.md`: such a program writes a few MiB to the
  swap disk instead of more than 1200, and runs without a swap disk, where it was killed.
  With data that do not shrink, such as films or encrypted files, zswap changes little
  and zram does not save the program: 2560 MiB of them were killed in all 21 runs of
  monadOS up to 2026-12-19, and are no longer run without a swap disk (ADR 0019).
- The price, with the memory still free: zram takes about 0.5% of the RAM for its table,
  at 100 twice as much as at 50; zswap takes nothing that can be measured. The benchmark
  measures it as the RAM of the tables of the kernel.
- Verified in a VM with the slice: zram, and zswap with a swap file on btrfs in LUKS; the
  data read back intact and no failed unit. Apart, on a swap partition, a hibernation with
  pages in zswap came back with the same data. How much room it needs is in the disks
  slice.

## Benchmark

- `task bench:memory`, about 4 minutes. Four machines with 2 GiB of RAM, one at a time:
  with a swap disk and without, each with the default of NixOS and with the slice.
- The program is fio on a tmpfs, which the kernel swaps like the memory of any program:
  2560 MiB, 500000 accesses, 9 of 10 in the same fifth, with data that shrink by a chosen
  amount; the wait is the 99th percentile of the reads. So there is no program of ours.
  It runs in the unit `program.service`, which `systemd-run --unit=program` puts in
  `system.slice`.
- The machines with a swap disk run data that shrink to a third and data that do not
  shrink; those without one only the first (ADR 0019). The tmpfs belongs to its systemd
  unit, so it is freed when the last process of the unit exits, not when the kernel
  kills the program: the kernel takes back only the memory of the program itself, 2
  seconds after the kill, then passes over it and kills the next process by its score
  (`mm/oom_kill.c` of Linux 6.18.68, lines 202-238, 322-330 and 643). With data that do
  not shrink in zram, the program took about 50 seconds to exit on 2026-12-16 and
  2026-12-19, and the kernel killed other services meanwhile: on run 50416518302 the
  shell of the test driver too, so the test waited until its timeout
  (`claude_docs/reports/incidents/2026-12-19-monados-red-on-main-memory-benchmark.md`).
  Without that run, the kernel killed nothing but the program in the 21 runs of monadOS
  up to 2026-12-19. The list of the measures changed with it, so the first run after it
  adds an entry to the history.
- After each run of the program the benchmark reads the kernel log with `dmesg`, and
  `kernel_faults` fails it, with the whole line, on each `oom-kill:` whose `task_memcg` is
  not `/system.slice/program.service`; a line without it fails too. The kernel writes
  `,oom_memcg=<group>` or `,global_oom`, then `,task_memcg=<group>,task=`
  (`mm/memcontrol.c` of Linux 6.18.68, lines 1554-1562), so the commas around the group
  tell the program from a unit whose name starts like it, and from a limit of the
  program that killed another process. When systemd says the program was killed and no
  line names it, it fails too, or a kernel that wrote that line in another form would
  leave the check blind. The 8 tests of `test_measures.py`, beside it, run in
  `test:unit`; each fault they name was seen to fail them in a scratch copy. `dmesg`
  reads the ring buffer of the kernel, 1 MiB (`LOG_BUF_SHIFT`, `common-config.nix` of the
  pinned nixpkgs), where the whole log of a machine of the benchmark, ten kills included,
  took 215 KB; `journalctl -k` reads it through journald, which may not have read the
  last lines yet. Replayed on the 21 job logs on 2026-12-19, it fails 4 runs as they were,
  and none with the lines after the kill of the run dropped cut away (inferred: without
  that run, what came after could differ); each of the 42 machines whose program was
  killed has its line.
- `SHELL_TIMEOUT`: 300 seconds on the socket of the shell of the driver, set once the
  machine is started, so a command whose shell is gone fails after 5 minutes instead of
  the global timeout of the test, 20 minutes, which names no command (ADR 0020). The
  longest command, the program, took at most 57 s in the 126 of its runs that the
  benchmark still does, over the 21 runs of monadOS up to 2026-12-19. `shell` is an
  attribute of `QemuMachine`, not of `BaseMachine`, so `measure` and `main` take a
  `QemuMachine`; the driver checks it with ty only when it is built, in CI, and the check
  was reproduced in a scratch copy with the ty of the pinned nixpkgs. It is a workaround,
  noted in the root `README.md` with NixOS/nixpkgs#604564: it goes when the driver has a
  timeout of its own.
- 2560 MiB are enough to kill the program with zram at 50% of the RAM, and still fit in
  zswap. With 2800 zswap was full, and the writes were half of the default instead of
  almost none.
- The swap is a disk of its own, held to the speed of a SATA SSD, so what is written to it
  is only swap. A NixOS test turns every swap off with `mkVMOverride` (`mkOverride 10`):
  the one of the benchmark needs `mkOverride 5`, a higher priority.
- `vm.panic_on_oom = 0`: a NixOS test sets 2, so it stops the machine at the first program
  killed for lack of memory, and here that is a result. nixpkgs sets 2 so that the OOM
  killer does not kill processes at random, which makes failures hard to diagnose
  (`nixos/modules/testing/test-instrumentation.nix:205-208`): with 0, the benchmark fails
  when the kernel kills anything but its program: by the check of its kernel log, or,
  when the kill takes the shell of the driver, by the timeout of that shell.
- The limits, seen to fail when zswap is off and zram at 50%: with data that shrink to a
  third, the swap disk gets at most half of the writes of the default, and the program
  runs without a swap disk. It must run with one too, because a killed program writes
  little: seen to fail on made-up results only.
- One run each: the writes with data that do not shrink went from 1003 to 1363 MiB
  between runs, so they have no limit.
- An entry of the history is opened by the writes with data that shrink to a third, when
  they move by 500 MiB or more, and by a program that is killed or no longer is. How the
  history works is in `claude_docs/code/benchmarks.md`.

## Open points

- Real hardware is not tested.
- The timeout of the shell is never seen to fire in CI: without the run dropped no run
  kills the shell, so a green run shows only that 300 seconds are enough. On 2026-12-19,
  in a scratch copy, `_execute` of the pinned driver on a socket pair that does not answer
  raised `TimeoutError: timed out` at its `recv`, with the line of the script and no
  command in the trace.
- Why the program sometimes takes about 50 seconds to exit after its kill is not proven.
  Each exit slower than 2 seconds came with failed allocations of the swap table of
  Linux 6.18, while reclaim moved pages of the tmpfs to zram (`mm/swapfile.c:505`,
  `:521`), and none of the faster ones did; no stack of the program in that window was
  read.
- Hibernation with more data than 1.3 times the RAM is not tried: it can still find no
  room in the swap file.
