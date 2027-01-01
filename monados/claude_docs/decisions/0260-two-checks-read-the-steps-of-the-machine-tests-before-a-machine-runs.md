<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0260. Two checks read the steps of the machine tests before a machine runs

- Status: Accepted
- Date: 2027-01-01
- Area: `ci`, `scripts/steps`
- Decided by: the session `manager-monados`, delegated by the user

## Context

- In the night of 2027-01-01 nine merges broke a test. Three were two files that no longer agreed: a sentence of monadOS that a step waits for (#537, #538), a module that the driver of the ISO
  was not given (#551), which no pull request builds.
- #587 left a unit test of the modules, which reads a list beside the test alone: without `./steps.py` in
  `server-nodes.nix` twelve drivers break, and it was green (trial).

## Drivers

1. A break is said before the merge, from principle 11.
2. No false alarm, or nobody reads it.
3. The time of a pull request, from principle 14.
4. No list kept by hand, from principle 9.

## Options

| Option | 1, of the nine | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo, with the test of #587 | 1, since it | none | 0 | yes |
| **A. What a work took away since the merge base** | 2 | 1 in 822 commits | 2 s | yes |
| A list of the words of others | 2 | 8 in 64 commits | 5 s | no |
| **B. `ty` on each driver, with no machine** | 1, and twelve that it misses | 0 in 64 commits | 6 s | yes |
| Each machine test whose text changed | 2, others | none | 7 to 14 min | yes |
| One run on the sum of the works | 9 | none | 38 to 60 min | yes |

## Decision

- A, `steps:words`, in `verify` and Commits; B, `steps:check`, first in `check`. B takes the place of the test of
  #587: each of its lists is of a driver that B reads.
- They win on 1 for the three. The other six had a check that nobody waited for, or need a machine.
- Details: `claude_docs/code/tests/vm.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| A list of words | 2, 4 | the base were not at hand |
| Each machine test whose text changed | 3; it sees no change of the other side | a machine took a minute |
| One run on the sum | 3 | works came by the dozen: the manager may do it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A driver that B does not find | each test with a `testScript` is in its list | `test_drivers.py` |
| A wait wrong from its first day, or with no four words in a row | none | the machine alone |
| The Python inside a Nix file | the build of the driver, by `ty` too | `VM (slices)`; the ISO after the merge |

## Confirmation

- `scripts/steps/test_*.py`, `../tools/maps/templates/workflows.tmpl`.

## Critique

- One critic, normal level: 7 findings, all accepted. The strongest: B took a driver that is given nothing for one that is
  given all. Fixed.

## Revisit when

- A false alarm comes twice in a month.
