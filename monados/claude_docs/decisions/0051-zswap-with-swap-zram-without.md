<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0051. zswap with a swap file, zram without

- Status: Accepted
- Date: 2026-12-14
- Area: `modules/memory`
- Decided by: Claude, approved by user

## Context

When the RAM fills up, the pages go to the swap file as they are, and on a machine
without one a program is killed.

## Decision

- With a swap file, zswap compresses in the RAM first; without one, zram, with
  `memoryPercent = 100`.
- The swap file stays, because zram cannot hibernate.
- Details: `claude_docs/code/modules/memory.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Swap in zram only, without the swap file | zram is in the RAM, which is lost when the machine turns off: no hibernation |
| zram in front of the swap file | the oldest pages stay in zram and those in use go to the disk; zswap does the opposite |
