<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0020. `bbr` and a send buffer of 16 MiB

- Status: Accepted
- Date: 2026-12-12
- Area: `modules/network`
- Decided by: Claude, approved by user

## Context

Uploads on a lossy or far line were slow with the defaults.

## Decision

- `bbr`, and 16 MiB as the maximum of `tcp_wmem`; the rest keeps its default.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `fq` as the default qdisc | with `bbr`, the same speed as the default `fq_codel` in three runs each |
| `tcp_rmem` at 16 MiB | it lowers the maximum: the kernel already sets about 30 MiB in the VM |
| `rmem_max` and `wmem_max` at 16 MiB | they bound only the programs that set their own buffer, and none here does |
