<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the labels of the pull requests and an AI review, 2026-12-19

- Skill: /devops-implementa
- Commit: `0571be449dd1476dd6f580661c2e21ca4c9693ef`, with the changes not yet committed
  of the audit below, in the worktree `devops-analizza-labels-ai-review`; checked again
  on `0d22db9` of `main`.

## Approved

- The report: `claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md`,
  proposal 1, "Label each merged pull request by its type, and split the notes by type",
  with the answers of the user there: the `GITHUB_TOKEN`, one category for each type, and
  an ADR of the target architecture beside it. Proposal 2, that no App reviews the pull
  requests, was done in the audit itself (ADR 0022).
- Level: full, because the change adds a job of CI that writes: Label adds a label with
  `pull-requests: write`.
- The ADRs of the audit were renumbered in this run, as the user asked, when `main` took
  0019 and 0020 for `modules/memory` (#129): 0019 became 0021, 0020 became 0022, and the
  ADR of the target architecture, 0021 when the critic read it, is 0023. The brief and the
  reply below keep, word for word, the numbers they had.
- Sources of today, read again: gh 2.108.0 came out on 2026-12-16 and the repo pins
  2.107.0, which Renovate holds for its 7 days of `minimumReleaseAge`; gomplate 5.3.2
  came out today and the repo pins 5.3.1; `actions/checkout` v7.0.1 and commitlint 21.3.0
  are the latest. The change is built and read on the pinned versions.
- Tools: go-task 3.55.0 for the tasks; gomplate 5.3.1, commitlint 21.3.0, gh 2.107.0,
  zizmor 1.33.1 and actionlint 1.7.12, as the `mise.lock` of each module pins them;
  Python 3 for the edits of the breaches in the scratch copies.

## Proposals

### 1. Label each merged pull request by its type, and split the notes by type

Done.

- Files:
  - `../.github/workflows/labels.yml`, new: after each push to `main`, the job Label runs
    `../scripts/ci/label` with the `GITHUB_TOKEN`, `contents: read` and
    `pull-requests: write`, one run at a time with `queue: max`; its `alert` opens an
    issue when it fails.
  - `../scripts/ci/label`, new: the number from the ` (#N)` of the squash header, the
    title of that pull request through the API, its type from
    `../tools/commits/scripts/type`, a read of that label, then the label added.
  - `../tools/commits/scripts/type`, new, the parse of the type, which
    `../tools/commits/scripts/lint` runs after it lints a title; `lint --print-config`
    prints what commitlint resolves; the description of `lint:title` in
    `../tools/commits/Taskfile.yml`.
  - `../.github/release.yml`: a category for each of the eleven types, Dependencies,
    Chores leaving out `dependencies`, and last "Other changes" (`*`).
  - `../tools/maps/`: `templates/types.tmpl`, new, which `templates/contributing.tmpl`
    runs; the rule of `labels.yml` in `templates/workflows.tmpl`; the datasources
    `commits` (standard input), `release`, `renovate` and `settings` in
    `config/gomplate.yml`; `scripts/docs` takes `--commitlint PROGRAM`, which
    `Taskfile.yml` passes.
  - `../tools/checks/config/github/actionlint.yaml`: actionlint 1.7.12 does not know the
    key `queue` of `concurrency`, which GitHub documents, so it is ignored for
    `labels.yml` alone.
  - `../CONTRIBUTING.md`: the paragraph on Labels, its row of "When a Check Fails", and
    the map of CI drawn again.
  - Docs: `claude_docs/topics/ci.md` ("Labels" and its open points), `ci/checks.md`,
    `ci/github.md`, `ci/alerts.md`, `release.md`, `overview.md`, `skills.md`; ADR 0021
    updated, ADR 0023 new, and their rows in the register.
- Proof of the check of the types, `../tools/maps/templates/types.tmpl`, and of the rule
  of `labels.yml`: from the root of a scratch copy whose `.github/settings.json` holds the
  eleven labels, `MISE_TRUSTED_CONFIG_PATHS=<copy> tools/maps/scripts/docs --check
  --commitlint tools/commits/scripts/lint`, each breach made alone, then undone. Exit 0
  before and after each. The messages, cut:

| # | Breach | Exit | Message |
| --- | --- | --- | --- |
| T1 | the category Performance removed | 65 | the categories of .github/release.yml have the labels *, build, chore, …: they must have … |
| T2 | Performance also takes `fix` | 65 | the category Performance of .github/release.yml has no label, or more than one |
| T3 | "Other changes" moved first | 65 | the last category of .github/release.yml is not the one of * |
| T4 | the label `perf` gone from `.github/settings.json` | 65 | GitHub has no label perf in .github/settings.json, so the workflow Labels would fail … |
| T5 | commitlint allows a type `wip` | 65 | the categories of .github/release.yml have the labels …: they must have … wip |
| T6 | the category Dependencies removed | 65 | the categories of .github/release.yml have the labels … |
| T7 | the configuration of commitlint broken | 69 | the configuration of commitlint cannot be printed by: tools/commits/scripts/lint |
| C1 | Chores loses its `exclude` | 65 | the category Chores of .github/release.yml takes the pull requests of Renovate, of type chore: give it exclude.labels with dependencies alone … |
| C1b | Chores also leaves out `feat` | 65 | the same |
| C2 | Features leaves out `feat` | 65 | the category Features of .github/release.yml has more than labels and title … |
| C3 | the notes leave out the label `fix` | 65 | the exclude of .github/release.yml leaves out more than authors … |
| C6 | Renovate writes the type `deps` | 65 | Renovate writes the type deps in .github/renovate.json, which commitlint does not allow |
| C7 | Renovate writes `build` | 65 | the category Build of .github/release.yml takes the pull requests of Renovate, of type build … |
| W0 | `labels.yml` deleted | 65 | no workflow labels.yml labels each merged pull request with its type … |
| W1 | it also runs on `pull_request` | 65 | labels.yml does not run after each push to main, and only then … |
| W2 | it also runs on a branch `dev` | 65 | the same |
| W3 | Label asks `contents: write` | 65 | the job label of labels.yml does not ask exactly what adds a label … |
| W4 | Label also asks `issues: write` | 65 | the same |
| W5 | Label takes the environment `monad-deps` | 65 | the job label of labels.yml can take a key, be skipped, or hide its red … |
| W6 | a secret in the env of Label | 65 | labels.yml names a secret … |
| W7 | `queue: max` dropped | 65 | labels.yml can drop a run that waits, or run two at once … |
| W8 | a group for each commit | 65 | the same |
| W9 | the `if` of Label is `false` | 65 | the job label of labels.yml can take a key, be skipped, or hide its red … |
| W10 | Label is `continue-on-error` | 65 | the same |
| W11 | an action beside the step of the token | 65 | the job label of labels.yml runs more than its checkout, its setup and scripts/ci/label … |
| W12 | the step of the script under `if: false` | 65 | the same |
| W13 | the run is `scripts/ci/label; true` | 65 | the same |
| W14 | a job `other` beside Label | 65 | the job Other of labels.yml has no row in the table of failures of CONTRIBUTING.md (first round, before the critic) |
| W14c | the same, with its row and the `needs` of the `alert` | 65 | labels.yml does more than label the merged pull requests: keep the jobs alert and label (first round) |
| W15 | the token from `secrets.GITHUB_TOKEN` | 65 | labels.yml names a secret … |
| W16 | the checkout keeps its credentials | 65 | the job label of labels.yml runs more than its checkout, its setup and scripts/ci/label … |
| C4 | an `env` at the top of the workflow | 65 | labels.yml sets more at its top than its cache-mode, concurrency, defaults, jobs, name, on and permissions … |
| C5 | `defaults.run.working-directory` | 65 | labels.yml does not only read at its top, or sets more defaults than the shell … |
| C8 | `actions: read` at the top | 65 | the same |

- Proof of the parse at `lint:title`, in the same copy:
  `tools/commits/scripts/lint --title 'feat(monados): add x' --number 7 <copy>` exits 0
  (L0); with `TYPE_PATTERN` of `type` turned to `^([A-Z]+)\(`, it exits 65, "no type in
  lower case followed by its scope in parentheses" (L1).
- Proof of `../scripts/ci/label`, in a repo of two commits, `feat(monados): add x (#5)`
  and `feat(monados): add y`, with a stub `mise` first in `PATH` that names a stub `gh`,
  whose answers each trial sets and whose calls it logs:

| # | Trial | Exit | Output |
| --- | --- | --- | --- |
| S1 | the title is `fix(monados): add x` | 0 | label: pull request 5 labelled fix, from the title and not the header |
| S2 | the commit has no ` (#N)` | 65 | the header of … names no pull request, as GitHub writes it when it squashes one |
| S3 | the title is `Add x` | 65 | the type of pull request 5 cannot be read from its title: edit the title on GitHub, then run the job again |
| S4 | GitHub has no label `fix` | 69 | GitHub has no label fix in o/r, or does not answer: create the label, run task settings … |
| S5 | the POST is refused, 403 | 69 | GitHub refused the label fix on pull request 5 of: o/r |
| S6 | the pull request answers 404 | 69 | GitHub does not show pull request 5 of: o/r |
| S7 | the commit is not in the clone | 69 | the commit is not in the clone: 0123… |
| S8 | `GITHUB_SHA` unset | 78 | GITHUB_SHA is missing, which the workflow Labels sets |

  S1 called `gh api repos/o/r/pulls/5 --jq .title`, `gh api repos/o/r/labels/fix
  --silent`, and `gh api --method POST repos/o/r/issues/5/labels -f labels[]=fix
  --silent`, in that order.
- Only in CI: the first run of Labels after the merge of this change, on the pull
  request that merged it. Its green is the label of its type on that pull request; its
  red is the job Label red with the message of the script, and an issue opened by its
  `alert`.

## Settings left to the user

1. The eleven labels, created on GitHub with `gh` logged in as the owner:

   ```sh
   for type in build chore ci docs feat fix perf refactor revert style test; do
     gh label create "${type}" --repo andreaaazo/monad --color c5def5 \
       --description "Type of a merged pull request, read from its title"
   done
   ```

2. `task settings` at the root, which writes `.github/settings.json` from GitHub; then
   commit that file in this pull request.

- Proof, read only: `gh label list --repo andreaaazo/monad --limit 100 --json name --jq
  '.[].name'` lists the eleven types beside the labels already there; then `task check`
  exits 0, and so does `task settings:check:read-only`, which compares the file with GitHub.
- Until then `task check` fails on "GitHub has no label build in .github/settings.json",
  and so does Checks on the pull request: the user chose to keep it so (To decide 1).
  The colour and the description are Claude's; any other works, since the file is
  written from GitHub.

## Checks

- The fast checks, `task check` at the root:
  - in the worktree: exit 201, red only on `maps:docs:check`, "GitHub has no label build
    in .github/settings.json", as expected until the owner creates the labels; go-task
    stopped there, so the checks after it ran only in the copies below;
  - in a scratch copy of the worktree with the eleven labels in `.github/settings.json`:
    exit 0, "all checks passed!", zizmor "No findings to report";
  - in a scratch copy of `main` at `0d22db9`, with this change applied, the register
    resolved with the rows 0019 and 0020 of `main` first, and the eleven labels: exit 0.
    Only the register conflicted.
- The unit tests, `task test:unit`: exit 0, 99/99. No unit test covers `type` or `label`
  (To decide 2).
- Only CI can show: the first run of Labels, above; Checks red on the pull request until
  `.github/settings.json` holds the labels; and Title, where `lint:title` now runs the
  parse on the real title.

## Verified

- Verified: each breach of the tables, red with its message and green when undone; the
  eight trials of the script; the parse at `lint:title`, red when broken; zizmor 1.33.1
  and actionlint 1.7.12 on `labels.yml`; the change on the `main` of today; the docs and
  ADRs against the code, lines over 90 columns wrapped but the paths.
- Not verified: a run of Labels on GitHub, so that `pull-requests: write` is enough is
  read in the docs of GitHub, not seen; where GitHub lists a pull request with labels of
  two categories, which it does not document and which the `exclude` of Chores makes
  moot; the backfill of the pull requests merged before, an open point of
  `claude_docs/topics/ci.md`.

## Way back

- Before the merge: drop the change.
- After it: revert its commit. `.github/release.yml` takes back its earlier categories,
  and Labels is gone; the labels already set stay, and do no harm. Each of the eleven
  labels goes with `gh label delete <type> --repo andreaaazo/monad --yes`, then
  `task settings` and a commit of `.github/settings.json`. ADRs 0021 and 0023 are then
  superseded by the ADR of the revert.

## Independent critique

- Level: full, because the change adds a job of CI that writes.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 10 accepted, 1 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Two choices left to the user from accepted findings 3 and 4, and one
  proposal, are in "To decide". Cost: 114488 tokens, 7 minutes.

### Brief

```text
A piece of work of the project to attack: the implementation of an approved CI/CD proposal. Level: full (a job of CI that writes).

The work (read whole):
- The diff of the change, not yet committed, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/devops-analizza-labels-ai-review (the repository root; `monados/` inside it). The whole diff, docs and ADRs included, untracked files included, is saved at /home/andreaaazo/.claude/jobs/505f1faf/tmp/impl/diff.patch; you can also run `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/devops-analizza-labels-ai-review status` and `git diff` there. Files of the change: .github/workflows/labels.yml (new), scripts/ci/label (new), tools/commits/scripts/type (new), tools/commits/scripts/lint, .github/release.yml, tools/maps/scripts/docs, tools/maps/Taskfile.yml, tools/maps/config/gomplate.yml, tools/maps/templates/types.tmpl (new), tools/maps/templates/workflows.tmpl, tools/maps/templates/contributing.tmpl, tools/checks/config/github/actionlint.yaml, CONTRIBUTING.md, and in monados/claude_docs/: topics/ci.md, topics/ci/checks.md, topics/ci/alerts.md, topics/ci/github.md, topics/release.md, overview.md, decisions/README.md, decisions/0019-*.md (written by the analysis, changed here) and decisions/0021-*.md (new).
- Not part of this change, context only, already criticised in their own run: monados/claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md and decisions/0020-*.md.

The approved proposal: proposal 1, "Label each merged pull request by its type, and split the notes by type", of monados/claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md (section "### 1."), with its "To decide" answers in the same report: the label job writes with the GITHUB_TOKEN (ADR 0019); one category per type; the target architecture in an ADR written with proposal 1. Approved by the user as "/devops-implementa <that report> 1".

The bar, file by file (read first): monados/CLAUDE.md; monados/claude_docs/principles.md; monados/claude_docs/README.md; the topics of CI and the release (monados/claude_docs/topics/ci.md and its parts in topics/ci/, topics/release.md); the ADRs in force of the areas `ci` and `release` in monados/claude_docs/decisions/README.md (0018, 0019, 0020, 0021); and these two sections of rules of the skill, word for word:

"## Rules of this repo for CI/CD
- A step of CI kept outside the repo is pinned by its full commit, with its version beside it, so the dependency bot updates it. A tool is pinned where the project pins its tools, with its lock, and covered by the check of the locks and by the dependency bot.
- CI runs the tasks a developer runs. Logic lives in a task, never only in the CI configuration (principle 14).
- Least privilege: each pipeline only reads by default, and a job gets more only when it needs it. A job that writes uses the shortest-lived credential the forge and the registry offer, reachable only from the ref that releases.
- No comments, except the license header and directives with their reason (principle 7).
- What no file holds (a required check, a protection of a branch or a tag, a secret, the identity of a bot, a setting) is the user's: write the steps one by one, with where to click or the exact command of the CLI of the forge. Never change a setting of the forge yourself.
- One proposal per run, unless the user names several that ship as one pull request: say in which order the others go, and what to wait for between them.

## Built to last
The practice of the industry for a pipeline that lasts:
- Nothing floats: every job names its runner by version and its timeout, and nothing a job relies on rests on a default of the vendor that can change (its permissions, its shell, its concurrency, where the CI has them).
- A list is derived, never kept by hand: a matrix comes from the build or the tasks, and a gate covers every job by construction, or a check fails when one is missing.
- Each invariant of the target architecture gets its check, in the fast checks of "Commands" of CLAUDE.md and so in CI: a change that breaks one fails there, not years later.
- The settings of the forge live in files of the repo where the API allows, with a check that compares them with the forge and only reads; applying them stays the user's.
- No tool, job or service without a present use (principle 10)."

The question: Find what is wrong. Each finding with evidence anyone can rerun, and a gravity: blocking, important or minor. For the diff, the fidelity of its docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise. Does it do what was approved, no less and no more? Check in particular: whether each new check really fails on the breach it guards and compares the whole of what it guards; whether the label job can reach a write or a key it should not, or be fooled by what a pull request controls (its title, its body, its number); whether anything floats or rests on a vendor default; whether any claim of the docs and ADRs does not match its source and line, or is stated as verified when it was not; and whether the ADRs record the user's choices, no less and no more.

Rules: no WebFetch; read sources at their origin with `gh api` or curl, only reading. No long test (no `task test`, no `task bench`, nothing over a couple of minutes); the fast checks are allowed. Nothing written in the working tree of the worktree or of /home/andreaaazo/Dev/monad: make any trial in a scratch copy under /home/andreaaazo/.claude/jobs/505f1faf/tmp/critic/ (mise needs MISE_TRUSTED_CONFIG_PATHS=<scratch dir> to run there; never `mise trust`). Every `gh` call only reads: never a POST, PATCH, PUT or DELETE, never a label, issue or comment. Return your findings as a table with columns #, Finding, Gravity, Evidence, Sure, Refuted by; then what you tried to break and could not; then your sources.
```

### Reply

```text
- I had the diff of proposal 1, uncommitted, in the worktree `devops-analizza-labels-ai-review`, with its docs and ADRs 0019 and 0021, and the report with its "To decide" answers. I did not have the author's verdict, the hand-off message to the user, or any run of Labels on GitHub. ADR 0020 and the report I read only as context.
- Tools in this run: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The check of the categories does not compare all of what the notes depend on.** It compares only the set of labels and that `*` is last. Three changes stay green: 1) Chores moved above Dependencies, so every Renovate PR, which carries `dependencies` + `chore` after the merge, leaves "Dependencies"; 2) a category that excludes its own type; 3) a global `exclude.labels: [fix]`, which drops every fix from the notes. ADR 0021 row 10 and `checks.md` present this as the invariant's check. | important | Scratch copy with the 11 labels added to `settings.json`: `task docs:check` gives rc=0 for "chore before dependencies", rc=0 for "Features excludes feat", rc=0 for "global exclude fix". `tools/maps/templates/types.tmpl:11-18` reads only `.labels` and `.title`. | reproduced | `docs:check` going red on any of the three |
| 2 | **"Dependencies" relies on behaviour GitHub does not document, and the approved design was dropped.** Proposal 1 said "Chores excluding `dependencies`". The implementation has no `exclude` and relies on order. `release.md` says "before chores, so that its `chore(deps)` lands there", with no source. The GitHub doc only says `*` catches what "didn't match any of the previous categories". It never says a PR with two matching labels shows only in the first, and its own example uses a category `exclude` for `dependencies`. | important | `.github/release.yml` (no `exclude`); `automatically-generated-release-notes.md:48` of `github/docs` at `92b5c4d58ad6`, read with `gh api`; report, "### 1.", the `release.yml` bullet | verified (doc), inferred (behaviour) | A GitHub source, or generated notes, showing a PR labelled `dependencies` + `chore` listed once, under Dependencies |
| 3 | **The fast checks are red at hand-off.** This also blocks the merge: Checks runs `task check`. The steps left to the owner (create 11 labels, run `task settings`, commit) are prose in `github.md`, with no exact `gh label create …` command and no colour or description, against the CI/CD rule "write the steps one by one … with the exact command". | important | `cd tools/maps && task docs:check` in the scratch copy: `assertion failed: GitHub has no label build in .github/settings.json`, exit 65. Principle 5: "The fast checks pass before anything is handed over". | reproduced | A hand-off message giving the commands; or `settings.json` already holding the labels |
| 4 | **The parse and the label script ship with no test,** though ADR 0019 says "The script still ships without a test until `/devops-implementa` builds one", and this is that run. Principle 4 asks for a test with every change; principle 16 for a test of each control. `ci.md` "Open points" moves `label` among the untested scripts, so ADR 0019's critique line is now false and the risk is unrecorded as a choice. | important | `decisions/0019-…md`, "Critique"; `topics/ci.md`, "Open points" (`label` added); no test file in the diff | verified | A test of `type` or `label` in the diff, or the user accepting none |
| 5 | **The label job trusts a title that can change after the merge.** It reads the PR title when it runs, not at merge time. `type` accepts any lower-case word followed by `(`, and the script never checks it against `type-enum`. Whoever can edit the merged PR's title (its author, or anyone with triage) can make the job add any existing label: `red`, `bug`, `dependencies`. Linting at `task lint:title` covers only titles before the merge. | minor | `tools/commits/scripts/type -- 'red(repo): x'` prints `red`, rc 0; `lint --title 'red(repo): x'` gives rc 3; `scripts/ci/label` GETs then POSTs the parsed type; `settings.json` has the label `red` | reproduced (parse), inferred (edit after merge) | Merged PRs' titles being read-only for their author; or the script checking the type against commitlint's types |
| 6 | **The concurrency differs from the approved design and a doc misquotes its source.** The proposal said "a group for each commit that nothing cancels, as CI on main"; the code uses one group per workflow with `queue: max`, and no ADR records the switch. ADR 0019 says `queue: max` "cancels none". The source says: "When the queue is full, any additional jobs or workflow runs are canceled." | minor | `labels.yml:5-8`; report, "### 1."; `data/reusables/actions/actions-group-concurrency.md:18` at `92b5c4d58ad6` | verified | — |
| 7 | **ADR 0021 records more than the user chose, and its Confirmation is wrong.** The user chose where the invariants live: "ADR with proposal 1". Row 10 also writes Claude's design under "Decided by: user": `dependencies`, `*` last, `--print-config`. This is the defect ADR 0019 was corrected for (R1). Its Confirmation says every check is in `task check` except rows 2 and 3; rows 6 (Settings each morning), 7 (`release:publish`) and 10 (at run time) are not. Row 8 says `tools/maps` holds "Loud", yet an `alert` whose `if` never runs passes. | minor | `decisions/0021-…md`, the table and Confirmation; scratch: `alert if` set to `${{ always() && false }}` gives `docs:check` rc=0 | verified / reproduced | — |
| 8 | **ADR 0019 cites stale or wrong lines.** It cites `topics/ci.md:122-126`; the rule is now at 126-131 (it was 123-128 at HEAD). Its risk "a type with no label" gives as proof `api/queries_repo.go:809-822`, which is the `gh pr edit` path the code no longer takes: the code does GET `labels/{name}`, and a 404 is the actual proof. `ci.md` says `edit.go:302` asks for "the assignees", but that line has no assignees field. | minor | `grep -n 'writes uses the token of its own' topics/ci.md` gives 127; `gh api …/cli/cli/contents/pkg/cmd/pr/edit/edit.go?ref=v2.107.0`, line 302 | verified | — |
| 9 | **"Does no more" is not held at the workflow level.** A workflow-level `env:`, such as `GH_DEBUG: api` or `BASH_ENV`, or a `defaults.run.working-directory`, passes the rules of `labels.yml`. Docs and ADR say the rule compares the job's trigger, concurrency, jobs, keys, permissions and steps, which is true, but workflow-level `env` is outside it. | minor | Scratch: env `GH_DEBUG` added, rc=0; `working-directory` added, rc=0 | reproduced | — |
| 10 | **Proposal 2's docs ship in this diff.** The register row for 0020, `github.md` "No App reviews…", and the `pull_request_target` / `monad-events` note belong to proposal 2, yet they are in this diff. The user approved "1" only; the rule is one proposal per run unless the user names several. | minor | `git diff monados/claude_docs/topics/ci/github.md monados/claude_docs/decisions/README.md` | verified | The user's choice that the analysis docs ship with proposal 1 |
| 11 | **The new cross-module call and some text are out of line.** `scripts/ci/label` calls `tools/commits/scripts/type` directly. It is the first `scripts/ci` script to reach into a module (principles 1 and 13: a new pattern gets a record); only `ci.md` names the path, not why the boundary allows it. The description of `lint:title` in `tools/commits/Taskfile.yml` still says it only lints. Several new lines exceed the ~90 columns the docs keep (`docs` usage, `checks.md:16`, `github.md:127`, `release.md`). | minor | `grep -n 'tools/' scripts/ci/*` (only `label`); `tools/commits/Taskfile.yml:30-31` | verified | — |

- **Runner-up:**
  - Two choices of the proposal were dropped, and each holds up better.
    - A group per commit (`${{ github.workflow }}-${{ github.sha }}`, `cancel-in-progress: false`). Nothing waits, nothing is cancelled even at 100, and runs never depend on each other. Two alerts can race, but `ci.yml` already solves that with a concurrency for its `alert` alone.
    - `exclude: dependencies` on Chores. It is the form of GitHub's own example, and works whatever the order or matching rule.
  - Another runner-up is to read the type from the squash header on `main` instead of the title. The header is immutable and already linted by Commits, and it removes finding 5. It loses only where a single-commit PR's commit title differs from the PR title, which the notes show.
- **Right as it is:**
  - The three endpoints accept `pull_requests` (GET `pulls/{n}` read, GET `labels/{name}` read, POST `issues/{n}/labels` write), checked in `server-to-server-permissions.json` at `92b5c4d58ad6`.
  - A PR cannot inject through its number or type: the number is matched by `[1-9][0-9]*`, the type by `[a-z]+`, and the title goes after `--`.
  - `labels.yml` passes zizmor and actionlint ("No findings", rc 0), and so does the Bash lint (rc 0).
  - With the labels present, `docs:check` passes and `CONTRIBUTING.md` is in line.
  - Two breaches of the step and of the cache are caught: a `continue-on-error` step, and the dropped `cache-mode: none`.
  - `cli.ts:236-242` at v21.3.0 is `--print-config json`, as `checks.md` says.
  - The `headerPattern` of `conventional-changelog-conventionalcommits` 10.4.1 is `^(\w*)(?:\((.*)\))?!?: (.*)$`, which agrees with `type`, including `feat(x)!:`.
  - The lock pins 10.4.1.
  - `squash_merge_commit_title` is `COMMIT_OR_PR_TITLE`.
  - Every header on `main` but the 4 initial commits ends with ` (#N)`.
  - Merges by Apps start push runs: CI ran on main for Renovate #79 and for the bench PRs.
  - The `queue` key exists in GitHub's docs.

Sources:
- `github/docs` at `92b5c4d58ad6`, read with `gh api`: `content/repositories/releasing-projects-on-github/automatically-generated-release-notes.md`, `data/reusables/actions/actions-group-concurrency.md`, `src/github-apps/data/fpt-2022-11-28/server-to-server-permissions.json`
- `conventional-changelog/commitlint` v21.3.0: `@commitlint/cli/src/cli.ts`
- `conventional-changelog/conventional-changelog` tag `conventional-changelog-conventionalcommits-v10.4.1`: `packages/conventional-changelog-conventionalcommits/src/parser.js`
- `cli/cli` v2.107.0: `api/queries_repo.go`, `pkg/cmd/pr/edit/edit.go`
- Search used only to look for a statement on matching a PR with labels from several categories; none found: [automatically generated release notes](https://docs.github.com/en/repositories/releasing-projects-on-github/automatically-generated-release-notes)
- Scratch copy: `/home/andreaaazo/.claude/jobs/505f1faf/tmp/critic/repo`. Nothing was written in the worktree, and no `gh` call wrote anything.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted. `types.tmpl` now compares each category whole, its keys and its `exclude`, and the `exclude` of the notes; the types of Renovate come from `.github/renovate.json` | Chores above Dependencies, an `exclude` of `feat` in Features and an `exclude` of `fix` in the notes passed, exit 0, in the first round; now C1, C1b, C2, C3, C6, C7 exit 65 | `held:` `.claude/skills/devops-implementa/SKILL.md`, "A check of a configuration compares the whole of what it guards"; `claude_docs/reports/reviews/2026-12-19-implementation-github-refused-the-token-of-monados-release.md` holds a `held:` there for the same class, so the next rung was proposed: a case of `/revisiona eval` (To decide 3) |
| 2 | Accepted. Chores leaves out `dependencies`, as the example of GitHub does, and the check holds it for each type Renovate writes | GitHub documents only the catch-all `*` (`automatically-generated-release-notes.md:48`), not which category takes a pull request with two labels; its example (`:95-100`) leaves `dependencies` out; C1, C1b, C7 exit 65 | `held:` `claude_docs/principles.md`, principle 15: the order of the categories was assumed, not read |
| 3 | Accepted. The exact commands, and the read that proves them, are in "Settings left to the user"; whether the check stays red until then went to the user | the worktree: `task check` exit 201 on the labels alone | `held:` `claude_docs/principles.md`, principle 5; the user kept it red, so that the pull request cannot merge before the labels (To decide 1) |
| 4 | Accepted. ADR 0021 no longer says this run builds the test; the level of test of the Bash scripts went to the user | `claude_docs/topics/ci.md`, "Open points": no script of `../scripts/ci/` has a test; `label` tried with stubs, S1 to S8 | `held:` `claude_docs/principles.md`, principle 4; the user kept it an open point for a later `/qa-analizza` (To decide 2) |
| 5 | Accepted as an open point of `claude_docs/topics/ci.md` | `type` takes any `[a-z]+` before `(`; the title of a merged pull request can still be edited | none: minor |
| 6 | Accepted. `ci.md` and ADR 0021 say that `queue: max` cancels only the runs past 100; `ci.md` records the group for each commit as rejected, since its `alert` would need a group of its own, as CI on `main` does | `actions-group-concurrency.md:18` | none: minor |
| 7 | Accepted. ADR 0023 says that the invariants are the user's and the checks Claude's, which change with the code; its confirmation names where each row runs; the `if` of an `alert`, not compared, is an open point of `ci.md` | `.github/workflows/settings.yml` runs row 6 each morning; `release:publish` runs row 7 | none: minor |
| 8 | Accepted. Cited lines fixed: `ci.md:126-133`, the 404 of "Get a label" for the risk of a missing label, `edit.go:302` and `316-320` | `grep -n "Every workflow asks only to read" claude_docs/topics/ci.md`: line 126 | none: minor |
| 9 | Accepted. The rule compares whole the keys of the top of `labels.yml`, its permissions and its defaults | an `env` at the top and a `working-directory` passed, exit 0; now C4, C5, C8 exit 65 | none: minor |
| 10 | Rejected. The row of 0022, the bullet of `ci/github.md` and ADR 0022 are the work of the audit, which "Change nothing else in the repo, except … an ADR of a decision taken" of `/devops-analizza` lets it write, and which ships before this one: "a report of an analysis with no code change ships alone, as its own change" ("Reports" of `claude_docs/README.md`) | the two lines quoted | none: minor |
| 11 | Accepted in part. `label` keeps calling `type`, with its reason in "Labels" of `ci.md`: the root composes the modules, and `type` needs no tool of its module; the description of `lint:title` fixed; the lines of the docs wrapped to 90 columns, but the paths | `../Taskfile.yml` includes each module; `type` runs no program | none: minor |

### Rebuttal

None: the one rejected finding, 10, is minor.

### To decide

1. "Labels: il controllo nuovo in `task check` resta rosso finché su GitHub non esistono
   le 11 label dei tipi (feat, fix, …) e `.github/settings.json` non è committato. …
   Come procedo?" Recommended: keep it, so that the pull request cannot merge before the
   labels. Answer: "Tienilo (Recommended)", 2026-12-19.
2. "Labels: `scripts/ci/label` e `tools/commits/scripts/type` non hanno un test
   unitario, come nessuno script di `scripts/ci/`. … Cosa faccio?" Recommended: an open
   point, for a later `/qa-analizza`. Answer: "Resta open point (Recommended)",
   2026-12-19; written in "Open points" of `claude_docs/topics/ci.md`.
3. The proposal of finding 1, by "The proposal" of `claude_docs/skills/learning.md`:
   where, "Open points" of `claude_docs/skills.md`, beside the first case of
   `/revisiona eval`; the text, "A second case seeds a check of a configuration that
   compares only a part of what it guards: the categories of `.github/release.yml` read
   by their labels alone, so that an exclude or a category moved passed; found by the
   critic on 2026-12-19, after the jobs of the probe of the release the same day."; the
   fault, row 1. Answer: "Annotalo (Recommended)", 2026-12-19; written there.

## Sources

All read on 2026-12-19.

- `github/docs` at `92b5c4d58ad6`, with `gh api`:
  `content/repositories/releasing-projects-on-github/automatically-generated-release-notes.md`
  (`:48`, `:95-100`); `data/reusables/actions/github-token-scope-descriptions.md:30`;
  `data/reusables/actions/actions-group-concurrency.md:15-20`;
  `src/github-apps/data/fpt-2022-11-28/server-to-server-permissions.json`;
  `src/rest/data/fpt-2022-11-28/issues.json` ("Get a label") and `repos.json`
  (`squash_merge_commit_title`).
- `cli/cli` at v2.107.0: `pkg/cmd/pr/edit/edit.go:302`, `316-320`;
  `pkg/cmd/api/api.go:130`, `308`. Its releases: v2.108.0, 2026-12-16.
- `conventional-changelog/commitlint` at v21.3.0: `@commitlint/cli/src/cli.ts:59-63`,
  `236-242`; `@commitlint/config-conventional/package.json`.
- `conventional-changelog/conventional-changelog` at
  `conventional-changelog-conventionalcommits-v10.4.1`:
  `packages/conventional-changelog-conventionalcommits/src/parser.js`, `headerPattern`.
- `hairyhenderson/gomplate` at v5.3.1: `docs/content/datasources.md:739-751`. Its
  releases: v5.3.2, 2026-12-19.
- `actions/checkout`: its releases, v7.0.1 the latest.
- The repo at `0571be4` and `main` at `0d22db9`: `.github/renovate.json:74`, `:201`;
  `git log --format=%s main`, every header but the first four ending with ` (#N)`.
- The critic also read, with its own tools, the sources its reply names.
