<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0060. Claude reads from wide to narrow, and every ADR stays in one register

- Status: Superseded by 0086
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

The user asked whether the docs should be grouped by folder, each with its own register
of decisions, so that Claude finds at once what a request needs, and whether Claude can
know how monados is made without reading the code each time. On 2026-12-16 the 58 ADRs
were spread over 30 areas: 17 areas had one ADR, 4 had four or more, and 12 ADRs were in
areas that own no single folder (`monados`, `modules`, `ci`, `release`, `claude_docs`).

## Decision

- Claude reads as a funnel, from wide to narrow, and stops when it knows enough:
  `monados/CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md`, the doc of
  the path, the ADRs of its area and of the areas above it, then the code.
- `overview.md` says how the parts connect, end to end, each step with its doc.
- A doc in line with its code is trusted: the code is read for the lines that change,
  for what the docs do not say, and to verify a claim.
- The ADRs stay in one folder, with one register, apart from the docs of `code/` and
  `topics/`.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A folder per area, with its doc, its ADRs and a register of its own | 30 registers, 17 of one line; 12 ADRs with no folder; the next number spread over all of them, or "ADR 0011" ambiguous; no single register to read as the history (ADR 0001); an ADR never moves, while code is renamed and split |
| The list of its ADRs at the top of each doc | it repeats the area column of the register, which one `grep` reads |
| Reading the code first, the docs after | each session reads again what an earlier one already learned |

## Consequences

- The decisions of a path cost one `grep` of the register, as a register of their own
  would cost one read.
- `overview.md` changes with every change to how the parts connect.
