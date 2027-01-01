<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0283. An answer later than a second moves no clock, and no pace past 500 ppm is learnt

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/network`
- Decided by: Claude, approved by the manager session, delegated by the user

## Context

- ADR 0207 weighs who moves the clock by the keys. Who delays the answers needs none.
- chrony believes an answer up to 3 seconds late, so 1.5 s off, and a pace of the clock up to 100000 ppm off. From late answers it learns
  a false pace, then runs by it.

## Drivers

1. Secure (principle 16): how far the network, alone or with one operator, moves a clock.
2. Resilient: the clock finds the time on the networks that people have.
3. Essential (principle 10).

## Options

Seconds at worst once the clock runs, by some 1000 attacks in `clknetsim`, chrony's simulator:

| Option | Network alone, nothing cut | An hour cut | A day cut | With one operator | Resilient |
| --- | --- | --- | --- | --- | --- |
| Status quo | 270 | 52 | 894 | 51 | within 3 s |
| `maxdelay 1` | 3 | 20 | 289 | 7 | within 1 s |
| `maxdrift 500` | 10 | 28 | 46 | 51 | as now |
| Both | 3 | 17 | 45 | 7 | within 1 s |
| **Both, `maxunreach 1`** | 3 | 7 | 47 | 7 | within 1 s |

## Decision

- The three, on every role. Without `maxunreach 1` chrony believes a mute server by its last
  answers: 61 s off after five hours cut, with it 13.
- 500 ppm is the limit of the kernel's own NTP (`MAXFREQ`, `timex.h`).
- 1 second is the standard value (RFC 8915, 8.6: no cipher stops a delay), and a satellite answers in 0.6 to 0.9. It loses on 2, accepted: a slower network gives no time.
- Details: `claude_docs/code/modules/network/paused.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Fewer | 1 | the trials | no network were hostile |
| `maxdelay 0.5` | 2 | a satellite is refused | no PC were on one |
| `makestep 1 3` at home | 1 | 126 s at a start become 33, but only for a clock that starts right | that were enough: an open point |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| On a slower network a lost clock no longer mends, and no name resolves | the time by hand, once | the simulator; `time.md` |
| A PC does not say it | `timedatectl` does | read |
| A machine past 500 ppm stays off: 0.5 s at 1000, 10 at 10000 | chrony warns in the journal | the simulator; read |
| At a start 126 s is the worst found, not 7 (453 before) | none: an open point | the simulator |
| A worse attack | none: a search is no bound | none |

## Confirmation

- `testFollowsTwoServersThatProveWhoTheyAreWhateverTheDate`, and `clock`: a late answer is refused, and a pace of 1% is not learnt.

## Critique

- The strongest: the network still stepped a cloud machine, by servers long mute. Accepted: `maxunreach 1`.

## Consequences

- None.

## Revisit when

- chrony bounds what it corrects at a start.
