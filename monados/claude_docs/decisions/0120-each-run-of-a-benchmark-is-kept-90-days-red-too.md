<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0120. Each run of a benchmark is kept 90 days, a red one too

- Status: Accepted
- Date: 2026-12-25
- Area: `benchmarks`, `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

The limits of a benchmark come from its runs (ADR 0113, 0119), but CI kept no samples: a green
run left its medians in its summary, a red one in its log. From action 3 of
`claude_docs/reports/incidents/2026-12-25-disks-server-cpu-on-a-xeon.md`.

## Drivers

1. Every run, red too: limits set on green runs miss the worst (principle 18).
2. Read by a program, as it is.
3. Small (principle 10).

Constraints: no permission or key more, no new cost, no change to `run.json`, whose format is
that of the histories.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | medians only | cut out of a log | none |
| An artifact of the run | 90 days, the most of a public repository (`about-artifact-log-retention.md` of `github/docs`) | `gh run download` | one step |
| `run.json` in the log | 90 days | cut out of a log | one line |
| An entry for each run | for ever | yes | up to 22 pull requests a day for each benchmark |
| A branch of data | for ever | yes | a key that writes, on a red too |

## Decision

- Chosen: Measure ends with the run in the artifact `<name>-run-<attempt>`, unless cancelled.
- It wins on 2 over the log, on 3 over the entries. It loses on 1, accepted: ten runs come
  in a day or two.
- Of two artifacts with one name, one is refused or hidden (`actions/toolkit` #2540): so the
  attempt.
- A red run is `run.json.red`, which `history:add` refuses, or a lost effect becomes the
  next baseline.
- One that stops before its last measure leaves none, and says so.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the report, "Root cause" | no limit came from runs |
| The log | 2, by one `grep` | a time before each line | artifacts cost money |
| Entries | 3 | 22 runs on 2026-12-25 | runs were few |
| A branch | a constraint | `claude_docs/topics/ci.md`, "Which job holds which key" | 90 days were too short |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It costs money | the six take 10 KB: 20 MB in 90 days at 22 runs a day, of the 500 of the Free plan (`actions-included-quotas.md`) | measured |
| It says something private | the fields of an entry, public; machines of slices, never a host | read |
| A red run enters the history | its name | test; renamed, none |
| GitHub keeps artifacts less | a warning | a hope |

## Confirmation

- `scripts/test_bench.py`, `scripts/history/test_add.py`, and
  `../tools/maps/templates/workflows.tmpl`: red on each breach (trial).

## Critique

- With one name, `history:add` took a red run in silence. Accepted: `.red`.

## Consequences

- An outage of artifacts turns the job red, also with no entry yet.

## Revisit when

- A limit needs older runs, or almost every run opens an entry for four weeks: weigh again a
  branch of data.
