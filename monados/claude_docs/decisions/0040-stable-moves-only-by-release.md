<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0040. `stable` moves only through monadOS Release

- Status: Accepted
- Date: 2026-12-14
- Area: `release`
- Decided by: user

## Context

`stable` must hold the very commit that was tested and put in the ISO.

## Decision

- `stable` is a pointer to the last release, and nobody works on it. Only monadOS
  Release creates or moves it, as the GitHub App `monad-release`; not the owner either
  (the user decided).
- Two rulesets guard it, `stable-branch-release` and `stable-branch`.
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Renovate on `stable` | it would skip the slow tests |
| A pull request from `main` to `stable` | the merge is a squash, so `stable` would hold another commit than the one tested and in the ISO, and the two branches would part |
| `stable` as the default branch | the rules of `main` follow the default branch, and so do the schedules of Renovate and monadOS Release |
| A `develop` branch, or channels such as `rc` and `edge` | one more step without one more test; for a team, or for many users |
| The merge queue of GitHub | only for organizations |
