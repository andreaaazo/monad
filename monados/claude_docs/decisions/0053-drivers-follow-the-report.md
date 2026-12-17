<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0053. The drivers follow the cards of the report, NVIDIA's own driver from Turing on

- Status: Accepted
- Date: 2026-12-14
- Area: `modules/graphics`
- Decided by: user

## Context

The host chooses no driver, every hardware must work (the user decided), and the local
models need CUDA.

## Decision

- AMD and Intel with Mesa; NVIDIA from Turing on with its own driver and the open kernel
  modules; an older NVIDIA with `nouveau`.
- No driver of a graphics card in the initrd.
- Dynamic Boost on laptops with NVIDIA (the user decided).
- Details: `claude_docs/code/modules/graphics.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The free driver for a recent NVIDIA card | no CUDA |
| Refusing a machine with an old NVIDIA card | `nouveau` makes it work (the user decided: every hardware) |
| A driver in the initrd for each card | it can double the initrd, and the prompt for the passphrase does not need it |
