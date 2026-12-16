<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0045. One benchmark per slice, each apart from the others

- Status: Accepted
- Date: 2026-12-14
- Area: `benchmarks`
- Decided by: user

## Context

A benchmark measures what the settings of a slice gain. Its numbers move, and each one
has its own result to propose.

## Decision

- A measure has a reason: a value of ours changes it, or it is one of the basic measures
  of that hardware (the user decided).
- A slice has one benchmark at most, with the name of the slice; each has its test,
  script, task, page, history, job and pull request (the user decided).
- `docs/benchmarks/` holds only the pages; the code and the histories are in
  `benchmarks/` (the user decided).
- The test is two files, `machines.nix` and `measures.py` (the user decided).
- No benchmark needs a real computer, so power and graphics have none (the user
  decided).
- Details: `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The histories of the benchmarks in `docs/benchmarks/` | that folder shows only what there is to read (the user decided) |
| One page for all the benchmarks | each one has its own pull request, and they would conflict on the same file |
