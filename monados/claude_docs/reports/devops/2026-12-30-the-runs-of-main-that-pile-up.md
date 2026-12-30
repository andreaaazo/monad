<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the runs of main that pile up, 2026-12-30

- Skill: /devops-analizza
- Commit read: `5fa58570`; runs up to 2026-12-30 02:30 UTC.
- Method, matrices, the seven pushes: `source/2026-12-30-the-runs-of-main-that-pile-up/measures.md`.

## Summary

The queue is not the main reason of the red. Since 27 December direct pushes skip `Gate`: 7 of 24 brought a new
red, and CI was red 73 hours of 74. Then each push tests again all that changed since the last green: two thirds of the slice
minutes repeat a test on the same derivation (the hash of all that builds it). First: 1, 2, 3.

## Current map

A push starts CI (changed slices), Labels, and monadOS, one run at a time (all slices, ISO, benchmarks). The gates
hold only `stable`.

## Metrics

| Metric | Now | The 26th, or latest |
| --- | --- | --- |
| Push to verdict, CI | median 36 min, p90 56 | 13, 19 |
| Push to verdict, monadOS | 65, 84 | 65, 86 |
| CI red on `main` | 73.3 h of 74.4 | 0.6 of 22.8 |
| CI on a pull request | 11.6, 19.0 | 10.2, 15.7 |

## Threat model

That of 23 December, and one more: each direct push opens every rule of `main` to the owner for about 4 seconds. Proposal 2 closes it.

## Target architecture

ADR 0023 holds, unchanged. Loud fails: CI, Labels, Settings stay red.

## Scorecard

Level (latest): feedback speed 3 (3), correctness 2 (2), governance 2 (3, user's decision), cost 3 (3).

## Proposals

Effort S, undone by a revert, unless said. Verdicts of CI are simulated: today 34 and 53.

### 1. A push is compared with the last CI that is over, and its reds run again

- Problem: `../scripts/ci/last-tested` wants a commit wholly green. Three pushes of `armorer/` alone took 634 machine minutes, and
  needed 20.
- Choice (84): the nearest commit whose CI ended. A test runs when its derivation changed since, or was not green there; one left
  out is a green job, `(false, …)`, so the next push reads its state.
- Serves Fast, costs Minimal: 9,035 machine minutes become 5,949, the verdict 28 and 40.
- Runner-up (76): one CI at a time: 32 and 45.
- Risk: a red left out; its test: a red stays red after a push elsewhere. Effort M.

### 2. A direct push passes `Gate` before it enters `main`

- Problem: only slices saw the seven. It matters only if direct pushes outlive this queue.
- Choice (75): the ready commits go through one pull request; once green, the same commits are pushed. Only the rules on pull
  requests can be bypassed, so GitHub refuses a push without `Gate`.
- Serves Extreme, costs Fast: one CI of wait. Runner-up (67): the same, held by nothing.
- Risk: two `Gate` on one commit confuse `../scripts/ci/alert` (reproduced): it changes first. Effort M. **The user's.**

### 3. monadOS leaves the slices to the CI of the same commit

- Problem: `stable` wants the `Gate` of CI already; monadOS runs all 38 again, 2,603 of 4,075 minutes.
- Choice (82): they leave it; a change of what runs them (`runs_the_tests` of `../scripts/ci/alert`) marks all changed. After 1:
  24 and 29.
- Serves Minimal, costs Extreme: 4 intermittent reds in 34 runs were seen only there.
- Runner-up (79): all once a week. Condition: after 1, 30 runs with no other red seen only there. **The user's: ADR 0056.**

### 4. Labels stays green on a commit with no pull request

- Problem: 31 reds in 101 runs hide a true one.
- Choice (86): with no `(#N)`, `../scripts/ci/label` asks GitHub for the pull request and labels it; none, green. Its token
  suffices.
- Serves Extreme, costs Minimal. Runner-up (71): as it is.

### 5. A push of `armorer/` alone starts no monadOS

- Problem: monados reads nothing there; three runs repeated the one before, 1,142 of 15,731 minutes.
- Choice (86): `armorer/**` in `paths-ignore`, its rule in `tools/maps`.
- Serves Fast, costs Minimal. Runner-up (79): as it is. **The user's.**

## Next

- `monados-prestazioni`: `disks` (44 minutes) and the ISO (43) keep both verdicts over 60.
- `monados-qualita`: intermittent: `disks-mute`, `disks-joined`, `persistence`.

## Already the best

- Checks, Commits, Lockfiles, Test: 6% of the minutes.

## To decide

Answered by `manager-sessioni-claude`, for the user:

1. Proposals 1 (ADR 0166) and 4? Yes.
2. Proposals 2, 3, 5? Open, the user's. Recommended: yes.
3. A test in `tools/maps`: a report's table with a column `Sum` has a column `Evidence` (finding 6)? Open, the user's.
   Recommended: yes.

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 7 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 143019 and 150963 tokens, 4 minutes.

Word for word, but the paths of the machine: `<repo>` is the worktree, `<scratch>` the folder of the session.

### Brief

Find what is wrong with this work. Each finding with evidence anyone can rerun.

The work: the draft of a DevOps audit, its five proposals, its threat model and its measures. Everything is in the worktree <repo> (work only there; run git only there; its paths below start from its `monados/`):
- `claude_docs/reports/devops/2026-12-30-the-runs-of-main-that-pile-up.md` (the sections "To decide", "Independent critique" and "Sources" are still empty: that is no finding)
- `claude_docs/reports/devops/source/2026-12-30-the-runs-of-main-that-pile-up/measures.md`

Read first: `CLAUDE.md`, then the bar, each file whole: `claude_docs/principles.md`; "Design characteristics" of `README.md`; `claude_docs/topics/ci.md`, `claude_docs/topics/ci/slices.md`, `claude_docs/topics/ci/alerts.md`, `claude_docs/topics/ci/github.md`, `claude_docs/topics/release.md`; the ADRs in force of the areas `ci` and `release` by `claude_docs/decisions/README.md` that these proposals touch: 0021, 0023, 0053, 0054, 0056, 0057, 0106, 0115, 0128, 0131, 0154; "An argued choice" of `claude_docs/README.md`; `claude_docs/sources.md` for how a source is read.

The files the proposals change: `../scripts/ci/last-tested`, `../scripts/ci/label`, `../scripts/ci/alert`, `scripts/test/changed`, `tests/changed.nix`, `scripts/release/choose`, `../.github/workflows/ci.yml`, `monados.yml`, `labels.yml`, `../.github/settings.json`, `../tools/maps/templates/workflows.tmpl`.

The data and the scripts behind the numbers, read only: <scratch>/ci (`runs.jsonl`; `jobs/<run>.jsonl`; `drv/<run>.json`, the derivation each job of a virtual machine built; `lists/`, the lines of the log of each List; `an.py`, `rep.py` that load them; `a4.py` the replay of proposal 1; `a6.py` verdicts and red hours; `a7.py`, `a8.py`, `a9.py`, `a10.py` the counts; `sim.py`, `sim2.py` the simulator, whose noslice option differs between the two). Run one from that folder as: /usr/bin/python3 -I -c "import sys; sys.path.insert(0,'.'); exec(open('a4.py').read())"; the simulator needs sys.argv=['s','2026-12-29T16','2026-12-30T02:10']. A prototype of proposal 1 is the uncommitted `git diff` of the clone <scratch>/scratch: another session writes the real one. Docs of GitHub at github/docs 4810584f are `apb.md`, `prm.md`, `limits.md`, `available-rules-for-rulesets.md` in the same data folder; read others with `gh api`, read only.

Facts of the request that are constraints, not findings: the user ordered on 2026-12-27 that finished works enter `main` with one direct commit each until these works end, then the rules of GitHub return; a proposal that changes a choice of the user must say so; at most five proposals; the audit has a focus, the runs of main that pile up and the time from a push to a green main, so the other dimensions are not assessed.

Check above all: whether a number says what its sentence claims (rerun it); whether a proposal can let a red reach `stable` or hide it; whether what a proposal says GitHub does is what GitHub does; whether an option is missing or unfairly dismissed.

Rules: change nothing in any working tree, no WebFetch, no long test, no virtual machine, no `task check`; each command under two minutes. Never cancel or start a run, and never write to GitHub. Return your findings in the shape of your instructions, at most 400 words.

### Reply

- Given: the draft, `measures.md`, the bar, the data and the scripts. Not given: the critique, "To decide" and the real diff of proposal 1. No verdict of the author was in the brief. The reply runs past 400 words because no important finding is dropped.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Proposal 3 removes the only run that tests a change to how slices are run (`scripts/test/slice`, `raise-open-files`, the setup action), so a fault there can reach `stable` with every slice at `(false, …)`; the report never says so. | important | `scripts/test/changed` compares only `drvPath`; `claude_docs/topics/ci/slices.md`, "Open points": such a change "alone runs no such test before the merge". | verified by reading | a rule that marks every slice changed when these files change |
| 2 | Proposals 2 and 4 contradict each other: once GitHub marks the train's pull request merged, 4 finds it for a commit with no `(#N)` and "fails as today", so Labels goes red at each train. | important | Proposal 4's text; REST docs at 4810584f, "List pull requests associated with a commit": "the merged pull request that introduced the commit". | inferred for indirect merges | that endpoint returning `[]` for a pull request merged indirectly |
| 3 | Proposal 2 puts two `Gate` checks on one SHA, and `alert` counts the pull request's green one, so a red push reports "It covers : the merges since #9" and names no merge. | important | `MERGES_RULE` of `../scripts/ci/alert`, run with `jq` on a made-up history with both checks on the top commit; with only the push's checks it names c2 and c3. | reproduced on synthetic data | a real rollup that holds only the push's check |
| 4 | The same pull request `Gate` may satisfy `stable-branch` while the push's is running or red, leaving `choose` as the only guard; the report names no such risk. | important | `../.github/settings.json` binds `Gate` by name and app; `choose` filters on `--event push`, the ruleset does not. | inferred | a trial showing which of two same-named checks the ruleset takes |
| 5 | "12 of 31" direct pushes "brought a new fault" is wrong twice. In 5 of the 12 (`45f21b3e`, `b4bebabb`, `135af8ae`, `75c65666`, `9333a984`) every new red pair is a test already red at its previous run, under a new derivation. And 7 of the 31 runs are bot pull requests that passed the rules. That leaves about 7 of 24. | important | `a8.py`, plus each test's previous result from `rep.py`; `gh api …/rulesets/rule-suites`: `31ac12d6`, `b8e8715a`, `a5c42dbe`, `ca73ab28`, `9992db97`, `3436a9ef`, `e1a97dfb` are `pass`. | reproduced | logs showing a different fault in those five |
| 6 | The scores hide what 3 costs: no criterion covers correctness or what holds `stable`, so 3A gets 73 with no penalty for a cost the report itself admits; every cell is a bare digit. | important | `measures.md`, "The options"; "An argued choice" of `claude_docs/README.md` wants evidence and certainty in each cell. | verified | a column for correctness, with evidence |
| 7 | "CI red on `main`: none" for the 26th is false if it means no red: 3 of its 61 runs failed. | minor | `runs.jsonl`: `bfc65e43`, `c07096a6`, `ae5ccf2a`. | reproduced | "none" meaning "not measured", which the table should say |

One minor finding is left out.

- Runner-up: 3C, every slice once a week. It catches a new runner image and most of finding 1, and keeps nearly all the saving. Its stated loss is one more trigger, and `schedule` is already allowed by `monad-events`. Marking every slice changed when its runner files change would close the rest.
- Right as it is:
  - Proposal 1: I found no path that hides a red. In the prototype a test not green in the compared run is tested again, and a run with no passed test is skipped.
  - 9,035 to 5,949 minutes, 73.3 of 74.4 hours, 9,441 of 14,287 and 32 of 40 all follow from the scripts.
  - Both simulators reproduce the table, and the matrix sums are right.
  - 31 direct pushes since the 27th bypassed the rules, as the threat model says.
  - GitHub does mark a pull request merged when its commits are pushed directly (`prm.md`, "Indirect merges").
  - Proposal 5: no file of `monados/` outside `claude_docs/` reads `armorer/`; only a unit test names it. The 1,142 minutes hold.
  - `choose` still wants a green push run of CI and of monadOS on the same commit.

### Verdicts

Finding 8 is of the answer to the rebuttal.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: a change of what runs a slice marks all as changed | `scripts/test/changed` compares `drvPath` alone | `held:` `claude_docs/topics/ci/slices.md`, "Open points" |
| 2 | Accepted: the pull request that GitHub names gets its label | the text of the endpoint, in the description of REST | `work:` two proposals never read together |
| 3 | Accepted: `alert` changes first, in proposal 2 | rerun: with both checks it names no merge, with one `c2` and `#9` | `work:` two `Gate` on one commit |
| 4 | Rejected: only the latest check suite of a workflow counts | `troubleshooting-required-status-checks.md:78`, github/docs `4810584f` | |
| 5 | Accepted: 7 of 24, each with its cause in the measures | `rulesets/rule-suites`: 7 `pass`; the last result of each test | `held:` `.claude/skills/devops-analizza/SKILL.md`, "Measure before you judge" |
| 6 | Accepted: a column for correctness, one for the evidence | the matrix of the measures | `held:` `claude_docs/README.md`, "each cell with its evidence"; the second time, so a test is proposed |
| 7 | Accepted: 0.6 hours of 22.8 | `runs.jsonl`: 36 minutes | |
| 8 | Accepted: the list of `alert`, whole | `runs_the_tests`: 16 of 191 commits since the 26th, none of 58 in the storm | `work:` a list written again by hand |

### Rebuttal

Sent:

Six findings are accepted; finding 4 is rejected, with counter-evidence. Withdraw it, or keep it with new evidence.

Finding 4 says that the pull request's `Gate` may satisfy `stable-branch` while the push's is running or red. GitHub says that it does not: `content/pull-requests/how-tos/merge-and-close-pull-requests/troubleshooting-required-status-checks.md:78` of github/docs at `4810584fb4e8`: "required status checks only evaluate the latest check suite for each workflow. If the check run is attached to an older workflow run, and the same workflow has a newer run on the commit, the check run doesn't count toward the requirement." The run of CI for the push is of the same workflow (`../.github/workflows/ci.yml`), on the same commit, and newer than the one of the pull request, since the push follows its green `Gate`. The copy is `<scratch>/ci/troubleshooting-required-status-checks.md`. And `monadOS Gate`, which `stable-branch` wants too, has no run on a pull request.

The fixes of the others are in the same two files of the worktree (the ones you read are `draft-1.md` and `measures-1.md` in `<scratch>`): 1, proposal 3 counts every slice as changed when what runs a slice changes; 2, proposal 4 labels the pull request that GitHub names; 3, proposal 2 names the change of `alert`; 5, 7 direct pushes of 24; 6, a column for correctness and one for the evidence; 7, 36 minutes on the 26th.

Change nothing, and answer in at most 150 words.

Answer:

Finding 4 is withdrawn. I reread the passage at its origin (github/docs at `4810584f`): required checks count only the latest check suite of each workflow. The push's CI is the same workflow, on the same commit, and newer, so its `Gate` replaces the pull request's. Before that run exists, `monadOS Gate` is missing too, so `stable` cannot move.

From the diffs, the fixes for 2, 3, 5, 6 and 7 answer their findings. I did not recompute the 36 minutes.

The fix for 1 is incomplete (important, verified by reading). Its list of what runs a slice leaves out:
- `monados/Taskfile.yml`, whose line 194 calls `scripts/test/slice`;
- the VM (slices) job of `../.github/workflows/ci.yml`.

A fault in either could still reach `stable` with every slice at `(false, …)`. The `runs_the_tests` list in `../scripts/ci/alert` already covers both, plus `mise.toml` and `mise.lock`. Proposal 3 should use that list, kept in one place (principle 9).

## Sources

- github/docs `4810584f`, 2026-12-23: the files named in the measures.
- Not verified: proposal 2.
