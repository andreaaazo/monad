<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the schemas, copies, untested scripts and the long run, 2026-12-25

- Budget: 1900 words (the manager session, for the user, 2026-12-25)
- Skill: /devops-analizza
- Commit read: `36aa8b16`; runs up to 2026-12-25 12:10 UTC.

## Summary

Three small remedies in two pull requests. The long run needs nothing: without the network benchmark its
median stays 42 minutes. Worth the most:

1. A test for the scripts that can stop refusing in silence.
2. The TOML schemas pinned, so `task check` never changes its answer by itself.
3. A rule that holds the copied scripts equal.

## Current map

- Pull request: Checks, Commits, Lockfiles, Test, the changed slices, then `Gate`. After the merge:
  the same, Labels, and monadOS, one run at a time. Sunday and Monday: monadOS Release.
- In Checks, beside the caches of Nix and Go, only Tombi reads a site of others.

## Metrics

| Metric | Value | Window | Command | Latest report |
| --- | --- | --- | --- | --- |
| CI on a pull request | median 7.5 min, p90 12.6 | 100 green, 25 December | `gh run list` | 170 s, 247 |
| Jobs of CI on `main`, median | Test 399 s, Checks 190, List 83, Lockfiles 45, Commits 30 | 60 runs | jobs of each run | none |
| monadOS | 30 green, 6 red, 52 replaced; median 42 min, p90 46 | 90 merges since 23 December | the same | 42, 74 |
| Its longest jobs, median | disks-server 71 min (3 runs), ISO 40, disks 40, network 29 | 36 runs | the same | disks 42 |
| Merge to its first verdict | median 64 min, p90 100; a merge every 14 | the same | the same | none |
| Red to green, monadOS | at most 3 h since 24 December | 200 runs | `gh run list` | 38 h |
| Checks red by a schema | 1, a site down | 791 runs since 21 November | logs | none |
| Deployment frequency (DORA) | 5 | 90 days | `gh release list` | 4 |
| Change lead time (DORA) | median 17 h, p90 40 | 88 released of 200 merges | GraphQL | 28 h, 67 |
| Open updates | 1, red (#336) | today | `gh pr list` | 1 |

Not recorded: recovery time, rework (DORA). Ten of the 14 TOML files have a schema.

## Threat model

- As in the report of 2026-12-23.
- Two controls could fail unseen: `../scripts/settings`, which shows a ruleset turned off with a stolen
  token of the owner, and `../scripts/ci/install-mise`, whose sha256 stops a changed mise beside the keys.
  Proposal 1.
- Tombi fetches data, never code: a changed schema only turns Checks red.

## Target architecture

ADR 0023 holds, unchanged, but for two invariants: pinned, proposal 2, and loud, proposal 1.

## Scorecard

| # | Dimension | Level | Latest | Evidence | Verdict |
| --- | --- | --- | --- | --- | --- |
| 1 | Feedback speed | 3 | 3 | 7.5 min, from 170 s | its open point, 2027-01-04 |
| 2 | Correctness | 3 | 2 | slices run before the merge | proposal 1 |
| 3 | Local parity | 3 | 3 | each job runs a task | holds |
| 4 | Reproducibility | 2 | 3 | three schemas follow a `main` | proposal 2 |
| 5 | Security | 3 | 3 | no cache beside a key | holds |
| 6 | Supply chain | 3 | 3 | locks with checksums | proposal 1 |
| 7 | Governance | 3 | 3 | 10 comparisons, all green, no test | proposal 1 |
| 8 | Release | 3 | 3 | 5 in 90 days | holds |
| 9 | Operations | 1 | 1 | `nh os switch` by hand | user's decision |
| 10 | Dependencies | 3 | 3 | 43 updates merged in a month | holds |
| 11 | Cost and limits | 3 | 3 | free; a job waits 7 s | holds |
| 12 | Maintainability | 2 | 3 | 3440 lines, 1837 pure copies | proposal 3 |
| 13 | Durability | 3 | 2 | a job for each slice | holds |

No deprecation ahead touches the repo.

## Proposals

Scores 0 to 5, in order, by weight: security 3, durability 3, speed 3, reproducibility 2, essential only 2,
developer experience 2, cost 1, effort 1; at most 85.

- 1, as today: 2-2-3-3-5-2-5-5, 51.
- **1A, the silent ones**: 4-4-3-3-3-4-5-3, 61.
- 1B, all: 4-4-2-3-1-3-4-1, 49.
- 1C, `alert`, `label`, `type`: 2-2-3-3-3-3-5-4, 48.
- 2, as today: 3-2-4-1-4-2-5-5, 51.
- 2A, only the schemas Tombi carries: 4-3-5-5-5-3-5-5, 72.
- **2B, and mise and Ruff at their tags**: 4-5-4-4-4-4-5-4, 72.
- 2C, copies of the schemas here: 4-4-5-5-1-4-4-2, 65.
- 2D, `TOMBI_OFFLINE`: 4-2-5-1-3-1-5-5, 53.
- 3, as today: 4-2-3-3-3-3-5-5, 55.
- **3A, a rule that they are equal**: 4-4-3-4-3-4-5-5, 65.
- 3B, one file: 4-5-3-4-5-4-5-1, 68.

### 1. A test for each script whose fault shows nowhere

- Problem: ADR 0106 asks it when a fault leaves every job green. By reading:

| Script | Its fault | Test |
| --- | --- | --- |
| `../scripts/settings --check` | a ruleset off, Settings green each day | yes |
| `../tools/checks/scripts/`: `check` of each language, `licensing/lint` | nothing is linted; 43 updates merged alone | yes |
| `../scripts/ci/install-mise` | any mise runs beside the keys | yes |
| `../scripts/ci/alert` | of a red run of a bot, nobody is told | yes |
| `scripts/test/slice --since` | the wrong commit: no slice runs before the merge | yes |
| `../tools/commits/scripts/lint --title`, `type` | any title merges | yes |
| `scripts/test/slice` and `host`, the last loop | a red machine is green, and `stable` moves | open: "Next" |
| `label`, `raise-open-files`, `renovate-constraints`, `cache-key`, `lock --check` | red elsewhere, or harmless | no |

- Choice, A, in the shape of `test_auto_merge.py`, the real `gh` against a false GitHub. Settings: one changed
  ends 1, a token that sees too much 65, no answer 69.
- Alert: the first red opens an issue, the second comments it, a refusal ends 69. Linters: a bad
  file each, refused; a language with no row fails.
- Tried: a bad file in ten languages, not C++, a bad title, other bytes for mise: all refused.
- Runner-up, 1C, holds two that do little harm, and no gate. Wrong if none is red by 2027-03-25.
- Effort M, about 560 lines, the least serious cut past 1000; low risk; undo: revert. Works when a fault put
  in each script, one at a time, turns `task test:unit` red.
- Touches: `../scripts/`, `../tools/checks/scripts/`, `../tools/commits/scripts/`, `scripts/test/`,
  `topics/ci.md`, `topics/ci/slices.md`.

### 2. The TOML schemas are pinned

- Problem: with no network and no cache, `task check` and `task fmt` end 1 at once; with a cache of any age
  they pass. CI never has one: red once, run 51637297841.
- Worse, the schemas follow the `main` of others: that of mise changed 100 times in a month, and a
  deprecation there is a red here.
- Choice, B, 11 lines in `../tools/checks/config/toml/tombi.toml`: the catalog
  `tombi://www.schemastore.org/api/json/catalog.json`, which moves with Tombi, and a `[[schemas]]` for
  `mise.toml`, `v2026.12.11/schema/mise.json` of jdx/mise, and for `ruff.toml`, `0.17.8/ruff.schema.json` of
  astral-sh/ruff, both on `raw.githubusercontent.com`.
- A regex manager of `../.github/renovate.json`, about 12 lines, moves both with the tools. Tried in scratch:
  14 files green, then with no network; the regex finds both.
- Corrected by the implementation: each run of CI needs GitHub; its first red is for 2C. What goes:
  the schema of the `.codex/config.toml` of Armorer. Four other files have none today.
- Runner-up, 2A, equal in points, is one line and no network, but turns off nine schemas of ten, and mise only
  warns of an unknown key. 2D, with no cache, validates nothing and is green.
- Effort S; low risk; undo: revert. Works when a wrong `mise.toml` and a wrong `ruff.toml` are refused with an
  empty cache, then with no network: not run here.
- Touches: those two files, the usage of `toml/lint`, `topics/ci/checks.md`.

### 3. The copies of `bootstrap`, `lock` and `outdated` are held equal

- Problem: 21 files, no check. One text for each kind of module, but `lock` of monados: 12 lines from that of
  `../tools/checks`, none needed: the usage, and `.mise/locks`, copied only where it exists.
- Choice, A: six lines in `../tools/maps/templates/modules.tmpl`: each is, byte for byte, that of
  `../tools/maps`, or of `../tools/checks` when the module has a `flake.nix`; two faults in `test_docs.py`;
  `scripts/lock` takes that text.
- Tried in scratch: red on that file, then green, 0.3 s. The three of the root, which say `root_dir`, stay out.
- Runner-up, 3B, scores more, 2900 lines fewer, but is about 4000 changed lines, four pull requests, for a
  drift that never hurt. It wins when all the copies must change again.
- Effort S, about 40 lines; low risk; undo: revert. Works when a changed copy turns `task maps:check` red.
- Touches: `../tools/maps/`, `scripts/lock`, `topics/ci/checks.md`.

## Next

- ISO and disks set the long run; both shorter save about 8 minutes. In 1 run of 36 Propose of network made it
  4 longer.
- `disks-server` made the last three 71 minutes; #338 promises 38, unseen on `main`: read run 51782540275 or
  the next. Past 42, `/perf-analizza disks`.
- The last loop of `test/slice` and `test/host` has no test: it needs KVM in the job Test.
- `task outdated`, 1036 lines, does what Renovate does: to remove, on the user's yes.

## Already the best

- One run of monadOS at a time (the user decided): a replaced merge is tested by a later one.
- The network benchmark stays in monadOS: free.

## To decide

Answered by the manager session, for the user, 2026-12-25. No one-way door. The long run: agreed.

- TOML, 2A or 2B? Recommended and answered: 2B, proved as in "Works when", with a line in the doc on the files
  left with no schema.
- Copies, 3A or 3B? Recommended and answered: 3A; a line that proves needed is allowed by name.
- Scripts, 1A or 1C? Recommended and answered: 1A; the last loop stays open, with no KVM in Test.
- Order: 2 and 3 with this report, at the full level, then 1.
- A line for `.claude/skills/devops-analizza/SKILL.md`, phase 5, after "Give its effort": "- A trial of a check
  shows what it still refuses, never only the files of today, which pass when it checks nothing."
  Recommended: add. It waits for the user in person.

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 143498 tokens, 2 minutes.

### Brief

You are an independent critic of a DevOps audit, with a focus, of the CI of a monorepo (monados, a NixOS flake, and its tools). Find what is wrong in its measures, its threat model and its three proposals, and in its answer that the long run needs nothing. Each finding with evidence anyone can rerun.

The work, whole: `/home/andreaaazo/.claude/jobs/e224b92d/tmp/draft.md`. "To decide" is empty on purpose: it is filled after your reply.

The repo, clean at commit `36aa8b16`: the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-schemas-scripts-tests`; the project is in `monados/`, and paths of the draft start there.

The request of the user, in short: a strict analysis of four points. 1, `task check` reads the TOML schemas from the network: what breaks without it, and the smallest remedy. 2, `bootstrap`, `lock` and `outdated` are copied in several modules with no check: one file, or a check that they are equal. 3, `alert`, `label`, `type` and other scripts of CI have no test: which really matter, that is, whose fault passes in silence. 4, the network benchmark on `main` takes about 28 minutes and the long runs queue: where the time goes, measured, without losing a test. For each: the measure, the smallest remedy, the lines. "Nothing to do" is a valid answer. At the end one list by value, at most two pull requests.

The bar, read first and whole: `monados/CLAUDE.md`, `monados/claude_docs/principles.md`, then the ADRs in force of `ci`, `scripts` and `release` by `monados/claude_docs/decisions/README.md`, above all 0023 and 0106 (0050, 0054, 0056, 0057, 0073, 0092 beside them); `monados/claude_docs/topics/ci.md` and its parts `ci/checks.md`, `ci/alerts.md`, `ci/slices.md`; `monados/claude_docs/critique.md`. A pull request holds at most 1000 changed lines. What the user decided is a constraint, never a defect.

Read at least: `scripts/settings`, `scripts/ci/*`, `tools/checks/scripts/toml/*`, `tools/checks/config/toml/tombi.toml`, `tools/checks/scripts/{go,yaml,github,licensing}/check`, `tools/commits/scripts/{lint,type}`, every `scripts/{bootstrap,lock,outdated}`, `tools/maps/templates/modules.tmpl`, `tools/maps/scripts/test_docs.py`, `.github/workflows/*.yml`, `.github/actions/setup/action.yml`.

The raw facts are in `/home/andreaaazo/.claude/jobs/e224b92d/tmp/`: `gate.py` with `monados-runs.json` and `jobs/` (monadOS), `cij/` (jobs of CI on `main`), `ci1000.json`, `log/` (the red Checks), `tombi-net.sh` and `tombi-cfg.sh` (Tombi with no network), `rule.py` (the rule of proposal 3). Verify what you use. You may read GitHub, read only, with `gh` (`andreaaazo/monad`, and the sources of the tools at their pinned tag).

The question: find what is wrong. Are the measures right, and do they prove what they are used for? Is the table of the silent scripts right, script by script: is one called loud that is silent, or silent that is loud? Does each remedy do what it says, and is a smaller or better one missing? What does each lose without saying it? Does any break an ADR, a principle or a choice of the user? Is the answer on the long run right?

Limits: no `WebFetch`, no long test, no virtual machine, no benchmark, no whole `task check` or `task test:unit`; any trial that may not end under `timeout 60`; nothing written in any working tree, trials only in a new folder made with `mktemp -d`. Run git only from that worktree. Reply in at most 400 words, in the shape of your definition.

### Reply

- Given: the draft, the repo at `36aa8b16`, the raw facts and the bar. Not given: the author's verdict, or the denied TOML fault trials, which I did not redo. This reply runs past 400 words because no important finding may be dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | 2A turns off almost all schema validation: Tombi carries only the Cargo, PyProject and Tombi schemas, so of our 14 files only `tombi.toml` keeps one. The green trial therefore proves little, and 2B is rejected for the same fault, "validates nothing, and is green". | important | tombi v1.12.0, `www.schemastore.org/api/json/catalog.json`: three entries; the networked run cached the mise, Ruff and Codex schemas (`tombi.yTFh/a`) | verified | an embedded schema that matches `mise.toml` |
| 2 | The stated loss of 2A is too small. It omits the `deprecated = "error"` check on mise and Ruff files, and "mise still warns" is a warning that turns no job red (principle 11). No scoring criterion counts lost validation, so 80 against 62 misleads. | important | `tools/checks/config/toml/tombi.toml`, `[schema.lint.rules]`; mise `unknown_key.rs` words a warning | verified; "no job red" inferred | a job that fails on a mise warning |
| 3 | An option is missing: `[[schemas]]` with raw URLs at the pinned tags. It keeps validation and stops the drift with no 750 KB copy, but still needs the network on a cold cache and a Renovate rule. | important | `schema/mise.json` exists at `v2026.12.11`, `ruff.schema.json` at `0.17.8`; Tombi's `json-schema.mdx` documents raw URLs in `[[schemas]]` | verified, not run | Tombi refusing those URLs |
| 4 | "The four silent ones" leaves out `monados/scripts/` without saying so. If `test/slice` loses `failed=1`, or compares the wrong commit, the slice tests go green, and that green moves `stable`. | important | `monados/scripts/test/slice`, `list_since` and the final loop; `topics/ci/slices.md`, "Open points": "in silence"; no `test_*.py` names it | verified by reading | a test that turns red on either fault |
| 5 | "The network benchmark is never on the critical path" is false. In run 51741016601 its Propose ended at 46.0 minutes, and Propose of disks started only then; ISO had ended at 42.4. `gate.py` misses it, because dropping network leaves the delayed disks job. | important | `jobs/51741016601.json` | verified | disks' Propose delayed by something else |
| 6 | "By 12 minutes at most" is wrong: the script prints 34.0 without ISO and disks, against 42.0, so about 8. The draft stops at network's Measure (29) and forgets its Propose. | important | `python3 gate.py`, "also w/o ISO" | reproduced | a median floor of 30 |
| 7 | "Needs nothing" and "the same 42 minutes" describe the past: the last three finished runs took 71 to 72 minutes. The answer rests on the 38 minutes of #338, estimated and never seen on `main`. | important | `span.py`; body of #338, "Not verified" | verified | a finished run after #338 near 42 |
| 8 | The table mixes two criteria. ADR 0106 asks only whether a fault is silent, and commit `lint` that accepts everything is as silent as a linter that lints nothing. `lint --title` is the same script, so not a second check. | important | `tools/commits/scripts/lint`, `lint_title` | verified by reading | another check that refuses a bad header |
| 9 | The linter table is under-tried and misses REUSE: `licensing` has only `lint`, outside `*/check`. The six languages tried exclude Go, YAML, GitHub and C++, so "0.3 s at most" does not cover Go. | minor | `tools/checks/scripts/licensing/`; `lint.*.out` | verified | trials of those four |

One minor finding dropped.

- Runner-up: 2C, or finding 3, keeps the strict check the repo has today. One red in 791 runs is a weak reason to drop it.
- Right as it is:
  - The weighted sums, the 3440 and 1837 lines, and 30 green, 6 red, 52 replaced all recompute.
  - Tombi with no network and no cache fails; with a cache of any age it passes.
  - `install-mise`, `settings` and `alert` deserve tests.
  - 3A does not break Armorer's choice: its doc already says the copies are byte for byte.
  - 3B is rightly refused on the size limit.
  - zizmor runs `--offline`.

### Verdicts

The options of proposal 2 had other letters in the draft: its 2B is 2D here, and 2B here is finding 3.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: 2A is the runner-up | the three entries of the catalog, read; nine of ten schemas go | `bar:` the line of "To decide"; its case, this trial of 2A, green on files that nothing checked |
| 2 | Accepted: 2A scores 72, not 80, and its loss is said | 75 `deprecated` in the schema of mise at its tag, 53 in that of Ruff | `held:` `claude_docs/principles.md`, principle 15, "the fast checks fail on one" |
| 3 | Accepted: it is 2B, chosen | run: both schemas at their tags, 14 files green | `held:` `.claude/skills/devops-analizza/SKILL.md`, "List every real option" |
| 4 | Accepted: `--since` is in proposal 1, the last loop in "Next" | `test/slice`: it refuses to start without `/dev/kvm`, which Test does not open | `held:` `claude_docs/topics/ci/slices.md`, "Open points" |
| 5 | Accepted: 1 run of 36, by its Propose | the last job of each run, counted | `work:` the Proposes of a run wait in one line |
| 6 | Accepted: about 8 | `gate.py`: 34.0 against 42.0 | `work:` a number of the draft that its own script denied |
| 7 | Accepted: the 71 minutes are in the metrics, and the run to read in "Next" | three runs, 71.1 to 71.5 | `work:` #338 merged an hour before |
| 8 | Accepted: one criterion, and the title has its test | run: a bad title ends 3 | `held:` `claude_docs/decisions/0106-a-script-whose-fault-shows-nowhere-has-a-test-that-breaks-it.md`, "leaves every job green" |
| 9 | Accepted: three of the four tried, and `licensing/lint` named | YAML 0.1 s, GitHub 0.2, REUSE 0.5, Go 1.2 | — |

### Rebuttal

None: no finding was blocking, and none was rejected.

## Sources

- tombi-toml/tombi v1.12.0: `docs/src/routes/docs/json-schema.mdx`, `cli/offline-mode.mdx`,
  `crates/tombi-schema-store/src/http_client/cached.rs`, its catalog.
- jdx/mise v2026.12.11: `src/config/config_file/unknown_key.rs`, `schema/mise.json`. astral-sh/ruff 0.17.8:
  `crates/ruff_workspace/src/options.rs`. golangci/golangci-lint v2.16.0: `pkg/commands/config_verify.go`.
- github/docs `4810584f`, 2026-12-23: `limits.md`. Announcements of actions/runner-images, 2026-12-25.
- Not run: faults seeded in the TOML files, refused twice by the permissions of the session; what mise and Ruff
  refuse is read. Not verified: `disks-server` after #338.
