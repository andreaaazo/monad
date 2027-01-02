<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0249. Three jobs run the unit tests, and warn before their limit

- Status: Superseded by 0288
- Supersedes: 0175
- Date: 2027-01-01
- Area: `ci`, `scripts/test`
- Decided by: the session `manager-monados`, delegated by the user

## Context

- ADR 0175 split the unit tests in two, until a half passes 600 s. Test (programs), the builds and
  the tests in Python, took 803 to 878 s in five runs, and was cut at its 15 minutes in eight.
- In three logs `test-monad-folder`, 452 to 699 s, began 71 to 98 s late, and `monados/scripts`, the longest suite in Python,
  425 and 476 s, after 372 s at least.

## Drivers

1. No red by time alone.
2. No test is lost, from principle 11.
3. `task test:unit` stays one command, from principle 14.
4. The growth is seen before it cuts.
5. The least machines, from principle 10.

## Options

The longest job, by the parts of those logs, without 30 to 90 s of setup.

| Option | 1 | 2, 3 | 4 | 5 |
| --- | --- | --- | --- | --- |
| Status quo | 810 to 900 s | yes | no | nothing |
| Three jobs, in the order of today | 514, 609, 784 s | yes | no | one setup |
| **Three jobs, the longest build first, a warning past 600 s** | 452, 547, 699 s, that build | yes, checked | yes | one setup |
| A longer limit | as today | yes | no | one line |
| A job for each build | 452, 547, 699 s | yes | no | 30 setups |
| Red past 600 s | red by time | yes | yes | one setup |

## Decision

- Chosen: Test (builds), Test (Nix), with the tests of armorer and of the tools, and Test (Python), each by its
  `test:unit:<part>`. The limit stays 15 minutes.
- `test-monad-folder` starts first. `scripts/test/unit` ends with its three longest parts, when it is cut too; in GitHub
  Actions, past 600 s, a warning on the page of the run names them. `tests/limits.nix` holds what Nix declares, never the time of a run.
- The Go tests run in the `test-*` builds alone, as by 0175.
- Wins on 1 and 4, loses on 5.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1 | the parts shrank by a third |
| A longer limit | 4 | no part could move |
| A job for each build | 5 | their sum neared the limit |
| Red past 600 s | 1 | none read the warning |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test in no job | compared with the whole | `test_unit.py`, `tools/maps` |
| The longest build nears the limit | the warning | `test_unit.py`; on GitHub, a hope |
| What Test (Nix) runs before the script grows unseen | none: 290 to 454 s in all today | open, `claude_docs/topics/ci.md` |

## Confirmation

- `scripts/test/test_unit.py`, `../tools/maps/templates/workflows.tmpl`.

## Critique

- One critic, 6 findings, all accepted. The strongest: the longest build began fifth, and a cut job told no time. Fixed.

## Revisit when

- Most runs of a day warn: then `internal/look` of `monad-folder`, 374 to 598 s, is split.
