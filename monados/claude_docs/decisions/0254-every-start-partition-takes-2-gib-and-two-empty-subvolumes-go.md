<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0254. Every start partition takes 2 GiB, and two empty subvolumes go

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- The format gave 4 GiB to `/boot` and each `esp-<n>`, 1 in the cloud, neither measured. The user approved the shape of
  ADR 0040: its design writes 4 GiB, the question they answered no size.
- It made `@cache` and `@snapshots`, where nothing writes. No ADR or doc gives them to the user.
- No machine is installed: until the first, a format changes for free (ADR 0231).

## Drivers

1. Secure (principle 16): a partition that fills stops the updates. Enough is the ten years of a disk.
2. Essential (principle 10): room that nothing uses is taken from the data.
3. One source (principle 9).

## Options

The largest start, 73.9 MiB, needs 817 today: 7 at once, and 300 of other files. A start grew by 13 to 18% a year since
NixOS 22.11 (measured).

| Option | Years until full: the largest PC, a PC with Intel, a server | Data of a disk of 40 GB | One number |
| --- | --- | --- | --- |
| Status quo: 4 GiB, 1 in the cloud | 12-16, 13-17, 16-21 | 9409 MiB | no |
| 1 GiB | 2-3, 3-4, 8-10 | 12481 | yes |
| **2 GiB** | 7-10, 8-11, 12-16 | 11457 | yes |

## Decision

1. 2 GiB on every layout.
2. `@cache` and `@snapshots` go.

- Why it wins: on 2 and 3 over the status quo, on 1 over 1 GiB. It loses on 1 to the status quo: at the fastest pace a PC
  falls short of ten years. Accepted: the check is red before, and a start can shrink. The cloud needs 176 MiB.
- Details: `claude_docs/code/modules/boot/room.md`, `claude_docs/code/modules/disks/subvolumes.md`.

## Migration

- None is installed. A disk formatted before keeps its 4 GiB; one that takes its place gets 2, and 2 more of data.
  Installed again, its `partnerSize` is refused before the erase, as too small.
- Its two subvolumes stay, not mounted, with what they hold; the version before mounts them again (trial).
- Backup: none needed, as nothing is erased. Before the release: the unit tests, and CI's machines.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 2, 3 | starts grew faster than 18% |
| 1 GiB | 1 | the menu of a PC held one version |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A start outgrows it | the release that would is red | `test:host`, `tests/test_sizes.py` |
| It fills all the same | what starts today still starts | `seal-test/room.nix` |
| Too small on a formatted disk | room from its end, by hand | one trial, no start: a hope |
| A version from before does not start on a disk formatted since | make both subvolumes first | the mount fails (trial) |

## Confirmation

- The unit tests of the layouts hold 2048 MiB and the list of the subvolumes.

## Critique

- PENDING: no critic yet.

## Consequences

- Each subvolume of the system is `nosuid` and `nodev`: `/persist/cache` was not.

## Revisit when

- The check is red, or a PC keeps more than three versions.
