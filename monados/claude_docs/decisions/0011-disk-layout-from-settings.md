<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0011. One disk layout, built from the settings, with values chosen by benchmark

- Status: Accepted
- Date: 2026-12-11
- Area: `modules/disks`
- Decided by: user

## Context

The user had five earlier layouts. Every value must be measured, and stay the user's.

## Decision

- One layout is built from the settings of the host (the user decided). Every value of
  it is the user's, chosen by benchmark, and never changes without the user.
- Without AES both disks use Adiantum, whose modules the initrd loads on demand.
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The five earlier layouts of the user as a base plus deltas | replaced by one layout built from the settings, with measured values (the user decided) |
| The Adiantum modules in `boot.initrd.kernelModules`, by module name | the generic `nhpoly1305` registers first, so the kernel never loads the SSE2 or AVX2 one, and they never enter the initrd |
| Models compressed on NVMe or HDD | tried by benchmark: slower, more CPU |
| `compress-force` | tried by benchmark: it recompresses games and models, ignoring the property of the subvolume, +40% CPU on incompressible files |
| `--perf-high_priority` | tried by benchmark: p50 latency from 27 to 42 µs |
| Single metadata | tried by benchmark: it loses the spare copy of the metadata |
| `zstd:3` on HDD and `zstd:-3` without AES | tried by benchmark: the same space or worse than `zstd:1`, more CPU or more space |
