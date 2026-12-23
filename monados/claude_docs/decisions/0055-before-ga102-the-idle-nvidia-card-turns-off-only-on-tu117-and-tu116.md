<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0055. Before GA102 the idle NVIDIA card turns off only on TU117 and TU116

- Status: Accepted
- Date: 2026-12-22
- Area: `modules/graphics`
- Decided by: user

## Context

- ADR 0004 turns the card off "from `0x1E02` to below `0x2200`". This ADR wins on that
  line only: the range starts at `0x1F80`.
- What changed: a fault of the driver, unknown to ADR 0004. On TU102, TU104 and TU106 each
  wake from RTD3 (the driver cutting the power of an idle card) allocates a channel as if a
  lock were held that this path does not take, and may fail (`kgraphics_tu102.c:467`,
  `alloc_free.c:260-264` of `NVIDIA/open-gpu-kernel-modules` at 620.85.02, the pinned one;
  also 621.73.07). Issue 1677 and pull request 1501, both open, report it.
- TU116 and TU117 (GTX 16, MX450, MX550, T series) never run that code
  (`g_kernel_graphics_nvoc.c:415`). In `pci.ids` the three chips end at `0x1F76`, and TU117
  starts at `0x1F81`.

## Drivers

1. Resilient: a wake must not fail. In issue 1677 one did, the next three worked; no report
   shows a card lost.
2. Optimized: an idle card uses no power.
3. The native mechanism first (principle 8).

Constraint: every such notebook is covered (ADR 0004).

## Options

| Option | Resilient | Optimized | Native |
| --- | --- | --- | --- |
| Status quo: wait for the driver | yes | no card | yes |
| From `0x1F80` | the fault is not reached (verified) | TU117, TU116 | yes |
| From `0x1E02`, as ADR 0004 | a wake may fail | all | yes |
| All, with the open pull request as a patch | an unmerged kernel patch | all | no |

## Decision

- Chosen: from `0x1F80` to below `0x2200`; the rest of ADR 0004 stands.
- Why it wins: on driver 1 over ADR 0004, on driver 2 over waiting. It loses on driver 2
  to ADR 0004: RTX 20 and Quadro RTX cards stay on, which the user accepted.
- Details: `claude_docs/code/modules/graphics.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | `dynamic-power.c:780-796` | GTX 16 cards failed too |
| From `0x1E02` | driver 1 | issue 1677 | the driver were fixed |
| The patch | driver 3 | pull request 1501, no answer from NVIDIA | NVIDIA merged it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| "Not supported" on 620.70 and 620.73 (issue 640) | the card stays on, as today | none, a hope |
| Issue 1372: on a T1200, RTD3 off, suspend fails after an undock | none; the user kept the range | the journal of the first such notebook |
| Issue 1329: a suspend hangs while a browser plays, on any chip | none | none, a hope |
| A GTX 16 that does not wake | the panel is on the other card; the previous generation | none, a hope |

## Confirmation

- `testLeavesTheNvidiaCardToItsDriver` of the graphics slice, with `0x1F7F` and `0x2200`.

## Critique

- `claude_docs/reports/designs/2026-12-22-the-nvidia-card-off-before-ga102.md`. Strongest
  objection: issue 1372, on a chip of the range, was not named; accepted, the user kept the
  range. The code:
  `claude_docs/reports/reviews/2026-12-22-implementation-the-nvidia-card-off-before-ga102.md`.

## Consequences

- One more bound, until the note of `../README.md` removes it.

## Revisit when

- A pinned driver no longer assumes that lock: the range starts at `0x1E02`.
