<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of Renovate after its own merges, 2026-12-22

- Skill: /devops-implementa
- Commit read: `1918c30`, on `06ddb70` of `main`, in the worktree `ci-red-disks-server`.

## Approved

- Action 2 of `claude_docs/reports/incidents/2026-12-22-monados-red-on-main-disk-unplug.md`,
  with the mitigations of its "Risks", decided by the user in ADR 0053.
- Level: full, because the job Renovate holds the key of `monad-deps`, which can change the
  workflows (`claude_docs/critique.md`).

## Proposals

Action 2: done. A two-way door.

| Part | Files | Proof |
| --- | --- | --- |
| A push to `main` starts Renovate, and its job skips one that `monad-deps[bot]` did not send | `../.github/workflows/renovate.yml` | only on GitHub: "Checks" |
| No waiting run is dropped, by `queue: max` | the same, and `../tools/checks/config/github/actionlint.yaml`: actionlint 1.7.12, the latest, does not know the key | red without the exception (`checks:github:check`), green with it |
| Five rules: the triggers, the group, the `if`, the keys of the job, no `if` or `continue-on-error` in a step | `../tools/maps/templates/workflows.tmpl`, the usage of `../tools/maps/scripts/docs` | the breaches below |
| The map, and what an owner sees after a merge | `../CONTRIBUTING.md`, the description of the lock file maintenance in `../.github/renovate.json` | `docs:check` |
| The docs | `claude_docs/topics/ci/renovate.md`, `github.md`, `alerts.md`, ADR 0053 | their budgets |

- The breaches, each in a scratch copy with `../tools/maps/scripts/docs --check`: exit 0 on
  the file as it is, and 65, with the message that says what to put back, for each of the
  thirteen:
  - triggers: `push` removed, `schedule` removed, `pull_request` added, a second branch, a
    `paths`;
  - group: `queue` removed, `cancel-in-progress: true`;
  - `if`: its filter removed, `github.actor` in place of the sender, cut short;
  - the rest: an `if` on the step that runs Renovate, `continue-on-error` on that step, and
    on the job.

## Settings left to the user

None. The policy `monad-events` already allows `push`, and the environment `monad-deps`
admits `main` alone; both read with `gh api` and in `../.github/settings.json`.

## Checks

- The fast checks: green. The first run was red, on `queue`, unknown to actionlint.
- The unit tests: green, 195 of 195 of the Nix ones, and those in Go and Python. They ran
  before the fixes of the critique, which touch none of their code.
- Only GitHub can show the rest, in this order:
  1. The merge of this change, by the owner: a run of Renovate on `push`, `skipped`.
  2. A start by hand, or the cron: #169 or #187 is rebased and merges.
  3. That merge: a run on `push` that ends `success` and rebases the other. If it ends
     `skipped`, the sender is not `monad-deps[bot]`, and only the cron is left.
- To read it: `gh run list --workflow renovate.yml --event push`.

## Verified

- `main` has not moved since the postmortem; #169 and #187 are still `BEHIND`.
- The events of GitHub name `monad-deps[bot]` as the actor of the pushes `fdd264d` and
  `0db1925`, two auto-merges of 2026-12-19: the nearest proof of the sender.
- zizmor names `github.event.sender` as the safe context for the events with no author of
  their own; for `push` it names none, and refuses `github.actor`.
- Not verified: the `sender` itself. GitHub documents that it can be `ghost`: the run
  would then be skipped, a failure on the safe side.
- The branch `worktree-dtcg-reader` changes other lines of `renovate.yml` and of two docs.

## Way back

- Revert the change: Renovate waits for the cron again, and nothing else is left behind.
- To stop it at once: `gh workflow disable renovate.yml`, by the owner.

## Independent critique

- Level: full, because the job holds a key.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 5 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 104939 tokens, 2 minutes.

### Brief

You are given a change to the CI of the monorepo `monad`, whose project `monados` is a NixOS flake. Reply in at most 400 words, in the shape your definition gives.

#### The work
In the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-red-disks-server` (paths below start there), not yet committed: `git diff` and `git diff origin/main`, copied in `/home/andreaaazo/.claude/jobs/37ee8eed/tmp/increment.diff` and `whole.diff`. This change is `increment.diff`: `.github/workflows/renovate.yml`, `tools/maps/templates/workflows.tmpl`, `tools/maps/scripts/docs`, `tools/checks/config/github/actionlint.yaml`, `CONTRIBUTING.md`, and in `monados/claude_docs/` the ADR `decisions/0053-*.md` and the topics `ci/renovate.md`, `ci/github.md`, `ci/alerts.md`. The rest of `whole.diff` is an earlier commit of the same branch, a postmortem already reviewed: read it only as context.

#### What was approved
Action 2 of `monados/claude_docs/reports/incidents/2026-12-22-monados-red-on-main-disk-unplug.md`, with its "Risks", and ADR 0053, decided by the user: Renovate starts again after each of its own merges into `main`; an assertion of `tools/maps` on that trigger, seen to fail without it; `task docs`; the doc. Nothing else was approved.

#### The bar, read first
- `monados/CLAUDE.md`, `monados/claude_docs/principles.md`, `monados/claude_docs/sources.md`.
- `monados/claude_docs/topics/ci.md` and its parts in `monados/claude_docs/topics/ci/`, `monados/claude_docs/topics/release.md`, and the ADRs in force of the area `ci` by `monados/claude_docs/decisions/README.md`, 0023 and 0053 among them.
- "Rules of this repo for CI/CD", "Built to last" and "Prove it" of `monados/.claude/skills/devops-implementa/SKILL.md`.
- "Limits" and "An argued choice" of `monados/claude_docs/README.md`.

#### The question
Find what is wrong. Each finding with evidence anyone can rerun. Start with the fidelity of the docs: read the doc of each path first, write what it says the change does, then find where the code does otherwise. Then the behaviour on GitHub: which event starts what, who the sender is, what the concurrency group does with skipped, waiting and long runs, whether a chain of runs can fail to end or can stop short, what the key of that job is exposed to now, what `alert` does on a skipped or failed run, what happens to the pull requests of others. Then the new rules in `workflows.tmpl`: which breach of what they guard still passes? Try your own in a scratch copy. Is anything done that was not approved, or approved and not done?

By words: no `WebFetch`, no long test, nothing written in any working tree (a scratch copy goes in a folder of your own under `/home/andreaaazo/.claude/jobs/37ee8eed/tmp/`; `tools/maps/scripts/docs --check --commitlint <copy>/tools/commits/scripts/lint` runs there in a second, in a Git repository, with `MISE_TRUSTED_CONFIG_PATHS=<copy>`), and nothing written on GitHub: `gh` only to read.

### Reply

Given: both diffs, the bar and read access to GitHub. Not given: the author's proofs. No verdict was suggested to me. Nothing blocking or important found.
Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The new rules hold the start, not its effect: a push run that never launches Renovate, or whose red never reaches `alert`, still passes. | minor | In a copy, `if: github.event_name != 'push'` on "Run Renovate", then `continue-on-error: true` on the job: `docs --check`, actionlint (without ShellCheck) exit 0, zizmor output unchanged | reproduced | any of the three going red |
| 2 | The first assertion says "on its schedule" but never compares the cron; only the map does, and `task docs` redraws that. | minor | `41 3 * * *` gives only "not in line: run task docs"; `workflows.tmpl` compares the keys of `on` and `push` | red reproduced, redraw inferred | an assertion naming the cron |
| 3 | If `sender` is `ghost`, the feature is off with no red: runs are skipped, so `alert` is too, and someone must remember the command in "Open points". | minor | `github/docs`, `webhook-events-and-payloads.md`, "The `sender` property"; `alert` needs `failure()` | inferred | the first auto-merge starting a run that is not skipped |
| 4 | `CONTRIBUTING.md` says Renovate "updates the next one"; it updates every open branch that is behind, as `renovate.md` says. | minor | Run 50969412653 updated `dependencies` and `github-actions`; `rebaseWhen: behind-base-branch` | verified | a run rebasing one of several |
| 5 | Unapproved trims in `renovate.md` drop a fact: that 45.15.x was already older than 7 days, which is why Renovate 45 pending is odd. | minor | `increment.diff`, last hunk of `renovate.md` | verified | that fact kept elsewhere in the docs |
| 6 | `renovate.json` still describes the flake refresh as "on every run, every hour", though runs now also follow merges. | minor | `.github/renovate.json`, rule `lockFileMaintenance` | verified | none expected |

One more minor left out: an unwrapped line in `renovate.md`.

- Runner-up: starting after every merge needs no `sender`, so finding 3 disappears, and no foreign merge stops the chain; it costs more runs and puts the owner's pull requests behind.
- Right as it is:
  - Removing `push`, removing `queue`, or changing the sender each fails with a message that says the fix.
  - `queue: max` with `cancel-in-progress: false` is valid, and holds 100 waiting runs (`github/docs`).
  - zizmor does refuse `github.actor` here (`bot-conditions`), and accepts the new `if`.
  - The actor of run 51053342987 is `monad-deps[bot]`.
  - Chain: a run that merges nothing starts nothing; a merge during a run waits its turn; one stopped by another's merge waits for the cron, as documented.
  - Key: only a push to `main` sent by `monad-deps` newly reaches it; a skipped job takes no environment.
  - `alert` is skipped with a skipped job, and runs on a failed one.
  - Others' pull requests: their merges start only a skipped run.
  - Approved and done: trigger, assertion, map, docs; `queue: max` and its actionlint ignore follow from the approved risks.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: two rules more, on the keys of the job and on its steps | rerun, exit 0 for both breaches; now 65, with a third, `continue-on-error` on the step | — |
| 2 | Rejected: the minute is no part of ADR 0053, and a second copy of it would break principle 9; a change shows in the map, in the diff | `schedule: []`: actionlint exits 1, "section should not be empty"; no `schedule`: exit 65 | — |
| 3 | Accepted as a known risk: on the safe side, and the first merge of Renovate settles it | the section "The `sender` property"; "Open points" of `claude_docs/topics/ci/renovate.md` | — |
| 4 | Accepted: "updates the others" | the log of run 50969412653: two branches updated, one created | — |
| 5 | Accepted: the fact is back | `claude_docs/topics/ci/renovate.md`, "Open points" | — |
| 6 | Accepted: "on every run" alone | `../.github/renovate.json`, `lockFileMaintenance` | — |

- The line it left out is wrapped.

### Rebuttal

None: the rejected finding is minor.

## Sources

Read on 2026-12-22.

- `github/docs` at `6df9ab5d12`: `contexts.md`, `actions-group-concurrency.md`, and "The
  `sender` property" of `webhook-events-and-payloads.md`.
- zizmor 1.33.1: `bot_conditions.rs` and `docs/audits.md` at its tag.
- actionlint 1.7.12: its latest release, of 2026-03-30, and its open issues #654 and #657 on
  `queue`.
- The forge with `gh` 2.107.0: the activity and the events of `main`, the pull requests #169
  and #187, the environment `monad-deps`, the variables, run 50969412653.
- Tools: `task` for the checks and the maps, gomplate through `../tools/maps/`.
