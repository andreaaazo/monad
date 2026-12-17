<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of workflow-alignment, 2026-12-16

Written on `HEAD` `e81ae006236b85866d7be0521a4bfe57c9af0b15` of the lane `lane/ci`, local
and not pushed, whose parent is `1991644` of `main`. Every change is left uncommitted in
the lane, as the coordinator asked: how `e81ae00` ships waits for a design of the lane
skills. GitHub was read with `gh`, GET only, on 2026-12-16; nothing was written there.

It implements the four proposals of
`claude_docs/reports/devops/2026-12-16-workflow-alignment.md`, all approved by the user on
2026-12-16, each with its chosen option, and its two "To decide", both answered yes: if
GitHub refuses the probe of proposal 2, `monad-release` gets no Workflows write and a
design by `/progetta` at the full level comes first; one ADR that supersedes ADR 0091
comes with proposal 4. The owner runs the probe of proposal 2; this run only writes its
steps.

Beside the run, at the request of the coordinator, the review of `e81ae00` by
`/revisiona` was copied unchanged into
`claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md` (`cmp`
identical to its source): its writer could not save it in the main checkout. Its
findings are not acted on here; they go to the next session of this lane. Its finding 1
is proposal 1.

The level of the run is full, by "The level of a run" of `claude_docs/critique.md`:
proposal 3 changes steps of jobs that hold a key (Renovate holds `monad-deps`, Propose
holds `monad-bench`), and proposal 2 is about the release.

## Sources read again

Each fact a proposal rests on, verified on 2026-12-16 before the change:

| Fact | Command | Result |
| --- | --- | --- |
| The drift of P1 | `scripts/settings --check` | exit 1, one field: `can_admins_bypass` `true` in the file, `false` on GitHub |
| `stable` and `main` | `gh api repos/andreaaazo/monad/branches/stable --jq .commit.sha`, and the same for `main` | `7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f`; `f417d661eab75af0bb9a346d09dc8f5193c6f802` |
| A workflow changes between them | `gh api repos/andreaaazo/monad/compare/7e15659...main --jq '[.files[].filename \| select(startswith(".github/workflows/"))]'` | `[".github/workflows/renovate.yml"]` |
| The permission sets of "Update a reference" | `gh api "repos/github/docs/commits?path=src/rest/data/fpt-2026-03-10/git.json&per_page=1"`, then the file at `main` | last change `59e1cdd2c227`, 2026-12-01, as the analysis read; Create and Update a reference: Contents write, or Contents and Workflows write; `serverToServer` and `fineGrainedPat` both true |
| The source of a required check | `available-rules-for-rulesets.md` at `1e6ab0ef577d`, the latest, lines 183-187 | "you can select an app as the expected source of status updates" |
| Task quotes the arguments after `--` | `gh api -H 'Accept: application/vnd.github.raw' "repos/go-task/task/contents/args/args.go?ref=v3.55.0"` and `cmd/task/task.go` | `ToQuotedString` quotes each one with `syntax.Quote(arg, syntax.LangBash)` (lines 44-54), and `CLI_ARGS` is set from it (lines 186-191); Task 3.55.0 is the one pinned in the root `mise.toml`. Quoted, but still run as a template: see the critique, finding 1 |
| No branch `probe` exists | `gh api repos/andreaaazo/monad/branches/probe` | 404, "Branch not found" |

No proposal changed an action or a pinned tool, so no release or deprecation of one was
read again.

## Proposal 1: `.github/settings.json` regenerated

- Done, as option B: `task settings`, with the owner's login, wrote the file from GitHub
  by GET only (every call of the root `scripts/settings` passes `--method GET`).
- Files: `.github/settings.json`, one line: `can_admins_bypass` of `monad-release`, from
  `true` to `false`, as ADR 0097 decided.
- Proof: red, `scripts/settings --check` exit 1 with the diff of that field, before the
  change; green, exit 0 after it. `jq -c '.environments[] | {name, can_admins_bypass}'
  .github/settings.json` gives `false` for all four environments.
- Left: the rebase on `main`, which the strict policy asks before the merge, is part of
  shipping the lane, not of this run. Only CI shows the rest: the first run of Settings
  after the merge, with the token of `monad-settings`, is green, or names the field the
  App cannot read (the open point of `claude_docs/topics/ci.md`).

## Proposal 2: the probe, and no Workflows write

- Done, as option D, in docs and an ADR; the probe itself is the owner's.
- Files: `claude_docs/decisions/0102-monad-release-without-workflows-write.md`;
  `claude_docs/topics/release.md`, its open point rewritten and the condition of the
  gates of `stable` written in its text; I7 of ADR 0101.
- No check: the permissions of the Apps are in no file. The proof is the probe below.

### The probe, step by step, for the owner

Run it before Sunday 2026-12-20 at 20:17, Europe/Zurich: then the scheduled monadOS
Release tries the same move, whether `e81ae00` is merged or not, since `choose` gave
`e3b73c9a6520dd27ad174f3da05db72af677c9b0` on 2026-12-16, past the change to `renovate.yml`
of #80. If that run comes first, it is the trial: its log answers instead. Run it from the
main checkout, in zsh. It changes nothing on GitHub but a branch `probe`, made and
deleted, and a token of one day. Every commit is written in full, so nothing is left to
fill in:

- `7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f`, `stable` today;
- `0c50585dba89f9f93d51b50d1db97ac83fb87869` (#74), the control: five commits past
  `stable`, none of them in `.github/`;
- `e3b73c9a6520dd27ad174f3da05db72af677c9b0` (#86), the commit the release would move
  `stable` to, past `renovate.yml`.

1. Check that the probe still asks the question. All three commands only read:

   ```bash
   gh api repos/andreaaazo/monad/branches/stable --jq .commit.sha
   gh api repos/andreaaazo/monad/compare/7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f...0c50585dba89f9f93d51b50d1db97ac83fb87869 --jq '.status, [.files[].filename | select(startswith(".github/"))]'
   gh api repos/andreaaazo/monad/compare/0c50585dba89f9f93d51b50d1db97ac83fb87869...e3b73c9a6520dd27ad174f3da05db72af677c9b0 --jq '.status, [.files[].filename | select(startswith(".github/workflows/"))]'
   ```

   The first must give `7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f`: otherwise a release
   has already moved `stable`, and its run is the answer. The second must give `ahead` and
   `[]`; the third `ahead` and `[".github/workflows/renovate.yml"]`.
2. Make the token, on GitHub: your avatar, Settings, Developer settings, Personal access
   tokens, Fine-grained tokens, Generate new token. Name `probe-stable`; resource owner
   `andreaaazo`; expiration: custom, tomorrow; repository access: only select
   repositories, `andreaaazo/monad`; repository permissions: Contents, read and write.
   Nothing else, Workflows above all; GitHub adds Metadata, read only, by itself.
   Generate it and copy it.
3. Make the branch at the commit of `stable`, by SSH, with no token:

   ```bash
   git push origin 7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f:refs/heads/probe
   gh api repos/andreaaazo/monad/branches/probe --jq .commit.sha
   ```

   The second command must give `7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f`. No workflow
   runs: every trigger on `push` names `main`.
4. The control: move `probe` to `0c50585` with the token alone, as Publish moves
   `stable` (`--raw-field sha`, `--field force=false`, in
   `monados/scripts/release/publish`). `read -rs` keeps the token out of the history of
   the shell; `GH_TOKEN` wins over the login that `gh` saved:

   ```bash
   read -rs PROBE_TOKEN
   GH_TOKEN=$PROBE_TOKEN gh api user --jq .login
   GH_TOKEN=$PROBE_TOKEN gh api --include --method PATCH repos/andreaaazo/monad/git/refs/heads/probe --raw-field sha=0c50585dba89f9f93d51b50d1db97ac83fb87869 --field force=false
   ```

   The second command must give `andreaaazo`. The third must give `200`, on its first
   line, and a body with `"ref": "refs/heads/probe"` and `0c50585…`: the token may move
   the branch where no workflow changes. Any other answer: the probe is inconclusive, and
   its message names what is wrong (the repository the token may use, Contents write, a
   typo); do steps 6 and 7, then start again from step 2 with a new token.
5. The probe, only after a `200` at step 4: move `probe` on to `e3b73c9`, past the change
   to `renovate.yml`:

   ```bash
   GH_TOKEN=$PROBE_TOKEN gh api --include --method PATCH repos/andreaaazo/monad/git/refs/heads/probe --raw-field sha=e3b73c9a6520dd27ad174f3da05db72af677c9b0 --field force=false
   ```

   `200` and `e3b73c9…` in the body: accepted. Any other status: refused, because the
   control just showed that the same token moves the same branch where no workflow
   changes; keep the status and the message, whatever its words.
6. Delete the branch, by SSH, and check it:

   ```bash
   git push origin --delete probe
   gh api repos/andreaaazo/monad/branches/probe
   ```

   The second command must answer 404, "Branch not found".
7. Delete the token: Fine-grained tokens, `probe-stable`, Delete. Then check it and
   forget it:

   ```bash
   GH_TOKEN=$PROBE_TOKEN gh api user
   unset PROBE_TOKEN
   ```

   The first command must answer 401, "Bad credentials".
8. Give the statuses and the messages of steps 4 and 5 to the lane `ci`, or to a new
   `/devops-implementa`: accepted, the open point of `claude_docs/topics/release.md`
   goes; refused, `/progetta` designs at the full level how the gates of `stable` bind a
   source that a side branch cannot produce, before any permission (ADR 0102);
   inconclusive, nothing changes, and the run of Sunday answers.

What the probe does not prove: that the token of an App is checked as a fine-grained
token is. Both take the same two permission sets on the endpoint (`git.json`); that they
are checked alike is a hope: if they differ, the next release shows it, and its `alert`
opens an issue.

## Proposal 3: five steps of logic out of YAML

- Done, as option D: a task or a script for each step, and no rule.
- Files:
  - the title: `tools/commits/scripts/lint`, whose `--stdin`, used only by CI, became
    `--title TITLE` and `--number NUMBER` (it sets `MONAD_LINT_PR_TITLE=1` itself, so no
    title is ignored; an empty NUMBER lints the title alone); the task `lint:title` in
    `tools/commits/Taskfile.yml`, which passes `"${PR_TITLE:?…}"` and `"${PR_NUMBER:-}"`
    from the environment, never through a template of Task, and in the root
    `Taskfile.yml`; `.github/workflows/ci.yml` runs `task lint:title`, with `PR_TITLE`
    and `PR_NUMBER` in the env of its step;
  - the open files: the root `scripts/ci/raise-open-files`, which raises the limit of its
    own process with `sudo --non-interactive prlimit`, then runs its command in its
    place; `.github/workflows/monados.yml` runs
    `../scripts/ci/raise-open-files 524288 -- task test:host` in `monados/`;
  - the entry test: the root `scripts/ci/changed`, `git diff --quiet` on one file,
    printed as `changed=true` or `changed=false`; `.github/workflows/monados-benchmarks.yml`
    redirects it into `GITHUB_OUTPUT`;
  - the merge wait: the root `scripts/ci/auto-merge`, the same loop, with the `gh` of
    the runner as before, and a check that `GH_TOKEN` is set;
  - the version of mise: `scripts/ci/install-mise --print-version`, and the root
    `scripts/ci/renovate-constraints`, which prints `constraints={"mise":"<version>"}`;
    `.github/workflows/renovate.yml` redirects it into `GITHUB_OUTPUT`;
  - `tools/maps/templates/ci.tmpl`: the map finds a task after `-- `, as well as at the
    start of a line;
  - `CONTRIBUTING.md`: the row of Commits names `PR_TITLE='<title>' task lint:title`,
    and the map, redrawn, shows `task lint:title`.
- Differences from the YAML they replace, each stricter: `changed` fails (66) when the
  history is missing, where the step printed `entry=false`; `install-mise` says its
  version, where `sed` parsed its text; `auto-merge` stops (78) without `GH_TOKEN`;
  `raise-open-files` never asks a password.
- Proofs, all in the working tree but the map, in a scratch copy:
  - The first form, `task lint:title -- "<title>" --number <n>`, was tried first and
    replaced after finding 1 of the critique. The form kept: with `PR_NUMBER=42`,
    `PR_TITLE='feat(monados): add the network slice' task lint:title` exit 0;
    `'feat(monados): Add the network slice.'` exit 201 from Task around the 3 of
    commitlint (lower case, ending punctuation); without `PR_NUMBER`, exit 0; without
    `PR_TITLE`, "PR_TITLE: set PR_TITLE to the title of the pull request" and exit 201.
    The script alone: `--number 0` and an empty title exit 64 with the usage;
    `"Merge branch 'main'"` exit 3, so no title is ignored.
  - A hostile title: ``docs(repo): explain {{.home}} {{/* x */}} `id` $(id) it's.``
    reached commitlint as written (its `--- input ---` line), and so did
    `docs(repo): explain {{.HOME}} {{env "PROBE_SECRET"}}` with `PROBE_SECRET` set;
    `x {{template "y"}}` failed on `subject-empty`, a message of commitlint, not of Task.
  - `scripts/ci/renovate-constraints` printed `constraints={"mise":"2026.12.4"}`, the
    version of `RELEASE_TAG`.
  - `scripts/ci/changed`, in a `mktemp -d` repository: `changed=false` on a committed file,
    `changed=true` once changed, exit 66 on a file that does not exist.
  - `scripts/ci/raise-open-files` with a `sudo` and a `prlimit` that only print: it called
    `sudo --non-interactive -- …/prlimit --pid 1000449 --nofile=524288`, and the command
    then ran as pid 1000449, so in the same process that got the limit; the exit status
    of the command came through (7); `52x` and a missing command exit 64.
  - `scripts/ci/auto-merge` with a `gh` that answers `OPEN` twice, then `MERGED`, and a
    `sleep` that returns at once: merge, three views, two updates of the branch, exit 0;
    with no `GH_TOKEN`: exit 78; with the wait set to -1 in a copy: the warning, exit 0.
  - The map without the change of `ci.tmpl`, in the scratch copy: `docs --check` shows
    `-        monados_hosts["VM (hosts)<br/>task test:host"]` and
    `+        monados_hosts["VM (hosts)"]`; with it, no difference.
  - ShellCheck reads the new scripts: an unquoted `${target_file}` in
    `scripts/ci/changed`, in the scratch copy, fails `tools/checks/scripts/bash/lint .`
    with SC2086.
- Only CI shows: the five steps on a runner. Commits on the pull request of this change:
  its log shows `task: [commits:lint:title] … lint . --title "${PR_TITLE:?…}" --number
  "${PR_NUMBER:-}"`, then the `⧗ input` of commitlint, twice; red, the lines `✖` of
  commitlint and "exit status 3". VM (hosts) after the merge: red
  with "raise-open-files: error: sudo or prlimit refused" if sudo asks a password, or
  "a host is installed with more open files than this shell may have" if the limit did
  not reach the task. Measure: `changed=true` or `changed=false` in its log; red,
  "changed: error". Propose: red, "auto-merge: error: GitHub refused the auto-merge".
  Renovate, within the hour after the merge: `constraints={"mise":"2026.12.4"}` in the log
  of the step; red, "renovate-constraints: error".

## Proposal 4: a row for each job, checked, and a link in each alert

- Done, as option B, with To decide 2: ADR 0101 supersedes ADR 0091.
- Files: `CONTRIBUTING.md`, four rows (Propose, Choose, Publish, Renovate), the first
  cell of the four rows of CI, now `Checks, in the CI workflow` and so on, and the
  sentence before the table, which now holds only for the jobs that run a task;
  `tools/maps/templates/workflows.tmpl`, the rule; `tools/maps/scripts/docs`, its usage
  text; the root `scripts/ci/alert`, the link in the body of the issue;
  `claude_docs/decisions/0101-ci-target-architecture-rows-and-thin-yaml.md`, ADR 0091
  marked superseded, and the register.
- The rule: for each job of a workflow that is not called by another, but `gate` and
  `alert`, a row of "When a Check Fails" (and of no other section) whose first cell is
  `<name>, in the <workflow> workflow`; for a job that calls a reusable workflow, a row
  for each job of the called one, by the name GitHub shows, `Benchmark (…) / Propose the
  result, in the monadOS workflow`; and a `name` on every job.
- Three differences from the text of the proposal: the row of Choose says to run
  `monados/scripts/release/choose` with `gh` logged in, since it only reads, and not
  "not on the PC"; the link is in the body of the issue, which every comment sits under,
  and not in each comment; and the assert of a `name` on every job, since a row names a
  job as GitHub shows it.
- Proofs: the rule was red on the tree as it stood, before the rows: "the job Choose the
  last green commit of monados-release.yml has no row in the table of failures of
  CONTRIBUTING.md: add one, with what to run and the usual fix". In a new scratch copy,
  after the fix of finding 5, `tools/maps/scripts/docs --check` failed on each of eight
  breaches, with the job it names: the row of Renovate removed; the row of Propose
  removed (`Benchmark (…) / Propose the result of monados.yml`); the row of Choose
  removed; the job Test renamed `Unit tests`; the row of Renovate only in a table after
  the section; the `name` of the job Renovate removed ("the job renovate of renovate.yml
  has no name: add one"); the job Compare of Settings renamed `Test` and its row removed,
  the trial of the critic (`the job Test of settings.yml`); the row of Renovate naming
  the Settings workflow. Green, exit 0, with the rows. The alert, with a `gh` and a `mise` that only print, wrote the body
  "monadOS Release failed on main: https://github.com/andreaaazo/monad/actions/runs/1.
  What to do for each job: https://github.com/andreaaazo/monad/blob/main/CONTRIBUTING.md#when-a-check-fails.
  Close this issue once it is green again; until then, each red adds a comment."
- Only CI shows: the link in a real issue, at the next red on `main`.

## Settings left to the user

| Setting | Who | The GET that proves it, and what it must give |
| --- | --- | --- |
| None changes for P1: the file follows GitHub | — | `task settings:check` from the root: exit 0, no output; after the merge, `gh run list --workflow settings.yml --branch main --limit 1 --json conclusion --jq '.[0].conclusion'`: `success` |
| The probe of P2: a branch and a token, both deleted | the owner, by the steps above | `gh api repos/andreaaazo/monad/branches/probe`: 404; `GH_TOKEN=$PROBE_TOKEN gh api user`: 401 |
| `monad-release` without Workflows write | stays as it is (ADR 0102) | none: `gh api apps/<slug>` answers 404 for a private App; the owner reads it on the page of the App, Permissions, Repository permissions, Workflows: "No access" |

## Order of the pull requests

How `e81ae00` ships waits for a design of the lane skills; what that design must keep:

1. P1 goes with `e81ae00`, never after it: `e81ae00` adds `.github/settings.json`, so
   nothing can go before it, and Settings runs on the merge that adds it, red while the
   field differs.
2. The probe of P2 before Sunday 2026-12-20 at 20:17, Europe/Zurich, merged or not; ADR
   0102 and the text of `claude_docs/topics/release.md` with any of the pull requests,
   since they change no code.
3. P3 and P4 apart or together, after `e81ae00`: they share `CONTRIBUTING.md` and ADR
   0101, so ADR 0101 goes with the later of the two. Nothing to wait for between them
   but a green `Gate`.

## What `task check` said

- `task check` from the root, last run after the fixes of the critique: exit 0 in 34 s,
  "all checks passed!", actionlint and zizmor 1.33.1 on every workflow and on the setup
  action, ShellCheck and shfmt on the new scripts. A run before it failed on yamllint,
  a line of 124 characters in `tools/commits/Taskfile.yml`, now folded.
- `task test:unit`, after the fixes: exit 0 in 23 s, 95 unit tests passed and none
  failed, and the Go tests of `tools/monad-yamlfmt`, since scripts and Taskfiles changed.
- `task lock:check` was not run: no lock changed.
- `claude_docs/checks`: exit 0 once the critique below was written; before it, it
  printed the two ADRs whose critique it names.

## Verified, and not verified

- Verified on the PC: every proof above; the sources in "Sources read again".
- Not verified: the four scripts on a runner of GitHub (its `sudo` without a password,
  its `prlimit`, its `gh`, the warning read as an annotation); the probe; whether
  `monad-settings` reads every field of `.github/settings.json`; whether the token of an
  App and a fine-grained token are checked alike on a reference.

## How to undo it

- Before the merge: `git checkout -- <file>` for each file changed, and delete the
  scripts and the two ADRs, which are drafts until then (`claude_docs/README.md`, "The
  register"); ADR 0091 goes back to Accepted.
- After the merge: revert the commit of each pull request. P1 needs no undo: the file
  says what GitHub holds. P2: the owner deletes the branch and the token, as steps 6 and
  7 say.

## Independent critique

- Level: full, because proposal 3 changes steps of jobs that hold a key (Renovate holds
  `monad-deps`, Propose holds `monad-bench`), and proposal 2 is about the release.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings, 12 rows after the split: 11 accepted, 1 rejected, 0 to decide; 0
  withdrawn after the rebuttal; 0 settled later by the user for the critic. Cost: 136,749
  tokens, 8.5 minutes (510,347 ms, 37 tool calls), as the completion of the subagent
  reports them.

### Brief

The work: an implementation, in the CI/CD of the monad monorepo, of four approved proposals. The repo is the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci` (root of the monorepo; monados is in `monados/`), branch `lane/ci`, at `HEAD` `e81ae00` (local, not pushed). The whole change is uncommitted there: read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/ci diff HEAD` and `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/ci status --short`, and read every untracked file whole:
- `scripts/ci/auto-merge`, `scripts/ci/changed`, `scripts/ci/raise-open-files`, `scripts/ci/renovate-constraints` (new scripts);
- `monados/claude_docs/decisions/0101-ci-target-architecture-rows-and-thin-yaml.md` and `monados/claude_docs/decisions/0102-monad-release-without-workflows-write.md` (new ADRs; the register `monados/claude_docs/decisions/README.md` and ADR 0091 changed too);
- `monados/claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`: the author's record of this run. Of it, attack as work only the section "### The probe, step by step, for the owner", and the tables "Settings left to the user" and "Order of the pull requests"; do not take its other sections as evidence of anything.
- `monados/claude_docs/reports/devops/2026-12-16-workflow-alignment.md` is NOT part of the work: it is the analysis that holds the approved proposals (read its section 7, proposals 1 to 4, and section 10, "To decide"). Part of the uncommitted diff of `monados/claude_docs/topics/ci.md` and `monados/claude_docs/topics/release.md` came from that analysis run (its "Docs fixed in this run"); the whole diff of those two files is still in scope.

What the user approved, on 2026-12-16: proposals 1 (option B), 2 (option D), 3 (option D) and 4 (option B) of that analysis. "To decide 1": yes, if GitHub refuses the probe of proposal 2, `monad-release` gets no Workflows write, and a design by `/progetta` at the full level comes first. "To decide 2": yes, one ADR that supersedes ADR 0091, with proposal 4. The owner runs the probe of proposal 2 himself: the implementer only writes its steps for the owner, and writes nothing on GitHub. The changes stay uncommitted in the lane. Does the change do what was approved, no less and no more?

The bar, file by file:
- `monados/claude_docs/principles.md`, whole.
- `monados/claude_docs/topics/ci.md` and `monados/claude_docs/topics/release.md`, as they stood at `HEAD` and as changed.
- The ADRs in force of the areas `ci` and `release`: `cd /home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados && claude_docs/checks --decisions ci release monados` lists them (now including the two new ones). A choice marked "Decided by: user" or "(the user decided)" is a constraint, not a defect.
- The two sections "Rules of this repo for CI/CD" and "Built to last (ADR 0062)" of `monados/.claude/skills/devops-implementa/SKILL.md`.
- `monados/claude_docs/code/scripts.md` for the template every script follows, and "An argued choice" and "Reports" of `monados/claude_docs/README.md` for the shape of an ADR.

For the fidelity of the docs: for each path the change touches, read its doc first (`monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/release.md`, `monados/claude_docs/code/benchmarks.md`, `monados/claude_docs/code/scripts.md`, `CONTRIBUTING.md`), write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

Find what is wrong. Each finding with evidence anyone can rerun: a `file:line`, a command and its output, or a source with its path and version. In particular: does any new script, task or workflow step behave differently from the YAML it replaced in a way that breaks a job on a runner of GitHub (paths, working directories, which `gh`, `sudo`, step outputs, exit codes, quoting of an attacker-written pull request title); does the new rule of `tools/maps/templates/workflows.tmpl` miss a breach it claims to catch, or fail on a valid tree; would the probe steps for the owner give a wrong answer, leave something behind, or risk the repository; does any ADR break the shape of "An argued choice", contradict an ADR in force, or claim a check that does not exist; is anything approved left undone, or anything unapproved done.

Rules you keep by your words: no WebFetch; no long test (no `task test:*` but `task test:unit`, no `task bench`, no VM, no image build; `task check` and `task test:unit` are allowed); write nothing in the working tree or on GitHub (every `gh api` call is a GET, with no `--method` other than GET; never `gh pr`, `gh run rerun`, `git push`); trials, if any, in a `mktemp -d` scratch copy outside the working tree (there, `git add` every new file, since some checks read the repo through git), with `MISE_TRUSTED_CONFIG_PATHS` set to the copy for its mise configs.

Reply with: the tools you have; a table of findings (#, gravity blocking/important/minor, finding, evidence, how sure: verified/inferred, what would refute it); the strongest option the change missed for its weakest part; and what you found right.

### Reply

- **What I was given, and what I was not.** I was given the uncommitted diff of the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci` (lane/ci, HEAD `e81ae00`), the four new scripts, ADRs 0101 and 0102, and the bar files. Of the author's report I judged only "The probe, step by step, for the owner", "Settings left to the user" and "Order of the pull requests". The brief gave no verdict from the author. Nothing was written in the working tree or on GitHub: every `gh` call was a GET, and all trials ran in `mktemp -d` scratch directories, which are now deleted.
- **Tools:** Read, Bash, WebSearch, Yield, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The new title lint evaluates the pull request title as a Go template.** Task treats `CLI_ARGS` as a template, so `{{…}}` in the title is expanded before the lint script sees it. What gets linted is not the header GitHub will write. An outsider can write a title that passes the gate and then lands an invalid squash header on `main`. From then on, `task lint:commits` (which lints the whole history) fails on every pull request. `main` cannot be rewritten (`non_fast_forward`, no bypass). The title can also print environment variables into the public log. The `printf … \| lint --stdin` it replaced had none of this. `topics/ci.md` ("reaches the script as one word, never as shell") and the risk row of ADR 0101 claim the input is safe, but they tested only shell injection. | blocking | Task 3.55.0, the version pinned in root `mise.toml:18`, on a scratch copy of the tree: `task --dry lint:title -- '{{"feat(monados): add the slice"}}{{/* Bad Title. */}}' --number 9` → `lint . --title 'feat(monados): add the slice' --number 9`. Also: `… 'docs(repo): explain {{.HOME}} and {{.GITHUB_SHA}} here'` → `--title 'docs(repo): explain /home/andreaaazo and  here'`. A minimal include+`task:` Taskfile with `FOO_SECRET=s3cret` and title `{{.FOO_SECRET}} {{env "FOO_SECRET"}}` → `[feat: x s3cret s3cret]`. Title `x {{template "y"}}` → exit 1, a template error instead of a lint message. Files: `tools/commits/Taskfile.yml` (`lint . --title {{.CLI_ARGS}}`), `.github/workflows/ci.yml` (lint:title step) | reproduced | A run of Task 3.55.0 in which `{{…}}` inside an argument after `--` reaches `CLI_ARGS` unexpanded |
| 2 | **The probe's deadline is wrong.** The probe steps (report line 67), "Order of the pull requests" item 2 (line 245) and `topics/release.md:182` all tie the probe to "the first release after the merge of e81ae00" or "the next change to a workflow". In fact `main` already crosses a workflow change (#80, `renovate.yml`), and Choose already picks a commit past it. So the next scheduled monadOS Release, Sunday 2026-12-20 at 20:17 Europe/Zurich, will try to move `stable` across a workflow change whether or not the lane merges. The owner is told he has more time than he has. | important | `monados/scripts/release/choose` (read-only) → `commit=e3b73c9a6520…`. `gh api …/commits/e3b73c9/check-runs` → `Gate` success and `monadOS Gate` success. `gh api …/compare/7e15659...main` lists `f2617e8 … (#80)` before `e3b73c9 (#86)`. `stable` = `7e15659`. Cron `17 20 * * 0` in `monados-release.yml:99`. `date -d 2026-12-20 +%A` → Sunday. ADR 0102's own Context says `main` is past #80 | verified | Choose skipping `e3b73c9`, or `stable` no longer being at `7e15659` |
| 3 | **Both ADRs cite a critique that does not exist, and `claude_docs/checks` fails on both.** The "Critique" sections of ADRs 0101 and 0102 name the section "Independent critique" of the implementation report. That report has no such section, and its "see the end of this report" for the checks has nothing at the end. Under "An argued choice" they should say `PENDING`, or name the strongest objection and how it ended. | important | `cd monados && claude_docs/checks` → `0101…: its critique names no report that holds one, and is not marked PENDING`, the same line for `0102…`, exit 1. `grep -n '^#' reviews/2026-12-16-implementation-workflow-alignment.md` shows no critique heading | verified | `claude_docs/checks` exiting 0 on the tree |
| 4 | **The probe can give a wrong "refused".** Step 4 says "Any other status: refused", and step 7 then sends a refusal to `/progetta` for a full-level design. Several other failures would also give a non-200: `HEAD` left literally in `--raw-field sha=HEAD`, a typo, a 404 from a wrong repository selection on the token, or a 422 "Object does not exist" or "not a fast forward". Each would be read as GitHub refusing a token without Workflows write. The steps neither name the message that means a workflow refusal nor treat other answers as inconclusive. Step 1 also does not store the SHA in a variable for step 4. | important | Report "### The probe, step by step, for the owner", steps 4 and 7 | inferred | A step that classifies the answer by its message (the `workflow` permission refusal) and calls the rest inconclusive |
| 5 | **The new rule asks for a row per job name, not per job.** A job in one workflow passes on another workflow's row that has the same name. I renamed the Settings job `Compare` to `Test` and deleted its row: `docs --check` asked only for the maps; after `docs` it passed with exit 0, matched by CI's row "Test". ADR 0101 I9 says "each job … has its row". | minor | Scratch copy: `sed -i '45s/name: Compare/name: Test/' .github/workflows/settings.yml`, delete `^| Compare, in the Settings workflow`, `tools/maps/scripts/docs`, then `docs --check` → exit 0. Template `tools/maps/templates/workflows.tmpl:12,56` | reproduced | The same trial failing on the tree |
| 6 | **"Order of the pull requests", item 1, is wrong.** It says P1 "goes with `e81ae00` or before it". It cannot go before: `.github/settings.json` does not exist before `e81ae00`, which adds it. | minor | `git cat-file -e 1991644:.github/settings.json` → "exists on disk, but not in '1991644'". `git show --stat e81ae00 -- .github/settings.json` → 438 insertions | verified | The file existing on `main` before `e81ae00` |
| 7 | **ADR 0102 misstates where D loses.** "Why it wins" says D loses to B on developer experience, which is not one of its drivers. In its own matrix D loses on durability ("stable stays behind after a change to a workflow"), its second driver. Its risk row "The probe differs from the App" gives as proof "the first release after the merge shows it": that is a hope, and "An argued choice" asks for it to be called one. | minor | `0102-monad-release-without-workflows-write.md`, Drivers, Options row D, Why it wins, Risks row 2. `claude_docs/README.md:128,132-133` | verified | A driver of developer experience in ADR 0102 |
| 8 | **ADR 0101 rejects "zizmor alone" on a condition it says it meets.** Its "Would win if" is "I2 moves the shell out of YAML, which this ADR does", yet the option stays rejected and is deferred to "the next audit" without being weighed again. ADR 0101 I8 also adds "which links to the table of failures", and Confirmation counts I8 as checked by `task check`. No check reads the link in `scripts/ci/alert`; only the heading is asserted. | minor | `0101-…md`, Rejected (last row), Revisit when, I8 row, Confirmation. `workflows.tmpl:26-27` | verified | A check that ties the alert URL to the anchor |
| 9 | **Small departures from the approved text.** Proposal 3 said "I2 stays an open point" in `topics/ci.md`; the open point was removed and the fact moved into the body. Proposal 2 planned an ADR of `release` only "if refused"; ADR 0102 is written before the probe answers. The extra "a `name` on every job" assert is not in proposal 4, though the row rule needs it. | minor | Analysis section 7, P2 "Touches" and P3 "Touches". `git diff HEAD -- monados/claude_docs/topics/ci.md` (Open points) | verified | The user's approval covering these |

- **Runner-up for the weakest part (finding 1).** Call the script directly from YAML: `tools/commits/scripts/lint . --title "${PR_TITLE}" --number "${PR_NUMBER}"`. Keep `task lint:title` for the PC, and have the CONTRIBUTING row name both. This still meets I2 ("one task or one script"), keeps the same bash quoting the old step had, and takes Task's templating off the attacker-controlled input. Another way: the script reads the title from standard input or from the environment (`PR_TITLE`), which Task passes through without templating (that path I did not test). Either way, the risk row of ADR 0101 should get a test with `{{…}}` in the title.
- **Right as it is:**
  - P1: `scripts/settings --check` (GET only) exits 0 on the tree.
  - The new scripts keep the old paths and working directories: `scripts/ci/changed` runs from the root, and `../scripts/ci/raise-open-files` from `monados/`.
  - The new scripts are mode 755 on disk with `core.fileMode=true`, so `git add` records 100755.
  - `auto-merge` gets `GH_TOKEN` in its step env (`monados-benchmarks.yml:100`).
  - The Propose job checks out `main`, which holds the script.
  - `changed` and `auto-merge` are equivalent to the YAML they replace, or stricter.
  - `raise-open-files` raises its own PID and then `exec`s, so the task inherits the limit as before. `sudo-rs` (the `sudo` of recent Ubuntu) accepts `--non-interactive` (its `cli/mod.rs:700`).
  - `renovate-constraints` prints `constraints={"mise":"2026.12.4"}`, and Renovate's regex manager on `install-mise` is untouched.
  - Shell injection through the title is closed: `syntax.Quote` in Task v3.55.0 `args/args.go`, reproduced. Only template evaluation is open (finding 1).
  - The row rule passes on the tree. Its section bounds stop at the next `## ` and do not stop at `###`.
  - `ci.tmpl` finds the task after `-- `.
  - The SSH push of `probe` starts no workflow: every `push` trigger names `main`. It passes `all-branches`: `7e15659` is verified as signed.
  - The rulesets of `stable` bind only the name and `integration_id` 15368, as ADR 0102 says. Only `monad-release` bypasses `stable-branch-release`, so the I7 condition is consistent.
  - The new CONTRIBUTING row for Choose is accurate: `choose` runs read-only from the PC.
  - ADR 0091 is marked "Superseded by 0101", and the register gains two lines at the end only.

Files: /home/andreaaazo/Dev/monad/.claude/worktrees/ci/tools/commits/Taskfile.yml, /home/andreaaazo/Dev/monad/.claude/worktrees/ci/.github/workflows/ci.yml, /home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/topics/release.md, /home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/topics/ci.md, /home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/decisions/0101-ci-target-architecture-rows-and-thin-yaml.md, /home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/decisions/0102-monad-release-without-workflows-write.md, /home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md, /home/andreaaazo/Dev/monad/.claude/worktrees/ci/tools/maps/templates/workflows.tmpl

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Rerun: `task --dry lint:title -- '{{"feat(monados): add the slice"}}{{/* Bad Title. */}}' --number 9` gave `--title 'feat(monados): add the slice' --number 9`; `{{.HOME}}` became `/home/andreaaazo`; `{{env "PROBE_SECRET"}}` became `s3cret`; in a `mktemp -d` Taskfile, `CLI_ARGS_LIST` with `shellQuote` was run as a template too, and `"${TITLE}"` read by the shell was not. Fix: the title reaches the script only from the environment: `tools/commits/Taskfile.yml` runs `lint . --title "${PR_TITLE:?…}" --number "${PR_NUMBER:-}"`, `ci.yml` runs `task lint:title` with `PR_TITLE` and `PR_NUMBER` in the env of its step; the script lints the title alone on an empty `--number`. Proof: ``docs(repo): explain {{.home}} {{/* x */}} `id` $(id) it's.`` and `docs(repo): explain {{.HOME}} {{env "PROBE_SECRET"}}` reached commitlint as written (`--- input ---`); `x {{template "y"}}` failed on `subject-empty`, from commitlint. The env route over the runner-up keeps one task for the PC and CI (I9). `topics/ci.md`, `code/scripts.md`, the row of Commits and the risk row of ADR 0101 now say so |
| 2 | Accepted | Rerun: `monados/scripts/release/choose` gave `commit=e3b73c9a6520dd27ad174f3da05db72af677c9b0`; its check runs `Gate` and `monadOS Gate` success, app 15368; `compare/7e15659...e3b73c9` `ahead`, `[".github/workflows/renovate.yml"]`; `TZ=Europe/Zurich date -d '2026-12-20 20:17'` Sunday, CET. Fix: the deadline is Sunday 2026-12-20 at 20:17, merged or not, in the probe, the order of the pull requests, `topics/release.md` and the Context and Consequences of ADR 0102 |
| 3 | Accepted | Rerun: `claude_docs/checks` printed both lines, exit 1: the skill launches the critic after the ADRs, so this section did not exist yet. Fix: this section, and "What `task check` said" no longer points at the end; `claude_docs/checks` exit 0 after it |
| 4 | Accepted | Rerun: step 4 read any status but 200 as refused, and HEAD was left to fill in. Fix: every commit written in full; a control first, `probe` to `0c50585` (#74; `compare/7e15659...0c50585` `ahead`, no file in `.github/`), which must answer 200; only then a status other than 200 on `e3b73c9` counts as refused, whatever its message, since the same token just moved the same branch; any other answer is inconclusive |
| 5 | Accepted | Rerun: the rule matched `^\| <name>(,\| \|)`, and `git show HEAD:CONTRIBUTING.md` has, at line 311, the row of CI whose first cell is `Test` alone, which a job `Test` of any workflow passed on. Fix: the first cell is `<name>, in the <workflow> workflow`, bound to the `name` of the workflow; the four rows of CI gained `, in the CI workflow`. Proof, in a new scratch copy: the trial of the critic fails ("the job Test of settings.yml has no row…"), and so does a row naming the wrong workflow; the six earlier breaches still fail; exit 0 with the rows |
| 6 | Accepted | Rerun: `git cat-file -e 1991644:.github/settings.json` gave "exists on disk, but not in '1991644'", exit 128. Fix: item 1 says P1 goes with `e81ae00`, never after it |
| 7 | Accepted | Rerun: ADR 0102 lists security, durability and evidence as drivers, no developer experience. Fix: "Why it wins" says D loses on durability and why that is accepted; the risk row calls the likeness of App and token a hope |
| 8a | Accepted | Rerun: the Rejected row of zizmor alone named a condition the ADR met. Fix: the row says it met it, and that dropping actionlint was not proposed or approved; an open point of `topics/ci.md` holds it |
| 8b | Accepted | Rerun: `tools/maps/templates/workflows.tmpl` asserts the heading of the table, not the URL of `scripts/ci/alert`. Fix: the row I8 and the Confirmation of ADR 0101 say the link has no check, and an open point of `topics/ci.md` says so; a check of it was not proposed |
| 9a | Accepted | Rerun: the analysis, line 425: "`claude_docs/topics/ci.md` (I2 stays an open point, with no step left)". Fix: the open point is back, with no step left, and the link of 8b beside it |
| 9b | Rejected | The user's answer to "To decide 1", in the brief: "yes, if GitHub refuses the probe of proposal 2, `monad-release` gets no Workflows write, and a design by `/progetta` at the full level comes first", is a decision the user took on 2026-12-16, and `claude_docs/README.md:178` gives "A decision with real alternatives, which the user took" an ADR. It holds whatever the probe answers: accepted, no Workflows write is needed; refused, none by that choice. Minor, so not sent back |
| 9c | Accepted | Rerun: proposal 4 does not name it. Fix: none to the code, since a row names a job as GitHub shows it; the section of proposal 4 lists it among the differences from the proposal |

### Rebuttal

None: the only rejected finding, 9b, is minor, and stays with its counter-evidence
(`claude_docs/critique.md`, "The verdicts").

## Sources

- The approved proposals: `claude_docs/reports/devops/2026-12-16-workflow-alignment.md`,
  section 7 (proposals 1 to 4), section 10 ("To decide"), and line 425 (I2 stays an open
  point).
- GitHub, read with `gh`, GET only, on 2026-12-16: `repos/andreaaazo/monad/branches/stable`
  (`7e15659…`), `branches/main` (`f417d66…`), `branches/probe` (404);
  `compare/7e15659...main` (the commits, #80 `f2617e8`), `compare/7e15659...0c50585` (no
  file in `.github/`), `compare/0c50585...e3b73c9` (`renovate.yml`);
  `commits/e3b73c9/check-runs` (`Gate` and `monadOS Gate` success, app 15368).
- `monados/scripts/release/choose`, run read-only on 2026-12-16: `commit=e3b73c9…`;
  `.github/workflows/monados-release.yml`, the schedule `17 20 * * 0`.
- `github/docs`, `src/rest/data/fpt-2026-03-10/git.json`, last changed in `59e1cdd2c227`
  on 2026-12-01: the permission sets of Create and Update a reference.
- `github/docs`, `content/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets.md`
  at `1e6ab0ef577d`, lines 183-187: the app as the expected source of a status.
- `go-task/task` at `v3.55.0`: `args/args.go` lines 44-54 and `cmd/task/task.go` lines
  186-191, the quoting of `CLI_ARGS`; the templates run on it, tried on the PC with the
  Task 3.55.0 of the root `mise.toml`, and in a `mktemp -d` Taskfile for
  `CLI_ARGS_LIST` and an environment variable.
- The bar: `claude_docs/principles.md`, `claude_docs/topics/ci.md`,
  `claude_docs/topics/release.md`, `claude_docs/critique.md`, `claude_docs/README.md`
  ("An argued choice", "Reports", "When to write what"), `claude_docs/code/scripts.md`,
  and the ADRs in force of `ci` and `release`.
