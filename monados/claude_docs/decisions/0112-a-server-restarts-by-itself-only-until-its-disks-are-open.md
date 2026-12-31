<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0112. A start that fails restarts a server only until its disks are open

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; **to be confirmed by
  the user in person**

## Context

- A failed start restarts the machine always, or never: `boot.panic_on_fail`, in NixOS's initrd.
- Once the disks are open, a start can fail each time in the same way: the version GRUB loaded is not
  in the store of the half that opened (trial).
- Analysis: `claude_docs/reports/designs/2026-12-25-the-start-of-the-server-and-the-cloud.md`, 7.

## Drivers

1. Resilient, a design characteristic: no loop that opens two halves again and again. Before ADR 0108
   md wrote over one of them in 3 starts of 6 (trial).
2. A server with no person near comes back from a fault that passes.
3. Essential (principle 10).

## Options

| Option | 1. No loop over the halves | 2. Comes back | 3. Essential |
| --- | --- | --- | --- |
| Status quo: a console waits | yes | no | nothing |
| Restart at every failure | no: about every 40 seconds (trial) | yes | three settings |
| Restart, with a limit | up to the limit | yes | a count that outlives a restart |
| Restart until the disks are open | yes | before the unlock alone | a condition, a udev rule |

## Decision

- Chosen: restart until the disks are open. `panic-on-fail` has a condition: the device of `/nix` is
  not there.
- `panic=10` holds as long: a udev rule on that device sets `kernel.panic` to 0, before it is mounted.
- After that a panic stops, and a failed start says what to do. A crash of systemd never restarts.
- Why it wins: on driver 1. On 2 it loses the faults after the unlock, until increment 4, which
  counts the restarts and starts the version before.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | the shell waits for a password | a person stood at each server |
| Restart at every failure | driver 1 | the trial of the two halves | md refused the older half |
| A limit | driver 3 | a count to write and test | increment 4 brings it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A server with no screen stops, off the network, until someone goes there | increment 4 | none: a hope |
| The person starts the same version from the other disk | the message asks for another number | `boot-parts` chooses it in the menu |

## Confirmation

- nix-unit holds the condition, the rule and the kernel's line; `boot-parts` a start that fails before
  the unlock, one after, and a panic after it, in the initrd and in the system.

## Critique

- Two critics: a panic after the unlock, at each start, restarted for ever. Accepted: taken out.

## Consequences

- Before the unlock it restarts with no limit: nothing is open, and the menu gives the other version.
- ADR 0108 keeps two halves apart at those starts, but for a rare case with three disks or more.
