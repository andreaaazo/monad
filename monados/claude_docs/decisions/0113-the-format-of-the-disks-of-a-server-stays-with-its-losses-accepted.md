<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0113. The format of a server's disks stays, its losses accepted, and RAID5 is out

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/disks`, `benchmarks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the user
  confirms before the first server

## Context

After the first server, a change is a reformat. Five runs of `disks-server` compare ours
with plain NixOS. **Target X of the design is not met**, and stays: of one disk, programs
are read at 65-84%, not 90; large files written at 30-41% with an HDD partner, not 45, at
34-50% on three HDDs, not 90.

## Drivers

1. Resilient: never lose data.
2. Fast.
3. Optimized: space.

## Options

| Large data on three HDDs | Resilient | MiB/s written, read (trials) |
| --- | --- | --- |
| btrfs RAID1, status quo | yes | 53-66, 218 |
| RAID5 with `ppl`, dm-integrity | but while it grows | 2-19, 44 |
| RAID5, dm-integrity | a power cut, then a dead disk, loses blocks | 17, 46 or 57, 22 |
| RAID5 | the same, no repair | 147, 196 |

## Decision

- Chosen: both status quo, a lone disk too. The fast RAID5 is not safe; the safe one
  writes three times slower. They lose on 2 and 3:

| Loss, % | One NVMe | Two | With an HDD | It buys |
| --- | --- | --- | --- | --- |
| programs written | 27-40 | 24-28 | 27-44 | 48% less space, and the next |
| programs read | 16-34 | 20-33 | 17-31 | repairs; alone, that any disk joins |
| wait of a read | +85-103 | +85-103 | +62-97 | the same |
| synced writes | 16-19 | 26-47 | none | the same |
| large file written | 0-52 | unclear | 55-68 | no block half written |

- Also CPU per GiB, to +65%; large and random reads, to 13%; writes on three HDDs, 0-39%:
  the simulation charges our extra requests (cause unknown).
- RAID1 holds half of two, three or more disks (RAID5: 1/2, 2/3, 3/4), or the sum of the
  others when one is larger: 4+4+8 TB hold 8, 4+12, 4.
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| RAID5, `ppl`, dm-integrity | 2 | many large disks, little money, slowness accepted |
| btrfs RAID1, system | 1, no spare | btrfs kept reads off an HDD, now experimental |

## Risks

- Slow writes have no remedy but a reformat: dm-integrity's bitmap can miss a corruption
  after a crash, and writes an HDD at 10 MiB/s, not 39.
- A power cut, the fast disk dead: 0 of 4096 synced blocks lost, 1510 unsynced (trial).
  Plain btrfs loses up to 30 s (source).

## Confirmation

- `LIMITS` of `server.py`: the worst run, clear or not, less its distance from the best, 25%
  at least.
- All simulated. On the first server, before its data, `system-0` a fast disk:

```sh
for disk in /dev/disk/by-partlabel/system-0 /dev/md/system; do
  sudo nix run nixpkgs#fio -- --readonly --filename=$disk --rw=randread --direct=1 \
    --ioengine=io_uring --size=1G --time_based --runtime=20 --name=4k --bs=4k \
    --iodepth=1 --name=128k --stonewall --bs=128k --iodepth=2 | grep READ
done
```

  `md` under 45% of the partition at 4k, or 60% at 128k, reopens it.

## Critique

- Both critics: RAID5 grows with `ppl` off, then on. Accepted (trial): the reasons
  changed.
