<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0075. CI saves the cache of mise only from `main`

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

On 2026-12-16 the cache of Actions held 16 entries, 10.87 GB, over the 10 GB past which
GitHub evicts the least used. 9 came from `refs/pull/*`, about 650 MB each, and the four
jobs of a pull request raced to save the same key ("Unable to reserve cache").

## Decision

- The step that saves the cache in `.github/actions/setup` runs only on
  `refs/heads/main`. A pull request still restores the cache of `main`.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Keep it as it is | over the limit, with entries evicted |
| deadnix and statix from nixpkgs, without the Rust toolchain | it reopens ADR 0009, and the fork of statix must be found in nixpkgs first |
| A larger cache | it costs money for no reason |

## Consequences

- A pull request that changes a file of mise installs its tools cold, about 70 seconds
  instead of 20.

## Revisit when

- ADR 0009 is reopened.
