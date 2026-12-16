<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0007. vader is a placeholder host

- Status: Accepted
- Date: 2026-12-11
- Area: `hosts`
- Decided by: user

## Context

The whole `monad.host` namespace must be seen and evaluated before the real machine
exists.

## Decision

- `hosts/vader/` holds fictitious data: disks that match no real one, and a real report
  of a throwaway QEMU VM, filtered like any other (the user decided).
- The real choices and report replace them when the machine exists.
- Details: `claude_docs/code/hosts.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Filling vader with the data of the PC monados is developed on | that machine must not be touched |

## Revisit when

- The real machine exists.
