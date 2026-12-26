<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident Checks hangs, out of memory, 2026-12-26

- Skill: /sre-indaga
- Commit: `f5be12fc`.
- Severity: SEV 2: the queue waits on a required check; `main` and the machines are fine.

## Summary

- Since #423 Checks takes 6 to 9 minutes instead of 4 to 5, and hung twice.
- `nix flake check` holds every test in one process: 16.6 GB, on a runner of 16.
- The fix evaluates them in processes restarted past a limit: 7.1 GB.

## Impact

The queue, since 15:27 UTC; two runs lost, 26 and 17 minutes.

## Way back

Cancel a Checks past 12 minutes and rerun it: both second attempts were green.

## Timeline

UTC, from the runs.

- 15:10: #423, merged at 15:27, brings 20 tests of slices to 24: `test-host` takes 163 s in Checks,
  13 to 21 before.
- 16:20: #430 hangs; cancelled at 16:41, over at 16:46, with no log.
- 16:55: #431 hangs; cancelled, over at 17:13.

## Root cause

1. Both runs hung in `task check`, most likely in `flake:check`, the slow part of those that ended.
2. It needs 16.6 GB (PC, 4 processors), more than the runner has. Inferred for the hung runs.
3. 11.4 GB are still in use after its last collection: held, not garbage.
4. `flake check` forces each output of `packages`, whose value lives to the end: `test-slice.entries`
   holds every test with its machines (6.8 GB), and so each `benchmark-*` (3.8).
5. Root: the memory of one process grows with each test, and nothing limits or measures it. The same
   holds in Test: `nix-unit` reads those machines, 4.1 and 4.6 GB at once.

The trigger is #423; without it, 14.2 GB. `armorer/.ai-docs` weighs nothing: 5.0 GB with and without.

`/devops-analizza` measured only the minutes of this step. No line proposed: the limit is a check.

## Detection

A person watching the queue, after 20 minutes.

## Fix

Drivers: 1. a peak that no new test moves (11); 2. no check lost (11); 3. one command, no slower on
the PC (14); 4. the least code (10).

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | 16.6 GB, grows | yes | 104 to 116 s | nothing |
| Let go of each test in one process | 14.5 GB | yes | 109 s | one file |
| Groups of names, as `scripts/test/changed` | by number, not size | yes | not measured | about 100 lines |
| `nix-eval-jobs`, chosen | 7.1 GB, the same with 48 tests | yes, below | 89 to 105 s; 165 with 48 | a program, 45 lines |

- **Why it wins**: it alone limits bytes. It loses on 4, a second program, pinned by `flake.lock`.
- **Runner-up**: the groups, if `nix-eval-jobs` falls behind nix.
- **Searched**: `nix flake check` has no option for it; of `legacyPackages` it reads only names.
- **Risks**: `nix-eval-jobs` exits 0 on a test that does not evaluate: the script reads each answer
  (regression test). `flake check` keeps 5.0 GB, which grow with `shapes.txt`: its limit says it.
- **Confirmation**: the limits; Checks under 5 minutes, median of 10 runs.
- **Door**: two-way.

Red on the cured copy, each with its error: a test of a slice (93 s), a warning in one (104), a host (4),
the ISO (12), too little memory for `flake check` (16) and for a test (43). An option with no
description is red in `docs:check`, as today.

Actions (1 and 2: `source/2026-12-26-checks-hang-out-of-memory/trial.patch`):

1. `test-host`, `test-slice` and each `benchmark-*` move from `packages` to `legacyPackages`; their
   commands stay. `lib.tests` reads both.
2. `scripts/flake/check` gives `flake check` `GC_MAXIMUM_HEAP_SIZE=8G`, then evaluates the tests with
   `nix-eval-jobs`: 3 processes of 2600 MiB, an empty store, warnings as errors.
3. Their docs, their ADR, and the row of `CONTRIBUTING.md`.
4. Checks stops at 15 minutes, not 30, if another cause hangs it.
5. Later, a limit for `nix-unit` in `scripts/test/unit`.

Nothing is left to decide.

## Regression test

- Unit, `scripts/flake/test_check.py`: a test that does not evaluate or answer is red, and both limits
  hold under 10 GB. 4 of 6 fail on `f5be12fc`, none with the fix.
- Replayed: the hung runs end green if memory was the cause, else red at 15 minutes.

## Lessons

A slower job was a warning nobody read.

## Independent critique

- Level: full, because action 4 touches `../.github/`, a critical part; with one critic, as the skill says. Action 4 came from its finding 3, after it read.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 121000 tokens, 5 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Is the cause named here the root cause, or a symptom?

The work, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/the-checks-that-run-out-of-memory (commit f5be12fc plus one untracked file):
- the draft of a postmortem: monados/claude_docs/reports/incidents/2026-12-26-checks-hang-out-of-memory.md (its section "Independent critique" is yours, and still empty);
- the diff of the fix it proposes, a prototype in a scratch copy, not in the worktree: /home/andreaaazo/.claude/jobs/67004b38/tmp/sre/cure.diff. The copy itself: /home/andreaaazo/.claude/jobs/67004b38/tmp/sre/rep/jobs (today's code: .../rep/base).

What the fix was asked to do, by the owner's delegate: (1) the peak goes under 10 GB with the 24 tests of slices of today, and does not grow with their number; (2) no check is lost: the same things turn red, proven with one fault per kind (a slice that does not evaluate, a host, the ISO, an option with no documentation); (3) `task check` on the PC stays one command and gets no slower; (4) when memory runs out the log says it and the job fails at once, instead of hanging for 25 minutes. The report must be short.

The raw evidence, to read and not to change, in /home/andreaaazo/.claude/jobs/67004b38/tmp/sre/out: result.txt (exit, seconds, peak of each trial), <trial>.log (seconds, GB, line), base.gc and strings.gc (log of the collector), base.stats. The trials: base (today), strings and release-8G (each test let go in one process), base-8G (today with a limit of the collector), jobs-full (the prototype), f-<fault> (one fault each; f-memory and f-heap lower the limits, f-aidocs removes armorer/.ai-docs), double (twice the slice tests, may still run), unit-jobs (the unit tests on the prototype, may still run). The scripts that ran them: ../an. The pinned sources read: ../src. Logs of CI runs of this check: /home/andreaaazo/.claude/jobs/67004b38/tmp/p6/chk; earlier measures at two commits: /home/andreaaazo/.claude/jobs/67004b38/tmp/p6/flk.

The bar, read whole before you judge: monados/CLAUDE.md; monados/claude_docs/principles.md; monados/claude_docs/critique.md ("The level of a run", "The verdicts"); "Limits", "Reports" and "An argued choice" of monados/claude_docs/README.md; the "Role and bar", "Phase 4" and "Report" of monados/.claude/skills/sre-indaga/SKILL.md; monados/claude_docs/topics/ci/checks.md; monados/claude_docs/code/flake-modules.md; the ADRs 0023 and 0140 in monados/claude_docs/decisions/.

Limits: change nothing in the worktree or in those folders; a trial goes in a new folder of your own under /home/andreaaazo/.claude/jobs/67004b38/tmp/sre/critic. Never evaluate every host or every test of the flake (nix flake check, task check, the script flake/check, nix-eval-jobs on all of them): the PC is shared and such a run needs 7 to 17 GB. A single small nix eval, reading sources, gh in read only and the unit test of the prototype are fine. No long test, no WebFetch, no raised privilege. Do not delete files.

Your reply holds 400 words at most: drop the minor findings first, never a blocking or important one. Number each finding, give its gravity (blocking, important, minor), its evidence and what would fix it.

### Reply

- Given: the draft, `cure.diff`, the trials, the bar. Not given: memory of a hung runner. Over 400 words, to keep every important finding.
- Tools: Read, Bash, WebSearch, SubagentHandback.
- Root or symptom: right mechanism, scoped too narrowly (1, 2). For the hung runs it is still inferred (3).

| # | Finding | Gravity | Evidence | Sure | Refuted by | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | The same cause lives in the required Test job, and the report omits it: `nix-unit` forces the machines of every slice test and benchmark in one process, with no limit. | important | `tests/nodes.nix:7-17`; `out/result.txt`: `unit-jobs` peak 8.9 GB; `/proc` during it: two `nix-unit`, 4.1 and 4.6 GB | verified; growth inferred | the peak of `nix-unit` flat with `double` | Name it in "Root cause"; add an action or an open point with its limit |
| 2 | "A peak that no new test moves" is false for what stays in `flake check`: `test-installer-shapes` evaluates a NixOS system per line of `shapes.txt` (47), so new shapes or hosts climb to the 8G limit and turn Checks red. | important | `jobs-full.log`: 2.1 to 5.0 GB on that output; `installer/program/shapes-test.nix`, `built = nixosSystem` | verified; growth inferred | the same peak with twice the shapes | Move it to `legacyPackages` too, or state the 3 GB left as a risk |
| 3 | If the hang has another cause, or another step, Checks still hangs silently for 30 minutes: the report admits memory and place are inferred, yet no action bounds the job. | important | `ci.yml:66`, `timeout-minutes: 30`; "Not verified" of the draft; both logs return BlobNotFound | verified | a log of a hung run showing memory | Lower the timeout to about 15, above the 13 minutes of run 51960187243; say why it hangs instead of being killed |
| 4 | "89 s" is the best of several runs, against a status quo partly measured under load. | important | `result.txt`: green runs of the prototype 88.8, 103.1, 105.4 (the last beside `unit-jobs`); `base` began 18:03:26 and lasted 116 s, `strings` began 18:04:55 | verified | repeated runs, alone, alternated | Write "89 to 105 s, against 104 to 116", or repeat both |
| 5 | The report is over its budget, and the owner asked for a short one. | important | `wc -w`: 922, limit 800 | verified | a count under 800 | Cut |
| 6 | `jq` is taken from `PATH`; if missing, the script blames the answer of `nix-eval-jobs`. | minor | `cure.diff`, `errors=$(jq`; `scripts/secrets/sync:197` builds the pinned one; principle 6 | verified; message inferred | a rule allowing `PATH` | Build `nixpkgs#jq^bin` the same way |
| 7 | The usage text becomes false. | minor | `scripts/flake/check:80`, "Exit status is nix flake check's own"; it now also exits 1 or 70 by itself | verified | none | Rewrite it |
| 8 | 15:10 is the pull request run of #423, not its merge, so the impact on the queue starts later. | minor | run 51966121951 is `pull_request`; the `main` run of `06780c1a` starts at 15:27 | verified | a queue delay before 15:27 | Correct "Impact" and the timeline |

- Runner-up: groups of names reuse the pattern of `scripts/test/changed` and add no program that must follow nix. They were rejected unmeasured.
- Right as it is:
  - Twice the slice tests: green, 7.1 GB, 165 s (`double`, now ended). Add it to the report: it proves request 1 for slices.
  - An option with no description: I ran `docs --check` on `f-option`; it fails and names `monad.ssh.unsaid`.
  - Slice, warning, host and ISO faults exit 1; the slice's error is in its log.
  - Both limits speak: `out of memory`, and the test with its budget.
  - `legacyPackages`: `flake.cc:707-714` reads only names.
  - The unit test: 4 of 6 fail on the base, 6 pass on the prototype.
  - Both second attempts were green.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: step 5 of "Root cause", and action 5 | `tests/nodes.nix` reads `packages.test-slice.entries`; `nix-unit` with a limit of 200 MB, on one large list, ends red with `std::bad_alloc` | held: `.claude/skills/sre-indaga/SKILL.md`, "what else the same cause reaches" |
| 2 | Accepted as a risk, which the limit of 8 GB settles | moved, in a trial: `flake check` 2.1 GB, but that test takes 4.3, passes its share and starts again: 120 s, slower than today | held: `.claude/skills/sre-indaga/SKILL.md`, "what else the same cause reaches" |
| 3 | Accepted: action 4, and "Not verified" | run 51960187243 is green in 13.3 minutes, the longest of the 20 read | held: `.claude/skills/sre-indaga/SKILL.md`, "or only failed in another way" |
| 4 | Accepted: 89 to 105 s | a fourth green run, with a load of 23 on 24 processors: 95 s | work: the PC is shared, and no trial ran alone |
| 5 | Accepted: cut | `wc -w` without this section | held: `claude_docs/README.md` |
| 6 | Accepted: in the patch | `nixpkgs#jq^bin`, as `scripts/secrets/sync` | none owed |
| 7 | Accepted: in the patch | `scripts/flake/check --help` | none owed |
| 8 | Accepted | #423 merged at 15:27:14 UTC (`gh pr view 423`) | none owed |

### Rebuttal

None: no blocking finding, and none rejected.

## Sources

- Runs 51966121951, 51974445762, 51978652515 and 20 of Checks, with `gh`.
- `NixOS/nix` 2.35.6: `src/nix/flake.cc`, `src/libexpr/eval-gc.cc`; `bdwgc/bdwgc` v8.2.12:
  `doc/README.environment`; `nix-community/nix-eval-jobs` v2.35.4: `README.md`, `src/nix-eval-jobs.cc`.
- `github/docs`, `supported-github-runners.md`: 16 GB. All read on 2026-12-26.
- Not verified: the memory of a hung runner, and why it was not killed; the time of the fix there.
