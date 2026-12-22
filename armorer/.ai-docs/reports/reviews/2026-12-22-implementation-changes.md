<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the relock check, 2026-12-22

- Skill: /implementa
- Commit: read at `b26c0ad`, in the worktree `.claude/worktrees/maps-relock-check`.
- Implements: `.ai-docs/reports/reviews/2026-12-22-changes.md`, findings 1 to 11. That review, "ready with fixes", reads `.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism.md`, increment 1 of `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`.

## Agreed

- The eleven findings, in one run, since they ship in the pull request of increment 1.
- The two answers of the user in that review: the root calls each task it shares with a module, but `default` and `verify`; the test of `../tools/maps` is a work of its own.
- Level: full. A run that fixes the findings of a review has at least its level (`.ai-docs/critique.md`).

## Points

Every point is a two-way door. "Seed" is the name of its case in "The seeds" of `.ai-docs/reports/reviews/2026-12-22-implementation-changes/critique.md`, which holds each edit and can be run again. Each seed of findings 1 to 5 left the check green at `d7674dc`, by the review.

| # | State | What changed | Seeds, now red with the right message |
| --- | --- | --- | --- |
| 1 | done | `../tools/maps/templates/relock.tmpl`: only a filter that ends in `/**` covers `.mise/locks` | one star; no filter |
| 2 | done | the same: the list of commands is built from `config_roots`, `uv` first where a module has a PyPI tool, and must be equal; each command is allowed; `installTools` has `mise` | `uv` not installed, not allowed, after the lock; no `installTools` |
| 3 | done | `../tools/maps/templates/modules.tmpl`: a root task calls each shared task | `maps:lock:check`, `monad-yamlfmt:lint`, `monad-yamlfmt:test`, `commits:lint` not called |
| 4 | done | `relock.tmpl`: a `!` in `matchFileNames` is refused | an exclusion |
| 5 | done | the equal list of finding 2; `config_roots` holds no folder where git tracks no `mise.toml` (M4) | a removed module, its command left, or left in `config_roots` |
| 6 | done | both messages say what is wanted | no `description`; the short include |
| 7 | done | `../monados/claude_docs/topics/ci/renovate.md` names the globs the check reads | a doc |
| 8 | done | `../tools/maps/scripts/docs`: `core.quotePath=false` | `tools/café` in every list: green, where it was red |
| 9 | done | `../README.md`, step 2: 39 words | the step followed on a copy: green |
| 10 | done | this report keeps the edit and the wanted message of each case | — |
| 11 | done | `../monados/claude_docs/topics/ci.md`: the test is a work of its own, by `/qa-analizza` (the user decided) | a doc |

- The help of `docs` and `../monados/claude_docs/topics/ci/checks.md` say what the two templates now hold.
- Beyond the review, from the mutation trial below: three lines, for M4 to M6. M4 completes finding 5; M5 and M6 complete finding 2, whose promise is that the commands run.

## Mutation trial

A subagent, on its own copy, with the 37 seeds of that moment. Each survivor was run again here.

| # | Fault | First result | Verdict | Now |
| --- | --- | --- | --- | --- |
| M1 | the match of a file inverted | caught | — | — |
| M2 | the name of the folder taken for the name of the include | caught | — | — |
| M3 | the assertion of `mise.lock` left out | survived | accepted: a seed was missing, not a rule | seed added; the change is red on it |
| M4 | a module removed everywhere but `config_roots` and `commands` | survived | accepted, fixed | 65 |
| M5 | `workingDirTemplate` added to `postUpgradeTasks` | survived | accepted, fixed: its keys are closed | 65 |
| M6 | `RENOVATE_ALLOWED_COMMANDS` moved to another step | survived | accepted, fixed: read from the step that runs Renovate | 65 |

- What else it saw: a seed could pass for the wrong reason, so each now names its message; the message of `commits:lint` said "call it from lint" where `lint:commits` calls it, now "from one, such as lint".
- Two limits stay. A task called by two root tasks may lose one of them: the user chose "called by the root", and `checks.md` says "of any name". And no job runs the seeds: the work of finding 11.

## Surface

- None: no permission, port, secret or command is added. The check reads the same files.

## Rollout

- It takes effect at the merge to the default branch. Nothing is deployed.
- A pull request that adds or removes a module turns red until every list agrees, and the message names the list. Increment 3 meets it first.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success" (the command was run in this work).
- Roll back when Checks is red on a pull request that touches no module, no root task and no rule of Renovate.

## Checks

- The seeds, on a clone of the final code: 41 of 41, 16 s.
- The fast checks: exit 0.
- The unit tests: none in Armorer. No Go code changed.
- Nothing is left to CI alone: its job Checks runs the same `task check`.

## Verified

- On Renovate 44.257.9: `workingDirTemplate` sets the folder of every command; `allowedCommands` is empty by default.
- The words of the docs, by `wc -w`: `ci.md` 2199 of 2200, `checks.md` 1298 of 1300, `renovate.md` 849, from 854 on the default branch.
- The work merges with the default branch at `0bcdb9f` with no conflict (`git merge-tree`).

Not verified:

- Renovate was not run.
- The first live update after the merge is the first run of the relock with this check in place. The check changes nothing Renovate reads.

## Way back

- Revert the commit of the pull request. No data, no lock and no rule of Renovate changes.

## Independent critique

- Level: full, because it fixes the findings of a review at the full level.
- Critic: none in this run. The two critics of `/revisiona` read the code these fixes answer, and "ready with fixes" asks no new review (ADR 0016).
- Trials: one mutation trial, 6 faults: 2 caught, 4 survived; 4 accepted, 0 rejected, 0 to decide. Cost: 106,148 tokens, 5 minutes.
- The brief, the reply, word for word, and the seeds: `.ai-docs/reports/reviews/2026-12-22-implementation-changes/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M3 | Accepted, seed added | `tools/*/mise.lock` out of `fileFilters`: 65 | `work:` a case missing from the seeds |
| M4 | Accepted, fixed | run again: exit 0 before, 65 after | `held:` `.claude/skills/revisiona/checklist.md`, "Configuration and composition": code that re-derives what a dependency computes reads every input it reads |
| M5 | Accepted, fixed | run again: exit 0 before, 65 after | the same line |
| M6 | Accepted, fixed | run again: exit 0 before, 65 after | the same line |

- That line has failed before in this work, and its next step is already the user's: the test of finding 11. Nothing new is proposed.

### Rebuttal

- None: nothing was rejected.

## Sources

- The review and its critics' replies, at `b26c0ad`.
- `../tools/maps/`, `../.github/renovate.json`, `../.github/workflows/renovate.yml`, the root `../Taskfile.yml` and `../mise.toml`, at `b26c0ad`.
- Renovate 44.257.9, read with `curl` from its tag on 2026-12-22: `lib/workers/repository/update/branch/execute-post-upgrade-commands.ts`, `lib/config/options/index.ts`.
- mise 2026.12.11 and gomplate 5.3.1, run on scratch copies.
