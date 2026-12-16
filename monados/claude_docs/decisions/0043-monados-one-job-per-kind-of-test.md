<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0043. monadOS has one job per kind of test, and runs after every merge

- Status: Accepted
- Date: 2026-12-14
- Area: `release`
- Decided by: user

## Context

A red run must say what is broken, and every commit that can be published must be tested
whole.

## Decision

- One job for each kind of test, all at once: "VM (slices)", "VM (hosts)", "ISO" and the
  benchmarks. "monadOS Gate" is green only when all of them are (the user decided).
- The tests in a virtual machine are of three kinds, `test:slice`, `test:host` and
  `test:iso`, each in a job of its own (the user decided).
- It runs after every merge, whatever changed, except a merge of results of the
  benchmarks only, and never by hand (the user decided).
- A run that started always ends; of the merges that come meanwhile only the last one
  waits (the user decided).
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A matrix for the long tests, or for the jobs of CI | they differ in more than the name: files, limits, time, the history or a token, so it would be full of conditions (the user decided) |

## Consequences

- The last merge can wait for a whole run before its own, about 45 minutes.
