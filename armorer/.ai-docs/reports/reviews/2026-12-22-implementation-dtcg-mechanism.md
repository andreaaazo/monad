<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the DTCG mechanism, increment 1, 2026-12-22

- Skill: /implementa
- Commit: read at `9e4bdc6`, the default branch; written in the worktree `.claude/worktrees/maps-relock-check`.
- Implements: `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, increment 1, with findings 10 and 19 of its review, `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`, "ready with fixes".

## Agreed

- Increment 1, the relock check: `task check` fails on a module whose lock Renovate does not write again after an update of its tools (G5, Choice 7).
- Finding 10: it also fails on a `mise.toml` that git tracks and that `config_roots` or the root `Taskfile.yml` leaves out. These two assertions stay when Renovate's own fix arrives.
- Finding 19: the help of `../tools/maps/scripts/docs`, and the docs of the CI.
- Finding 1 is met: the design is on the default branch since `9e4bdc6`.
- Level: full. A run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`). Alone, this increment is a two-way door that reaches the pipeline: normal.

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| Every module is listed (finding 10) | done | `../tools/maps/templates/modules.tmpl`, new; `../tools/maps/scripts/docs`, which passes the `mise.toml` files git tracks | two-way |
| Renovate relocks every module (Choice 7) | done | `../tools/maps/templates/relock.tmpl`, new | two-way |
| The wiring | done | `../tools/maps/config/gomplate.yml`, `../tools/maps/templates/contributing.tmpl` | two-way |
| Renovate's note deletes the check | done | `../README.md`, step 2 | two-way |
| The docs (finding 19) | done | the help of `docs`; `../tools/maps/Taskfile.yml`; `../CONTRIBUTING.md`; `../monados/claude_docs/topics/ci.md`, `ci/checks.md`, `ci/renovate.md` | two-way |

Where it differs from the design:

- **Two templates, not one.** Finding 10 made half of the check permanent. With `relock.tmpl` apart, the note of `../README.md` deletes a file, not lines of one.
- **The permission is a pattern.** The design speaks of an exact name in `RENOVATE_ALLOWED_COMMANDS`. The workflow holds regular expressions, and one already covers all of `../tools/`. The check matches each command against them, as Renovate does.
- **Three assertions more,** all under G5: one rule alone has `postUpgradeTasks`, since of two that match a file the last replaces the first; that rule has no other matcher (M1); the `.mise/locks` of a module are committed too (M3).

The proof, on scratch copies with a seeded module `armorer`. The project has no test for these templates, so each case was run by hand:

| Case | Exit |
| --- | --- |
| today; `task docs` leaves `CONTRIBUTING.md` unchanged | 0 |
| `armorer/mise.toml` not tracked by git | 0 |
| tracked, in no list | 65, `config_roots` |
| then in `config_roots` | 65, `Taskfile.yml` |
| then included | 65, `matchFileNames` |
| then in `matchFileNames` | 65, `fileFilters` |
| then in `fileFilters` | 65, the command |
| then with its command | 65, `RENOVATE_ALLOWED_COMMANDS` |
| then allowed | 0 |
| today, without the command of `tools/maps` | 65 |
| no rule with `postUpgradeTasks`, or two | 65 |
| the root out of `matchFileNames` | 65 |
| a file that two patterns match | 0 |
| no `RENOVATE_ALLOWED_COMMANDS`, or its pattern narrowed to `tools/checks` | 65 |
| a new `tools/new`: with `config_roots` alone, then with its include | 65, then 65 |
| the same, with its command: the globs and the pattern cover the rest | 0 |
| the root `mise.toml` not tracked | 65 |
| no git repository | 69 |
| step 2 of the note followed on a copy | 0 |

## Mutation trial

A subagent, on its own copy. Each survivor was run again here.

| # | Fault | First result | Verdict | Now |
| --- | --- | --- | --- | --- |
| M1 | `matchManagers` added to the relock rule | survived | accepted: the rule holds three keys only | 65; `enabled: false` too |
| M2 | a new module, not allowed in the workflow | caught | — | 65 |
| M3 | `tools/*/.mise/locks/**` out of `fileFilters` | survived | accepted: asserted for each module that has the folder | 65 |
| M4 | `docs` lists the root `mise.toml` alone | survived | accepted, open point | survives |
| M5 | the match of a file inverted | survived | accepted, open point | survives |
| M6 | the assertion of `config_roots` deleted | survived | accepted, open point | survives |

M4 to M6 weaken the check itself. No job sees them, as for every rule of `../tools/maps`: an open point of `../monados/claude_docs/topics/ci.md`, which now names the lists too. The test that would kill them is the table above, run by a task: a new level of test, a decision of its own.

## Surface

- None. The check reads files of the repository, one more list from `git ls-files`, and gives nothing a permission. Nothing Renovate may do changes.

## Rollout

- It takes effect at the merge to the default branch. Nothing is deployed.
- An open pull request that adds a module without its lists turns red once rebased: that is its purpose.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success" (the command was run here).
- Roll back when Checks is red on a pull request that touches no module and no rule of Renovate.

## Checks

- The fast checks: exit 0, 39.8 s.
- The unit tests: none in Armorer. No Go code changed.
- The title `ci(maps): check that renovate relocks every module`: accepted by `task lint:title`.
- Nothing is left to CI alone: its job Checks runs the same `task check`.

## Verified

- On the source of Renovate 44.257.9, the version the workflow pins: a command runs only when a pattern of `allowedCommands` matches it; without that, the pull request gets an artifact error; only files that `fileFilters` match are committed; `postUpgradeTasks` is not merged between rules.
- On the docs of gomplate 5.3.1: the `env` data source, `path.Match`, `data.JSONArray`.
- renovatebot/renovate#47884 is still open, so the check has its use.

Not verified, or found and not done:

- Renovate was not run.
- **A module that the root `Taskfile.yml` includes and no root task calls still passes.** Its `lock:check` and its tests would never run. Finding 10 asks for the include alone; the message of the check asks for the calls. Written in `../monados/claude_docs/topics/ci/checks.md`. Increment 3 wires Armorer by hand into each of those tasks.
- The check does not read a pattern with `!` in `matchFileNames`. None exists; written in `ci/renovate.md`.
- The default branch moved to #172 during the run. `/consegna` merges it.

## Way back

- Revert the commit. No data, no lock and no rule of Renovate changes.

## Independent critique

- Level: full, because it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics of `/revisiona` read the code.
- Trials: one mutation trial, 6 faults: 1 caught, 5 survived; 2 closed, 3 kept as an open point. Cost: 76,660 tokens, 2 minutes.

### Brief

> You run a mutation trial on a small change of a monorepo. You judge whether its checks catch faults; you do not fix anything.
>
> Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check (read only, never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, then the change: `git -C <worktree> diff --cached HEAD`. Its heart is `tools/maps/templates/modules.tmpl`, `tools/maps/templates/relock.tmpl` and `tools/maps/scripts/docs`. What they must hold: every `mise.toml` that git tracks is in `config_roots` of the root `mise.toml` and in the includes of the root `Taskfile.yml`; and Renovate relocks the root and every module of `config_roots` (`.github/renovate.json`, `.github/workflows/renovate.yml`).
>
> Your scratch copy, your own, made with `D=$(mktemp -d)`:
> - `git clone -q --no-hardlinks /home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check $D/repo`, then `git -C $D/repo apply` of the diff above (`git diff --cached --binary HEAD`), then `git config commit.gpgsign false` in the clone and commit there as the base.
> - `export MISE_TRUSTED_CONFIG_PATHS=$D`, for your process only: never run `mise trust`, never change a global setting.
>
> The project has no unit test for these templates. The test is the check itself, from the root of the clone:
> `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"` (half a second; 0 in line, 65 a rule broken, 69 a tool failed).
>
> Make six small faults of your own choice, one at a time, each from the clean base:
> 1. Three in the data that the check guards (the root `mise.toml`, the root `Taskfile.yml`, `.github/renovate.json`, `.github/workflows/renovate.yml`, or a new module tracked by git), each a mistake a person would plausibly make and that would leave a module without its relock, or unseen. Prefer subtle ones to obvious ones. Run the check on each.
> 2. Three in the logic of the change itself (a condition inverted, a value changed, a line left out, in the two templates or in what the change added to `docs`). For each, first run the check on the clean data, then on one or more seeded data faults that this logic should catch, and say whether the seeded fault now passes.
>
> Everything runs in seconds: run nothing long, no virtual machine, no `task check` of the whole repository. No WebFetch. Stop when the six are done.
>
> Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), the command run, its exit status and the message or "survived". Then, for each survivor, one line on whether Renovate or a developer would really be harmed by it, with the evidence. Then the path of your scratch copy. Report what you saw, those that go against the change included.

### Reply M

> **Result: the check caught 1 of 3 data faults. All 3 logic faults pass on clean data and then let a seeded fault through.**
>
> The command every time, from the clone's root: `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"`. The clean base exits 0.
>
> | # | Fault | Exit | Result |
> | --- | --- | --- | --- |
> | M1 | `.github/renovate.json`, relock rule: before, no `matchManagers`; after, `"matchManagers": ["mise"]` | 0 | **survived** |
> | M2 | New tracked module `armorer/`, added to `config_roots`, the Taskfile includes, `matchFileNames`, `commands` and `fileFilters`. `RENOVATE_ALLOWED_COMMANDS` still `(\\.\|monados\|tools/[a-z][a-z0-9-]*)` | 65 | "Renovate may not run env MISE_SAFE=1 mise -C armorer lock --bump: allow it in RENOVATE_ALLOWED_COMMANDS…" |
> | M3 | `.github/renovate.json`, `fileFilters`: `"tools/*/.mise/locks/**"` removed | 0 | **survived** |
> | M4 | `docs`: `ls-files -- ':(glob)**/mise.toml'` → `ls-files -- 'mise.toml'` | clean 0; seed A 0 | **survived**, seed passes |
> | M5 | `relock.tmpl`, `globbed`: `if path.Match . $file` → `if not (path.Match . $file)` | clean 0; seed B 0; seed C 0 | **survived**, both seeds pass |
> | M6 | `modules.tmpl`: the `test.Assert … (has $roots $module)` line removed | clean 0; seed D 0; seed A 65 | **survived**: D passes, A is still caught by the includes assert |
>
> Seeds, each exiting 65 with the right message on the unmutated logic:
> - **A:** new tracked `tools/links/mise.toml`, listed nowhere.
> - **B:** `"monados/mise.toml"` removed from `matchFileNames`.
> - **C:** `"tools/*/mise.lock"` removed from `fileFilters`.
> - **D:** `tools/links` in the Taskfile includes, but not in `config_roots`.
>
> **Would the survivors do harm?**
> - **M1: yes, as a red pull request.** The statix commit in `tools/checks/mise.toml` is updated by `custom.regex`, not `mise`, so a statix-only update would not relock. I changed that commit without relocking: `tools/checks/scripts/lock --check` exits 1, "not in line with its mise.toml". CI runs `task lock:check`.
> - **M3: yes, as a red pull request.** `tools/checks/mise.lock` names `.mise/locks/pypi-*/<version>` with a digest, and `tools/commits` has such folders too. With `pypi-reuse/6.3.0` removed, the same lock check exits 1. That Renovate commits only what `fileFilters` matches is my knowledge of it, not tested here.
> - **M4: yes, silently.** A module listed nowhere goes unseen. Root `task lock:check` names its modules by hand, so it would not see it either. The "git tracks no mise.toml at the root" assert does not help, because the root file is still listed.
> - **M5: yes, for a developer who trusts the check.** `matchFileNames` and `fileFilters` are effectively unchecked: any one pattern that does not match satisfies it. The resulting stale lock would turn `lock:check` red later.
> - **M6: yes.** `relock.tmpl` walks only `config_roots`, so nothing asks for the module's relock. It is also silent if its `lock:check` is not called from the root task, which the check's message asks for but no assert verifies.
>
> **Pattern:** M4 to M6 survive because the check only ever runs on in-line data; nothing in the project feeds it a fault. M1 and M3 are gaps in the rule itself: it reads neither other matchers on the relock rule nor `.mise/locks`.
>
> **Limits**
> - Renovate itself was not run, nor any other repository check on M1 to M6, so I cannot say whether another lint would object to them.
> - I ran `git write-tree` and `git status` in the worktree, to compare trees. These can write git metadata (a tree object, the index cache). The staged diff is still byte-identical to the one I applied, and no file was changed.
>
> Scratch copy, back on its clean base: `/tmp/tmp.WcohdcENeT/repo` (helpers `run.sh` and `reset.sh` are one level up).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | rerun: exit 0 before, 65 after; `../.github/renovate.json`, the custom manager of statix | `held:` `.claude/skills/revisiona/checklist.md`, "Configuration and composition": code that re-derives what a dependency computes reads every input it reads |
| M3 | Accepted, fixed | rerun: exit 0 before, 65 after; `execute-post-upgrade-commands.ts` of Renovate 44.257.9, which commits only what `fileFilters` match | the same line |
| M4 | Accepted, open point | rerun: exit 0 with a module in no list | `work:` the templates have no test of their own, already written |
| M5 | Accepted, open point | rerun: exit 0 with `monados` out of `matchFileNames` | the same |
| M6 | Accepted, open point | rerun: exit 0 with a module out of `config_roots` | the same |

### Rebuttal

- None: nothing was rejected.

## Sources

- The design, its review and ADRs 0016, 0017 and 0026, at `9e4bdc6`.
- `../tools/maps/`, `../.github/renovate.json`, `../.github/workflows/renovate.yml`, `../scripts/ci/cache-key`, at `9e4bdc6`.
- Renovate 44.257.9, read with `curl` from its tag on 2026-12-22: `lib/workers/repository/update/branch/execute-post-upgrade-commands.ts`, `lib/util/string-match.ts`, `lib/util/package-rules/files.ts`, `lib/config/utils.ts`, `lib/config/options/index.ts`.
- gomplate 5.3.1, read the same way: `docs/content/datasources.md`, `docs/content/functions/path.md`, `docs/content/functions/data.md`.
- renovatebot/renovate#47884, through `gh api`, on 2026-12-22: open, last updated on 2026-12-18.
- mise 2026.12.11, Task 3.55.0 and the pinned gomplate, run in scratch copies.
