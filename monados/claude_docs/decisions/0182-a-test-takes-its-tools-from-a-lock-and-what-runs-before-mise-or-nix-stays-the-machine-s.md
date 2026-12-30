<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0182. A test takes its tools from a lock, and what runs before mise or Nix stays the machine's

- Status: Accepted
- Date: 2026-12-30
- Area: `ci`, `scripts`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

A Python test was red on one PC and green on another, for curl 8.24.0; reuse, which is pinned, was red on Debian 12 for a
library. Invariant 4 of ADR 0023 does not say what holds for what the machine gives. The analysis:
`claude_docs/reports/devops/2026-12-30-the-tools-that-are-not-pinned.md`.

## Drivers

1. Reproducible, principles 5 and 6: one commit, one outcome on any PC and in CI.
2. Essential, principle 10: no useless pin, no new road.
3. Loud, principle 11: what is missing is named.

Constraint, the user's: no devShell (`claude_docs/code/flake.md`).

## Options

| Option | 1. Reproducible | 2. Essential | 3. Loud |
| --- | --- | --- | --- |
| Status quo | red on one PC of two (seen); eight tests red on Debian 12 (trial) | nothing new | the tool is not named |
| A. The tests from `flake.lock`, the rest left with a trial | one set everywhere (prototype) | 16 lines, a fetch that exists | what is outside the list is not found (prototype) |
| B. The same from mise | its registry has no curl, git, Bash (read) | a second source of packages | as A |
| C. Every script from `flake.lock` | as A | 100 ms a tool each run; none before Nix | as A |
| D. The tests as builds of Nix | as A | 9 of 11 folders name mise or Nix, which a build lacks | as A |

## Decision

- Chosen: A.
  - What a Python test of `test:unit` starts comes from `flake.lock` or a lock of mise. Its PATH holds nothing else but the
    machine's mise and Nix, which the scripts meet. That of `install-mise` runs with the machine's curl too.
  - A linter comes from the lock that gives it whole: deadnix, statix and reuse from `flake.lock`.
  - Before mise and Nix, the machine's: Bash and mise with a checked minimum; Git, Nix and curl by a trial.
  - uname, env, sha256sum, mktemp, sort, diff, tar, timeout: left; no version tried changed a result.
- It wins on 1 over the status quo, on 2 over the others. It loses to the status quo on 2: accepted.

## Rejected

- Status quo, cured test by test: 1. It would win with one tool only.
- B: 2. It would win if its registry had them.
- C: 2. It would win if a script's result changed with the tool.
- D: 2. It would win for a suite that names neither.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A path of failure breaks with the runner's tools | only the test of `install-mise` keeps the machine's curl; accepted | none: a hope |
| A tool leaves the cache of nixpkgs | seen when the lock changes | that pull request is red |

## Confirmation

- `scripts/test/test_unit.py`, from the first increment: a test does not find a program outside the list.

## Critique

- One critic, 8 findings, 7 accepted. The strongest: the tests of `install-mise` and `pinned.bash` would no longer see the
  machine's curl and Nix; both stay.

## Revisit when

- The user works from monadOS: mise was not tried on NixOS.
