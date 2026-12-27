<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0146. The read of the closed fast data keeps their replay in a file with no name, under a key only in memory

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0139 reads the closed fast data over "a snapshot in memory", as btrfs mounts only once its log is replayed, and
  nothing may be written on the only disk that has them. This one wins on that line.
- Design: `claude_docs/reports/designs/2026-12-26-the-read-before-a-disk-comes-back.md`.

## Drivers

1. Resilient, principle 1: a full copy is a read that failed, and the old disk stays out.
2. Secure, principle 16: the replay holds fast data in clear.
3. Fast: a start with little memory goes on.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: memory, all that a log may take | yes | yes | no: 1 GiB of a small server |
| Memory, 64 MiB at most | fills up sooner | yes | yes |
| A file on the system, 1 GiB, sparse | yes | no: a power cut leaves 106 lines readable on the opened system (VM) | yes |
| **That file, with no name, under a random key** | yes | yes: none (VM) | yes |

## Decision

- Chosen: `O_TMPFILE` in `/var/lib/monad-disks`, a loop device, `cryptsetup --type plain` with 64 bytes of
  `/dev/urandom`, and `dm-snapshot` on it, over a LUKS that is read-only.
- Each device is removed as the next one holds it (`losetup --detach`, `dmsetup remove --deferred`): a stop, a kill or
  a power cut leaves none, and no key.
- With less than 1 GiB free, or a system that takes no writes, it does not begin, and says what to do.
- Only it holds on all three. It costs three commands more.
- Details: `claude_docs/code/modules/disks/opening.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Memory, 64 MiB | 1 | 7000 synced writes took 4 MiB; the largest log is not known | the file had blocked a start |
| The file, no key | 2 | VM, the power cut in the read | the system held no data in clear |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A file mounted as a disk blocks with little memory | none needed | VM: 560 MiB, two writers on the system: 2 s to open, no task blocked |
| The copy fills up | the kernel makes it invalid; "not read", and the command to try again | VM, `opening_test.go` |
| A kill leaves a device open | removed at the next opening, before the data start, and by `replace` | `opening_test.go` |

## Confirmation

- `disks-closed`: the checksum of the closed fast data after two reads and a power cut. nix-unit: the sandbox.

## Critique

- "64 MiB in memory needs no loop device, no file, no key." Not taken: nobody knows the largest log, and a full copy keeps
  the disk out until a person acts.
- "What a kill leaves open holds the array closed." Accepted: removed before the data start too.

## Consequences

- The unit may mount, and use loop devices and the device mapper.

## Revisit when

- btrfs scrubs a mount with `rescue=nologreplay`.
