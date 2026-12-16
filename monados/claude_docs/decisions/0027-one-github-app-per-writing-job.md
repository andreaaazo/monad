<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0027. One GitHub App for each job that writes, its key in an environment

- Status: Accepted
- Date: 2026-12-13
- Area: `ci`
- Decided by: user

## Context

Some jobs open pull requests or publish releases. Each needs a token that can do that
and nothing else, and that a workflow changed on another branch cannot read.

## Decision

- `monad-bench` opens the pull requests of the results, `monad-deps` is Renovate,
  `monad-release` publishes (the user decided).
- Each private key is a secret of an environment named after its app, which only `main`
  may use (the user decided).
- `monad-bench` and `monad-deps` are "Exempt" in the ruleset `main-branch-review` (the
  user decided).
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The `GITHUB_TOKEN` of the workflow for the pull requests of the results | CI would wait for an approval |
| `monad-deps` for the results too | it is for the dependencies only, and its key can also change the workflows |
| The keys as secrets of the repository | a workflow changed on another branch could read them |
