<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0047. Every benchmark runs after every merge, and is part of the green

- Status: Superseded by 0072
- Date: 2026-12-14
- Area: `benchmarks`
- Decided by: user

## Context

A result depends on the kernel and on the packages as much as on the slice.

## Decision

- The benchmarks run in monadOS after every merge, all at once, and never by hand;
  monadOS calls monadOS Benchmarks once for each (the user decided).
- They are part of the green that `stable` needs (the user decided).
- CI proposes each result as soon as its measure ends, in a pull request that merges by
  itself (the user decided).
- Details: `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A benchmark after each merge, for the slices that changed | it misses what the updates of the dependencies change, and it needs a script that chooses (the user decided) |
| monadOS Benchmarks with a start of its own after a merge | of several merges each of the two workflows would test other commits, and only one that is green in both can be published |
| The jobs of monadOS Benchmarks inside `monados.yml` | a job cannot wait for one element of a matrix only, so every result would wait for the longest benchmark |

## Consequences

- A change that makes a result worse is seen after its merge.
- A benchmark that is red by chance keeps its commit back, security fixes included,
  until "Re-run failed jobs" or the next green commit.
