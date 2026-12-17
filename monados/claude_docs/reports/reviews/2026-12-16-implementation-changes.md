<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes, 2026-12-16

Written on `HEAD` `e81ae006236b85866d7be0521a4bfe57c9af0b15` of the lane `lane/ci`, local
and not pushed, on top of the uncommitted work of the same lane, which is kept and built
on. Every change is left uncommitted. Started by `/lead-coordina`. GitHub was read with
`gh`, GET only, on 2026-12-16; nothing was written there.

It implements the findings 1 to 11 of the review
`claude_docs/reports/reviews/2026-12-16-changes.md` (verdict ready, level full, no "To
decide"), with the constraints of the coordinator: finding 5 before findings 4, 6 and 8;
finding 1 now, before the merge, as the review advises; in `monados/CLAUDE.md` only line
67 changes, in place, with no line added (the lane `lane/skills` changes lines 80, 160,
179 and 194). The decisions of the user of 2026-12-16 hold: one pull request; the ruleset
on the tags `monados-*` first, by the owner (ADR 0104). Left to the owner, as agreed: the
permission Attestations read of `monad-release`, the tag ruleset and then `task
settings`, the probe of proposal 2 before Sunday 2026-12-20 at 20:17 (their steps are in
`claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`
and `2026-12-16-implementation-workflow-alignment.md`).

The level is full, by "The level of a run" of `claude_docs/critique.md`: the run changes a
job of CI that holds a key (Propose, with `monad-bench`), the rules of the alerts, and
the messages of `release:publish`, the release. Every point is a two-way door: each is
undone by a revert, and none changes what a machine runs.

## Sources read again

| Fact | Source | Result |
| --- | --- | --- |
| A job whose only step is skipped is `success` | `gh api repos/andreaaazo/monad/actions/runs/49725204886/jobs`, the last green run of CI on `main` | `Gate`: conclusion `success`, its step "Fail unless every job succeeded" `skipped` |
| A step may read `needs` in its `if` | `github/docs`, `content/actions/reference/workflows-and-actions/contexts.md:110` at `51b65b0154f9` | `jobs.<job_id>.steps.if`: `github, needs, strategy, matrix, job, runner, env, vars, steps, inputs` |
| What GitHub documents of a skipped job in a reusable workflow | the same file, `:468-477`, the `jobs` context | only `jobs.<job_id>.result` inside the reusable workflow, for its outputs; nothing on what the caller reports |
| `git diff HEAD -- FILE` outside a repository | git 2.53.0 of the PC, in `/tmp` | takes `HEAD` for a path, compares with `--no-index`: "Could not access 'HEAD'", exit 1, so `changed=true` |
| No tag ruleset yet | `gh api repos/andreaaazo/monad/rulesets` | five rulesets, all `branch`; `stable` at `7e15659d58b2` |
| The checks of `claude_docs/checks` on topics | `claude_docs/checks:758` at the start of the run | the check of the docs behind their code read `claude_docs/topics -maxdepth 1`; the limits, the paths and the open points read the subfolders |

No action and no tool changed pin.

## The points

### 5. `claude_docs/topics/ci.md` split

- Done, first. `topics/ci.md` (300 lines, the limit) keeps what holds for every part, "The
  jobs" and "Built to last" with their open points, and lists its parts at its top, by
  "Limits": `claude_docs/topics/ci/checks.md` (the checks of `task check`), `alerts.md`,
  `renovate.md`, `github.md` (the settings of GitHub and the GitHub Apps). Each section
  moved word for word, its heading renamed only where it would repeat the title; the one
  open point that named four subjects ("Not yet seen on GitHub") is split among the parts.
  Proof that no line was lost: the sorted lines of the old file against those of the five
  new ones (`comm -23`, `LC_ALL=C`): only the old headings and that split open point.
- `claude_docs/README.md`, "Limits": "A doc has 300 lines at most", what the check does;
  after the critique (its finding 4), the same for `monados/CLAUDE.md` ("200 lines at
  most") and the register ("300 lines at most"), which the check measures the same way
  (`CLAUDE_MD_LIMIT=200` and `DOC_LIMIT=300`, each with `<=`).
- Needed by the split, so done with it: `claude_docs/checks` read only the top level of
  `topics/` in its check of the docs behind their code, so the parts would have left the
  check, silently. Its `-maxdepth 1` goes. Proof, in a scratch clone with the split
  committed and then a commit to `tools/checks/scripts/nix/lint`, a path that only
  `topics/ci/checks.md` names: with the change it prints
  `claude_docs/topics/ci/checks.md: b4345e2 chore(checks): touch the lint` (and the same
  for `renovate.md`, which names `tools/`), exit 1; with `-maxdepth 1` put back, nothing,
  exit 0. The README line "a topic covers each path it names" is left as it is: a part is
  a part of its topic, and the lane `lane/skills` rewrites that paragraph.
- The links that named a section that moved follow it: the `Details:` of ADRs 0092, 0096
  and 0097, in force; the link of `settings` in `claude_docs/code/scripts.md`; two links of
  `claude_docs/overview.md`. A link to `topics/ci.md` alone still holds, since it lists its
  parts; the superseded ADRs 0093 and 0095 keep theirs. The skills of `.claude/skills/`
  that name `topics/ci.md` are left to the lane that owns them, and still reach the parts.
- Files: `claude_docs/topics/ci.md`, `claude_docs/topics/ci/*.md`,
  `claude_docs/README.md`, `claude_docs/checks`, ADRs 0092, 0096, 0097,
  `claude_docs/code/scripts.md`, `claude_docs/overview.md`. Door: two-way.

### 1. The test of the entry, in the steps of Propose

- Done. `.github/workflows/monados-benchmarks.yml`: the job `propose` keeps
  `if: github.repository == 'andreaaazo/monad'`; each of its five steps gets
  `needs.measure.outputs.entry == 'true'` in its `if`, the token of `monad-bench`
  included, and the last one keeps its test of the operation of the pull request. A step
  `if` with no status function still has the implicit `success()`, so a step still runs
  only after the ones before it passed.
- `claude_docs/code/benchmarks.md` says why, with its sources (above); the open point "Not
  known" of `claude_docs/topics/release.md` goes, and after the critique (its finding 3b)
  `benchmarks.md` holds the open point "Not yet seen on GitHub" of a job Propose with every
  step skipped inside the reusable workflow, since the evidence, the gate of CI, is in no
  reusable workflow and holds no environment.
- The mutation trial (below) showed that no check failed when the test was taken off a
  step, or put back on the job: a rule of `tools/maps` now fails on both
  (`tools/maps/templates/workflows.tmpl`, its help in `tools/maps/scripts/docs`, and the
  list of the rules in `claude_docs/topics/ci.md`). Proof, in a scratch clone of the
  change: without the rule, the three mutants below pass (exit 0); with it, each fails with
  exit 65 and its message, and the tree passes:
  - the `if` taken off the step that creates the token: "the step Create a token for
    monad-bench of the job propose of monados-benchmarks.yml does not test the entry";
  - the test put back on the job, as before: "the job propose of monados-benchmarks.yml
    tests the entry in its own if";
  - the test taken off the last step: "the step Merge it once CI passes, and wait until it
    is merged of the job propose … does not test the entry".
- Only CI shows the rest: on the first run of monadOS after the merge where a benchmark
  adds no entry, `Benchmark (<name>) / Propose the result` is green with every step but
  "Set up job" and "Complete job" skipped, and `monadOS Gate` is green. Red would be
  `monadOS Gate` red while every Measure is green; its `alert` opens an issue.
- Files: the workflow, `tools/maps/templates/workflows.tmpl`, `tools/maps/scripts/docs`,
  `claude_docs/code/benchmarks.md`, `claude_docs/topics/release.md`,
  `claude_docs/topics/ci.md`. Door: two-way; a revert brings back the skipped job.

### 2. The rules of the alert and of the setup action

- Done, as the review says, then tighter after the critique (its finding 1). In
  `tools/maps/templates/workflows.tmpl`, the alert counts every step that uses
  `./.github/actions/setup` (a trailing `/` included), wants `modules: false` on each and
  at least one. The setup action counts every step whose `run` runs `task` at the start of
  a line or after `;`, `&`, `|` or `(`, and every save of the cache, wants at least one of
  each, and for each an `if` that starts with `inputs.modules == 'true'` and holds no
  `||`. The review asked "a line that starts with `task`" and an `if` that contains the
  test; the critic showed `cd monados && task bootstrap` and `inputs.modules == 'true' ||
  true` passing, while the doc and ADR 0101 say `task check` fails on I8, and the review
  had chosen to make the rule hold rather than loosen the text.
- Proof, in a scratch clone of the lane, with the template of the lane and the final one
  (`scripts/docs --check` of `tools/maps`):

  | Breach | Before | After |
  | --- | --- | --- |
  | none | 0 | 0 |
  | a second setup, with no input, in the alert of `renovate.yml` | 0 | 65, "the alert of renovate.yml installs the tools of every module" |
  | a step `run: task monados:bootstrap`, with no `if`, in the setup action | 0 | 65, "the step Install the tools of monados of the setup action runs whatever its input modules" |
  | the `if` of `task bootstrap` taken out | 65 | 65 |
  | `modules: true` in the alert of `ci.yml` | 65 | 65 |
  | no setup in the alert of `settings.yml` | 65 | 65 |
  | no step that runs a task in the setup action | 65 | 65 |
  | a step `run: cd monados && task bootstrap`, with no `if` | 0 | 65, "the step Extra of the setup action runs whatever its input modules: start its if with inputs.modules == 'true', and add no \|\|" |
  | the `if` of `task bootstrap` made `${{ inputs.modules == 'true' \|\| true }}` | 0 | 65, the same for that step |
  | the `if` of `task bootstrap` made `${{ !(inputs.modules == 'true') }}` | 0 | 65, the same |
  | a step `run: printf '%s\n' "$(task --version)"`, with no `if` | 0 | 65, the same |

- Files: the template, `claude_docs/topics/ci.md` ("Built to last"). Door: two-way.

### 3. `task verify` and the title

- Done, in the four places the review names, each saying "but the title of the pull
  request" with `PR_TITLE='<title>' task lint:title`: the root `CONTRIBUTING.md` (the
  comment of `task verify`, and one line after the block), the `desc` of `verify` in the
  root `Taskfile.yml`, `monados/CLAUDE.md` line 67 only (`git diff -U0` shows one line
  changed, 200 lines before and after), `claude_docs/overview.md`.
- A fifth place said the same, the row of `verify` in the table of
  `claude_docs/code/scripts.md`: fixed with them, the same fault.
- Files: the five. Door: two-way. No test: words.

### 4. How the four scripts and `lint --title` were tried

- Done after finding 5: an open point of `claude_docs/topics/ci.md`, with the job that
  shows each and the two that would fail in silence, as the review says.

### 6. The setup action, the third exception to thin YAML

- Done: "The jobs" of `claude_docs/topics/ci.md` names the steps of the setup action, its
  seam to `GITHUB_ENV`, `GITHUB_PATH` and the key in `GITHUB_OUTPUT`, and the install of
  mise; its open point says "outside the setup action".

### 7. The nearest evidence in ADR 0102

- Done: two sentences in the "Context" of the draft ADR 0102: `monad-bench` refused on
  "Update branch" when the workflows changed (`claude_docs/code/benchmarks.md`), and why
  it is no proof (a new merge commit, against a fast-forward to commits already in the
  repository).

### 8. The link of the alerts

- Done, in `claude_docs/topics/ci/alerts.md`: the anchor `#when-a-check-fails` of the root
  `scripts/ci/alert`, changed or dropped, breaks it silently; a renamed heading fails
  `tools/maps`. Not reproduced again: the review reproduced both.

### 9. `scripts/ci/changed` against the commit

- Done, with one more line than the review wrote. `git diff --quiet HEAD -- FILE` alone
  answers `changed=true` outside a repository: git takes `HEAD` for a path and compares
  the two with `--no-index` (git 2.53.0). So the script resolves the commit first with
  `git rev-parse --verify --quiet HEAD`, fails with 69 when there is none, and diffs
  against it. Proof, in a `mktemp -d` repository, the script before and after:

  | Case | Before | After |
  | --- | --- | --- |
  | no commit yet, the file staged | `changed=false`, 0 | 69, "no commit is checked out here" |
  | committed, unchanged | `changed=false` | `changed=false` |
  | changed, not staged | `changed=true` | `changed=true` |
  | changed and staged | `changed=false` | `changed=true` |
  | changed and staged, with a file named `HEAD` in the folder | `changed=false` | `changed=true` |
  | a file that git does not track | `changed=false` | `changed=false` |
  | a file outside the repository | 69, status 128 | 69, status 128 |
  | outside any repository | 69, status 129 | 69, "no commit is checked out here" |
  | the review's fix alone, outside any repository | | `changed=true`, 0 |

- `claude_docs/code/benchmarks.md` says what it compares and why the commit is resolved
  first. No unit test: the open point of finding 4. CI: the step "Tell whether the
  history got a new entry" of Measure; its red would be exit 69 there.

### 10. Deleting a tag once the ruleset exists

- Done: the message of `release:publish` for a tag with no release, and the row of Publish
  in `CONTRIBUTING.md`, say to set the ruleset of the tags `monados-*` to Disabled before
  the tag is deleted, and to Active again after; `claude_docs/topics/release.md` says so.
  They do not name the ruleset: no decision fixes its name, so a copy of it could point to
  nothing (the critique, its finding 2a). Written now and not at step 5 of the owner's
  actions: the user decided the ruleset comes before the merge, and the message only
  shows after it, in monadOS Release.
- No test: a message. Its red would be the owner refused by the rules of the repository
  while following a message that does not name them.

### 11. Two paragraphs reflowed

- Done: `claude_docs/code/scripts.md` ("Only in the root") and
  `claude_docs/code/benchmarks.md` (the paragraph of the histories).

## Mutation trial

A general-purpose subagent at effort `medium`, in its own scratch clone of the change as
the critic saw it, made six mutants and ran on each `scripts/docs --check` of
`tools/maps`, `tools/checks/scripts/github/lint .` (actionlint and zizmor) and
`claude_docs/checks`; all three pass on the clone unmutated:

| # | Mutant | Result | Rerun and verdict |
| --- | --- | --- | --- |
| M1 | the `if` with the entry taken off the step that creates the token of `monad-bench` | survived | accepted: killed by the rule on the job Propose added after it; rerun, exit 0 without the rule, 65 with it (finding 1 above) |
| M2 | the entry tested on the job Propose again, and on none of its steps: the revert of finding 1 | survived | accepted: killed by the same rule; rerun, 0 without, 65 with |
| M3 | a second step `uses: ./.github/actions/setup/` in the alert of `renovate.yml` | caught by `tools/maps`, 65 | the rule of finding 2 |
| M4 | `task monados:bootstrap` added as a second line of the step that installs the tools of the root | caught by `tools/maps`, 65 | the rule of finding 2 |
| M5 | the `rev-parse` guard of the root `scripts/ci/changed` dropped, back to `git diff --quiet -- FILE` | survived | no check runs the script: a test of a Bash script with stubs is a new level of test, a decision with its ADR (principle 13), the open point of finding 4. Its trial: a staged change and a repository with no commit print `changed=false`, exit 0. CI: the step "Tell whether the history got a new entry" of Measure, silent; seen only as results never proposed |
| M6 | `-maxdepth 1` put back in `claude_docs/checks` | survived | nothing tests `claude_docs/checks`, and nothing in CI checks `claude_docs/` (ADR 0099); its trial, a commit to a path named by a part: nothing printed with the mutant, two lines without |

## The surface on each host

No file of `modules/`, `core/`, `roles/`, `hosts/` or `installer/` changes: no derivation of
a host or of the ISO changes, and no host gains or loses a port, a privilege or a
package; `surface.nix` was not run. On the runner, Propose now starts on every run of
monadOS, in the environment `monad-bench`, where it was skipped before when there was no
entry: with no entry every step is skipped, so no step reads the key and no code of the
repository runs. Not verified: whether GitHub hands the runner the secrets of the
environment of a job whose steps never read them. The need: a gate that does not depend on
what GitHub reports for a skipped job inside a reusable workflow. The threat: none new; the
runner is a GitHub-hosted one that runs nothing of ours in that case. The test: the rule
of `tools/maps` on the steps.

## Rollout

- No machine changes, so no `switch` or `boot`. The change reaches `main` with the pull
  request of the lane, then CI, monadOS and monadOS Release.
- After the merge, the owner reads the first run of monadOS: each `Benchmark (<name>) /
  Propose the result` green, with its steps skipped when the benchmark added no entry,
  and `monadOS Gate` green. The signal to go back: `monadOS Gate` red while every
  Measure is green; its `alert` opens an issue, and the revert of the workflow brings back
  the job skipped as before.
- The messages of `release:publish` show only on a red release: nothing to watch.

## What `task check` and `task test:unit` said

- `task check` from the root of the worktree, on the final state: "all checks passed!",
  exit 0. The same in a scratch clone with every file tracked (before the fixes of the
  critique): exit 0.
- `task test:unit` from `monados/`, on the final state: "95/95 successful". The same in the
  scratch clone.
- `claude_docs/checks`: no output, exit 0, at the start and at the end.

## Verified, and not verified

- Verified: each proof above, rerun on the final template; the sources of "Sources read
  again"; `monados/CLAUDE.md` has 200 lines, with only line 67 changed.
- Not verified: what GitHub reports for a Propose with every step skipped inside a
  reusable workflow and its environment (the open point of `claude_docs/code/benchmarks.md`);
  whether the runner gets the secrets of an environment whose steps never read them; the
  four scripts on a runner of GitHub; the new rule of the setup action against a `task`
  run in a form it does not read (`exec task`, `env X=1 task`), which the doc names by the
  forms it reads.

## How to undo it

Each point is undone by reverting its files, listed in each point. The split is undone by
putting the old `claude_docs/topics/ci.md` back
(`git show HEAD:monados/claude_docs/topics/ci.md`, then the edits of findings 4, 6 and 8)
and deleting `claude_docs/topics/ci/`. Nothing was written on GitHub.

## Left to decide or to do

- Nothing to decide.
- For the owner, as agreed: the permission Attestations read of `monad-release`; the
  ruleset on the tags `monados-*`, then `task settings` from the lane (the open point "Not
  yet made" of `claude_docs/topics/release.md` then goes); the probe of proposal 2 before
  Sunday 2026-12-20 at 20:17.
- Found and not touched: `.claude/skills/sre-indaga`, `devops-analizza` and
  `devops-implementa` name `topics/ci.md`, which now lists its parts; they belong to the
  lane that owns `.claude/skills/`.

## Independent critique

- Level: full, because the run changes a job of CI that holds a key (Propose, with
  `monad-bench`), the rules of the alerts, and the messages of `release:publish`, the
  release (`claude_docs/critique.md`, "The level of a run").
- Critic: `.claude/agents/critic.md`.
- Count: 5 findings, 7 rows once findings 2 and 3 are split: 5 accepted, 2 rejected, 0 to
  decide; 0 withdrawn, since both rejected rows are minor and did not go back; 0 settled
  later by the user for the critic. Cost: 132,506 tokens, 8 minutes, as the completion of
  the subagent reports them.
- Trials, when they ran: the mutation trial, 6 mutants, 2 caught, 4 survived: M1 and M2
  became a rule of `tools/maps`; M5 and M6 have no unit test (above). Cost: 62,856
  tokens, 2 minutes.
- The critic saw the change before the rule on the job Propose, which came from the
  mutation trial while it ran; its finding 3a asks for that rule.

### Brief

```markdown
Find what is wrong. Each finding with evidence anyone can rerun.

## The work

A change on top of the uncommitted work of the lane `lane/ci` of the monad monorepo (worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci`, monados is its `monados/`). A scratch clone holds the lane as it was before this change as commit `HEAD~1`, and this change as commit `HEAD`, on the branch `mine`: `/home/andreaaazo/.claude/jobs/5567c306/tmp/work`. Read only there, or clone it into your own folder (below).

- The whole change: `git -C /home/andreaaazo/.claude/jobs/5567c306/tmp/work diff --stat=200 HEAD~1 HEAD -- . ':!monados/claude_docs/reports'`, then `git -C ... diff HEAD~1 HEAD -- PATH` for one path, `git -C ... show HEAD:PATH` for a whole file. The report `monados/claude_docs/reports/reviews/2026-12-16-changes.md` that the diff also adds is not part of the change: it is what was agreed (below).
- `monados/claude_docs/topics/ci.md` was split: its parts are the new `monados/claude_docs/topics/ci/checks.md`, `alerts.md`, `renovate.md` and `github.md`.
- Do not read the other files of `monados/claude_docs/reports/reviews/`: they are the author's own records. The register of the lane ends 0102, 0104 on purpose: another lane holds its own ADR 0103.

What the change was asked to do: the findings 1 to 11 of the review `monados/claude_docs/reports/reviews/2026-12-16-changes.md` (read its sections "Findings" and "Doors" in the clone, at `HEAD`), each with the fix the review gives, with these constraints of the coordinator:
- finding 5 (split `claude_docs/topics/ci.md` by the rules of `claude_docs/README.md`) before findings 4, 6 and 8;
- finding 1, which the review advises before the merge: the test of the entry moves from the job Propose to its steps, as the review says;
- finding 3 touches `monados/CLAUDE.md`, which another lane also changes at other lines: change only the line of `task verify` (line 67) in place, add no line, since `CLAUDE.md` sits at its limit of 200 lines, and touch no other line of it;
- decisions of the user of 2026-12-16 still hold: one single pull request; the ruleset on the tags `monados-*` first, made by the owner on GitHub (ADR 0104). Left to the owner, known: the permission Attestations read of `monad-release`, the tag ruleset and then `task settings`, the probe of proposal 2 of ADR 0102 before Sunday 2026-12-20 at 20:17.
- Nothing else: what the change does beyond the eleven fixes must be needed by one of them.

For the fidelity of its docs: before the code of each path, read the doc of that path (the CI in `monados/claude_docs/topics/ci.md` and its parts, the release in `topics/release.md`, the tasks in `code/scripts.md`, the benchmarks in `code/benchmarks.md`, `claude_docs/checks` in `claude_docs/README.md`, "Checks"), write what the doc says the change does, then find where the code does otherwise. A doc or an ADR that misleads the next session is a finding, since that session trusts the doc and does not read the code again. For the split, check that no fact of the old `topics/ci.md` (`git -C ... show HEAD~1:monados/claude_docs/topics/ci.md`) was lost or changed, and that the split keeps every check that `claude_docs/checks` held on it.

## The bar

Judge by, one by one:
- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/principles.md`, whole.
- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/.claude/skills/revisiona/checklist.md`, whole, with its "Scale of gravity". No NixOS module, host, boot or disk code changes here: for the pipeline, "Reversibility and blast radius" covers what reaches `stable` (from which every machine updates), the release, the alerts and what a job does on a runner; "Security" covers the jobs that write or hold a key (`monad-bench` in the job Propose, `secrets.*`, environments, the tag ruleset); "Tests" asks, for each script, rule and workflow change, which check fails when it is reverted, and whether each rule of `tools/maps` can pass on a breach.
- The design characteristics of `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/README.md`.
- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/README.md`: "Limits", "Order", "Writing", "When to write what", "Checks", and "An argued choice" for the ADRs.
- The ADRs in force of the areas touched: `monados/claude_docs/checks --decisions ci release claude_docs monados`, run in your clone's `monados/`; above all 0062, 0070, 0072 (benchmarks), 0094, 0099, 0101, 0102, 0104.
- How sources are read: `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/sources.md` (GitHub through `gh api` GETs only; actions and tools at the commit or version the repo pins).

## Rules you keep by words

- No `WebFetch`. Read GitHub with `gh api` GET calls only, never `--method` other than GET, and `-f`/`-F` only with `--method GET`.
- No long test: no `task test`, `test:slice`, `test:host`, `test:iso`, `iso:build`, `bench`, nothing that builds an image or starts a VM. `task check` and `task test:unit` in your own scratch clone are allowed if you need them, nothing longer.
- Write nothing in `/home/andreaaazo/Dev/monad` or its worktrees, nor in `/home/andreaaazo/.claude/jobs/5567c306/tmp/work`: no file, no git command that writes. Your own scratch clone goes under `/home/andreaaazo/.claude/jobs/5567c306/tmp/critic/` (`git clone --quiet /home/andreaaazo/.claude/jobs/5567c306/tmp/work DIR && git -C DIR checkout --quiet mine`); run a script there with stubs if you need to prove it. In a scratch clone, `MISE_TRUSTED_CONFIG_PATHS` set to the clone lets mise run there.
- Never run sudo. Do not delete Docker volumes or touch the git stash.

Return each finding as a row of a table: number, `file:line`, what breaks and where, gravity by the "Scale of gravity" (blocking, important, minor), how sure (verified, reproduced, inferred), and the evidence as a command and its output or a source and its line. Then what you found right, in one line each. Open your reply with the list of tools you have.
```

### Reply

- I was given the diff `HEAD~1..HEAD` of branch `mine` in `/home/andreaaazo/.claude/jobs/5567c306/tmp/work`, the review it implements (findings 1 to 11, "Doors"), the coordinator's constraints and the bar. I was not given the author's verdict or proofs. I did not read the author's other review reports on purpose. One grep, run to find the name of the tag ruleset, matched lines in `2026-12-16-implementation-chore-claude-docs-and-skills.md`. I rely on nothing from it.
- Tools: Read, Bash, WebSearch, SubagentHandback. I did not use WebSearch. I read GitHub only through `gh api` GETs. All trials ran in my own clones, `/home/andreaaazo/.claude/jobs/5567c306/tmp/critic/c` and `c2`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The fix of finding 2 still lets two breaches through, and the new doc text claims more than the rule checks.** `topics/ci.md:77-78` says "in the setup, every step that runs a task, and the save of the cache, behind `inputs.modules == 'true'`". ADR 0101 "Confirmation" (lines 101-102) says `task check` fails on I8. The rule only checks a line that *starts* with `task` (`workflows.tmpl`, `regexp.Match (?m)^[ \t]*task([ \t]\|$)`). It only checks that the `if` *contains* the string (`strings.Contains`). So a step added to the setup action as `run: cd monados && task bootstrap`, with no `if`, passes. So does an existing `if` changed to `${{ inputs.modules == 'true' \|\| true }}`. Either one installs the tools of every module inside `alert`: the defect that finding 7 of the review of `e81ae00` fixed. | minor (no file shows either breach today; the review's own fix asked for "a line that starts with task", so the code follows it and the doc claims more) | In clone `c`, editing `.github/actions/setup/action.yml`, then `tools/maps/scripts/docs --check`: `cd monados && task bootstrap -> exit 0`; `if with \|\| true -> exit 0`. The review's two breaches do fail (exit 65): "the alert of renovate.yml installs the tools of every module" and "the step Extra of the setup action runs whatever its input modules". | reproduced | `tools/maps/scripts/docs --check` exiting non-zero on those two edits. |
| 2 | **Three places name a ruleset that does not exist, under a name no decision fixes.** `monados/scripts/release/publish:257`, `CONTRIBUTING.md:327` and `topics/release.md:126-128` tell the owner to set `monados-tags-release` to Disabled. GitHub has no such ruleset today. ADR 0104 ("Decision" and "Consequences") never names it, and `.github/settings.json` holds no tag ruleset. If the owner names it otherwise, a die message on a red Sunday release points to nothing. No check ties the three copies to the name that `task settings` will record (principles 9 and 11). The review placed this fix "in step 5 of the owner's actions (record the ruleset)", that is, once the name exists. The change wrote it now. | minor | `gh api repos/andreaaazo/monad/rulesets --jq '.[]\|{name,target}'` returns five rulesets, all `branch`: all-branches, main-branch, main-branch-review, stable-branch, stable-branch-release. `grep -n monados-tags-release` over ADR 0104 and `.github/settings.json` finds nothing. | verified (absence); inferred (risk) | ADR 0104 or a doc of today fixing the name, or the owner creating the ruleset under this name before the merge (as the brief plans). |
| 3 | **The fix of finding 1 has no check that fails when it is reverted, and the docs no longer say it was never seen on GitHub.** The fix moves the `entry` test from the Propose job to its steps. A later edit that moves it back to the job passes `task check`: no `tools/maps` rule looks at it. `code/benchmarks.md:94-104` states as fact that the job "is green with every step skipped". The evidence is run 49725204886: the CI `Gate`, which is not in a reusable workflow and has no environment. The open point of `release.md` was deleted outright. No "not yet seen on GitHub" replaced it, although README "Writing" asks for "how it was verified ... or not verified". | minor | `git diff HEAD~1 HEAD -- monados/claude_docs/topics/release.md` (the "Not known" item removed). `gh api .../runs/49725204886/jobs` shows Gate `success` with its step `skipped`, but in `ci.yml`. `grep -n 'needs\.' tools/maps/templates/workflows.tmpl` finds no rule on a job `if`. | verified (no check, wording); inferred (what it costs) | A `tools/maps` rule that rejects a job-level `if` reading `needs.*.outputs` in `monados-benchmarks.yml`, or a "not yet seen" line. |
| 4 | **Finding 5's fix left the same mismatch one line above.** The README "Limits" now says a doc "has 300 lines at most", but still says `monados/CLAUDE.md` "stays under 200 lines". `claude_docs/checks` allows 200 (`CLAUDE_MD_LIMIT=200`, `count <= ...`), and `CLAUDE.md` has exactly 200 lines. Read as written, the README says CLAUDE.md already breaks its limit. The brief itself says it "sits at its limit". | minor | `wc -l monados/CLAUDE.md` gives 200. `monados/claude_docs/README.md:71`. `grep -n CLAUDE_MD_LIMIT= monados/claude_docs/checks` gives line 36: `readonly CLAUDE_MD_LIMIT=200`. | verified | A README line 71 that says "200 lines at most". |
| 5 | **After the split, some pointers lead to `topics/ci.md`, which now holds only a link to the right part.** The `Details:` lines of ADRs in force 0009 and 0038 (now `ci/checks.md`), 0027 (`ci/github.md`), 0069 (`ci/renovate.md`) and 0070 (`ci/alerts.md`) were left on `topics/ci.md`. So were `overview.md:51` and the `sre-indaga` skill ("the issue it opens, found as `topics/ci.md` says"). The lane's own ADRs 0092, 0096 and 0097 were moved to the parts. README "Order" says a `Details:` line "follows its doc when the doc moves". "Limits" keeps the old links valid (X.md lists its parts), so nothing breaks: the next session just takes one more hop, and the ADRs are handled two ways. | minor | `grep -rn 'topics/ci\.md' monados --exclude-dir=reports`. `grep -m1 '^- Status' 0009-* 0027-* 0038-* 0069-* 0070-*`: all Accepted. | verified | README "Limits" read as making the parent link enough, so that only links to a section name had to move. |

- Runner-up (finding 1, keep the test on the job, as before, with the open point). It costs nothing now. Five jobs a run no longer enter the environment `monad-bench`, and none queue in `benchmarks-propose`. The risk may also never happen: Measure always runs inside the called workflow and succeeds before Propose is evaluated, so the caller job would likely see one `success` and one `skipped` inner job rather than only skips. In that case GitHub would likely report the caller as success, and the gate would never have gone red. The alert is loud if it does. What decides against it: no source settles what the caller reports, and a wrong guess stops `stable` on almost every run after the merge. The move costs a few lines and seconds. I found no added delay to the gate: a job with no entry that waits behind an auto-merge finishes seconds after it, and the gate already waits for that auto-merge.

- Right as it is:
  - Finding 1, the move itself:
    - `needs` is available in `jobs.<job_id>.steps.if`: `contexts.md` of `github/docs` at `51b65b0154f9`, line 110.
    - Every step is gated, the token step and `auto-merge` included. The job keeps its test on the repository.
    - `monad-bench` allows only `main` (`.github/settings.json`), and `monados.yml` runs only on push to `main`.
    - Run 49725204886 is as cited: Gate `success`, its step `skipped`.
  - Finding 2: the review's two breaches now fail, and so does a second setup step written `./.github/actions/setup/`. The tree passes: `tools/maps/scripts/docs --check` exit 0.
  - Finding 3: the four places say the title is left out. `CLAUDE.md` changed only line 67, in place, and still has 200 lines.
  - Finding 4: each job named for each script matches the workflows (`monados-benchmarks.yml:31,109`, `monados.yml:84`, `renovate.yml:55`, `ci.yml:75`).
  - Finding 5, the split:
    - No fact lost or changed apart from the edits of findings 2, 6 and 8.
    - Every path named by the old doc is still named: the paths matched by `TOPIC_PATH_PATTERN` before and after differ only by additions.
    - Dropping `-maxdepth 1` keeps the check on doc age for the parts: a commit touching `renovate.yml` in clone `c2` prints `claude_docs/topics/ci/renovate.md: b01dd6e`.
    - The parts follow `templates/doc.md`.
    - `claude_docs/checks` exit 0.
  - Finding 6: the third exception matches `action.yml:23-51`.
  - Finding 7: the evidence cited is at `code/benchmarks.md:115-116`, and the reason it is no proof is right.
  - Finding 8: the anchor is at `scripts/ci/alert:153`, the heading at `CONTRIBUTING.md:304`.
  - Finding 9: the extra `rev-parse` guard is needed by the fix. With git 2.53.0, outside a repository, `git diff --quiet HEAD -- f` exits 1 ("Could not access 'HEAD'"), which would print `changed=true` silently. With the guard it exits 69. A staged change now prints `changed=true`; an untracked file still prints `changed=false`, as the help says.
  - Finding 10: the message and the row were added (the name is finding 2).
  - Finding 11: both paragraphs are reflowed.
  - Root `task check` in clone `c`: "all checks passed!", exit 0.
  - Nothing beyond the eleven fixes, except what they need (the `checks` depth and the `rev-parse` guard).

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Reproduced both breaches with the template of the change: exit 0. The rule now reads `task` after `;`, `&`, `\|` or `(` too, and wants an `if` that starts with `inputs.modules == 'true'` and holds no `\|\|`: both fail with 65, and so do `!(…)` and `$(task …)`; the tree passes; the doc says what the rule reads (finding 2 above) |
| 2a | Accepted | `gh api repos/andreaaazo/monad/rulesets`: five rulesets, all `branch`; ADR 0104 names none. The three texts now say "the ruleset of the tags `monados-*`", with no name to copy |
| 2b | Rejected | The timing: the user decided on 2026-12-16 that the ruleset comes before the merge (ADR 0104; the constraints of the brief), and the message shows only in monadOS Release, after the merge; the review's own reason was "for after the owner makes the ruleset". Minor, not sent back |
| 3a | Accepted | The rule on the job Propose, added after the mutation trial (its M1 and M2), which the critic did not see: the revert of the move fails with 65, "the job propose of monados-benchmarks.yml tests the entry in its own if"; 0 without the rule |
| 3b | Accepted | Run 49725204886 is a job of `ci.yml`, in no reusable workflow and no environment (`gh api …/runs/49725204886/jobs`). `claude_docs/code/benchmarks.md` now says so, and holds the open point "Not yet seen on GitHub" with its signal |
| 4 | Accepted | `claude_docs/checks:36-37` and `:219`, `:225`: both limits with `<=`. "Limits" now says "200 lines at most" for `CLAUDE.md` and "300 lines at most" for the register too |
| 5 | Rejected | `claude_docs/README.md`, "Limits": "`X.md` stays where it is, keeps what holds for every part, and lists the parts at its top, so no link breaks"; "Order" moves a `Details:` line when its doc moves, and `topics/ci.md` did not. Only the links that named a section no longer in `topics/ci.md` (ADRs 0092, 0096, 0097, and two lines of `overview.md`) had to follow. The skills of `.claude/skills/` belong to another lane. Minor, not sent back |

## Sources

All read on 2026-12-16.

- The worktree `lane/ci` at `e81ae00` with its uncommitted work; the scratch clone of the
  review (`/home/andreaaazo/.claude/jobs/0382f7dd/tmp/repo`, `8e8654f`) as the base of this
  change; the scratch clone of this change (`/home/andreaaazo/.claude/jobs/5567c306/tmp/work`).
- `monados/CLAUDE.md`, `claude_docs/principles.md`, the "Design Characteristics" of
  `README.md`, the checklist of `/revisiona`, `claude_docs/README.md`, `critique.md`,
  `sources.md`, "Lanes" of `skills.md`, the docs and ADRs of each path touched; the review
  `claude_docs/reports/reviews/2026-12-16-changes.md`; the owner's steps in
  `2026-12-16-implementation-chore-claude-docs-and-skills.md`.
- The diff of the lane `lane/skills` on `claude_docs/README.md` and `claude_docs/checks`,
  read only, so that this change does not touch the same lines.
- GitHub through `gh`, GET only: the jobs of run 49725204886; the rulesets; the branch
  `stable`; `github/docs` at `51b65b0154f9`,
  `content/actions/reference/workflows-and-actions/contexts.md`.
- git 2.53.0 and the gomplate of `tools/maps`, in scratch copies.
