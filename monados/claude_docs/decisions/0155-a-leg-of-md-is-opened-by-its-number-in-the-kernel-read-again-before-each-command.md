<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0155. A leg of md is opened by its number in the kernel, read again before each command

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

A disk that goes mute while udev reads its leg gets no name in `/dev/mapper`, so the step that brings it back failed.
Postmortem: `claude_docs/reports/incidents/2026-12-26-ci-red-on-pr-445-mute-disk-name.md`.

## Drivers

1. Resilient: the step works whatever udev did.
2. Safe: no command reaches another disk.
3. Deterministic: no wait without a limit.
4. Essential, principle 10.

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | no (VM) | yes | yes | nothing |
| Ask udev again, by `change` | once (VM) | yes | reads the disk again | a wider sandbox |
| A udev rule that skips the read | not when udev dies otherwise | yes | yes | a file in both systems |
| **`/dev/dm-<n>`, from `/sys`** | yes (VM) | with a check | yes | one function |

## Decision

- Chosen: the last, for `return-disks`, `join` and `replace` alike, reads included. Just before each command the program
  reads `dm/name` again, and stops with nothing written when it changed.
- Why it wins: driver 1. It loses on 2 the instant between the check and mdadm, accepted: only a leg closed and
  another opened in that instant would meet it, and the program closes none there.
- Details: `claude_docs/code/modules/disks/names.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | red run of #445 | udev named a device before it reads it |
| Ask udev again | 1, 3 | VM | a second event read nothing |
| A udev rule | 1 | `10-dm.rules` | names were needed by more than md |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The number went to another device | the check | `TestNoCommandReachesADeviceThatTookTheNumberOfALeg` |

## Confirmation

- The test above; `disks-mute`, where a rule holds udev on the leg until the silence.

## Critique

- A udev rule that skips the read of the legs keeps every name, the command by hand with it (both critics). Rejected: it
  loses the name when udev dies for another reason, as `10-dm.rules` ignores the next `add` all the same.

## Consequences

- A person still types `/dev/mapper/<name>`: a number would be old by then.
