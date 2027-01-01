<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a green benchmark says

Read it before you lean on a number; who changes a benchmark rewrites its row. A part of `claude_docs/code/benchmarks.md`.

- A: the same monadOS, one decision apart. B: a NixOS with the same guarantees. C: one with fewer.
- Noise: what 95% of two runs of one base differ by on one processor, in the middle measure (the runs kept until 2027-01-01).
  One run proves nothing smaller: compare pairs (`claude_docs/topics/ci/compare.md`).

| Benchmark | Stands for | Against | Noise | Green says | Green does not say |
| --- | --- | --- | --- | --- | --- |
| `audio` | a workstation | A: PipeWire alone. NixOS has `rtkit` too, with Hyprland | 136% | the sound goes before busy programs; `fast` keeps the card awake | how long a sound waits: the 0 of `fast` is the card seen open |
| `boot` | a workstation | A: Plymouth on, which NixOS leaves off | 7% | Plymouth waits for no driver | anything of a disk, GRUB, the firmware or a server: a unit of the test asks |
| `disks` | a workstation | B; `@vms` has no checksums, the default has | 14% | zstd, none of it on `@gaming`, `noatime`, `+C`, `autodefrag`, Adiantum and the queue of a laptop work | that the sector, `xxhash` or the queues of a SATA SSD do (its random writes: 1.04 to 1.37 of the default): lost, it stays green |
| `disks-server` | a server at home | one table B, the others less (`claude_docs/code/modules/disks/benchmark.md`) | 18% | the programs are compressed, the fast data take less CPU to write; no loss is past its limit | that another gain is kept; the speed on a processor with no limits |
| `memory` | both servers without a swap disk, a workstation with one | A, clean | 27% | zram keeps alive what is killed without it; zswap spares the disk | any wait, and zstd against lz4: the data of fio shrink alike |
| `network` | by cable a cloud machine, and a server at home but for its `clients` | C | 43% | `tcp_wmem`, `bbr`, the power save, the scans and the privacy work; no name leaves by port 53 | that a name asked later, or by another port, is hidden |
| `server` | a server at home at rest, by SSH and after a restart | C: plain also lacks clocks, DNS over TLS, swap and DHCP | 25%; by SSH not known yet | no work of 0.15% of a core was added, and its memory is within the limit | SSH, a restart, how often a task ran: no limit; the memory of a real one (`claude_docs/code/roles/server.md`) |

## What no benchmark measures

- In the cloud, power on to the passphrase, and that to an SSH that answers; a server's firmware and menu.
- An answer while a machine swaps, updates or reads its disks; the cloud role as a whole.
- A real disk or network.

## Traps of the machines

- The clock is `acpi_pm`, read out of the guest (`test-instrumentation.nix`), but in `server`, by the kernel's line, and in
  `disks-server`: what reads it often, as
  4 KiB operations, costs more: fio reads it four times for each.
- A first read is cold for the guest, not for the PC: the throttle or the processor decides it, never a disk.
- On a held HDD, 4 KiB random writes and waits are the limit itself, not the layout.
- `--direct=1` writes through the cache on btrfs with checksums, one at a time whatever `--iodepth` says
  (`fs/btrfs/direct-io.c`, `io_uring/opdef.c`, Linux 6.18).
- The wait is fio's `lat`: `clat` starts once the request is given, and leaves out what a disk in memory does in that call.
- The first round of a layout can be a warm-up: of ours on one NVMe and of plain's system in `disks-server`. The median
  hides it or shows it by chance.
- A disk of 512-byte blocks gives the default LUKS sectors of 512; one of 4096, ours.

## What the history does not tell

- A loss of speed: only a `fixed` result opens an entry, so three times slower within the limits leaves no trace (trial).
- A page is one run on one processor; some differences change with it, as the large write of a laptop.

## Green with no measure

- A benchmark with no entry yet (ADR 0092): read its first run by hand.
- `disks-server` on a processor with no limits: the page and the log say so, and `stable` waits.
- A service that stops during the rest of `server`: nothing is looked at after.
