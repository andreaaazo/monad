<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0176. A server may lose one hour of data, takes a day to rebuild, and has no service level before its first service

- Status: Accepted
- Date: 2026-12-30
- Area: `roles`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- No ADR says how much a server at home may lose, or how long it may be away. The user said once, for the disks:
  99.9% a month, an offsite copy with "one hour lost at most", alerts "not important now"
  (`claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`).
- 99.9% a month is 43 minutes. ADR 0035, decided by the user, leaves the data closed after a restart with a dead
  disk, for days when the owner is away. The two cannot both hold.
- The first server starts with no service and no data. Analysis:
  `claude_docs/reports/reliability/2026-12-30-prr-the-first-server-at-home.md`.

## Drivers

1. No data lost, the constraint of the user.
2. A target that a measure can refuse, or it is a hope (principle 4).
3. Essential (principle 10): nothing before its need.

## Options

| Option | 1. Data | 2. Measured | 3. Essential |
| --- | --- | --- | --- |
| Status quo: numbers in a spec alone | nothing says when a copy is due | no | nothing |
| **One hour of data, a day to rebuild, no service level yet** | a copy is due before the first data | the copy and its restore, by their tests | two numbers |
| 99.9% from the first day | the same | nothing measures it, and ADR 0035 breaks it | a measure with no service |

## Decision

- The most that may be lost (the recovery point): one hour, from the first data with no other copy. Until a copy off
  the server exists and gave one file back, a server holds only data that live elsewhere too.
- The longest rebuild (the recovery time): one day with the owner at home, from the ISO and that copy.
- No service level until the first service. 99.9% stays the word of the user, to be asked again then.
- It wins on 1 over the first, on 2 and 3 over the last. It loses a date for 99.9%: accepted, as nobody feels it yet.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1, 2 | no data ever lived there alone |
| 99.9% now | 2, 3 | a service ran, and the data opened with a dead disk |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Data go on it before the copy exists | the steps of the installation say it | none: a hope |
| A day is too short for a large copy over the network | asked again by the spec of the copy | none: inferred from the 22 minutes of `installer-repair` |

## Confirmation

- None yet: the spec of the offsite copy brings the test that gives a file back.

## Critique

- "ADR 0035 accepts services down for days, so the two conflict" (a critic of the report above): accepted, and the
  reason for no service level today.

## Consequences

- The next work on data is the offsite copy: `/pm-definisci the offsite copy of a server`.

## Revisit when

- The first service, or the first data with no other copy.
