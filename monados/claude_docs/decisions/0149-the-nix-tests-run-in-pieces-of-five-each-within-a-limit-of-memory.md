<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0149. The Nix tests run in pieces of five, each within a limit of memory

- Status: Accepted
- Date: 2026-12-26
- Area: `ci`, `scripts/test`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- Action 5 of `claude_docs/reports/incidents/2026-12-26-checks-hang-out-of-memory.md`: the two
  `nix-unit` of Test held 4.1 and 4.6 GB, with no limit, of a runner's 16.
- `nix-unit` keeps what its tests share, and one group read every machine of every slice test.
- Near its limit a process is red by chance: the collector tries twice, then gives up (boehm-gc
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
| C. A process for five tests of a group at most, the machines of the slice tests read by `flake:check` | 4.3 GB; a process holds five tests | each rule red on its breach | 95 s | 300 lines, half tests |

## Decision

- Chosen: C. `scripts/test/unit` cuts each group of `lib.tests` in pieces, four at once, each
  within 3 GB; with no list, each group runs whole. Tests of the VM and the layouts free each
  machine once read.
- `tests/evaluated.nix` refuses a test whose machine breaks a rule of `tests/nodes.nix`, in
  Checks, which evaluates it alone.
- Why it wins: driver 1. It loses on 4 to A.
- Details: `claude_docs/code/tests.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, A | 1 | 16.6 GB in Checks came the same way | tests stopped growing |
| B | 1 | `core` red once in 2 runs within 3 GB, 2.3 of them alive | the same |
| B, `core` and `roles` in five files | 4 | 900 lines more, and each file grows | a file held one machine |
| `nix-eval-jobs` here too | 2 | it compares no values | it had `expected` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A piece passes its limit | the red names it | 1.2 GB alive at most, 1.6 if the five heaviest of `core` met; ten green runs |
| Four fill the runner | four limits hold less than 16 GB | `scripts/test/test_unit.py` |

## Confirmation

- `scripts/test/test_unit.py`, `tests/nodes-test.nix`, `tests/evaluated-test.nix`.

## Critique

- One critic, normal level, thrice: 14 findings, all accepted. The strongest: two tests let any
  machine make true keys; `trueKeys` now names it.

## Revisit when

- A piece keeps 2 GB alive, two thirds of the limit: fewer tests for each, before the limit moves.
