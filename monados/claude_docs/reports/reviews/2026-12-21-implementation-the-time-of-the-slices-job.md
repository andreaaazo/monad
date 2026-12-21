<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the time of the slices job, 2026-12-21

- Skill: /devops-implementa
- Commit read: `3d32d0a`, on `484ecf7`, in the worktree `ci-slices-time`.

## Approved

- Proposals 1 and 2 of `claude_docs/reports/devops/2026-12-21-the-time-of-the-slices-job.md`,
  one pull request with the audit.
- Level: normal: a change of the pipeline whose job holds only the read-only token.

## Proposals

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1, `VM (slices)` at 60 minutes | yes | `../.github/workflows/monados.yml`; ADR 0044, its register line; `claude_docs/topics/release.md` | only in CI: the job ends past 30 minutes without being cancelled; red as "The job has exceeded the maximum execution time of 60m" |
| 2, each test prints its time | yes | `scripts/test/slice` | a scratch copy of the loop, a second's stand-in: `disks: passed in 1 s`, `bad: failed in 1 s`, exit 1; in CI, `<name>: passed in <s> s` in the log of `VM (slices)` |

- No new check: a timeout is a number, which actionlint and zizmor read, and nothing
  else checks; the sum of the tests' timeouts is an open point of `release.md`.
- The audit's "Next" names a matrix for `VM (slices)`; `release.md` rejects "a matrix
  for the long tests": an audit that proposes it says what changed.

## Settings left to the user

None.

## Checks

- The fast checks: passed. The unit tests: not run, no Nix or Go changed.
- Only CI, after the merge: the new line of each test in the log of `VM (slices)`.

## Verified

- The timer of `globalTimeout` starts with the test script and stops at the cleanup
  (`driver.py:465,314`); `SECONDS` (`man bash`, 5.3.9); `timeout-minutes`
  (`workflow-syntax.md:1244-1248`).
- Not verified: the run of `test:slice`, a long test.

## Way back

Revert the commit: the timeout goes back to 30, and the lines to `passed`.

## Independent critique

- Level: normal, a change of the pipeline that holds no key.
- Critic: `.claude/agents/critic.md`.
- Count: 4 findings: 3 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal.
  Cost: 46364 tokens, 1 minute.

### Brief

You are an independent critic of a change to the CI/CD of the monados project (a NixOS flake in a monorepo on GitHub). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

- The whole diff of the work against the default branch, docs and ADR included: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/devimpl.diff`. It applies to the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-slices-time`, where every changed file is in its new state: read them whole there. The diff also holds the audit report it implements and a line of `monados/claude_docs/code/tests.md`, committed earlier in the same work.
- What was approved: proposals 1 and 2 of `monados/claude_docs/reports/devops/2026-12-21-the-time-of-the-slices-job.md` (read it): `VM (slices)` at 60 minutes, and each slice test printing its time. The user chose 60 among 45, a job per test now, and keeping 30.

#### The bar

- `monados/CLAUDE.md` first, then `monados/claude_docs/principles.md`, whole.
- The topics of CI and the release: `monados/claude_docs/topics/ci.md` and its parts in `monados/claude_docs/topics/ci/`, `monados/claude_docs/topics/release.md`; the ADRs in force of `ci` and `release`, by the register `monados/claude_docs/decisions/README.md`, above all ADR 0023, and the new ADR 0044.
- The sections "Rules of this repo for CI/CD" and "Built to last" of `monados/.claude/skills/devops-implementa/SKILL.md`.
- `monados/claude_docs/README.md` for docs and ADRs (its "Limits" and the template `monados/claude_docs/templates/adr.md`).
- Sources at their origin and pinned version, as `monados/claude_docs/sources.md` says; GitHub's records read-only with `gh`, GitHub's docs through `gh api repos/github/docs/...`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the change do what was approved, no less and no more? Does any doc or the ADR say something the code does not? Is anything left floating, unchecked, or without a present use?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark, so never run `task test:slice`), nothing written in any working tree. Reply in at most 400 words.

### Reply

- First line: I was given the diff, the worktree, the approved proposals 1 and 2, and the bar. I was not given the author's verdict or proofs, and none appeared in the brief.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | ADR 0044 claims that each test's `globalTimeout` covers a hang in the build or the setup. It does not. The driver starts its timer only in `run_tests`, after the `#test-slice` build and the driver's own setup. So a hung build now runs for 60 minutes instead of 30. That is the change's one real cost, and the ADR calls it covered. | important | nixpkgs `23bf3288` `test_driver/driver.py:199-201` (timer created), `:465` (`race_timer.start()`), `:314` (cancel) | verified | a timer that starts before `nix build` |
| 2 | The same bug weakens "60 binds only when every test runs long". Startup, cleanup (`machine.release`) and the build sit outside each timer. The "Revisit when" line triggers at 58 minutes of timeouts, which with 2 of setup is exactly 60 and leaves no room for the build (40-65 s measured). | minor | ADR "Revisit when", "Consequences"; `driver.py:312-319` | verified | a measured time outside the timers of under 0 s |
| 3 | "Confirmation" relies on someone reading the timeout during the "Rollout" of each increment, but no skill asks for that. The rule "timeouts sum within 58" has no check, and the copies the report listed under "Next" are in no "Open points". This breaks "Built to last" and the skill's rule that work outside the change goes to "Open points". | minor | `grep -n -i timeout .claude/skills/*/SKILL.md` finds no rollout rule; `claude_docs/topics/ci.md:181-211` | verified | a line in "Open points" or a check in `tools/maps` |
| 4 | The diff goes beyond what was approved. `code/tests.md` rewrites two unrelated sentences and drops "They test what only a whole machine shows". The table at line 30 already says it, and the file now sits at exactly 800 words, so this was cut to fit the budget. | minor | `wc -w code/tests.md` gives 800 | verified | none |

- Runner-up: one job per test, as a matrix derived from `#test-slice`. "Built to last" prefers derived lists. Each job would get its own bounded timeout, which would also cap the build hang in finding 1. A red job would name the slice. The time per test would be measured by GitHub itself, so the Bash timing would not be needed. Its real cost is a list job plus about 25 s of setup per test, and none of that is on the critical path behind Benchmark (disks).
- Right as it is:
  - The workflow change is exactly `timeout-minutes: 60`, explicit, and keeps invariant 4 of ADR 0023.
  - The `SECONDS` timing is correct under `nounset`/`errexit`, prints on both pass and fail, and `shellcheck scripts/test/slice` passes.
  - The ADR is 556 words (limit 600) and follows the template. `release.md` is 2443 words (limit 2500). The register row is present.
  - Rejecting the driver's own timing line holds: it times only `test_script` (`driver.py:419-421`).
  - `release.md` states the fact once, beside the other monadOS jobs. The report had named `ci.md` for it, but that doc does not describe the per-job timeouts.
  - The arithmetic 3×5 + 4×10 + 2 = 57 matches the design's "Tests".
- Paths: `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-slices-time/monados/claude_docs/decisions/0044-vm-slices-has-sixty-minutes-so-the-timeouts-of-its-tests-fit-it.md`, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-slices-time/monados/scripts/test/slice`, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-slices-time/monados/claude_docs/topics/ci.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: ADR 0044 names the hang as a risk, with no mitigation but the job's timeout | `driver.py:465,314`, reread | `held:` `claude_docs/principles.md`, principle 15 |
| 2 | Accepted: the sum is held within 55, leaving 5 for the build, the starts and the cleanups | as row 1 | — |
| 3 | Accepted: an open point of `claude_docs/topics/release.md` | — | — |
| 4 | Rejected: the cut came with the audit's commit `3d32d0a`, to fit the budget after a fact the code proved missing, and the table at `tests.md:30` says what was cut | `CLAUDE.md`, "Past a budget, cut" | — |

### Rebuttal

None: the rejected finding is minor.

## Sources

- nixpkgs `23bf3288`: `nixos/lib/test-driver/src/test_driver/driver.py:199-201,314,465`.
- github/docs `92b5c4d5`, 2026-12-21: `workflow-syntax.md:1244-1248`.
- GNU bash 5.3.9 of the machine, `man bash`, `SECONDS`; 2026-12-21.
