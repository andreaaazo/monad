<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0049. A swap file twice as large as the RAM, found through `HibernateLocation`

- Status: Accepted
- Date: 2026-12-14
- Area: `modules/disks`
- Decided by: user

## Context

The swap file holds both the pages of a full RAM and the copy of the RAM at a
hibernation.

## Decision

- The swap file is twice as large as the RAM (the user decided).
- No `resume=`: systemd writes `HibernateLocation` at the hibernation, and the initrd
  reads it.
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A swap file as large as the RAM | the machine does not hibernate when the RAM is full, and zswap makes it worse |
| `resume=`, with `noresume` where there is no disk | systemd finds a btrfs swap file through `HibernateLocation` |
