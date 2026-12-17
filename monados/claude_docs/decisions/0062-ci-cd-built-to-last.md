<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0062. The CI/CD is built to last: its structure changes once, and what runs inside it moves by itself

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: user

## Context

The user wants the CI/CD changed once and then kept for 15 years, scalable, and even
over-engineered. The platforms under it do not stay: GitHub retired its Ubuntu 20.04
runner image on 2025-04-15, ended Node 16 for actions on 2024-11-12, and removed Node 20
on 2026-09-23 for Node 24 (GitHub changelog and `actions/runner-images` issue 11101,
read on 2026-12-16). Principle 10, and the characteristics Minimal, Essential and
Bloat-free, refuse what has no present use.

## Decision

- Built to last means that every change is automatic, small and cheap, so the structure
  stays while what runs inside it moves (the user decided):
  - automatic: Renovate moves every version and every commit;
  - small: a new slice, host, benchmark or tool changes no CI file;
  - cheap: the logic lives in tasks and scripts, and the workflow YAML is a thin shell
    that another CI could replace.
- Over-engineer the structure, never the quantity: clear seams, automation, a check for
  every rule, the settings of GitHub as files, lists derived from the repo; never a
  tool, a job or a service without a present use.
- Durability weighs among the most when `/devops-analizza` weighs options, and does not
  override principle 10.
- The target architecture, the invariants the CI/CD keeps for years, gets an ADR of its
  own once the user approves it.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A pipeline nobody touches for 15 years | the platforms retire what it runs on, so it would stop, not last |
| Over-engineering by quantity: tools, jobs or services kept for a possible future | it breaks principle 10 and the characteristics Minimal, Essential and Bloat-free |
| The simplest option that works today | each change of scale or of platform would cost a rework |

## Consequences

- `/devops-analizza` measures durability and scale as a dimension of its own, and
  proposes a target architecture; `/devops-implementa` follows "Built to last".
- A structure that lasts needs more checks up front: each invariant costs a check to
  write once.
