<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the time of the slices job, 2026-12-21

- Skill: /devops-analizza
- Commit read: `484ecf7`, in the worktree `ci-slices-time`; focus: increment A of
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`, "Plan".

## Summary

`VM (slices)` uses about 4 of its 30 minutes, but the timeouts of A's two tests, by the
design's estimate, and of today's three reach 35, and A's tests are measured only after
the merge. Worth the most:

1. `VM (slices)` at 60 minutes before A (the user chose it).
2. Each slice test prints its time.

## Current map

- Pull request: CI, about 2 minutes, no VM.
- Push to `main`: monadOS, `VM (slices)` (30 min), `VM (hosts)` (60), `ISO` (120), five
  benchmarks, then `monadOS Gate`, and `alert` on a red.
- `task test:slice` builds `#test-slice`, then runs each driver in turn outside the Nix
  build; a log prints only on a failure.

## Metrics

| Metric | Value | Window | Command | Latest report |
| --- | --- | --- | --- | --- |
| Gate after a merge (monadOS) | 30 green, 1 red, 8 cancelled; median 42 min, p90 68 | 39 runs on `main`, 2026-12-14 to 21 | `gh api .../workflows/453159696/runs`, `/timing` | 22 runs, 1 red, median 42 |
| `VM (slices)` | median 3.9 min, 3.6 to 5.2 | 12 green runs, 2026-12-19 to 21 | `.../runs/{id}/jobs` | none |
| Each slice test | build 40-65 s; `disks` 91-110; `persistence` 36-44; `power` 14-19 | the same | `gh run view --log --job`, timestamps | none |

- Critical path: Benchmark (disks), 36 to 44 minutes.

## Threat model

- Assets: the read-only token of `VM (slices)`, its runner, the gate's verdict.
  Adversaries: a compromised dependency or step; a hung test.
- Controls: no secret, `main` only, steps pinned, each test's `globalTimeout`
  (`driver.py:200`). No proposal changes a credential or a trigger.

## Target architecture

ADR 0023 holds; both proposals keep invariants 1, 2, 4 and 9.

## Scorecard

| # | Dimension | Level | Latest report | Evidence | Verdict |
| --- | --- | --- | --- | --- | --- |
| 1 | Feedback speed | 3 | 3 | slices 4 min, off the critical path | holds |
| 3 | Local parity | 3 | 3 | the same script on the PC | holds |
| 5 | Security of the pipeline | 3 | 3 | read-only token, no secret | holds |
| 11 | Cost and limits | 3 | not assessed | public repo, free; 20 concurrent jobs | holds |
| 12 | Maintainability | 3 | 3 | a test adds one line to `vm-tests.nix` | holds |
| 13 | Durability and scale | 2 | 3 | 30 minutes short of the design's tests | proposal 1 |

- 2, 4, 6 to 10: outside the focus.

## Proposals

### 1. `VM (slices)` at 60 minutes

- Problem: A's timeouts at the design's upper estimate (2 × 10) and today's (3 × 5) make
  35 minutes; a wrong guess shows as a red `main`.
- Choice: 60, as `VM (hosts)`: through D, 3 × 5 + 4 × 10 + 2 of setup make 57. A green run
  is unchanged; each test stops at its own timeout.
- Runner-up: 45 (critic), short at B. Wrong if A's tests measure under 5 minutes.
- Effort S, risk none, undo the number; `../.github/workflows/monados.yml`,
  `claude_docs/topics/ci.md`.

### 2. Each slice test prints its time

- Problem: a test's time is read by parsing timestamps, and A's has no measure:
  `integritysetup format` wipes each member (`integritysetup.8:53`).
- Choice: `disks: passed in 98 s`, by Bash's `SECONDS`, in `scripts/test/slice`.
- Runner-up: the driver's own line, which times the script only (`driver.py:419-421`).
- Effort S, risk none, undo revert; `scripts/test/slice`, `tests.md`.

## Next

- A matrix derived from `#test-slice` when its tests measure 20 minutes, or their
  timeouts 58.
- A's tests: small virtual disks; each `globalTimeout` checked against its first run.
- The timeouts are copied in each `machines.nix` and the workflow, unchecked.
- monadOS keeps one pending run: 8 of 39 cancelled, some commits with no monadOS gate.

## Already the best

- Each test's `globalTimeout` under its job's: a hung test fails with its log.
- The drivers run outside the Nix build, which may lack `/dev/kvm`.

## To decide

- "Cosa fare prima di A?" Recommended: 60 minutes. Answer: "60 minuti (Recommended)".

## Independent critique

- Level: normal, an audit with a focus (`claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 5 findings: 4 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal.
  Cost: 50359 tokens, 2 minutes.

### Brief

You are an independent critic of a focused DevOps audit of the monados project (a NixOS flake in a monorepo on GitHub). Find what is wrong in its proposals and its conclusion. Each finding with evidence anyone can rerun.

#### The work

- The draft: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/devops-draft.md`, read whole: its measured facts, its estimate, its threat model, its two proposals, what it does not propose, and its one "To decide".
- The repo, clean at commit `484ecf7`: the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-slices-time` (paths in the draft start from there, `monados/` for the project). Read `.github/workflows/monados.yml`, `monados/scripts/test/slice`, `monados/flake-modules/vm-tests.nix`, `monados/modules/*/vm-test/machines.nix`, and the design the focus comes from, `monados/claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md` (its "Tests" and "Plan").

#### The bar

- `monados/CLAUDE.md` first, then `monados/claude_docs/principles.md`, whole.
- The ADRs in force of `ci` and `release`, by the register `monados/claude_docs/decisions/README.md`, above all ADR 0023 (the ten invariants of the CI/CD) and ADR 0001.
- `monados/claude_docs/topics/ci.md` and `monados/claude_docs/code/tests.md`.
- Sources at their origin and pinned version, as `monados/claude_docs/sources.md` says. You may read GitHub's own records read-only with `gh` (runs, jobs, logs of `andreaaazo/monad`) and the docs of GitHub through `gh api repos/github/docs/...`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. In particular: is the measure right and is the estimate for increment A sound? Does the conclusion (no pipeline change before A) hold? Is any proposal a workaround where a native mechanism exists, or a change without a present use? Does any break an invariant of ADR 0023? Is a better option missing?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree. Reply in at most 400 words.

### Reply

- Given: the draft, the repo at `484ecf7`, the bar files and read-only `gh`. Not given: the author's verdict, and no run of A's tests, which do not exist yet.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The estimate for A counts only boots (24 s each) and leaves out the disk work A's test does: the integrity format wipes every member, plus the md resync, `btrfs replace`, the balance and the synced writes. The time grows with disk size and is not measured. | important | `integritysetup.8` (cryptsetup 2.8.8, the pinned version), line 53: "wipes the device"; the design's "Choices" 3 ("wiping each member") and 4; the 24 s figure is the disks test's 91-110 s divided by 4 | inferred | a measured run of a test that wipes 2-3 members of the sizes A will use, under 3 min |
| 2 | The conclusion "no pipeline change before A" rests on that estimate. By the design's own figures (5 to 10 min a test), A's two tests at 10 min plus the three tests at 5 min make 35 min, which is over 30. The first real measure comes only after the merge, because VM tests run on push to main only, so a wrong guess shows up as a red main. | important | `.github/workflows/monados.yml` `on: push: main`; `code/tests.md` "CI only, after each merge"; principle 18 | verified | a runner that measures A's test before the merge |
| 3 | The draft's own trigger (sum of timeouts over 28) fires at B: 7 tests at 5 min make 35. So the split is only postponed, and the "To decide" does not say this. | minor | design "Tests": B and D add one test each | verified | B or D sharing a test |
| 4 | Proposal 1 times each test again in Bash, although the nixpkgs test driver already logs "(finished: run the VM test script, in X seconds)". The script hides that line because it prints the log only on failure. Principle 8 says to try the native mechanism first. | minor | nixpkgs `23bf3288` `test_driver/logger.py:271`, `driver.py:421` | verified | the driver line missing from a real log |
| 5 | Proposal 2 partly repeats what `tests.md` already says ("a `globalTimeout` under its job's"), and the timeout values stay copied across four files with nothing checking them. | minor | `claude_docs/code/tests.md`, "Tests in virtual machines" | verified | none |

- Runner-up: set the job's `timeout-minutes` to 45 now. It costs nothing on a green run, because the gate already waits about 40 min for Benchmark (disks) (run 50709724385: slices 3.7 min, Benchmark (disks) 43.5 min). A hung test is still stopped by its own 5-minute limit. This removes the bet on the estimate and also covers B, and it keeps invariant 4 (an explicit timeout). The draft rejects it with "only lengthens a hang", which the per-test limits already prevent.
- Better option missing: make A's pull request size its virtual disks small, take its timeouts from the design's upper estimate, and add the per-test time to the log at the same moment.
- Right as it is: the measured job and step times (setup 25 s, gate median about 42 min, matches what I checked); `globalTimeout` and where it applies (`driver.py:200`); the threat model and the read-only token; proposals 1 and 2 keep invariants 2 and 9 of ADR 0023; the rejection of cached Nix derivations (no `/dev/kvm` in the build).

One minor point dropped: 8 of the 39 gate runs were cancelled.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the estimate is dropped; proposal 2 measures it | `integritysetup.8:53`, reread | `held:` `.claude/skills/devops-analizza/SKILL.md`, "Measure before you judge" |
| 2 | Accepted: proposal 1, at 60, which also holds B and D | the design's "Tests" | `held:` `claude_docs/principles.md`, principle 18 |
| 3 | Accepted: the trigger in "Next" moves to 58 | the design's "Tests" | — |
| 4 | Rejected: the driver's line times the test script only, not the driver's run the job spends | `driver.py:419-421`, `nested("run the VM test script")` | — |
| 5 | Accepted: the rule is the line of `tests.md` this run wrote; the copies go to "Next" | `tests.md` | — |

### Rebuttal

None: the rejected finding is minor.

## Sources

- github/docs `92b5c4d5`, 2026-12-21: `workflow-syntax.md:1244-1248`,
  `limits.md:31,45,64-66`, `data/reusables/actions/actions-billing.md`.
- nixpkgs `23bf3288`: `nixos/lib/testing/driver.nix:164-174`,
  `driver-configuration.nix:99`, `test_driver/driver.py:200,419-421`, `logger.py:262-271`.
  cryptsetup `2.8.8`: `integritysetup.8:53`.
- The runs of `andreaaazo/monad`, read with `gh` 2.107.0 on 2026-12-21.
- Not verified: the time of A's tests, which do not exist yet.
