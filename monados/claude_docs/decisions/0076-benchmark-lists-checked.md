<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0076. Every list of the benchmarks is checked against `scripts/bench/`

- Status: Accepted
- Date: 2026-12-16
- Area: `benchmarks`
- Decided by: Claude, approved by user

## Context

A benchmark is named in seven places: `flake-modules/benchmarks.nix`, its folder in the
slice, its script, its task and the task `bench`, the matrix of
`.github/workflows/monados.yml`, its history, and its row in the table of failures of
`CONTRIBUTING.md`. Nothing checked them, and a benchmark left out of the matrix would
never be measured, without a sound.

## Decision

- `scripts/bench/` is the list the others are checked against.
- `benchmarks/tests.nix`, a unit test, checks what Nix reads: the packages
  `benchmark-<name>` of the flake, the slices with a `benchmark/` folder, the scripts and
  the histories are the same names, and every page has its benchmark.
- `tools/maps` checks what is YAML and Markdown, which it already reads: the tasks
  `bench:<name>`, the task `bench`, the matrix and the table of failures. Its
  `docs:check` fails, and so `task check`.
- Details: `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Keep it as it is, with the places listed in the doc | a miss is silent |
| The matrix from the flake, through a first job (`nix eval`, then `fromJSON`) | a job and an evaluation at every run for a list that changes rarely, and the other copies stay |
| All of it in `tools/maps`, reading the Nix file with a regular expression | string munging, a workaround by principle 8 |

## Consequences

- A new benchmark still changes `.github/workflows/monados.yml`, against the "small" of
  ADR 0062; the check makes a miss loud instead.
- A new benchmark has no page until CI measures it, so a page is checked only to have its
  benchmark.

## Revisit when

- Benchmarks come and go often: then derive the matrix from the flake.
