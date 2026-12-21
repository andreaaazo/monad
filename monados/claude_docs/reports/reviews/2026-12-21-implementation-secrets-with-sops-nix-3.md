<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-21

- Skill: /implementa
- Commit: 6357a18

## Agreed

Finding 1 of `claude_docs/reports/reviews/2026-12-21-changes.md`, "ready with fixes", on increment 2 of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full, the level of that review, which a run of its fixes keeps. No new review: ADR 0034.

## Points

1. Done. `installer/program/internal/installation/installation_test.go`, `TestInstallRefusesAPersistenceThatIsNotMounted`: its `mountinfo` also mounts `/persist/bulk/data` below the root, as the layout of the disks does. With a prefix match in `checkMounted` it failed, "Install() did not stop at the mount: <nil>"; with the code it passes. Two-way door.

## Mutation trial

By a general-purpose subagent, M, in a scratch copy, on `checkMounted`.

| Mutant | Result |
| --- | --- |
| M1 a prefix match | killed: the test of point 1 |
| M2 the fourth field instead of the fifth | killed: five tests, "nothing is mounted at" |
| M3 the comparison inverted | killed: the test of point 1 |
| M4 the target alone as the root | killed: the test of point 1 |

M1 survives the test before point 1, as the review found.

## Surface

None: a test changes.

## Rollout

None: no system changes.

## Checks

- The unit tests: 113 of 113, and the Go tests of the installer.
- The fast checks: all pass.
- Only CI: nothing more of this change.

## Verified

The test fails for its reason without the fix's guard, and passes with it.

## Way back

Revert the test.

## Independent critique

- Level: full, because it keeps the level of the review it fixes.
- Critic: none; the fixes of a review "ready with fixes" are made with no new review (ADR 0034).
- Count M: 4 mutants: 4 killed. Cost: 54652 tokens, 0.5 minutes.

### Brief

> You run a mutation trial on a small change to monadOS (a NixOS flake with a Go installer). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-machine-key/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-machine-key/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-machine-key, project in W/monados. The change under trial is uncommitted: `git -C W diff HEAD`, one test fixture in `monados/installer/program/internal/installation/installation_test.go`, `TestInstallRefusesAPersistenceThatIsNotMounted`. It guards `checkMounted` in `monados/installer/program/internal/installation/install.go`. Read both whole.
>
> The trial: make 4 small faults in `checkMounted` (a comparison loosened, a field index changed, a condition inverted, the joined path changed), one at a time, run the Go tests, then restore. Return for each mutant: its exact edit (a diff), and the test that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in a scratch copy: `C=/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-mount`; `mkdir -p $C && cp -a W/monados/installer/program $C/` (W's working tree, with the uncommitted change), then work in `$C/program`.
> - Run: `cd $C/program && go test ./internal/installation/`. First unmutated: it must pass.
> - For each mutant: back the file up, apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: abort and redo it), run, record, restore from the backup and verify with diff that the file is identical to before.
> - No long test, no WebFetch.
>
> Reply in at most 250 words: the baseline, then a table: mutant | edit | result (failing test and reason, or survived).

### Reply

> All 4 mutants were killed, and none survived. I worked only in the scratch copy `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-mount/program`, made from W's working tree with the uncommitted fixture. Nothing in W was touched: after the trial, `install.go` in scratch is byte-identical to W's.
>
> **Baseline:** `go test -count=1 ./internal/installation/` passes with the unmutated code (go 1.27.5 from mise).
>
> Each mutant hit line 111 or 104 of `install.go`. Before every run, grep confirmed the edit was in the file. After every run, `cmp` confirmed the restore was identical.
>
> | Mutant | Edit | Result |
> |---|---|---|
> | M1 comparison loosened | `fields[4] == root` → `strings.HasPrefix(fields[4], root)` | Killed: `TestInstallRefusesAPersistenceThatIsNotMounted:307`, "did not stop at the mount: <nil>" |
> | M2 field index | `fields[4] == root` → `fields[3] == root` | Killed: 5 tests fail with "nothing is mounted at …/mnt/persist" (e.g. `TestInstallErasesTheDisksOnlyAfterEverythingIsBuilt:141`, `TestInstallLeavesThePasswordAndTheRepository:213`) |
> | M3 condition inverted | `fields[4] == root` → `fields[4] != root` | Killed: `TestInstallRefusesAPersistenceThatIsNotMounted:307`, "<nil>" |
> | M4 joined path | `root := filepath.Join(todo.paths.Target, todo.plan.Persistence)` → `root := filepath.Join(todo.paths.Target)` | Killed: `TestInstallRefusesAPersistenceThatIsNotMounted:307`, "<nil>" |
>
> I also ran one extra check: M1 against the HEAD version of `installation_test.go`, which lacks the new line. There the whole suite passes, so M1 survives. That means the new `/persist/bulk/data` mount line is the only thing that kills the prefix-match fault. After that check I restored the test file and confirmed it is identical to W's.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 to M4 | Killed | the reply; M1 rerun by the author before the trial | – |

### Rebuttal

None.

## Sources

Read on 2026-12-21: `installer/program/internal/installation/install.go` and `modules/disks/layout.nix` at 6357a18; Go 1.27.5 of `mise.toml`. Tools: "the unit tests" and "the fast checks" of `CLAUDE.md`, `go test`.
