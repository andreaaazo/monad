<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0091. The way back of a server ships before its first real one

- Status: Accepted
- Date: 2026-12-25
- Area: `roles`, `modules/nix`, `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0078, "Decision": the way back of a version its owner does not confirm "ships after the first
  real server at home, and before the first in the cloud". This ADR wins on that line; the rest of
  0078 stands.
- What changed: the plan of both roles builds the installer and the way back at once, and the
  audits before the first real server read both.
- The analysis: `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`, "Conflicts" 1.

## Drivers

1. Resilient, a design characteristic: the owner can always repair the server.
2. The first real server soon: the homelab waits for it (the user, 2026-12-24).
3. Essential (principle 10): one audit reads the server as it will run.

## Options

| Option | Resilient | The first server | Essential |
| --- | --- | --- | --- |
| Status quo: after it | each update wants a screen and a keyboard at hand (H9) | one pull request sooner (the plan) | the audit is read again once it ships (inferred) |
| Before it, beside the installer | from the first update | held only if it ends after the installer (inferred) | one audit |
| Before the installer | the same | held by all of it (inferred) | one audit |

## Decision

- Chosen: before the first real server at home, built beside the installer. The first in the cloud
  still waits for it, as 0078 says.
- Why it wins: on drivers 1 and 3 over the status quo, on driver 2 over the last. It may lose one
  turn of `main` on driver 2, accepted.
- Details: `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | H9: "until S8, an update is made with a screen and a keyboard at hand" | the second trial had no design that holds, and the server could not wait |
| Before the installer | driver 2 | the two touch different folders: `modules/boot` and `modules/nix`, `installer` | they touched the same files |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The way back is late and holds the first server | the design of the start tries its riskiest part first, before any code | that trial: not run yet |
| The first real server is the first to use it | the faults of S8 in CI | none yet: they ship with it |

## Confirmation

- None: an order of works. The gate before the first real server, in the plan, names it.

## Critique

- The critic of the plan read the conflict and its recommendation, and found it rightly put. The
  strongest objection, by the author: the second trial has no design yet, so it can hold a server
  that needs only the installer. Accepted as a risk: if the trial fails, the choice goes back to
  the manager session.

## Consequences

- The written steps of the first server hold no update by hand (H9).

## Revisit when

- The trial of the design of the start fails.
