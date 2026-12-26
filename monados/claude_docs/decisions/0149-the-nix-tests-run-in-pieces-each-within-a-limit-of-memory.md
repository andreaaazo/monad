<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0149. The Nix tests run in pieces, each within a limit of memory

- Status: Accepted
- Date: 2026-12-26
- Area: `ci`, `scripts/test`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- Action 5 of `claude_docs/reports/incidents/2026-12-26-checks-hang-out-of-memory.md`: the two
  `nix-unit` of Test held 4.1 and 4.6 GB, with no limit, of a runner's 16.
- `nix-unit` keeps what its tests share; one group read every slice test's machines.
- Near its limit a process is red by chance: the collector gives up after two tries (boehm-gc
  8.2.12, `alloc.c:1732`). `GC_PRINT_STATS=1` says what is alive.
- It wins on "nix-unit is two of them" of ADR 0114.

## Drivers

1. No new test moves the peak, from principle 11.
2. No check is lost, from principle 11.
3. `task test:unit` stays one command, no slower on the PC, from principle 14.
4. The least code, from principle 10.

## Options

The Nix tests alone, on 4 processors of the PC, at `c07096a6`.

| Option | Driver 1 | Driver 2 | Driver 3 | Driver 4 |
| --- | --- | --- | --- | --- |
| Status quo | 6.2 GB, grows | yes | 155 s | nothing |
| A. A limit on the two | red once they pass it | yes | as today | one line |
| B. A process for each group | `core` 3.4 GB, grows | yes | 107 s | 15 lines |
| C. A process for ten tests, the slice tests' machines read by `flake:check` | 5.6 GB; a process holds ten tests | each rule red on its breach | 105 s | 300 lines, half tests |

## Decision

- Chosen: C. `scripts/test/unit` cuts the names of `lib.tests` in pieces of ten, four at once, each
  within 3 GB; with no list, each group runs whole. Tests of the VM and the layouts free each
  machine once read.
- Each process starts Nix again, 1.5 s on a runner: 95 pieces of five made Test slower. So ten, and
  the long builds start first, the pieces last.
- In Checks, `tests/evaluated.nix` refuses a test whose machine breaks a rule of `tests/nodes.nix`.
- Wins on driver 1, loses on 4.
- Details: `claude_docs/code/tests.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, A | 1 | 16.6 GB in Checks came the same way | tests stopped growing |
| B | 1 | `core` red once in 2 runs within 3 GB, 2.3 of them alive | the same |
| B, `core` and `roles` in five files | 4 | 900 lines more | a file held one machine |
| `nix-eval-jobs` here too | 2 | it compares no values | it had `expected` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A piece passes its limit | the red names it | 1.6 GB alive in the five heaviest pieces, and in ten heavy tests together; ten green runs |
| Four fill the runner | four limits are under 16 GB | `scripts/test/test_unit.py` |

## Confirmation

- `scripts/test/test_unit.py`, `tests/nodes-test.nix`, `tests/evaluated-test.nix`.

## Critique

- One critic, normal level: 20 findings, 19 accepted. The strongest: two tests let any machine
  make true keys.

## Revisit when

- A piece keeps 2 GB alive, two thirds of the limit: fewer tests for each.
