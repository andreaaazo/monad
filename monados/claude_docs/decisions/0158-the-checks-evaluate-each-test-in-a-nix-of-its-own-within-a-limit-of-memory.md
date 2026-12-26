<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0158. The checks evaluate each test in a nix of its own, within a limit of memory

- Status: Accepted
- Supersedes: 0148
- Date: 2026-12-26
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- One process held 16.6 GB, so ADR 0148 took `nix-eval-jobs`
  (`claude_docs/reports/incidents/2026-12-26-checks-hang-out-of-memory.md`).
- It turns Nix's collector off, and fills any budget: 17 of 22 runs of Checks passed its 7800 MiB.
  It then kills its largest process; one that ends just then turns the run red, every test good
  (2.35.4, and its `main`): twice on the PC, never in CI.

## Drivers

1. No new test moves the peak, from principle 11.
2. No check lost, no red without a fault, from principle 11.
3. One command, no slower, from principle 14.
4. The least code, from principle 10.

## Options

The 35 tests, on 4 processors of the PC. `flake:check` whole: 84 s, 7.1 GB; with B, 78 and 4.9.

| Option | Driver 1 | Driver 2 | Driver 3 | Driver 4 |
| --- | --- | --- | --- | --- |
| Status quo | 7.9 GB | red by chance | 63 s | a program |
| A. A larger budget | 10 GB, still reached | rarer | 56 to 58 s | one number |
| B. A `nix` for each test | 4.3 GB | each fault named | 64 s | no program |
| C. A `nix` for two tests | 4.9 GB; for three: red | the first fault hides the other | 51 s | a rule that cuts |

## Decision

- Chosen: B. `scripts/flake/check` evaluates each name of `lib.evaluated` in a `nix` with a heap
  of 2500 MiB at most, and up to 600 beside, four at once: 12.4 GB at worst, of 16. `nix flake
  check` does the rest before, within 8 GB.
- It wins on 1 and 2, and loses 13 s. 35 tests need no cut (ADR 0149).
- Checks stops at 15 minutes.
- Details: `claude_docs/code/flake.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, A | 2 | 20 kills in 22 runs; one in two trials at 10 GB | such an end were no error |
| C | 2 | the first error ends it | starts of Nix filled Checks |
| `test-installer-shapes` too | 1 | red within 2500 MiB | it read less |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test passes its limit | the red names it | `update-shut-out`, the heaviest, needs 1400 to 1500 MiB, 60% |
| Tests grow, and four fill the runner | lower `AT_ONCE` first: three hold 9.3 GB | `test_check.py` allows 13 GB |
| A name is lost | the flake lists them | the tests below; the same 35 names |
| `nix flake check` grows | its limit | red with 2 GB (0148) |
| Nix starts slower on a runner | none | a hope |

## Confirmation

- `scripts/flake/test_check.py`, `tests/evaluated-test.nix`.

## Critique

- One critic, 10 findings accepted. The strongest: the heap is not the process.

## Revisit when

- A test passes two thirds of its limit: with `LARGEST_TEST=1660M` in `scripts/flake/check`,
  `task flake:check` names it.
- Checks passes 8 minutes at the median of 10 runs.
