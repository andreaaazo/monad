<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0062. Only the two keys that sbctl names mark a former monadOS

- Status: Accepted
- Date: 2026-12-22
- Area: `installer/program`
- Decided by: user

## Context

ADR 0046 stops the installer on an entry of KEK or db named "Database Key" or "Key Exchange
Key", "or owned by sbctl's custom GUID". Its own way back leaves Microsoft's KEK 2023, which
has that owner: a PC that followed it is taken for a former monadOS, and in Setup Mode the
installer always stops. The review `claude_docs/reports/reviews/2026-12-22-changes-8.md`
found it (finding 10). This ADR wins on that line alone.

## Drivers

1. Reversible, principle 17: a PC that left monadOS can take it again.
2. Secure, principle 16: no key of a former monadOS stays trusted unseen.

## Options

| Option | 1. Reversible | 2. Secure |
| --- | --- | --- |
| The names or the owner (ADR 0046) | stops after our own way back | sees a key sbctl named otherwise |
| The names alone | installs again | blind if sbctl changes the names |

## Decision

- Chosen: only the names stop the installer. A KEK 2023 of Microsoft, whoever owns it, only
  says that none is to be added.
- Why it wins: the key left there is Microsoft's, and signs nothing of monadOS.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The names or the owner | Reversible | `firmware.go`, `ofMonadOS`; `enroll.go:82` | the way back removed that key too |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| sbctl changes the names of its keys | sbctl is pinned; the names the installer looks for are those it makes | `test:iso` compares both names with what sbctl 0.18 enrolls |

## Confirmation

- A Go test fails when a KEK 2023 of sbctl's owner, alone, stops the plan.

## Critique

- `claude_docs/reports/reviews/2026-12-22-changes-8.md`, finding 10, is the objection to ADR
  0046 that this ADR answers.
- `claude_docs/reports/reviews/2026-12-22-changes-7.md`, finding 1: with those two keys
  gone, the steps still restore the factory keys, and an older dbx with them. The user
  decided: only when that monadOS no longer starts.

## Consequences

- A former monadOS whose two keys were removed by hand is no longer seen.

## Revisit when

- sbctl renames its keys.
