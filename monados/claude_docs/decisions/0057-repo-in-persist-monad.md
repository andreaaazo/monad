<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0057. The repo is in `/persist/monad`, on a subvolume of its own

- Status: Accepted
- Date: 2026-12-14
- Area: `modules/nix`
- Decided by: user

## Context

A machine needs a copy of the repo whose scripts can run, outside the home.

## Decision

- The repo is in `/persist/monad`, on `@monad` (the user decided): the home stays clean,
  and `@persist` is `noexec`.
- It belongs to the person, with mode `0700`.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The repo in `/etc/nixos` | `/etc` is read-only |
| The repo in the home | the user wants the home clean |
