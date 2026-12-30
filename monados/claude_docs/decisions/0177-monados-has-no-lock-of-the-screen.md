<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0177. monadOS has no lock of the screen

- Status: Accepted
- Date: 2026-12-30
- Area: `modules/home`
- Decided by: user, as the session `manager-sessioni-claude` reports it

## Context

- 0173 decided a lock of the screen, and what it does when it dies. The user does not need one: asking for it was the
  mistake.
- This ADR wins on that part alone. The other half of 0173 stays in force: the login of the first console is the desktop,
  and ends with it.

## Options

| Option | Minimal | Protected |
| --- | --- | --- |
| **No lock** | nothing to keep | a machine left on is open |
| A lock | two programs, a unit and its tests | it closes when the person leaves |

## Decision

- No lock: Minimal wins, by the choice of the user.
- What stays open: a machine left on with its desktop, and one that wakes from a sleep in memory, as a laptop whose lid
  was closed. Who sits there has the open programs and the files of the person; `sudo` still asks the password.
- What closes it: `SUPER+M`, which ends the desktop with its programs and asks for a login, or turning it off.

## Confirmation

- None: there is no code to hold.

## Critique

- PENDING: no critic ran, the choice is the user's.

## Revisit when

- Only when the user asks for it.
