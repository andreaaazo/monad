<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0125. The two halves of the tests in Nix hold about as many tests, and the longest build starts first

- Status: Accepted
- Date: 2026-12-25
- Area: `scripts/test`, `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- This ADR wins on one line of ADR 0114, which stands: "its groups of tests taken in turn".
- In turn, a new group moves each one after it to the other half: `nodes` (#360) took them
  from 192 and 144 tests to 265 and 72: 190 and 84 s on a busy PC.
- `test-seal`, the longest build, ended last in the ten runs of ADR 0114.

## Drivers

1. Test under 330 s in CI (ADR 0114).
2. Nothing by hand that ages (principle 10).
3. The same halves in each run of the same tests, none lost.

## Options

The median of Test is simulated, not measured: the parts of the ten attempts of run
51813097163, four at once in the order of the script.

| Option | 1: median of Test | 2: by hand | 3 |
| --- | --- | --- | --- |
| Status quo | 342 s | nothing | yes |
| A. Only `test-seal` first | 341 s | its place | yes |
| B. A, and halves by number of tests | 309 s; 303 to 327 with 40 to 65% of the time in one half | its place | yes |
| C. B, by measured seconds | not simulated | a time for each group | yes |
| D. A part for each group | not simulated: 28 evaluations | nothing | yes |

## Decision

- Chosen: B. From the largest group to the smallest, each goes to the half with fewer
  tests; with as many, the name decides.
- By number, since a time written by hand ages. Today: 169 and 169.
- It loses on 1 if a group of few tests is slow: the ten runs show it.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | 265 and 72 | no group were added |
| A | 1 | simulation | the halves were even |
| C | 2 | 28 groups | the number told nothing of the time |
| D | 1, and memory | 1.3 GB for a half alone (trial) | an evaluation were free |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A group is lost, or runs twice | each goes to one half | `test_the_two_halves_hold_each_group_of_nix_tests_once` |
| The groups do not list | all run in one part, slower; a broken group is red and hides those after it | `test_nix_tests_that_do_not_list_run_whole` |
| Another build becomes the longest | the log gives the seconds of each | a hope |

## Confirmation

- `test_unit.py`, the order of the builds too; ten runs of Test in its pull request.

## Critique

- Strongest objection, minor: the number may not tell the time, which 309 s took for
  granted. Accepted: the range is above, the ten runs decide.
- Mutation trial: a second half of one group could go unrun, and green. A test holds it.

## Revisit when

- The median of Test stays over 330 s: armorer and the maps then run with the parts.
