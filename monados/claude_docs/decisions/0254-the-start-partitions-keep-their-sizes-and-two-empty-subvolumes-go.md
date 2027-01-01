<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0254. The start partitions keep their sizes, and two empty subvolumes go

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- The format gives 4 GiB to `/boot` of a PC and to each `esp-<n>`, 1 GiB in the cloud. Neither number was measured: would
  less do?
- It also makes `@cache` and `@snapshots`, where nothing writes.

## Drivers

1. Secure (principle 16): a partition that fills lets no update in, for the ten years of a disk.
2. Reversible (principle 17): a size is set at the format, a one-way door that wants the user's own yes.
3. Essential (principle 10): room that nothing uses is taken from the data.

## Options

The largest PC needs 817 MiB at once. A whole start grew by 13 to 18% a year, its kernel and microcode alone by 27%
(measured).

| Size on every layout | Years until that PC fills it, at 13 to 18%, at 27% | Data of a server's disk of 40 GB | One-way |
| --- | --- | --- | --- |
| **Status quo: 4 GiB, 1 in the cloud** | 12 to 16, 8 | 9409 MiB | no change |
| 1 GiB | 2 to 3, 1 | 12481 | yes |
| 2 GiB | 7 to 10, 5 | 11457 | yes |
| 3 GiB | 10 to 13, 7 | 10433 | yes |
| 4 GiB, in the cloud too | 12 to 16, 8 | 9409 | yes, 3 GiB less in the cloud |

## Decision

1. The sizes stay.
2. 1 GiB is enough in the cloud: it holds four versions of 42.3 MiB, 176 in all, and fills in 11 to 14 years, or 7.
3. `@cache` and `@snapshots` go.
4. `test:host` is red once what a start partition holds at once passes half of it.

- Why it wins: on 1 and 2. It loses on 3, 3 GiB a disk at most, and at the faster pace falls short of ten years too: hence the check. One too small cannot be mended safely: no start from a larger one on a
  formatted disk was tried.
- Details: `claude_docs/code/modules/boot/room.md`, `claude_docs/code/modules/disks/subvolumes.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| 1, 2, 3 GiB | 1, 2 | starts stopped growing, and the user said yes |
| 4 GiB in the cloud | 2, 3 | its starts passed half |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A start grows faster | red at half, years before | `tests/test_sizes.py`; the release is red in `test:host` |
| A partition fills all the same | none yet: the older version is lost | known fault, `boot/room.md` |
| A version from before, on a disk formatted since, mounts neither subvolume | one command makes each again, on any disk | the command and the mount (trial) |

## Confirmation

- The unit tests of the layouts hold the sizes and the list of the subvolumes.

## Critique

- The strongest objection: growth has sped up, so 2 GiB, the first choice of this ADR, would fill in 5 years. Accepted: the sizes stay.

## Consequences

- Each subvolume of the system is `nosuid` and `nodev`: `/persist/cache` was not.

## Revisit when

- The check is red.
