<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0249. Three jobs run the unit tests, and warn before their limit

- Status: Accepted
- Supersedes: 0175
- Date: 2027-01-01
- Area: `ci`, `scripts/test`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- ADR 0175 split the unit tests in two, to be looked at again when a half passes 600 s. Test (programs), the builds and
  the tests in Python, took 803 to 878 s in its last five whole runs, and was cut at its 15 minutes in nine others: no
  pull request could be green.
- In three of those logs the builds ended after 524 to 797 s, and `monados/scripts`, the longest suite in Python, took
  425 and 476 s and began after 333 s at least.

## Drivers

1. No red by time alone.
2. No test is lost, from principle 11.
3. `task test:unit` stays one command, from principle 14.
4. The growth is seen before it cuts.
5. The least machines, from principle 10.

## Options

The longest job from the three logs, without 30 to 90 s of setup.

| Option | 1 | 2, 3 | 4 | 5 |
| --- | --- | --- | --- | --- |
| Status quo | 810 to 900 s | yes | no | nothing |
| **Three jobs, and a warning past 600 s** | about 450 to 700 s, the longest build | yes, checked | yes | one setup |
| A longer limit | as today | yes | no | one line |
| A job for each build | the same longest build | yes | no | 30 setups |
| Red past 600 s | red by time | yes | yes | one setup |

## Decision

- Chosen: Test (builds), Test (Nix), with the tests of armorer and of the tools, and Test (Python), each by its
  `test:unit:<part>`. The limit stays 15 minutes.
- `scripts/test/unit` ends with its three longest parts; in GitHub Actions, past 600 s, a warning on the page of the run names
  them. `tests/limits.nix` holds limits that Nix declares, never a time that only the run knows.
- The Go tests run in the `test-*` builds alone, shuffled, as by 0175.
- Wins on 1 and 4, loses on 5.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1 | the parts shrank by a third |
| A longer limit | 4, and a stall costs more | no part could move |
| A job for each build | 5 | the sum of the builds, not one, neared the limit |
| Red past 600 s | 1 | nobody read the warning |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test in no job | the three are compared with the whole | `test_unit.py`, `tools/maps` |
| The longest build nears the limit by itself | the warning | `test_unit.py`; on GitHub, a hope |

## Confirmation

- `scripts/test/test_unit.py`, `../tools/maps/templates/workflows.tmpl`.

## Critique

- PENDING

## Revisit when

- A run warns.
