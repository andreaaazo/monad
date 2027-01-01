<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0264. A red run enters the history marked, and nothing is compared with it

- Status: Accepted
- Date: 2027-01-01
- Area: `benchmarks`, `ci`
- Decided by: Claude, approved by the manager session, for the user

## Context

A run out of a limit entered no history, so that a lost effect would not become the next baseline
(ADR 0120, on which this wins for that line). So the page lied by silence: on 1 January `server` was red
seven times in a row, with 380 MiB in use at rest, and its page still said 344.

## Drivers

1. Never a baseline: what is lost is never what the next run is measured by (ADR 0120).
2. True: the page says when a benchmark goes out of a limit, which one, and when it is back.
3. Undone by a revert, with the histories still read (principle 17).

## Options

| Option | Never a baseline | True | Undone |
| --- | --- | --- | --- |
| Status quo | yes | no | yes |
| A. A mark among the `versions` of the run, as the ruler (ADR 0256) | yes: it travels with the line | yes, in one order | yes: the old code reads it, and compares with a red until an entry opens |
| B. A file of its own for the reds | not by hand | no: two files have no order in a day, and a cure leaves no trace | no: the file and its tests conflict |
| C. A field `red` in the entry | yes | yes | no: the old code refuses it, and every Measure is red |

## Decision

- Chosen: A. A benchmark that passes a limit writes it in its run.
- A run opens an entry when it goes out of the limits, passes another one or comes back, and when it differs
  from the last. Each stands against the last entry within the limits.
- The tables stay those of the last run within them.
- Propose runs after a red Measure too; the gate stays red, and `stable` still waits.
- Details: `claude_docs/code/benchmarks.md`, `claude_docs/topics/release.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | the page of `server` on 2027-01-01 | no red lasted |
| B | 2 and 3 | built first, and broken by its critic | reds never ended |
| C | 3 | `Run(**fields)` raises on a field it does not know | the schema changed anyway |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| GitHub drops the outputs of a red Measure, and nothing is proposed | the runner sends them whatever the result (`JobExtension.cs`, v2.339.1) | only CI |
| One that flickers opens many entries | it is a fault to cure | none |

## Confirmation

- `test_history.py`: a red, a cure and a new red each open one entry, and none is compared with a red.
  `tools/maps` holds Measure and Propose whole.

## Critique

- Strongest objection: with a file of its own a cure left the page red, and the next loss was silent.
  Accepted: the design changed to A.

## Consequences

- A red that differs by its speed alone opens no entry. Each benchmark gets a new ruler by this change.
