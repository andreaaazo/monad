<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0151. A server in the cloud goes back by a switch of its guard, and never by a restart

- Status: Accepted
- Date: 2026-12-27
- Area: `modules/boot`, `roles`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0078 wants a version nobody confirms undone alone, in the cloud never by a restart, which waits
  for the passphrase (0084). The guard of 0096 knew only the restart.
- The design: `claude_docs/reports/designs/2026-12-25-the-start-of-the-server-and-the-cloud.md`.

## Drivers

1. The server answers again with nobody there (ADR 0078, a choice of the user).
2. The code of the version before alone brings it back (0096).
3. Essential (principle 10).

## Options

| Option | 1. Answers again | 2. Code of before | 3. Essential |
| --- | --- | --- | --- |
| Status quo: a restart | waits for the passphrase | yes | nothing |
| A timer of the new version switches back | when that version works | no | one unit |
| The guard switches back | while systemd and D-Bus live | yes | a word for the kernel, 200 lines |

## Decision

- Chosen: the guard switches back, by `monad.boot.server.wayBack = "switch"`, set by the cloud role.
- First it kills the process that holds NixOS's lock, then runs `switch-to-configuration test` of the
  last version the disks took for good, inside the system, by that version's own `nsenter`.
- `NIXOS_NO_CHECK=1`: no check made for a new version refuses the way back.
- A switch that does not reach its end is tried again after as many minutes, never by a restart.
- The version brought back counts as the one that started: the other has to pass both trials again.
- In a trial the minutes count once a disk of LUKS is open. With no system by their end, it restarts:
  nothing runs that a switch could mend.
- It wins on drivers 1 and 2, and loses on 3.
- Details: `claude_docs/code/modules/boot/way-back.md`, which narrows that version to the last that also ran, and
  that the guard did not leave.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, also as a last resort | driver 1 | `update-cloud`: it waits at the prompt | the disk opened alone |
| A timer of the new version | driver 2 | without it, or stuck, it never goes back | that version were trusted |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A switch that hangs holds the lock | killed first | `update-cloud`; `go test` |
| What it started goes on, and runs its version | the guard goes back again | `go test` |
| systemd or D-Bus is dead | the owner restarts it from the panel | none |
| The kernel stays that of the version left | the next start is of the one before | `update-cloud` |

## Confirmation

- `update-cloud`, whose start id never changes; `go test`; `test-seal`; the unit tests of the role.

## Critique

- A way back cut after its activation counted as done, with `sshd` still down. Right: only a switch that
  reached its end counts now.

## Consequences

- A trial that nobody unlocks lasts until a restart.

## Revisit when

- The disk of a cloud server opens alone.
