<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0175. Two jobs run the unit tests, each one half

- Status: Superseded by 0249
- Date: 2026-12-30
- Area: `ci`, `scripts/test`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- Test took 502 to 862 s in eleven runs of 2026-12-30: past 900, a green tree is red.
- Its four processors are full: no order helps.
- The Go tests of three programs ran twice: in their build, in their folder.
- ADR 0114 rejected a job for each part unless one passed 330 s. `test-seal` did, until
  `9776efc7` cut it; Test still took 862 s after. So the reason is the sum. This wins on that
  row alone.

## Drivers

1. No red by time alone.
2. No test is lost, from principle 11.
3. `task test:unit` stays one command, no slower on the PC, from principle 14.
4. The least machines, from principle 10.

## Options

The longest job, median and most, in seconds: the first row measured, the others a model, the
parts of those runs on four processors, within 1 s of their real times.

| Option | Driver 1 | Driver 2 | Driver 3 | Driver 4 |
| --- | --- | --- | --- | --- |
| Status quo | 660, 862 | yes | yes | nothing |
| A. The Go tests once | 628, 818 | the same 1537 names | faster | less code |
| B. A, the other root tasks at once | 559, 722 | yes | as A | little |
| C. A, two jobs | 438, 527 | yes, checked | as A | 116 s of machine a run |
| D. A job for each part | not modelled | yes | as A | 70 setups of 28 to 95 s |
| E. A limit of 25 minutes | 660, 862 | yes | yes | one line |

## Decision

- Chosen: C. Test (Nix) runs `test:unit:nix`: the tests in Nix, those of armorer and of the tools.
  Test (programs) runs `test:unit:programs`: the builds and the tests in Python.
- `scripts/test/unit` takes the half as its argument; with none, as on the PC, both.
- The Go tests run in the `test-*` builds alone, shuffled. The limit stays at 15 minutes.
- Wins on 1, loses on 4.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, A, B | 1 | B still reaches 722 s | the parts shrank by a third |
| D | 4 | the logs | a half neared its limit |
| E | 1 | it hides the growth | no part could move |
| Go tests in folders alone | 2 | the product has Go 1.27.4, mise 1.27.5 | both pinned one Go |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test in neither half | halves compared with the whole | `test_unit.py`, `tools/maps` |
| A Go module, or a part, untested | each has its whole build | `tests/builds.nix` |
| A half nears its limit | none | open, `claude_docs/topics/ci.md` |

## Confirmation

- `scripts/test/test_unit.py`, `tests/builds.nix`, `../tools/maps/templates/workflows.tmpl`.

## Critique

- One critic, normal level: 5 findings, all accepted. The strongest: a build that tested part of
  a module passed. Fixed.

## Revisit when

- A half passes 600 s.
