<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0148. The checks evaluate each test in processes that start again past a limit of memory

- Status: Superseded by 0155
- Date: 2026-12-26
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

`nix flake check` kept every test in one process: 16.6 GB, on a runner of 16, and more with each
test. Checks hung twice:
`claude_docs/reports/incidents/2026-12-26-checks-hang-out-of-memory.md`.

## Drivers

1. No new test moves the peak, from principle 11.
2. No check is lost, from principle 11.
3. One command, no slower on the PC, from principle 14.
4. The least code, from principle 10.

## Options

On the PC: 4 processors, 24 tests.

| Option | Driver 1 | Driver 2 | Driver 3 | Driver 4 |
| --- | --- | --- | --- | --- |
| Status quo | 16.6 GB, grows | yes | 104 to 116 s | nothing |
| A. Let go of each test | 14.5 GB | yes | 109 s | one file |
| B. Groups of names, as `scripts/test/changed` | by number, not size | yes | not measured | about 100 lines |
| C. `nix-eval-jobs` | 7.1 GB, the same with 48 tests | each fault is red | 89 to 109 s | a program |

## Decision

- Chosen: C. The tests and the benchmarks are in `legacyPackages`, of which `nix flake check` reads
  only the names; `tests/evaluated.nix` says what `nix-eval-jobs` evaluates.
- Why it wins: it alone limits bytes. It loses on 4.
- `nix flake check` ends with `out of memory` past 8 GB, and three processes of 2600 MiB hold 7.8:
  under 10 GB, on a runner of 16.
- Checks stops at 15 minutes, no longer 30.
- Details: `claude_docs/code/flake.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the incident | the runner held more |
| A | 1 | one name for all the tests keeps them | nix evaluated each output apart |
| B | 1 | 13 GB possible | `nix-eval-jobs` fell behind nix |
| `test-installer-shapes` too | 3 | 120 s: it passes its share, and starts again | it took under 2.6 GB |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `nix-eval-jobs` exits 0 when a test does not evaluate | the script reads each answer | `scripts/flake/test_check.py` |
| It skips what is not a derivation | `tests/evaluated.nix` refuses it | `tests/evaluated-test.nix` |
| A name moved is a name lost | nix looks in `packages`, then in `legacyPackages` | each keeps its derivation but `installer-workstation`, which holds `flake-modules/` |
| What stays in `nix flake check`, 5.0 GB, grows | its limit | with 2 GB, red in 16 s |
| A slow checkout passes the 15 minutes | run it again | one of 189 took 504 s |
| The runner is slower than the PC | none | a hope, until its first runs |

## Confirmation

- The two tests above, and the limits.

## Critique

- "A slow checkout turns a healthy run red at 15 minutes." Accepted as a risk.

## Consequences

- More tests take more time: 165 s with 48.

## Revisit when

- Checks passes 8 minutes at the median of 10 runs, or a test alone passes 7.8 GB.
