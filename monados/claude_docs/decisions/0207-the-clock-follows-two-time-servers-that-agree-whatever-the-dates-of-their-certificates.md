<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0207. The clock follows two time servers that agree, whatever the dates of their certificates

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/network`
- Decided by: Claude, approved by the manager session, delegated by the user

## Context

A board that lost its clock starts years back, where no certificate is valid yet: no name resolves, no time server is believed, and
the clock never mends. The design:
`claude_docs/reports/designs/2026-12-31-the-clock-of-a-machine-that-lost-it.md`. In force once its increment 1 is in `main`.

A constraint: every name goes to Quad9 over TLS, always (the user decided).

## Drivers

1. Resilient: the clock mends from any date, whatever certificate was renewed.
2. Secure (principle 16): who can move the clock.
3. Essential (principle 10): no program of ours.

## Options

| Option | Resilient | Secure | Essential |
| --- | --- | --- | --- |
| Status quo | no, from 1970, 2001, 2040 and 2099 (trial) | one operator that answers alone moves the clock (trial) | nothing |
| No dates, two operators, three names with their addresses | in 6 to 13 s (trial) | the network with the keys of two operators, old ones too, or of an authority | settings, and addresses to keep in line |
| The same, only when the clock is behind | not when it is ahead | the same, seldom | a script |
| The last time known, restored | no: behind by the time off | as the status quo | a flag; it may hide the mark of 0144 |

## Decision

- `nocerttimecheck 1`, `minsources 2`, `maxntsretry 10`, and `networking.hosts` for three of the four servers.
- It loses on when: chrony 4.9 never looks at the dates again while it runs (`nts_ke_session.c`, `deinit_tls`), whatever its manual says.
  Accepted: today one live key does as much.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | trial | no board lost its clock |
| Only when the clock is behind | 1, 3 | a new drift file has a wrong date (inferred) | such old keys leaked |
| The last time known | 1 | certificates of 90 days | they lasted years |
| One authority for each operator | 1 | they may change it | they never did |
| The four names in clear, or over TLS unchecked | the constraint | `claude_docs/code/modules/network.md` | the user let them out |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two operators' keys, with the network | a start of chronyd away from there mends it | `clock`: one alone moves nothing |
| An address that moved | two of three suffice; each release compares them | the test of its script |
| Two moved while the machine was off | the time by hand, once | none: a limit |
| One operator in reach | the greeting of a server says it | the tests of `modules/health` |

## Confirmation

- `modules/network/tests.nix`, and `clock`, a test of the slice.

## Critique

- "After the first correction the dates count again" was false, and a forged one lasts. Accepted: claim gone.

## Consequences

- With three out of reach the clock is not followed.

## Revisit when

- chrony counts each correction, or resolved can leave out the dates.
