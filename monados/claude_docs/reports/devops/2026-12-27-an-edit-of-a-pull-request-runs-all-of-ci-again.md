<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the CI that an edit of a pull request runs again, 2026-12-27

- Skill: /devops-implementa, stopped: it needs a setting of GitHub.
- Commit read: `d65df1df`; runs up to 2026-12-27 01:00 UTC.

## Summary

An edit of a pull request runs all of CI again. Skipping the jobs then opens a hole: an edit of
its text makes a red pull request mergeable. The safe cure is a check of its own for the title,
required on `main`. It saves little, 29 minutes in the busiest week, of 3,652 of CI: leave CI as
it is.

## Current map

An edit starts `../.github/workflows/ci.yml` and cancels its run in progress. Commits lints the
title, `Gate` needs every job, and the ruleset `main-branch` requires `Gate`.

## Metrics

| Metric | Value, 35 days | Since 20 December | Read from |
| --- | --- | --- | --- |
| Runs on a commit that had one | 67 of 738 | 40 of 508 | `gh api .../workflows/ci.yml/runs?event=pull_request` |
| Started by the text alone, the title, a reopening | 58, 7, 2 | 40, 0, 0 | GraphQL: events within 12 s |
| Edits within 2 minutes of the run before | 48 of 65 | 34 of 40 | the same |
| Wait lost: the run cancelled, or the one after an ended run | 50 minutes | 29, of 3,652 of first attempts | `created_at`, `updated_at` |

## Threat model

- Asset: the verdict of `Gate`, our only check before the auto-merges of the bots.
- The hole: a required check passes as `success`, `skipped` or `neutral`, and only the last run
  of each workflow on the commit counts (`github/docs`). So a `Gate` skipped on `edited`, or green
  on skipped jobs, covers a red one, or one still running.
- Today it is closed: an edit runs every job, and `Gate` fails on a skipped one.

## Target architecture

ADR 0023 holds; proposal 1 keeps it.

## Scorecard

Feedback speed 3; the others not assessed.

## Proposals

### 1. A workflow of its own for the title, required on `main`

- Drivers: no red merges (principle 11); no broken title enters `main`; less wait; few parts
  (principle 10).

| Option | No red merges | No broken title | Wait | Parts |
| --- | --- | --- | --- | --- |
| Status quo | yes (verified) | yes, once its run starts (verified) | 29 minutes a week | none |
| A: `title.yml`, required | yes (documented) | the same (documented) | none | a workflow, its rules, a setting |
| B: A, not required | yes | no | none | a workflow, its rules |
| C: on `edited`, `Gate` copies the full run | as good as its script | yes | none | a runner held up to an hour |
| D: on `edited`, a commit status `Gate`; it and the check must pass | yes (documented) | not until it arrives (inferred) | none | a token that writes, two `Gate` |
| Jobs skipped in `ci.yml` | no: the hole | yes | none | an `if` for each job |

- A, if the reruns must go: the job `Title`, with no `if`, at each opening, push and edit, and an
  `alert` for the bots; `ci.yml` loses `edited` and `task lint:title`; `tools/maps` compares both
  triggers and that job, and wants `Title` required in `../.github/settings.json`.
- The status quo wins today: A adds a job to each push and a setting, for 4 minutes a day. D
  needs no setting, but fails open.
- Effort S, two-way: undo the setting, then the commit.

## Next

- Free: write title and text before opening. It saves half: the 6 later edits cost as much as the
  34 early ones.
- Measure again past an hour a week.

## To decide

1. For the user: may `main` also require the check `Title`? Recommended: not now. Answer:
   PENDING; `manager-sessioni-claude` leaves CI as it is until then. After a yes:
   1. `/devops-implementa claude_docs/reports/devops/2026-12-27-an-edit-of-a-pull-request-runs-all-of-ci-again.md 1`.
   2. `Title` green there, before the merge, the owner adds that check alone; other pull requests
      wait for an update:

      ```bash
      rule=repos/andreaaazo/monad/rulesets/27803603
      gh api "${rule}" --jq '(.rules[] | select(.type == "required_status_checks").parameters.required_status_checks) += [{"context": "Title", "integration_id": 15368}] | {name, target, enforcement, bypass_actors: [], conditions, rules}' >/tmp/main-branch.json &&
        gh api --method PUT "${rule}" --input /tmp/main-branch.json
      ```

   3. After the merge, `task settings:check` exits 0, once `strict` is back: GitHub has it off
      since 27 December, the file on.

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 108664 tokens, 3 minutes.

### Brief

You are an independent critic of a focused DevOps audit of the monados project (a NixOS flake in a monorepo on GitHub, `andreaaazo/monad`). Find what is wrong. Each finding with evidence anyone can rerun.

The work, whole: the last commit of the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/edited-checks-the-title-alone` (`git show HEAD`), that is:
- the report `monados/claude_docs/reports/devops/2026-12-27-an-edit-of-a-pull-request-runs-all-of-ci-again.md` ("Independent critique" and the answer of "To decide" are still PENDING: not a finding);
- one line each in `monados/claude_docs/topics/ci.md` and `monados/claude_docs/topics/ci/slices.md`.

What was asked, in short: a change of the title or text of a pull request should run again only the check of its title, not all of CI (`.github/workflows/ci.yml`, type `edited`), and a required check skipped by a condition must still count as passed, also for the auto-merges of Renovate and of the benchmarks, proved on what GitHub documents. The session found that it needs a change of a ruleset, which only the user may decide, so it was asked for a short report instead: the hole with its source, the numbers, the roads, an advice, and the one question for the user with the command that follows a yes. No ADR, no change of CI.

The bar, read each first:
- `monados/CLAUDE.md`, then `monados/claude_docs/principles.md`, whole;
- `monados/claude_docs/README.md` ("Reports", "Limits", "An argued choice") and the section "Report" of `monados/.claude/skills/devops-analizza/SKILL.md`;
- `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/ci/github.md`, `monados/claude_docs/topics/ci/alerts.md`, and ADR 0023 in `monados/claude_docs/decisions/`;
- `.github/workflows/ci.yml`, `.github/settings.json`, `scripts/settings`, `scripts/ci/auto-merge`, `tools/maps/templates/workflows.tmpl`.

The records behind the numbers, to rerun them: in `/home/andreaaazo/.claude/jobs/81b57f9c/tmp/edited`, `runs.tsv` (every CI run of a pull request: id, commit, branch, conclusion, created, updated, attempt, actor), `prs.json` (every pull request with the edits of its text, its renames, reopenings and changes of base), `table.py` (run it there with `/usr/bin/python3 -I table.py`), `rest.json` (the OpenAPI description of GitHub at the commit the report names), and `draft-a.patch` (a first draft of option A, never committed: read it only to judge whether A would do what the report says). GitHub itself read only, with `gh api` (GET alone), and its docs through `gh api repos/github/docs/contents/...?ref=4810584fb4e8cbac9a162cda0bdcad0b35de0dea`.

In particular: is each claim on GitHub what its docs say at that commit, and is the hole real as written? Are the numbers right, and does "wait lost" measure what it says? Is a road missing, or judged wrongly, above all one that needs no setting? Does the advice follow from the matrix? Are the commands of "To decide" right and safe, run in that order, from where they say? Do the two changed lines of the docs say what the code does?

Limits: change no file of any repository and delete nothing anywhere; no WebFetch; no `task check`, `task verify` or `task test:unit`, no virtual machine, nothing over two minutes; on GitHub only read, never rerun, cancel, comment, edit or change a setting. A trial goes in `/home/andreaaazo/.claude/jobs/81b57f9c/tmp/edited/critic`. If a command asks for a permission, leave it. Reply in at most 400 words, in the shape of your definition, the minor findings dropped first.

### Reply

- Given: commit `0f5019c5` (report and two doc lines), the bar, the records. Not given: any run of A or of the hole on GitHub. Your "I cut it with your findings" noted; length is not a finding. This reply runs past 400 words, to keep every important finding.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The `PUT` of "To decide" sends the whole ruleset from the file, but GitHub has drifted from it: strict is `false` live and `true` in the file. The command would silently turn strict back on, and `settings:check` would then exit 0 and hide it. | blocking for the command, not for the advice | `gh api repos/andreaaazo/monad/rulesets/27803603`: strict `false`. Its `/history`: `true` on 16 December, `false` from 2026-12-27 00:43 +01:00, last edit 03:58. `.github/settings.json` on `main`: `true`. No `task settings:check` comes before the `PUT`. | verified; who wanted the drift is unknown | GitHub and the file equal again, and a check that must exit 0 on the old file before the `PUT` |
| 2 | The order leaves a gap. After the merge `ci.yml` no longer lints the title and `Title` is not yet required, so a broken title can enter `main`. Settings, which runs on that merge, also goes red until the `PUT`. | important | Report lines 98-100; `settings.yml:78-83`; `github.md`, "The file": the owner changes GitHub first, then commits the file | inferred from the files | Requiring `Title` before the merge, once that pull request shows it green; the others then wait for an update |
| 3 | A road that needs no ruleset change is missing: on `edited`, a separate workflow posts the title's result as a commit status named `Gate`, beside the check `Gate`. | important | `troubleshooting-required-status-checks.md` at `4810584f`, the page the report cites: "If a check and a commit status have the same name, both must pass when that name is required"; it also suggests statuses, with `statuses: write` | documented; that it satisfies the pinned app 15368 is inferred, not tried | A trial where a red status `Gate` does not block, or a rejection by driver, such as the write token |
| 4 | "A minute and a half a day" averages over 35 days and hides the rise: the last week lost 28.6 minutes, about 4 a day, against about 21 in the four weeks before. | important, since the advice rests on it | `table.py`: 49.8 in all, 28.6 since 20 December, 40 of the 65 edits | reproduced | A reason why that week is not typical |
| 5 | The free cure is oversold: since 20 December the 34 edits within 2 minutes cost 14.1 minutes, and the 6 later ones 14.5, so writing the text first saves about half. | minor | `cost.py`, "within 2 min" and "later than 2 min" | reproduced | A different split |
| 6 | `ci.md` says that skipping jobs lets a red pass, but today's `Gate` fails on a skipped job: the hole also needs `Gate` skipped or loosened, as report lines 42-44 say. | minor | `ci.yml`, job `gate`: `contains(needs.*.result, 'skipped')` | verified | none |

One minor finding dropped: "40 in a week" in `slices.md` is a dated number, which `README.md`, "Writing", keeps in reports.

- Runner-up: A. All 40 edits since 20 December changed only the text, which no check reads, yet each reran everything. A removes that whole cost, on documented behaviour, and is two-way. If the last week is the new normal, the wait reaches 2 hours a month, before counting runner minutes, which the report does not measure.
- Right as it is:
  - The hole is real as the report words it: `skipped` passes, and only the latest check suite of each workflow counts, both on the cited page. Untried, as it says.
  - A keeps `Gate` valid after an edit, by the same rule.
  - 738 runs, 67, 58, 7, 2, 48 of 65, 50 and 29 minutes, 7.0 and 14.3 all reproduce.
  - "Wait lost" measures what it says; one run is counted twice, 0.7 minutes.
  - Ruleset id 27803603 is `main-branch`; strict is the only difference from the file.
  - "Not now" still follows from the matrix, if 3 is answered and 4 corrected.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the command adds `Title` alone to the ruleset GitHub has | its reading half against the live ruleset: `diff` shows the new check only | `bar:` `/devops-implementa`, "Settings left to the user": "The command of a setting changes that setting alone, from what the forge has now, never the whole from the file." |
| 2 | Accepted: the setting before the merge | `../.github/workflows/settings.yml` starts on a change of the file | `held:` `claude_docs/topics/ci/github.md`, "The file" |
| 3 | Accepted: it is road D, rejected | the page it cites; no status, no block | `work:` a road named by the page already cited |
| 4 | Accepted: both windows are given | `table.py`: 28.6 of 49.8 minutes since 20 December | `work:` a mean over a rising week |
| 5 | Accepted: "saves half" | 14.1 and 14.5 minutes | |
| 6 | Accepted: `ci.md` names a skipped `Gate` | `../.github/workflows/ci.yml`, job `gate` | |
| 7 | Accepted, from the rebuttal: the command writes `bypass_actors: []`, as the file has it | `/history` of the ruleset: a bypass opened and closed on 27 December | `held:` `claude_docs/topics/ci/github.md`, "The rulesets": "no bypass" |

- For the user, through `manager-sessioni-claude`: the line of finding 1. Answer: PENDING.

### Rebuttal

Sent:

All six findings are accepted, and the dropped one too; HEAD is now `99401754` (`git diff 0f5019c5 99401754`).

- Finding 1, blocking: the command no longer sends the file. It reads the ruleset GitHub has now, adds the check `Title` alone, and writes that back, so nothing else changes. Its reading half was run, and `diff` against the live ruleset shows only the new check. `strict` stays as it is, and the report says that `task settings:check` exits 0 only once it is back.
- Finding 2: the owner runs it with `Title` green on its pull request, before the merge.
- Finding 3: the commit status is road D, rejected because it fails open: until the status arrives nothing blocks the merge.
- Finding 4 and 5: the week and the 35 days stand side by side, and the free habit "saves half".
- Finding 6 and the dropped one: both lines of the docs are reworded.

Is finding 1 closed, and does the new command or its order open something new? Withdraw it, or keep it with new evidence anyone can rerun. Same limits: on GitHub read only, never run the `PUT`. At most 150 words.

Received:

**Finding 1: withdrawn.** I reran the read half: `diff` against the live ruleset shows only `Title` added, and `strict` stays `false`. All six writable fields are sent.

**New, important, a small fix:** the command writes back whatever bypass it reads. `/history` of ruleset 27803603 shows an admin bypass (`actor_id` 5, `always`) opened and closed six times on 27 December, for 4 to 9 seconds each. A read inside such a window, followed by the `PUT`, would leave `main` bypassable until `task settings:check`, which your step 3 runs only after the merge. Fix: stop unless `bypass_actors` is `[]`, join the two commands with `&&`, and rerun the `diff` just before the `PUT`. Refuted by: that guard in the command.

**Minor:** 3,652 minutes counts the 491 first attempts, while the row above says 508 runs.

**Findings 2 to 6: closed.** Before the merge is the right order. D's rejection holds as inferred. A has a similar gap until its new run registers, probably shorter; say so.

## Sources

- `github/docs` at `4810584f`:
  `content/pull-requests/how-tos/merge-and-close-pull-requests/troubleshooting-required-status-checks.md`.
- `github/rest-api-description` at `f95a7945`: `PUT /repos/{owner}/{repo}/rulesets/{ruleset_id}`.
- Not verified: the hole, A and D on GitHub.
