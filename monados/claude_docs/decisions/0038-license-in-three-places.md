<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0038. The license of a file is in one of three places

- Status: Accepted
- Date: 2026-12-14
- Area: `ci`
- Decided by: user

## Context

REUSE wants a license for every file, and there were about 250 `.license` files.

## Decision

- An SPDX header inside every file that can hold a comment; `REUSE.toml` for the
  generated files and `assets/`; a `.license` file next to the rest, a few JSON files
  (the user decided).
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A `.license` file next to each script, image and generated file | there were 250 of them; a header inside or one line of `REUSE.toml` says the same (the user decided) |

## Consequences

- A new generated file goes in `REUSE.toml`.
