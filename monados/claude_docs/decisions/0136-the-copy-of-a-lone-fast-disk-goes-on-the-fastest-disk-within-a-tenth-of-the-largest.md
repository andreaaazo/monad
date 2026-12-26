<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0136. The copy of a lone fast disk goes on the fastest disk within a tenth of the largest

- Status: Accepted
- Date: 2026-12-26
- Area: `installer/program`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0130 copies the only disk of the fastest kind on the fastest other that holds it, or on the
  largest. One size is sold as 960, 1000 or 1024 GB: beside an NVMe of 1000, an SSD of 960 lost to an
  HDD, and a write of md waits for both disks.
- It gives every rest of 1 GiB to the archives. On three disks or more their metadata has three copies,
  which fill a third disk of 1 GiB at the format (`mkfs.btrfs`).
- This ADR wins on both lines.

## Drivers

1. Speed: no write waits for an HDD beside an SSD of about its size.
2. Room for the data.
3. Minimal (principle 10).

## Options

| Option | Speed | Room | Minimal |
| --- | --- | --- | --- |
| Status quo | an HDD for 4% of room | all | yes |
| The fastest, whatever its size | yes | an SSD of 120 GB leaves 83 GiB of an NVMe of 2 TB | yes |
| Ask each time | the owner's | the owner's | a question, for 4% |
| **The fastest within a tenth** | yes | up to a tenth less | one number |

## Decision

- What a pair could hold is the smaller of the fast disk and the largest other. The copy goes on the
  fastest disk that holds nine tenths of it, the larger when equal.
- When it is smaller by 64 MiB or more, they change places: the smaller is `fast`, and md still reads from
  the faster.
- A rest joins the archives from 1 GiB. When the third largest is under a 64th of the second, only
  the two largest do.
- The owner reads the fast room given up, if any.
- Why nine tenths: 240/256, 480/512, 960/1024 and 1920/2048 GB are 0.93 of each other, and 0.91 at
  worst once the system has its 64 GiB.
- Why a 64th: the checksums of a full pair take a 512th; the rest is for small files (inferred).

## Rejected

- Status quo, on 1. It would win if a write could safely end on one disk.
- The fastest whatever its size, on 2. It would win for an owner with little data.
- Asking, on 3. It would win for a choice worth more than a tenth.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A pair whose `fast` disk is the slower reads slowly | the slower is write-mostly | nine turns in a VM: 1726 to 2350 random reads a second, 1647 to 2099 with the NVMe as `fast`; none from the SATA |
| Archives of tiny files outgrow a 64th | none: no space left, no data lost | not tried |

## Confirmation

- `shapes.txt`, with each edge and the four sizes; `test-installer-shapes`; the tests of the words.

## Critique

- Of both critics: a disk 4% larger won over one much faster. Accepted: the tenth.

## Consequences

- Up to a tenth of the fast room goes to the archives, or stays unused.

## Revisit when

- A size on sale falls under nine tenths.
