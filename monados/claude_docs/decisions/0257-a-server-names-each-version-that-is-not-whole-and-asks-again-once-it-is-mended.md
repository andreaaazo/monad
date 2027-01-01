<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0257. A server names each version that is not whole, and asks again once it is mended

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/nix`, `modules/health`
- Decided by: the manager session, on the user's delegation

## Context

- ADR 0208 refuses to delete while a version is not whole, and "names `--repair`"; once it has run, "No switch waits".
  This one wins on both lines.
- `--repair` exits 0 and mends nothing when Nix no longer knows the path (trial). A switch forgets a failed unit, which
  then was skipped: the greeting said nothing, and no cleanup ran until the next start.

## Drivers

1. Resilient (design characteristics): each step ends the fault it is for.
2. Transparent: who enters reads that nothing is deleted, as long as it is so.
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no, for a version unknown to Nix (trial) | no, after a switch (source) | yes |
| A message with its commands for each state | partly: three states, each order its own (critic) | no | two messages |
| **The names, and one order of steps in `README.md`** | yes (trial, in a scratch store) | yes | a refusal asks again |

## Decision

- The unit names each version lost, or says that the database does not open, and sends to `README.md`, "A Version That
  Is Not Whole".
- A refusal takes its mark in `/run` away: the next switch, or a restart of the unit, asks again. That switch waits for
  it.
- The greeting says under each failed unit what it is for.
- Why it wins: 1 and 2; it loses a link to open, for steps that change with no new version on the server.
- Details: `claude_docs/code/modules/nix/leftovers.md`.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Asked again while Nix answers, it deletes what was just built and has no root | as each week, by the same collection | `test:host` |
| An older version lost holds the cleanup back for long | the greeting, the nearly full disk in it | `test-health-greeting` |

## Confirmation

- `testThrowsAwayTheLeftoversOfACutBeforeNixAnswers`, `testFindsInTheReadmeWhatMendsAVersionThatIsNotWhole`, `test:host`.

## Critique

- On the first draft, one message for each state: `--repair` alone fails for a path that the server built, once its recipe
  is collected. Accepted, reproduced: the version is sent first, then repaired.

## Consequences

- A switch on a server with a fault takes longer, by the check alone.
