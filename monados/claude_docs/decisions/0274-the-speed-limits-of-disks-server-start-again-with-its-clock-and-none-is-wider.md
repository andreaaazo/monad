<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0274. The speed limits of `disks-server` start again with its clock, and none is wider

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`, `benchmarks`
- Decided by: Claude, for the manager session to approve, for the user

## Context

`disks-server` measures otherwise: the clock of the processor, the whole wait of a read, an HDD with
blocks of 4096 bytes. Each limit of speed comes from runs by a slow clock, which hid part of what a
layer costs. ADRs 0113, 0119, 0121, 0153 and 0160 stand; this says which runs their rules read.

## Drivers

1. No loss hidden.
2. No red by chance: it stops `stable`.
3. `stable` moves: it holds security fixes.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: the runs of 2026 judge | yes | 7 of 32 limits have a run within 10% | until a red |
| A. None judges before three runs of its generation by this clock | space alone, for some runs | 0 of 22 (0153) | waits |
| B. As A, with the limits of 2026 a fifth wider meanwhile | less | not known | until a red |
| C. As A, and no limit wider than in 2026 | as A, then as tight or tighter | as A | waits |

## Decision

- Chosen: C. `runs.csv` starts again with no run, so `OWN_LIMITS` is empty and only the space of the
  programs can be red.
- `LIMITS` keeps its values, from `runs-2026.csv`: they judge nobody, and are the widest of the new.
- The new runs fill: `runs.csv`, with the origin of each line; `LIMITS`, by 0113 and 0119,
  under its value of 2026 only by a decision; `OWN_LIMITS`; the smallest gain of the CPU to write the
  fast data, now 1.1, the least that is clear (1.15 at worst in 82). Then `runs-2026.csv` goes.
- It loses on 3: until three runs of a generation are in, `choose` takes no commit, security fixes
  included. So they come from monadOS Compare, up to 24 of one commit: on the branch, before the merge,
  nothing waits.
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | the 82 runs kept | the clock moved no share |
| A | 1 | a noisy run widens a limit (0113) | none were noisy |
| B | 1 | wider by design | the runs took weeks |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A slowdown merged meanwhile sets the limits | the ceiling of 2026, common and of a generation | `test_limits.py` |
| A run of 2026 passes for a new one | another ruler (0256): `../CONTRIBUTING.md` | none: a hope |

## Confirmation

- `test_limits.py`: each limit from its runs, none wider; a first new run turns red each line of 2026.

## Critique

- The way out was shut: limits waited for a judged run, and none could be. Accepted: the first come
  from Compare. The ceiling left out `OWN_LIMITS`. Accepted: a test.

## Consequences

- Until then each run is neutral; the issue that asks for limits may open at once.

## Revisit when

- The runs by this clock are in `runs.csv`.
