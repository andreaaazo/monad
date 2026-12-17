<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# NNNN. <The decision, in one sentence>

- Status: Accepted | Superseded by NNNN | Deprecated
- Supersedes: NNNN (only when it replaces an ADR)
- Date: YYYY-MM-DD
- Area: `<path or topic>`
- Decided by: user | Claude, approved by user | Claude (area `claude_docs` only)

## Context

What made a decision needed, in a few lines. The analysis behind it, when one was
kept: `claude_docs/reports/<kind>/YYYY-MM-DD-<subject>.md`.

## Drivers

1. <criterion>, from <principle N, or a design characteristic>: why it weighs here.
2. <the next one, which weighs less>.

A choice of the user is a constraint, not a driver: say it here, with its ADR.

## Options

| Option | <Driver 1> | <Driver 2> |
| --- | --- | --- |
| Status quo | the effect, its evidence, how sure | |
| <Option A> | | |
| <Option B> | | |

## Decision

- Chosen: <option>.
- Why it wins: the drivers it wins on, and by how much; the driver it loses on, and why
  that is accepted.
- Details: `claude_docs/<doc>.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | | | |
| <Option B> | | | |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| what can go wrong | what prevents it | the test or check that shows the mitigation works; without one, a hope |

## Confirmation

- The test, check or benchmark that fails when the code leaves this decision; or "none",
  and why.

## Critique

- The report that holds the whole critique, by its path under `claude_docs/reports/`;
  the strongest objection of the independent critic, its verdict and its evidence. Or
  `- PENDING`, and why no critic ran yet: `claude_docs/checks --open-points` lists it.

## Consequences

- What it costs, and what follows from it.

## Revisit when

- Only when a known event would change it: a release, a closed issue.
