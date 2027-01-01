<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0269. A cloud machine steps its clock while it runs, since its host may stop it

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/network`, `roles/cloud.nix`
- Decided by: Claude, approved by the manager session, delegated by the user

## Context

- The design behind ADR 0207 held who moves the clock to "anywhere in the first three corrections, then two hours a day":
  nixpkgs' `makestep 0.1 3`. This one wins on that line, for the role `cloud` alone.
- A machine that its host stopped comes back behind by the stop (trial); chrony then regains a twelfth of the time that passes.

## Drivers

1. Reliable: the clock is right again by itself, soon.
2. Secure (principle 16): who can move it, and how far.
3. Essential (principle 10).

## Options

| Option | Reliable | Secure | Essential |
| --- | --- | --- | --- |
| Status quo | half a day for an hour (trial) | who passes for two operators: all at a start, then two hours a day | nothing |
| **`makestep 4 -1`, set by the role** | one step | the same, all at any time | one setting |
| On every role | the same | that price at home too | one setting |
| Where the hardware report says virtual | the same | at home too, in a virtual machine | no setting |
| A unit that restarts chronyd, or the host's agent | the same | no better | a program |

## Decision

- The role `cloud` sets `monad.network.hosted`. The others keep the line of 0207.
- 4 seconds: a network that only delays, with no key, forges 1.5 one way, then the other: about 3 (trial). Below 4 it slews, at a
  start too: 48 seconds at most.
- It loses on 2. Accepted: one operator alone moves nothing, and two already move all at each start.
- Details: `claude_docs/code/modules/network/paused.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | trial | no provider stopped a machine |
| On every role | 2 | no host there | one did |
| By the report | 2 | it says virtual, not who stops it | it did |
| A unit, an agent | 3 | no gain | chrony could not step |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| chrony's manual: "it is desirable to step the system clock only on boot, before starting programs that rely on time advancing monotonically forwards" | nearly every step goes forward; the option says it | none for a service the owner adds; the guard and the folder hold (read) |
| Who passes for two operators: by their keys, or one authority, as Let's Encrypt | none: a limit | trial |
| He jumps past 90 days: journald deletes his trace; or back: expired certificates are good again | none | read |
| One operator lies, or the setting spreads | `minsources 2`; the unit test | `clock`, red in both |

## Confirmation

- `testStepsTheClockOfARunningMachineInTheCloudAlone`, and `clock`.

## Critique

- The strongest: with 2 seconds the network alone could step it. Accepted: 4.

## Consequences

- For minutes after a stop a wrong clock counts as right: an open point of `claude_docs/code/modules/health.md`.

## Revisit when

- A server at home is a virtual machine.
