<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0253. The journal of each leg of a server is 8 MiB

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the session `manager-monados`, on the delegation of the user; to be confirmed by the user before the first
  server is installed

## Context

A *leg* is the part of an array on one disk. dm-integrity writes each block to a journal, then to its place, and keeps
the whole journal in RAM while the leg is open, a spare too. With no size named, the kernel took 64 MiB. The analysis: `claude_docs/reports/performance/2027-01-01-the-server-at-home.md`.

## Drivers

1. Resilient: no block half written, each disk back alone after a power cut.
2. Lightweight: 256 MiB for the whole role, on any machine (spec S18).
3. Fast.

## Options

Measured in CI on simulated disks; speeds against 64 MiB.

| Journal | Cuts with a fault, of 40 | Two legs of one slow disk open again: btrfs; writes scattered by hand | RAM of 2, 4, 8 legs, MiB | Large file: one NVMe, two, with a hard disk as partner |
| --- | --- | --- | --- | --- |
| 64 MiB, status quo | 0 | 21-29 s; 49-384 | 130, 260, 520 | – |
| 32 | 0 | not run | 62, 123, 246 | not run, +6%, +5% |
| 16 | 0 | 6-8 s; 51-97 | 32, 64, 129 | +1%, +11%, −14% |
| **8** | 0 | 3-4 s; 11-25 | 17, 34, 68 | −2%, +2%, −35% |
| 4 | 0 | 2-3 s; 10-17 | 9, 18, 35 | −7%, +2%, −43% |
| A bitmap in its place | a torn block passes for good | not run | 130, 260, 520 | not run |

## Decision

- Chosen: 8 MiB, one size for every leg.
- Why it wins: on eight disks, zram at 16 GiB, the role takes 231 MiB, and 292 with 16. It loses on 3 with a hard disk as
  partner alone, past the 10% set before the run: accepted for 2.
- Details: `claude_docs/code/modules/disks/server.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| 64, 32, 16 | 2 | the sum above. The 90 s of a start (ADR 0162) fall only under writes scattered by hand | memory weighed less than that layout |
| 4 | 3 | slower or equal everywhere | – |
| A size by the kind of disk | 1 | a leg with a larger journal is smaller, and its array refuses it | arrays were made smaller than their legs |
| Bitmap | 1, 2 | one sector that does not read after a cut stops the whole leg (`integrity_recalc`) | – |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A real hard disk loses more | measured before its data | none: a hope |

## Confirmation

- The unit tests of the format; `disks-true-keys` reads the size in the kernel.

## Critique

- "The start was measured on a leg of 256 MiB": accepted, measured again on legs of 64 and 90 GiB; it chooses no size.

## Consequences

- A smaller size later: one leg at a time, formatted and copied whole. The array refuses a larger one.

## Revisit when

- An array is made smaller than its legs: then a hard disk may keep a larger journal.
