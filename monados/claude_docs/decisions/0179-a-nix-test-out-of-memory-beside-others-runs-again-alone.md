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

- `nix-unit/8`, ten tests, seven on whole VMs of `core`, fell with `std::bad_alloc`, and was green
  four times after, with 1.7 to 2.4 GiB alive of its 3.
- That is "Revisit when" of ADR 0149, "fewer tests for each". This one wins on that line: ten stay.
- What is alive changes from run to run, and `nix-unit` keeps what the tests of a file share.
- No test alone keeps more than 0.92 GiB alive; the ten heaviest together, up to 2.57.

## Drivers

1. No red by chance, and a red that names its test: principle 11.
2. Test takes no longer, 5% at most: principle 14.
3. The least code: principle 10.

## Options

The bytes that Nix allocates in all pieces do not depend on the load of the machine.

| Option | 1 | 2, allocated | 3 |
| --- | --- | --- | --- |
| Status quo | red by chance | 78.0 GiB | nothing |
| A. Fewer tests in each | rarer | more starts (ADR 0149) | a number |
| B. Each VM of `core` read once, then let go | 1.4 to 1.8 GiB alive; the ten heaviest together, red 1 time in 7 | 75.1 GiB | few lines |
| C. B, neighbours in different pieces | the same, once heavy ones meet | 87.0 GiB: each piece makes again what a file shares | a loop |
| D. A process for each test | only what alone passes the limit | half as much processor again | less |
| E. B, and a test that falls beside others runs again alone | as D | as B, and seconds when one falls | 30 lines |

## Decision

- Chosen: E. After `std::bad_alloc` in a piece, each of its tests with no ✅ runs again in a process
  of its own, in the same place of the four, within the same 3 GB; the log names it.
- So a red for memory is one test that alone passes the limit, by name.
- Any other red runs nothing again.
- It wins on 1 and 2, and loses on 3.
- Details: `claude_docs/code/tests.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, A, B | 1 | above | what is alive were the same at each run |
| C | 2 | 12% more than today | no test shared its machines |
| D | 2 | 641 s of processor, not 425 | Nix started for nothing |
| A higher limit | 1 | four of 3 GB fill a runner | a runner had more |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A true red turns green | each test must pass, alone; a piece of one, or with no names, stays red | `scripts/test/test_unit.py` |
| Pieces fall often, unseen | the log says each | a hope: nobody counts them |
| One test grows near 3 GB, red by chance | the red has its name | none: the largest is at a third |

## Confirmation

- `OutOfMemory` of `scripts/test/test_unit.py`; with the true `nix-unit`, a piece made to fall (trial).

## Critique

- PENDING

## Revisit when

- A test alone keeps 2 GB alive.
