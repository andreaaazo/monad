<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0138. The owner of a server chooses between speed and room when speed costs a tenth

- Status: Accepted
- Date: 2026-12-26
- Area: `installer/program`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- By ADR 0136 a lone fast disk is copied on the fastest disk that nearly holds it. A large, slower disk
  may then have no partner: with an NVMe of 1 TB, an SSD of 960 GB and a hard disk of 8 TB, 7.8 TB stay
  unused; the copy on the hard disk gives 847 GB more of archives.
- ADR 0130 lets the owner choose only when speed leaves a disk unused and room does not: never there. This
  ADR wins on that line.
- After the format the other way is a new installation.

## Drivers

1. No room lost that the owner did not give up.
2. Few questions, for someone who does not know disks.
3. Minimal (principle 10).

## Options

| Option | Room | Questions | Minimal |
| --- | --- | --- | --- |
| Always speed | lost, said once worked out | none | yes |
| Status quo: ask when speed leaves a disk unused, and room does not | misses the case above, and 20 more of 594 sets of three | 15 of 594 | a second rule |
| **Ask when speed gives less than nine tenths of the room** | at most a tenth, and said | 35 of 594 sets of three, 232 of 2520 of four, none of two | the number of 0136 |
| Always ask | the owner's | each server | yes |

Sets counted with the code: every kind, six sizes on sale, one fastest disk.

## Decision

- Room is what the data can fill, fast and archives together. Under nine tenths (`nearTenths`) of the way
  that copies on the largest disk, the owner chooses between the two, by the numbers of their own disks.
- Fast is recommended, but when it leaves more than half of the room unused.
- What stays unused is said for each disk, also when nothing is asked.
- Why it wins: on 1 over the first two. It loses on 2, for one set in ten.

## Rejected

- Always speed and the status quo, on 1. They would win if a server were formatted again with no loss.
- Always asking, on 2. It would win if the ways differed in what a broken disk takes: they never do.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The owner takes the slow way for a word | each way says at which speed it saves | the test of the words |
| One way is less safe than the other | both keep two copies | `TestEachWayKeepsTwoCopiesOfEverything` |

## Confirmation

- Tests just over and just under nine tenths, and half; the case above; two disks, never asked.

## Consequences

- One question more, on some machines with three disks or more.

## Revisit when

- Owners take the way that is not recommended.
