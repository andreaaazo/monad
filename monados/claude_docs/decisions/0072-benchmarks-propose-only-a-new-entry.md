<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0072. Every benchmark runs after every merge and is part of the green, and proposes a pull request only when its history gets an entry (supersedes 0047)

- Status: Accepted
- Supersedes: 0047
- Date: 2026-12-16
- Area: `benchmarks`
- Decided by: Claude, approved by user

## Context

ADR 0047 had CI propose every result. From 14 December, when the history took its form,
to 16 December there were 10 pull requests of `monad-bench`, and only one added an entry
to a history; the other 9 changed only the table at the top of a page, with numbers that
depend on the runner and that ADR 0046 does not count. Each pull request runs CI twice,
leaves a commit on `main`, and leaves the pull requests of Renovate behind `main`.

## Decision

- The benchmarks run in monadOS after every merge, all at once, and never by hand;
  monadOS calls monadOS Benchmarks once for each (the user decided, ADR 0047).
- They are part of the green that `stable` needs (the user decided, ADR 0047).
- The job that measures says whether `benchmarks/results/<name>.jsonl` got a line, and
  only then the job that proposes opens its pull request, with the page and the history,
  which merges by itself. ADR 0046 opens an entry only when something happened; a commit
  now follows the same rule.
- The table of every run stays in the summary of its run.
- Details: `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A pull request for every result, as before | nine in ten are noise |
| A data branch `benchmarks`, written by the bot without pull requests | a new mechanism: signed commits through the API outside the rules of `main`, retries between five jobs, and the pages out of `docs/benchmarks/` (ADR 0045) |
| One pull request for each run, at the end | it barely halves the noise, and ADR 0047 rejected a job that waits for the whole matrix |
| Artifacts only, no git | the history would be lost after 90 days |
| A benchmark after each merge, for the slices that changed | it misses what the updates of the dependencies change, and it needs a script that chooses (the user decided, ADR 0047) |
| The jobs of monadOS Benchmarks inside `monados.yml` | a job cannot wait for one element of a matrix only (ADR 0047) |

## Consequences

- The page on `main` shows the run that added the last entry, which can be weeks old;
  its date and commit stay visible in the entry.
- A change that makes a result worse is still seen after its merge, and a benchmark red
  by chance still keeps its commit back.

## Revisit when

- Within four weeks entries come at almost every run, for example because a `fixed`
  measure hovers around 10%: then the data branch is worth it.
