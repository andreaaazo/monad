<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0179. A Nix test out of memory beside others runs again alone

- Status: Accepted
- Date: 2026-12-30
- Area: `ci`, `scripts/test`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- `nix-unit/8`, ten tests, seven on whole VMs of `core`, fell with `std::bad_alloc` twice in a day,
  and was green four times between, with 1.7 to 2.4 GiB alive of its 3.
- This one wins on "fewer tests for each" of ADR 0149: ten stay.
- What is alive changes, and `nix-unit` keeps what the tests of a file share.
- No test alone keeps over 0.92 GiB alive; the ten heaviest together, up to 2.57.

## Drivers

1. No red by chance, and a red that names its test: principle 11.
2. Test takes no longer, 5% at most: principle 14.
3. The least code: principle 10.

## Options

| Option | 1 | 2, allocated by Nix | 3 |
| --- | --- | --- | --- |
| Status quo | red by chance | 78.0 GiB | nothing |
| A. Fewer tests in each | rarer | more starts | a number |
| B. Each VM of `core` read once | the ten heaviest: red 1 time in 7 | 75.1 GiB | few lines |
| C. B, neighbours apart | as B, once heavy ones meet | 87.0 GiB | a loop |
| D. A process for each test | a test by itself | 89.8 GiB | less |
| E. B, and what fails runs again alone | as D | as B, till a piece fails | 40 lines |

## Decision

- Chosen: E. When a piece of `scripts/test/unit` fails, each test with no ✅ runs again once, in its own
  process, within 2 GB and 300 s for all; the log says which, and why.
- After any failure: memory that ends outside a test, or a kill, prints no `std::bad_alloc`.
- 2 GB, not 3: a test that grows is red before it fills a piece.
- It wins on 1 and 2, and loses on 3. Details: `claude_docs/code/tests.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo, A, B | 1 | each run kept the same alive |
| C, D | 2, by 12% and 15% | no test shared its machines |
| A higher limit | 1: four of 3 GB fill a runner | a runner had more |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A true red turns green | a wrong value is wrong again; no name or no time left is red | `NixTestsAgain` |
| A stop leaves a test running | one group of processes | the same |
| Pieces fail often, unseen | the log says each | a hope |
| A test over 2 GB passes with its piece | red once that fails | none: the largest is at half |

## Confirmation

- `NixTestsAgain` of `scripts/test/test_unit.py`; true pieces made to fall (trial).
- CI, a run before and one after: Test (Nix) 365 and 347 s, Test (programs) 447 and 421.

## Critique

- One critic, normal level: 6 findings, accepted. Strongest: only `std::bad_alloc` started
  the second run, and memory can end without it.

## Revisit when

- A test is red alone, within its 2 GB.
