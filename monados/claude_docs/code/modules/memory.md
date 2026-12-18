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
  and zram does not save the program.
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
  The tmpfs belongs to its systemd unit: when the program is killed, its memory is freed
  and the machine goes on.
- 2560 MiB are enough to kill the program with zram at 50% of the RAM, and still fit in
  zswap. With 2800 zswap was full, and the writes were half of the default instead of
  almost none.
- The swap is a disk of its own, held to the speed of a SATA SSD, so what is written to it
  is only swap. A NixOS test turns every swap off with `mkVMOverride` (`mkOverride 10`):
  the one of the benchmark needs `mkOverride 5`, a higher priority.
- `vm.panic_on_oom = 0`: a NixOS test sets 2, so it stops the machine at the first program
  killed for lack of memory, and here that is a result.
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
- Hibernation with more data than 1.3 times the RAM is not tried: it can still find no
  room in the swap file.
