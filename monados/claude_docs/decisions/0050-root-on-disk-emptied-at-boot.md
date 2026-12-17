<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0050. `/` on the disk, emptied at every boot, with one old root

- Status: Accepted
- Date: 2026-12-14
- Area: `modules/disks`
- Decided by: user

## Context

`/` was in RAM: a file of 3 GB in the home filled its 2 GB, then nobody could write
anything, and after a power cut a draft was lost.

## Decision

- `/` is in `@root`, swapped for an empty subvolume by `reset-root` in the initrd at
  every boot (the user decided).
- One old root stays as `@previous` until the next boot (the user decided).
- `/tmp` is in `@root` too, so the RAM stays free (the user decided).
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `/` or `/tmp` in RAM | a large file fills it, and the RAM stays free for the programs (the user decided) |
| Only the home on the disk, with `/` in RAM | two ways to do one thing |
| An empty snapshot to go back to | the same as a new subvolume, with one more thing to keep |
| Emptying `/` at the shutdown | a power cut skips it |
| `systemd.volatile` or an overlay for `/` | what is written stays in RAM; for a USB stick or a kiosk |
| ZFS or bcachefs for `/` | their modules are not in the kernel |
| A partition with a random key for `/` | a fixed size, and nothing can be recovered |
| The old roots for 30 days, as in the example of impermanence | caches and downloads pile up, and they are what must go |
