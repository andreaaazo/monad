<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident CI red on main, the list of the tests, 2026-12-30

- Skill: /sre-indaga
- Commit: `18ec4142`, red; the fix is on `09682e7a`.
- Severity: SEV 2: `Gate` red on `main`; no system was hurt. Level: normal: the fix leaves the derivation of
  `server-wide` byte for byte as it was.

## Summary

- "List the hosts and the slices" fails on `main` since `dcb9eca3`, which added the test `server-wide`.
- While it is evaluated, that test reads a file it wrote with `builtins.toFile`; the list evaluates with `--read-only`,
  where Nix writes none.
- `flake:check` evaluates the same tests on a store it can write, so it was green.
- Cure: the file is in the repository, and `flake:check` evaluates each test `--read-only` too, for 1 second.

## Impact

Three pushes to `main` red, and pull request #335. In the three, VM (slices) and VM (hosts) were skipped, and `stable`
could not move. monadOS ran every test on `18ec4142`: green.

## Way back

None needed. The next push compares with the last run whose list did not fail (`claude_docs/topics/ci/slices.md`), so it
tests all that changed since.

## Timeline

UTC, from git and the jobs of the runs:

- 2026-12-26: `f5be12fc` makes the list evaluate `--read-only`; `c07096a6` makes `flake:check` evaluate each test on a
  store in memory, written.
- 2026-12-30 06:30:35: `dcb9eca3` adds `modules/boot/vm-test/wide.nix`.
- 07:06:12: the list fails on `a69ae0f9`, the first push that holds it (run 52696072997).
- 07:31:27: the alert comments on issue #480, open since 07:30:57 for another red.

## Root cause

1. `path '/nix/store/mzh51zw6…-facter.json' is not valid`, while it evaluates `server-wide` (verified, the logs).
2. `contracts/host/default.nix:9` reads `monad.host.facter` at evaluation, to refuse a report that tells a machine from
   another; `wide.nix:194` gave it `builtins.toFile "facter.json"` (verified, the trace).
3. Read-only, `toFile` computes the path and writes nothing (verified: `prim_toFile` of the pinned Nix, 2.35.6).
4. `server-wide` is the first test whose machine has the whole role, so the first to read `monad.host.facter`; what the
   installer's tests write with `toFile`, only a build reads.
5. Nobody saw it before the push: `flake:check` could write, and the store of a PC that evaluated the test once holds
   the file, so there `test:changed` passes too (reproduced).

- Trigger: `dcb9eca3`. Cause: the same tests evaluated in two ways, the stricter one only in CI.
- The skill: `/implementa`, a row in "Escapes". No line proposed: the check now refuses the class.

## Detection

The alert of CI, 25 minutes after the job failed, since it waits for the whole run. `flake:check` should have, before the
push.

## Fix

Drivers, by weight: 1, the class is refused before a push; 2, the list stays within a runner's 16 GB; 3, small.

| Option | 1 | 2: the list, 4 processors (trial) | 3 |
| --- | --- | --- | --- |
| A the report as a file | no, the next test falls again | 102 s, 13.0 GB | a file |
| B A, and `flake:check` with `--read-only` | yes (verified) | same | and a word |
| C the list on `flake:check`'s store | yes, nothing to refuse | over 118 s, 13.8 GB | a line |
| D revert `dcb9eca3` | no | same | loses the wait for many disks |

- Chosen: B: the 47 tests take 79 s with it, 78 without (trial). It loses on 3 to C.
- The runner-up, C: it removes the difference itself, and a test may use all of Nix. But it comes near the memory of the
  runner, on every push.
- Searched in the pinned Nix: `toFile` has no other way in read-only mode.

| Risk | Proof |
| --- | --- |
| A test that must read back what it wrote | it takes a file of the repository, as a host does |
| `nix flake check` and nix-unit still write | CI runs neither `--read-only` |

Actions, done with this report, at the word of `manager-sessioni-claude`, which the user delegated:

1. `modules/boot/vm-test/wide.json`, read by `wide.nix`.
2. `--read-only` in the loop of `scripts/flake/check`, with its test.

Replayed: on an empty store, read-only, all 48 names evaluate, so that list would have ended green. What its machines
would have said is monadOS's green, for `server-wide` on the same derivation.

## Regression test

- `flake:check`, on each pull request and on the PC: with the flag, red on `18ec4142` in CI's words; green with the fix.
- `test_no_test_reads_what_its_evaluation_would_write`, `scripts/flake/test_check.py`: red without the flag.

## Lessons

- Well: monadOS runs every test after a merge, so the red hid none.
- Badly: "it sees what CI sees" held for one job of CI, not for another.

## Independent critique

(to come)

## Sources

- The whole logs of the list on `a69ae0f9`, `eb1f4b5d` and pull request #335; the jobs of runs 52696072997, 52697113856,
  52697674075; run 52697674103 of monadOS; read on 2026-12-30.
- `scripts/test/changed`, `scripts/flake/check`, `contracts/host/default.nix` on `18ec4142`; Nix 2.35.6,
  `src/libexpr/primops.cc`.
- Tools: `gh`, `git`, the pinned Nix, `systemd-run`.
- Not verified: the seconds of `--read-only` on a runner.
