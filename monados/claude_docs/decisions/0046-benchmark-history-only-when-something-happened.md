<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0046. The history of a benchmark: JSON Lines, with an entry only when something happened

- Status: Accepted
- Date: 2026-12-14
- Area: `benchmarks`
- Decided by: user

## Context

The page of a benchmark shows what changed over time. An entry for every run would be
more than 50 each year, almost all the same.

## Decision

- `benchmarks/results/<name>.jsonl`, one line for each entry, only ever added at the
  end.
- An entry only when a setting changed, the list of the measures changed, or a `fixed`
  result moved by at least 10% (the user decided).
- Details: `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `github-action-benchmark` for the history | it keeps the numbers on a branch of its own by default, without the settings that gave them |
| An entry of the history for every run of a benchmark | more than 50 each year, almost all the same (the user decided) |
