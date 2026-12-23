<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the slices job and the CI, 2026-12-23

- Budget: 1500 words (the user decided, 2026-12-23)
- Skill: /devops-analizza
- Commit read: `337790b`; runs up to 2026-12-22 23:42 UTC. Focus: split `VM (slices)`,
  improve the CI.

## Summary

`VM (slices)` went from 4 to 41 of its 60 minutes in two days. CI on a pull request takes
under 3 minutes. monadOS was red for 38 hours, then green twice, then red by chance. Worth
the most:

1. One job for each slice test, from a list the flake gives.
2. The jobs of the virtual machines set up as ISO does.
3. A pull request runs the slice tests it changes.

## Current map

- Pull request: CI, four jobs and `Gate`.
- Push to `main`: CI, Labels, and monadOS: VM (slices), VM (hosts), ISO and five benchmarks
  at once, then `monadOS Gate`; `alert` on a red.
- Sunday and Monday: monadOS Release publishes the last commit green in both gates and moves
  `stable`.

## Metrics

| Metric | Value | Window | Command | Latest report |
| --- | --- | --- | --- | --- |
| CI on a pull request, green | median 170 s, p90 247 | 93 runs, 18 to 22 December | `gh run list` | 2 min, 3 |
| monadOS | 34 green, 16 red, 17 cancelled; median 42 min, p90 74 | since 14 December | `gh run list` | 30, 1, 8; 42, 68 |
| Red to green, monadOS | 38 h, 14 reds in a row; one open since 22 December 19:43 | 200 runs on `main` | `gh run list` | none |
| `VM (slices)`, green | 41 min: build 197 s, boot 553, disks 101, joined 318, partner 556, server 583, persistence 39, power 20, secrets 75 | run 51119906908 | its log | 3.9 min |
| Setup, median and p90 | ISO 8 s, 10; VM (slices) 25, 87; VM (hosts) 26, 68; Measure 25, 75 | 26 runs | jobs of each run | none |
| Slice tests with a new derivation | 10 of 157, in 7 of 25 merges | to `337790b` | `nix eval`, `drvPath` | none |
| Deployment frequency (DORA) | 4 | 90 days | `gh release list` | 2 |
| Change lead time (DORA) | median 28 h, p90 67 | 79 merges | GraphQL | 68 h |

- Not recorded: recovery time, rework (DORA).
- `disks-server` is red by chance: one `drvPath`, green in 51119906908 and 51126363712, red
  in 51152329867, where `btrfs replace` ended in ENOSPC.

## Threat model

- Assets: `stable`, the release, the keys of the Apps, the signature of ISO, the cache.
  Adversaries: a fork, a compromised tool or dependency, a stolen token, a tricked bot.
- Tool to cache to `stable`: a tool run on `main` can plant a cache the test jobs restore,
  and their green moves `stable`. Proposal 2 closes it for monadOS, not for CI on `main`.
- Fork: a read token, no secret; proposal 3 changes neither.
- Bot: Renovate merges its own changes, after 7 days (user's decision).

## Target architecture

ADR 0023 holds, with no change proposed: its ten invariants hold today, each with its check.

## Scorecard

| # | Dimension | Level | Latest | Evidence | Verdict |
| --- | --- | --- | --- | --- | --- |
| 1 | Feedback speed | 3 | 3 | 170 s; gate 42 min | proposals 1, 2 |
| 2 | Correctness | 2 | none | six reds by a test never run before its merge | proposal 3 |
| 3 | Local parity | 3 | 3 | each job runs a task | holds |
| 4 | Reproducibility | 3 | 3 | commits and locks | holds |
| 5 | Security | 3 | 3 | `monad-events` only evaluates | proposal 2 |
| 6 | Supply chain | 3 | none | SLSA Build L2 | holds |
| 7 | Governance | 3 | 3 | rulesets in a file, compared daily | holds |
| 8 | Release | 3 | 3 | lead time 28 h | held 38 h by reds |
| 9 | Operations | 1 | none | `nh os switch` by hand | user's decision |
| 10 | Dependencies | 3 | none | one open update, under a day old | holds |
| 11 | Cost and limits | 3 | 3 | free; cache 11.3 of 10 GB | proposal 2 |
| 12 | Maintainability | 3 | 3 | `tools/maps` | proposal 4 |
| 13 | Durability | 2 | 2 | 105 minutes of timeouts in 60 | proposal 1 |

No deprecation ahead touches the repo.

## Proposals

Scores 0 to 5 in this order, with its weights: security 3, durability 3, speed 3,
reproducibility 2, essential only 2, developer experience 2, cost 1, effort 1; at most 85.

- 1, one job, as today: 5-2-1-3-5-2-5-5, 54.
- **1A, a matrix from the flake**: 5-5-5-5-4-5-4-3, 80.
- 1B, a matrix by hand, checked: 5-3-5-5-4-4-4-4, 73.
- 1C, tests in parallel in one job: 5-3-3-2-4-2-5-3, 57.
- 1D, 120 minutes: 5-3-1-3-5-2-5-5, 57.
- 2, as today: 3-4-3-4-3-4-3-5, 60.
- **2A, no cache, no modules**: 4-4-5-4-5-4-5-5, 75.
- 2B, no modules: 3-4-3-4-4-4-3-5, 62.
- 2C, a second cache: 3-3-5-4-2-4-4-3, 60.
- 4, as today: 5-3-2-4-5-2-5-5, 62.
- **4A, the names in the comment**: 5-4-4-4-4-5-5-4, 74.
- 4B, an issue for each job: 5-3-3-4-3-3-5-3, 61.

### 1. One job for each slice test, from the flake

- Problem: 105 minutes of timeouts in 60 (ADR 0044), and one red repeats all 41. The user
  decided the split. Serves invariants 1, 2, 9.
- Choice: a job runs `task test:slice -- --list`; `VM (slices)` is a matrix on it, each
  `task test:slice -- <name>`. The longest takes about 14 minutes (inferred).
- Runner-up 1B saves the list job, 40 seconds, but breaks invariant 1. Wrong if that job
  fails by itself.
- Risk: a merge peaks at 20 jobs, the limit of the Free plan; more wait.
- Tried in scratch: `--list`, actionlint, zizmor; no machine.
- Effort M; undo: revert. Works when no slice job passes 15 minutes.
- Touches: `monados.yml`, `Taskfile.yml` (it passes no argument today),
  `scripts/test/slice`, `../CONTRIBUTING.md`, `release.md`, an ADR superseding 0044.

### 2. The jobs of the virtual machines set up as ISO does

- Problem: VM (slices), VM (hosts) and Measure restore 720 MB of tools they do not use.
  Serves invariant 5.
- Choice: `cache-mode: none`, `modules: false`. Runner-up 2B downloads less. Wrong if a
  setup fails: none did in 26 runs of ISO.
- Effort S; undo: revert. Works when the p90 of the setup is under 15 seconds.
- Touches: `monados.yml`, `monados-benchmarks.yml`, `topics/ci.md`.

### 3. A pull request runs the slice tests it changes

- Argued in ADR 0054. Keep 62; **A, needed by `Gate`, 71**; B, not needed, 66; C, all, 50.
- Runner-up B blocks no merge on a red by chance: for it A falls to 69. So `disks-server`
  is repaired first.
- It would have stopped 6 of 14 reds. Risk: eight more short jobs each time.
- Effort M, after 1; undo: revert. Works when no slice test is first red on `main`.
- Touches: `ci.yml`, `tools/maps`, `scripts/test/slice`, `../CONTRIBUTING.md`, `release.md`.

### 4. The alert names the red jobs

- Problem: each comment says "Red again" and a link; under #157 and #179 the cause moved
  from ISO to VM (hosts) to VM (slices), unsaid. Serves invariant 8.
- Runner-up 4B closes each cause alone, with more issues by hand. Risk: the names cannot be
  read; the issue is written all the same, and says so.
- Effort S; undo: revert. Touches: `../scripts/ci/alert`, `actions: read` in each `alert`.

## Next

- `disks-server`, red by chance (#194): `/sre-indaga`, before proposal 3.
- Benchmark (disks), 39 to 44 minutes, the critical path: `/perf-analizza`.
- `monad-events` to "Active", if its insights show nothing blocked.

## Already the best

- Actions by commit: none calls another, no lockfile needed.
- monadOS runs whatever changed (user's decision): the minutes are free.

## To decide

- Slice tests on a pull request? Recommended: yes, needed by `Gate`. Answer: "Sì, e bloccano
  il merge (Recommended)" (ADR 0054).
- Renovate stops while monadOS is red? Recommended: no. Answer: "No, resta com'è
  (Recommended)".
- The budget of this report? Answer: "1500 parole (Recommended)".

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 1 withdrawn after the rebuttal.
  Cost: 119991 tokens, 9 minutes.

### Brief

You are an independent critic of a DevOps audit of the CI of monados (a NixOS flake inside a monorepo on GitHub), focused on splitting the job `VM (slices)` and improving the CI. Find what is wrong in its five proposals, its measures and its threat model. Each finding with evidence anyone can rerun.

#### The work

- The draft, whole: `/home/andreaaazo/.claude/jobs/e0dc8620/tmp/draft.md`.
- The repo, clean at commit `337790b`: the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/devops-audit` (root of the monorepo; the project is in `monados/`). Read at least `.github/workflows/*.yml`, `.github/actions/setup/action.yml`, `.github/renovate.json`, `scripts/ci/alert`, `monados/scripts/test/slice`, `monados/flake-modules/vm-tests.nix`, `monados/modules/*/vm-test/*.nix`, `tools/maps/templates/workflows.tmpl`, `CONTRIBUTING.md` ("How CI Works", "When a Check Fails").
- Open pull request #191 (branch `ci/renovate-after-its-merges`, readable with `git show`/`git diff main...ci/renovate-after-its-merges` from that worktree) changes `renovate.yml` and the rules of `tools/maps` on it.

#### The bar

- `monados/CLAUDE.md` first, then `monados/claude_docs/principles.md`, whole.
- The ADRs in force of `ci` and `release`, by the register `monados/claude_docs/decisions/README.md`: above all 0023 (the ten invariants), 0044, 0018, 0021, 0022, 0001.
- `monados/claude_docs/topics/ci.md` and its parts, `monados/claude_docs/topics/release.md`, `monados/claude_docs/code/tests.md`, `monados/claude_docs/code/flake-modules.md`.
- Sources at their origin and pinned version, as `monados/claude_docs/sources.md` says. You may read GitHub read only with `gh` (runs, jobs, logs of `andreaaazo/monad`; `gh api --allow-escape-sequences` for logs) and the docs of GitHub through `gh api repos/github/docs/contents/...`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. In particular: are the measures right? Does each choice do what it claims, with the rules that already exist (the gates, `tools/maps`, the user's decisions)? Does any break an invariant of ADR 0023 or a principle, or use a workaround where a native mechanism exists? Is a better option missing, or an option dismissed without the criterion it loses on? What fails silently? Is anything here without a present use?

No `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree; run git only from the worktree above. Reply in at most 400 words, in the shape of your definition.

### Reply

- Given: the draft, the repo at `337790b`, #191, the bar, and read access to GitHub. Not given: any script for proposals 3, 4 or 5. The scratch copy holds only the workflow of proposal 1. This reply runs past 400 words, so that no important finding is dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Proposal 3 blocks every pull request that changes no slice: an empty matrix is an error, a job skipped by `if` is `skipped`, and `Gate` fails on both. The draft names no way out. | blocking | `ci.yml`, step "Fail unless every job succeeded"; `actions/runner` (default branch) `WorkflowTemplateConverter.cs:973`, "does not contain any values"; `tools/maps` makes `Gate` need every job | verified for the gate, inferred for the run | a design where the empty case reports success and a skip by mistake stays red |
| 2 | Proposal 2 does not "close this path": the jobs of CI on `main` still restore the shared cache, and their `Gate` also moves `stable`. The threat model omits this, and Security 5 rests on it. | important | `ci.yml` sets `cache-mode` only in `alert`; `topics/release.md`: `stable` needs `Gate` and `monadOS Gate` | verified | CI on `main` reading no cache, or the claim narrowed to monadOS |
| 3 | Proposal 5 reads a stale result: monadOS takes about 40 minutes, while with #191 Renovate restarts after each of its merges, about 7 minutes apart. A queue can land before the first red shows. | important | #188 was opened at 12:03 and merged at 12:07, its monadOS red at 12:47; the incident report in #191, "each merge about 7 minutes after the last" | inferred | a rule that also waits for running and pending runs |
| 4 | Proposal 5 leaves "red" undefined when the last completed run is `cancelled`, which is common: 16 of 63. Read literally, Renovate goes live again on a broken `main`. | important | run 50945128207, cancelled between red runs | verified for the data, inferred for the effect | the rule skipping cancelled runs |
| 5 | Proposal 5 understates its price: one benchmark red by chance freezes every update, security included, until someone acts, and a green dry run tells nobody. | important | `topics/release.md`, "one red by chance keeps its commit back"; the draft's "Price" names only repairs | verified for the text, inferred for the effect | a visible notice, and the price put to the user |
| 6 | Proposal 1 omits `monados/Taskfile.yml`: `test:slice` does not forward `CLI_ARGS`, so `--list` and `"${SLICE}"` never reach the script. | important | `monados/Taskfile.yml:146-149`, against `update` at 156; the file is unchanged in scratch | verified by reading | the file added to "Touches", and the command run |
| 7 | Proposal 4 can lose the alert it improves: under `errexit`, a failed read of the jobs stops the script before the issue, unless handled. No test is named. | important | `scripts/ci/alert`, `set -o errexit`; principle 4 | inferred | the issue written even when the names cannot be read, and saying so |
| 8 | Proposal 1 meets its own "wrong if": 8 slices, hosts, ISO, 5 Measure and 4 CI jobs make 19; Labels makes 20, and Renovate (#191) or any pull request passes the limit. Proposal 3 adds more. | minor | `limits.md` of `github/docs`: Free, 20; the workflow files | inferred | measured queue times |
| 9 | "Twelve red runs in a row" is 14, leaving out cancelled ones. `VM (slices)` failed in only 6, so proposal 3 addresses 6 of 14. | minor | `gh run list --workflow monados.yml`, and the jobs of each run | verified | a different stated window |
| 10 | Two totals of proposal 3 are wrong: A is 71, not 72; B is 66, not 67. The order holds. | minor | the draft's scores times its weights | reproduced | none |
| 11 | Option D of proposal 1 scores the same Durability as today, though 120 minutes holds the 105 of timeouts; no criterion says why. | minor | the draft's table | verified | a stated reason |

- Runner-up: for proposal 3, B (not needed by `Gate`) keeps the user's rule that no pull request waits, and a slow or flaky virtual machine blocks no merge. It still needs a change to `tools/maps`, which makes the gate need every job.
- Right as it is:
  - Proposal 1 is the split the user decided, and the flake as the list keeps invariant 1.
  - The timeouts sum to 105.
  - 7 of 25 merges and 10 new derivations match the saved evaluations.
  - The times of the last completed slices job match its log.
  - The five bot merges did land on red.
  - The setup saving is real: 70 to 89 s against 6 s for ISO in run 51053342941.
  - #175 changed `disks-server`, so proposal 3 would have run it before the merge.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the matrix holds every test, never empty; the steps test `matrix.changed`, no job is skipped | `ci.yml`, "Fail unless every job succeeded"; `jobs.<job_id>.if` is evaluated before the matrix (`github/docs`) | `held:` `claude_docs/topics/ci.md`, "Only the gate catches a skipped job" |
| 2 | Accepted: the claim is narrowed to monadOS | `cache-mode` in `ci.yml`: the job `alert` alone | `held:` `.claude/skills/devops-analizza/SKILL.md`, "For each path from an adversary to an asset" |
| 3 | Accepted: the proposal is withdrawn; the user keeps Renovate as it is | #188 merged at 12:07, its red at 12:47 | `work:` the pace of Renovate after #191 |
| 4 | Accepted: withdrawn with 3 | 17 of 67 runs cancelled | `work:` the runs that monadOS cancels |
| 5 | Accepted: withdrawn with 3 | run 51152329867: `disks-server` red with the `drvPath` of two green runs | `held:` `.claude/skills/devops-analizza/SKILL.md`, "what would prove your choice wrong" |
| 6 | Accepted: `Taskfile.yml` is in "Touches" | with `{{.CLI_ARGS}}` in scratch, `task test:slice -- --list` prints the eight | `held:` `.claude/skills/devops-analizza/SKILL.md`, "what it touches" |
| 7 | Accepted: the issue is written all the same, and says that the names are missing | `../scripts/ci/alert`, `set -o errexit` | `held:` `claude_docs/principles.md`, principle 4; no script of `../scripts/ci/` has a test, an open point the user kept for `/qa-analizza` |
| 8 | Accepted: the peak of 20 is a risk of proposal 1 | the jobs of the workflows, counted | — |
| 9 | Accepted: 14, and 6 of them by `disks-server` | the jobs and logs of the 16 red runs | — |
| 10 | Accepted: 71 and 66; every other total computed again, 2A is 75 | the scores times the weights | — |
| 11 | Accepted: 1D gets 3, since it holds the timeouts of today and no new test | 105 in 120 | — |

- The new evidence of the rebuttal, on A and B of proposal 3, is accepted: `disks-server` is
  repaired before it ships, and A, scored again, is 69 against 66. It was read after the
  answer of the user, who knew of that red from the question on Renovate.

### Rebuttal

Sent:

Rebuttal round, once: the fix of your blocking finding 1. Every other finding is accepted, none is rejected, so nothing else needs an answer.

Finding 1, accepted. The new design of choice A of proposal 3:
- The list job of `ci.yml` runs `task test:slice -- --list --since <base commit>` and prints all the slice tests, each with `changed` true or false: the driver's `drvPath` against that of the base.
- `VM (slices)` in CI is a matrix over all of them, never empty, with no `if` on the job. Each of its steps has `if: matrix.changed`, so a test that did not change is a job of a few seconds that ends in success. `Gate` needs both jobs and its expression does not change: a `skipped` job stays red.
- It is the pattern the repo already has: the job `propose` of `monados-benchmarks.yml` tests the entry in the `if` of each step, "so that the job runs and monadOS Gate never sees it skipped" (`tools/maps/templates/workflows.tmpl`), and `tools/maps` would hold the same rule here.
- A `changed` false by mistake passes in silence on the pull request; monadOS still runs all eight after the merge.

Also changed: proposal 5 is withdrawn (keep Renovate as it is), on your findings 3 to 5 and on a new fact: run 51152329867 on `3fc2de2` (#169) is red by `disks-server`, whose `drvPath` is the same as in the two green runs before it (51119906908, 51126363712): `btrfs replace` failed with -28. A red by chance would have frozen every update.

Does the new design hold for finding 1? Withdraw it, or keep it with new evidence. At most 150 words, read only, no long test.

Answered:

Finding 1: withdrawn, as a design; nothing has run yet. The matrix is never empty and no job is skipped, so `Gate` stays green without a change to its expression. The step-level `if` is the pattern of `propose` (`monados-benchmarks.yml:62`).

Conditions to write into the proposal:

- `changed` must be a JSON boolean: the string `"false"` is truthy (`expressions.md:30` of `github/docs`), and would run all eight.
- A test absent from the base counts as changed, and a base that cannot be evaluated fails the list job.
- Eight more jobs start on every pull request, beside up to 15 of monadOS, under the limit of 20 (inferred).

New evidence, important, on the choice between A and B: I confirmed that `disks-server` passed in 583 s and 578 s, then failed with -28 in run 51152329867. I did not recheck its `drvPath`. Under A, that red by chance blocks a pull request that changes the test, or moves nixpkgs. Fix that test first, or choose B; score A again.

Withdrawing proposal 5 answers findings 3 to 5.

## Sources

- github/docs `c65064d4`, 2026-12-22: `limits.md`, `workflow-syntax.md`,
  `dependency-caching.md`, `workflow-dependency-lockfiles.md`.
- nixpkgs `23bf3288`: `trivial-builders/default.nix`, `nixos/lib/testing/driver.nix`.
- nix-community/nix-github-actions `f4158fa0`: `README.md`.
- [App tokens without a key](https://github.blog/changelog/2026-12-18-github-apps-now-trust-actions-workflows-as-credentials/),
  [execution protections](https://github.blog/changelog/2026-09-17-workflow-execution-protections-in-github-actions-generally-available/).
- The runs of `andreaaazo/monad`, with `gh`, 2026-12-22.
- Not verified: the plan of the account, 20 jobs or 40; the time of a split job.
