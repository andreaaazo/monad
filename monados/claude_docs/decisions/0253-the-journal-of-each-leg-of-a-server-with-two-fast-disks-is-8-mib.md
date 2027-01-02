<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0253. The journal of each leg of a server with two fast disks is 8 MiB

- Status: Superseded by 0287
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the session `manager-monados`, on the delegation of the user

## Context

A *leg* is the part of an array on one disk. dm-integrity writes each block to a journal, then to its place, and keeps
the whole journal in RAM, a spare too. By itself the kernel takes 64 MiB: with eight disks the role took 612 MiB past
plain NixOS. Analysis: `claude_docs/reports/performance/2027-01-01-the-server-at-home.md`.

## Drivers

1. Resilient: no block half written, each disk back alone after a power cut.
2. Lightweight: 256 MiB for the whole role, on any machine (spec S18).
3. Fast: no limit of `disks-server` passed or made wider, but by a decision.

## Options

| Option | 1: cuts with a fault, of 40 | 2: eight disks, two fast | 3 |
| --- | --- | --- | --- |
| 64 MiB everywhere, status quo | 0 | 680 | – |
| 8 everywhere | 0 | 224 | a hard disk as partner passes two limits: programs written at 0.27 of plain NixOS, under 0.40, a large file at 0.24, under 0.25 (53183973736) |
| 8, and 32 on that hard disk's leg of the fast data | 0 | 224 | the large file is cured, the programs are not: 0.35, under 0.40 (53196886890) |
| **8 on a server with two fast disks or more, any other as today** | 0 | 224 | within the limits, one lowered |
| A bitmap in its place | a torn block passes | 680 | – |

## Decision

- Chosen: by server. The read queue of the encryption goes off there too.
- Why it wins: on 2, eight disks take 156 MiB past plain NixOS, 224 with zram at its cap (53186447890). On 3, twelve pairs
  measured just that layout.
- By server and not by array: the system of a server with a partner is on that hard disk too, and no table measures it; and
  a lone disk may be joined by a hard disk later.
- Details: `claude_docs/code/modules/disks/server.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| 64 | 2 | – |
| 8 everywhere, or 32 on one leg | 3 | a couple of sizes wrote the programs as today: `layers-programs` |
| Bitmap | 1 | – |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A real disk loses more | a larger journal, with the server on (ADR 0278) | `disks-partner` |

## Confirmation

- The unit tests of the format; `disks-halves` reads the sizes and the queues in the kernel; `disks-server`, its limits.

## Critique

- "8 MiB lies on the limit of the partner": accepted once a run passed it.

## Consequences

- **S18 stays broken with a partner**: some 380 MiB of the 256 with two disks, 806 with eight (computed, zram at its cap). A
  lone NVMe is within, at some 250.
- With two fast disks: 3% fewer synced writes on the system, whose limit goes from 0.60 to 0.55, and a large file read 6%
  slower. A small read waits a fifth less.

## Revisit when

- `layers-programs` shows a couple of sizes at 0.90 of today for programs and large files.
