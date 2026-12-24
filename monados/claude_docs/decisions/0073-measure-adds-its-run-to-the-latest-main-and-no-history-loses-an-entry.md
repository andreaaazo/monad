<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0073. Measure adds its run to the latest main, and no history loses an entry

- Status: Accepted
- Date: 2026-12-24
- Area: `ci`, `benchmarks`
- Decided by: Claude, approved by user

## Context

The history of a benchmark is only ever added to (the user decided). Propose laid the whole
file of the measured commit over the latest `main`, so twelve pull requests replaced an
entry: `claude_docs/reports/incidents/2026-12-24-benchmark-histories-lose-entries.md`. The
session that coordinates the others approved it, delegated by the user. It wins on one line
of ADR 0050, which leaves such a script untested.

## Drivers

1. Data kept, the rule of the user.
2. Fail loud, principles 4 and 11.
3. Minimal, principle 10.

## Options

| Option | Data kept | Fail loud | Minimal |
| --- | --- | --- | --- |
| Status quo | 19 of 82 wrong | no | nothing |
| A. Measure adds the run to the latest `main` after measuring; a check; a branch for each commit | 0 lost in 43 runs replayed; one missed while a result waits | yes | a task, a checkout, a check |
| B. Measure reads `main` before it measures; the check | as A, and open for 30 minutes | check only | a checkout, a check |
| C. Propose adds the run | 0 lost | no: `continue-on-error` hides it | as A |

## Decision

- Chosen: A. `history:add` compares the run with the last entry of the latest `main`;
  `history:check` in Commits refuses a change that loses, changes or moves an entry;
  `tools/maps` holds Measure, Propose and Commits whole.
- Why it wins: only it loses no entry and shows its fault; Minimal, lost to B, weighs
  less.
- A script that can refuse a merge has a unit test: CI sees only its green.
- The eleven lost entries come back.
- Details: `claude_docs/topics/release.md`, `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Data kept | the twelve | no merge during a run |
| B | Data kept | an entry merged meanwhile turns it red | runs took a minute |
| C | Fail loud | its job may fail in silence | Propose were in the gate |
| One branch for each benchmark | Data kept | the next result replaced one (run) | results never waited |
| A check that new entries come last | Data kept | it refuses the eleven put back | none had to come back |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `main` moves between Measure and Propose | the check is red | run in a scratch clone |
| A result waits, and the next run opens none | the first run after it merges opens it | `test_a_run_like_an_older_entry_opens_one` |
| The new steps turn Measure red and hold `stable` | "Re-run failed jobs" | a hope |
| An entry put between two others passes | the bot only adds at the end | `test_history.py` |

## Confirmation

- `test_history.py`, `scripts/history/test_check.py`, Commits, `tools/maps`.

## Critique

- While a result waits, A misses an entry for longer than B's window (important): accepted
  as the risk above, which B has too.

## Consequences

- A result that cannot merge awaits the owner.

## Revisit when

- Entries come at every run.
