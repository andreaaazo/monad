<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident CI red on main, the list of the tests, 2026-12-30

- Skill: /sre-indaga
- Commit: `18ec4142`, red; the fix is on `09682e7a`.
- Severity: SEV 2: `Gate` red on `main`; no system was hurt. Level: normal: the derivation of
  `server-wide` stays the same.

## Summary

- "List the hosts and the slices" fails on `main` since `dcb9eca3`, which added the test `server-wide`.
- While evaluated, it reads a file it wrote with `builtins.toFile`; the list is `--read-only`, where Nix writes none.
  `flake:check` could write, so it was green.
- Cure: the file is in the repository, and `flake:check` is `--read-only` for each test, for 1 second.

## Impact

Three pushes to `main` red, and pull request #335: VM (slices) and VM (hosts) skipped, `stable` held. monadOS ran every
test on `18ec4142`: green.

## Way back

None needed. The next push tests all that changed since the last run whose list did not fail
(`claude_docs/topics/ci/slices.md`).

## Timeline

UTC, from git and the jobs of the runs:

- 2026-12-26: `f5be12fc` makes the list `--read-only`; `c07096a6` gives `flake:check` a store in memory, written.
- 2026-12-30 06:30:35: `dcb9eca3` adds `modules/boot/vm-test/wide.nix`.
- 07:06:12: the list fails on `a69ae0f9`, the first push that holds it (run 52696072997).
- 07:31:27: the alert comments on issue #480, open since 07:30:57 for another red.

## Root cause

1. `path '/nix/store/mzh51zw6…-facter.json' is not valid`, while it evaluates `server-wide` (verified, the logs).
2. `contracts/host/default.nix:9` reads `monad.host.facter` at evaluation, to refuse one that names a machine; `wide.nix:194` gave it `builtins.toFile "facter.json"` (verified, the trace).
3. Read-only, `toFile` computes the path and writes nothing (verified: `prim_toFile` of the pinned Nix, 2.35.6).
4. `server-wide` is the first test to give `monad.host.facter` a file of `toFile`: those of the hosts give a committed
   one, and what the installer's write so, only a build reads.
5. Before the push nothing saw it: `flake:check` could write, and a PC that evaluated the test once holds the file, so
   `test:changed` passes there too (reproduced).

- Trigger: `dcb9eca3`. Cause: the same tests evaluated in two ways, the stricter only in CI.
- The skill: `/implementa`, a row in "Escapes"; no line proposed, the check refuses the class.

## Detection

The alert of CI, 25 minutes after the job failed. `flake:check` should have, before the push.

## Fix

Drivers, by weight: 1, the class is refused before a push; 2, the list stays within a runner's 16 GB; 3, small.

| Option | 1 | 2: the list, 4 processors (trial) | 3 |
| --- | --- | --- | --- |
| A the report as a file | no, the next test falls again | 102 s, 13.0 GB | a file |
| B A, and `flake:check` with `--read-only` | yes (verified) | same | and a word |
| C the list on `flake:check`'s store | yes, nothing to refuse | over 118 s, 13.8 GB | a line |
| D revert `dcb9eca3` | no | same | loses the wait for many disks |

- Chosen: B: 48 tests, 6 at a time, take 79 s with it, 78 without (trial; the check runs 4). It loses on 3 to C.
- The runner-up, C, removes the difference itself, and a test may use all of Nix. But on every push it nears the
  runner's memory. Its one trial was cut at 118 s.
- Searched in the pinned Nix: `toFile` has no other way in read-only mode.

| Risk | Proof |
| --- | --- |
| A test that must read back what it wrote | it takes a file of the repository, as a host does |
| `nix flake check` and nix-unit still write | CI runs neither `--read-only` |
| The list reads `path:`, the check `git+file:`: a test that needs the commit passes here alone | none does |

Actions, done with this report (`manager-sessioni-claude` decided, delegated by the user):

1. `modules/boot/vm-test/wide.json`, read by `wide.nix`.
2. `--read-only` in the loop of `scripts/flake/check`, with its test.

Replayed: on an empty store, read-only, all 49 names evaluate: that list would have ended green.

## Regression test

- `flake:check`: with the flag, red on `18ec4142` in CI's words; green with the fix.
- `test_no_test_reads_what_its_evaluation_would_write`, `scripts/flake/test_check.py`: red without the flag.

## Lessons

- Well: monadOS ran every test: the red hid none.
- Badly: "it sees what CI sees" held for one job of CI only.

## Independent critique

Normal: one critic, 7 findings: 0 blocking for the cure, 1 blocking by the letter, 6 minor, all accepted; no code changed.

| Finding | Gravity | Verdict |
| --- | --- | --- |
| This report was past its 800 words | blocking | accepted: cut |
| `flake:check` reads `git+file:`, the list `path:`; unsaid | minor | accepted: a risk |
| "16 s more" came from a trial cut at its limit | minor | accepted: `slices.md` says slower |
| The names are 49 and 48, not 48 and 47 | minor | accepted: counted again |
| The trial ran 6 at a time, the check 4 | minor | accepted: said |
| The hosts' tests read `monad.host.facter` too | minor | accepted: cause 4 |
| A cut in `slices.md` changed a fact | minor | accepted: put back |

- The root: it found the cause, not a symptom, and no way left for the same red.
- Its shell closed before its own runs: the red and the green with the flag, the equal derivation and the red unit test
  are the author's alone.

## Sources

- The whole logs of the list on `a69ae0f9`, `eb1f4b5d` and pull request #335; runs 52696072997, 52697113856,
  52697674075, and 52697674103 of monadOS; read on 2026-12-30.
- `scripts/test/changed`, `scripts/flake/check`, `contracts/host/default.nix` on `18ec4142`; Nix 2.35.6,
  `src/libexpr/primops.cc`.
- Tools: `gh`, the pinned Nix, `systemd-run`.
- Not verified: the seconds of `--read-only` on a runner.
