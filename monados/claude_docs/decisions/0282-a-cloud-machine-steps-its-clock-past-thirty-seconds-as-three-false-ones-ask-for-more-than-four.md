<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0282. A cloud machine steps its clock past thirty seconds, as three false ones ask for more than four

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/network`
- Decided by: Claude, approved by the manager session, delegated by the user

## Context

- ADR 0269 set `makestep 4 -1` on the role `cloud`, as it read "about 3 (trial)" for the most that false time asks for. This one wins
  on that line; the rest of 0269 holds.
- `clock` went red in CI twice: 3 false seconds made a step of 4.036.
- chrony corrects by the end of a line through its samples, so past them all. The 3 was one trial.

## Drivers

1. Reliable: after a stop by its host the clock is right again by itself, soon.
2. Secure (principle 16): 3 false seconds do not step the clock.
3. Essential (principle 10).

## Options

Three false seconds at once asked for up to 5.1 in `clknetsim`, chrony's simulator (160 runs):

| Option | Secure | Reliable | Essential |
| --- | --- | --- | --- |
| Status quo, 4 | steps | under 4 s, 48 s of slew | one number |
| 10 | room for twice as much | under 10 s, 2 minutes | one number |
| **30** | room for six times as much | under 30 s, 6 minutes, after the 2 to 21 that chrony takes to believe it | one number |
| No step while it runs | never steps | half a day for an hour (0269) | nothing |

## Decision

- Chosen: 30.
- On 1 it loses little: a stop under 30 seconds is right at most 5 minutes later. Over 30, nothing changes.
- On 2 it leaves the most room, since the last number came from one trial.
- Details: `claude_docs/code/modules/network/paused.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | CI, the trials | 3 seconds asked for 3 |
| 10 | 2 | the trials | 4 minutes of slew more weighed on a service |
| No step | 1 | 0269 | no provider stopped a machine |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An error under 30 seconds lasts up to 6 minutes, not 48 seconds | none: accepted | 60 stops in the simulator |
| A start 16 to 30 seconds off: unconfirmed for up to 3 minutes | only the greeting reads it, and says so | read |

## Confirmation

- `testStepsTheClockOfARunningMachineInTheCloudAlone`, and `clock`.

## Critique

- The strongest: the first text claimed more than a number can hold. Accepted: it claims what was tried.

## Consequences

- None more.

## Revisit when

- A service on a cloud machine is hurt by an error under 30 seconds.
