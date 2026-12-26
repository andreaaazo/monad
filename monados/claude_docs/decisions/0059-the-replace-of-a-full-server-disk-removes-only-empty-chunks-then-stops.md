<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0059. The replace of a full server disk removes only empty chunks, then stops

- Status: Accepted
- Date: 2026-12-23
- Area: `modules/disks`
- Decided by: user

## Context

- With a disk dead, `btrfs replace` refuses to start when the disk left has no unallocated
  space (`block-group.c`, v6.18.68). A chunk is the space btrfs allocates at once.
- The user first chose to compact the nearly empty chunks too, until a trial made the file
  system read-only.
- Analysis:
  `claude_docs/reports/incidents/2026-12-23-monados-red-on-main-btrfs-replace.md`.

## Drivers

1. The last copy of the data is never put at risk: "never lose data", the owner's constraint.
2. The redundancy comes back with the fewest steps by hand.
3. The fewest parts (principle 10).

## Options

Trials in a small VM, each from a disk the replace refused.

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: the kernel refuses | nothing moves | all by hand | none |
| Empty chunks, `usage=0` | moves no data; 6 of 6 replaced, each with an empty chunk | by hand with none | one command |
| Then data chunks | rewrites the last copy; no abort on 4 disks | less by hand | a threshold: 50 or 90 was enough, once each |
| Data and metadata, `usage=10` | 1 of 4 forced read-only, its data intact | 3 of 4 replaced | one command |

## Decision

- Chosen: `replace` of `monad-disks` starts the replace; refused for space, it runs
  `btrfs balance start -dusage=0 -musage=0` and starts it again at once; refused again, it
  stops, touches nothing else and says what to do.
- The refusal of the kernel is the test: it changes nothing, and no threshold matches it.
- The message names only steps tried in its test. Deleting files is not one: with 1336 MiB
  free inside the chunks, the replace was still refused.
- Why it wins: driver 1. It loses on 2 when no chunk is empty: accepted by the user.
- Details: `claude_docs/code/modules/disks/room.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | 6 of 6 above | — |
| Then data chunks | drivers 1, 3 | the thresholds above | servers often have no empty chunk |
| Data and metadata | driver 1 | `Transaction aborted (error -28)`, moving the only metadata chunk left | btrfs kept room for it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| No chunk is empty | it stops and says so | refused, unharmed, in a trial; the VM test of increment C |
| A service takes the freed space first | the second start follows at once | seen once; the same test, under constant writes |
| On a disk full of data, the balance after the replace finds no space and leaves a `single` chunk | `status` reads it as not whole | seen once; the same test |

## Confirmation

- The VM test of increment C: `replace` on a full disk, with an empty chunk and without.

## Critique

- A first text sent the owner to delete files, which gives no room back. Accepted, with the
  second risk and the refusal as the test.

## Consequences

- With no empty chunk, the owner has a step by hand.
