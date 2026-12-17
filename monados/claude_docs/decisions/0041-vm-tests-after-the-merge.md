<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0041. Tests with a virtual machine run after the merge, in monadOS

- Status: Accepted
- Date: 2026-12-14
- Area: `release`
- Decided by: user

## Context

A test in a virtual machine takes many minutes, and a pull request must not wait for it.

## Decision

- Three speeds (the user decided): CI on every pull request and after every merge,
  monadOS after every merge, monadOS Release on Sunday evening and by hand.
- One rule says where a test goes: without a virtual machine in CI, with one in monadOS
  (the user decided), as nixpkgs does.
- On `main` each commit has a CI of its own, which nothing stops (the user decided).
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A test in a virtual machine on the pull request, or in `task verify` | every pull request would wait for it; nixpkgs runs none there either, and `stable` moves only after them (the user decided) |

## Consequences

- A fault that only a virtual machine shows can enter `main`. It is seen after the
  merge, and `stable` does not move.
