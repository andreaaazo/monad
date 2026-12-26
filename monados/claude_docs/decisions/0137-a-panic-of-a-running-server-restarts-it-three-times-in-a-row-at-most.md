<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0137. A panic of a server that runs restarts it, three times in a row at most

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated, for the limit; its
  numbers are of Claude, **to be confirmed**

## Context

- ADR 0112 stops a server at every panic once its disks are open.
- The first real server stands where nobody is: one panic, and it is off.

## Drivers

1. Resilient, a design characteristic: no restart for ever.
2. A server with no person near comes back from a fault that passes.
3. Essential (principle 10).

## Options

| Option | 1. Not for ever | 2. Comes back | 3. Essential |
| --- | --- | --- | --- |
| Status quo | yes | no | nothing |
| A. A count on the disk | after 3 | yes | a command, a unit, a file |
| B. A restart only after an hour of work | yes | not in the first hour | a timer |
| C. `panic=10` always | no | yes | one line less |

## Decision

- Chosen: A. `monad-boot restarts` runs early in the started system: it reads how many starts in a row
  ended with no shutdown; under three it writes one more, synced, and sets `kernel.panic` to 10.
- At three, or with a count that does not read, it leaves the 0 of the udev rule and says so in the
  journal: the next panic stops.
- An hour of work, or a shutdown in order, writes 0 over any count.
- The unit starts before those that load drivers. From there on it wins on the line of ADR 0112
  "after that a panic stops"; before the unlock there is still no limit, as 0112 says.
- Why it wins: on driver 2 over B, for a fault of the first hour. It loses on driver 3: accepted, as
  the count is one file.
- Details: `claude_docs/code/modules/boot/server.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | `boot-parts` stopped | a person stood at each server |
| B | driver 2 | read in its rule | no fault came in the first hour |
| C | driver 1 | the critics of ADR 0112 | a panic were never at each start |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A version written panics at each start: the server stops, and never tries the one before | the trial slot, not made yet | none: a hope |
| Three power cuts within an hour each count too | only the next panic stops | `TestAPanicRestartsAServerThreeTimesInARow` |
| A panic each hour and more restarts for ever | accepted: it works between them | none |

## Confirmation

- `restarts_test.go` holds the count, nix-unit the unit, `boot-parts` a panic at each start: three
  restarts, then it stops.

## Critique

- Two critics: a first write cut in half left an empty count, which nothing mended, so no panic
  restarted the server again. Accepted: it counts as three, and is written over.

## Consequences

- A server keeps `/var/lib/monad-boot`. The numbers have no option.

## Revisit when

- The trial slot tells the version before from the one that panics.
