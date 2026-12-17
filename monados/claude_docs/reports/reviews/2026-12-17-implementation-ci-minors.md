<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of ci-minors, 2026-12-17

The commit of `HEAD`: `30b2e4b5d2ea2abba74744f56a51af99ac2a4467`, `main` right after the
merge of #98, on the branch `lane/ci-minors`, in the worktree `.claude/worktrees/ci-minors`
of the root. The change is uncommitted (`git diff HEAD`, 8 files). It implements the
minor findings 1, 3, 5, 6, 7, 8 and 9 of the review
`claude_docs/reports/reviews/2026-12-17-lane-ci.md`, each with the fix it proposes, and
a tenth finding named in item 10 of "Known and open" in the body of #98: the root
`scripts/settings`, line 234, gives "GitHub refused to give …: the token cannot read it"
for any failed GET, a network timeout included, where exit 69 is right and the cause is
not. Out of this lane, by the request: finding 2 (`Skill` in `lead.md`, for the lane of
the coordinator) and finding 4 (the lane `landing` edits "The register" of
`claude_docs/README.md`). No new ADR. Started by `/lead-coordina`; the user asked for a
fast and lean round, `task check` and `task test:unit` only. Nothing is committed.

## Level

Normal, because the change is a two-way door that reaches the pipeline: a rule of
`tools/maps`, which `task check` runs in CI and whose looseness was silent, and the text
of a message of the root `scripts/settings`, which the workflow Settings runs ("The
level of a run" of `claude_docs/critique.md`). Not full: no permission, step, key or
command of a job that writes or holds a key changes. The job Settings makes the same
GET requests with the same token of `monad-settings`, which only reads, and only the
words of one failure and of the usage change; the job `alert` of `ci.yml` is not
touched, only the check that reads its group. `/consegna` sets the level again from the
change. The user named no level. So one critic ran, and no mutation trial.

## Doors

Every point is a two-way door: a template of checks, the text of a script, and docs, each
undone by reverting its lines, with nothing lost. Nothing reaches a machine or a
release.

## What was touched, in order

1. `tools/maps/templates/workflows.tmpl`: the rule on the group of the `alert` of
   `ci.yml` (finding 3).
2. The root `scripts/settings`: the message of `read_api` and the exit status in the
   usage (finding 10).
3. The root `CONTRIBUTING.md`: the run of Monday (finding 5).
4. `claude_docs/topics/ci/alerts.md`: who reaches the token of the `alert` (finding 1),
   and what the rule of the group checks (finding 3).
5. `claude_docs/topics/ci.md`: the rule of the group (finding 3) with its long line
   (finding 9), and an open point for findings 6 to 9 on the ADRs.
6. `claude_docs/topics/release.md` and `claude_docs/skills.md`: the long lines (finding 9).
7. `claude_docs/topics/ci/github.md`: what exit 69 of the root `scripts/settings` says
   (finding 10).

## The points

### 1. `alerts.md` treated the `if` of the job `alert` as a bound: done

- Files: `claude_docs/topics/ci/alerts.md`. Door: two-way.
- The paragraph now says that the `if` bounds no one, since it is part of the file the
  pull request can change, and names the two bounds: a fork gets no write token, and
  only the owner, `monad-deps` and `monad-bench` write a branch other than `main` and
  `stable`, by `side-branches` (ADR 0105). Found while writing it: the sentence before
  it, "it checks out `main` first, so the scripts of the pull request stay out of it",
  had the same fault, since the checkout is part of the same file; it now holds only for
  a pull request that leaves the job as it is, and the checkout is named with the `if`.
- Verified: `forked-write-permission.md` of `github/docs` at `dc428f9a2c66`, read with
  `gh api` on 2026-12-17: "typically you can't grant write access", with the exception
  of "Send write tokens to workflows from pull requests", which its link places under
  the forks of private repositories; `.github/settings.json` gives `"visibility":
  "public"`, and the ruleset `side-branches` active, with `creation` and `update`, and
  in its bypass list the role 5 (Repository admin) and two Integrations, as ADR 0105
  says.
- Test: none, a doc.

### 3. The rule on the group of the `alert` of `ci.yml` accepted a group of each run: done

- Files: `tools/maps/templates/workflows.tmpl`, `claude_docs/topics/ci/alerts.md`,
  `claude_docs/topics/ci.md`. Door: two-way.
- The rule now compares the group with the whole string
  `${{ github.workflow }}-alert-${{ github.ref }}`, in place of "contains `github.ref`
  and not `github.sha`", and its message names that string and why: one group for the
  workflow and the ref, as the title of the issue (`scripts/ci/alert`, `title`, from
  `GITHUB_WORKFLOW` and the place that the ref gives).
- Proof, red without the change and green with it, in a scratch copy of the worktree
  (`/home/andreaaazo/.claude/jobs/99798c58/tmp/scratch/repo`, every file added to git),
  from `tools/maps` with `MISE_TRUSTED_CONFIG_PATHS` set to the copy, by
  `task docs:check`:
  - the group of the `alert` set to `${{ github.ref }}-${{ github.run_id }}`, with the
    rule of `HEAD` (`git show HEAD:tools/maps/templates/workflows.tmpl`): exit 0, the gap
    the review found;
  - the same group with the new rule: exit 201, "assertion failed: the job alert of
    ci.yml runs at once for two red pushes, … with the group
    ${{ github.workflow }}-alert-${{ github.ref }}, one for the workflow and the ref as
    the title of its issue, cancel-in-progress: false and queue: max";
  - also red, exit 201, with the new rule: `${{ github.workflow }}-alert-${{ github.ref
    }}-${{ github.run_id }}` (the group of the critic of the review),
    `${{ github.workflow }}-alert-${{ github.ref_name }}`, and
    `${{ github.workflow }}-${{ github.sha }}`;
  - the tree as it is, with the new rule: exit 0; in the worktree too.
- The rules of `tools/maps` have no test of their own, an open point of
  `claude_docs/topics/ci.md` that this change keeps: the proof above is a breach made in
  a scratch copy, as for every rule of `tools/maps`.

### 5. `CONTRIBUTING.md` tied the Monday release to a missed Sunday: done

- Files: the root `CONTRIBUTING.md`. Door: two-way.
- The text is the one the review proposes: "…in case GitHub did not start it on Sunday;
  that run also publishes a commit that turned green since Sunday evening, and does
  nothing when `stable` is already on the last green commit."
- Verified on `scripts/release/choose`: it prints nothing, and says "is already on the
  last green commit", only when `stable` is on the commit it chose; and on
  `claude_docs/topics/release.md` ("It chooses as the run of Sunday does").
- Test: none, a doc.

### 6, 7, 8 and the ADR part of 9: not done, stopped

- ADR 0107 rows D (finding 6) and B (finding 7) of its "Options", its line of 116
  characters in its Decision (finding 9), and the row of ADR 0101 on the rule of I5 in
  its "Risks" (finding 8) are all on `main` since #98 merged on 2026-12-17. There
  `claude_docs/README.md` lets an ADR change only "its status line, … and its
  `Details:` line" ("Order"), says that a report is "never rewritten, moved or renamed,
  like an ADR" ("Reports"), and gives `decisions/` "never: a new ADR replaces an old
  one" ("What is here"). What was agreed asks to edit ADR 0107 "as
  `claude_docs/README.md` allows for an ADR in force": it allows none of these four
  edits. Superseding 0107 and 0101 would need a new ADR, which the request forbids, and
  the decisions did not change.
- What was done instead: an open point in `claude_docs/topics/ci.md` names the four
  faults, why they stay, and the facts of today, which that doc already holds. It goes to
  "To decide".
- Verified: each of the four faults still stands on `HEAD` (ADR 0107, lines 57, 59 and
  71; ADR 0101, line 95), read on 2026-12-17.

### 9. Lines of prose not wrapped: done but for ADR 0107

- Files: `claude_docs/topics/ci.md`, `claude_docs/topics/release.md`,
  `claude_docs/skills.md`. Door: two-way.
- Each line the review named now wraps at 88 characters at most, and the paragraph of
  `claude_docs/topics/ci.md` it sits in was reflowed after the critic (finding 3).
  `claude_docs/skills.md` stays at 300 lines: its open point lost "the" to fit two lines.
  ADR 0107, line 71: see above.

### 10. `scripts/settings` gave a refusal as the cause of any failed GET: done

- Files: the root `scripts/settings`, `claude_docs/topics/ci/github.md`. Door: two-way.
- `read_api` now dies, still with 69, with "the request for ENDPOINT failed: the error of
  gh above says why", and names no cause of its own. Its wording stays apart from
  "GitHub did not return", the message of exit 65 that the row of Compare in
  `CONTRIBUTING.md` answers with a permission to give. The usage says "69 when a request
  to GitHub fails, refused or not answered". After the critic (finding 1) the message
  lost its two cases, an HTTP status or none, since `gh` with no token prints neither;
  and `claude_docs/topics/ci/github.md` names the third case, and says that the two GETs
  of `status_of` exit 69 with their own message (finding 2).
- Verified on the pinned `gh` 2.107.0 (the root `mise.lock`): an HTTP error prints
  `gh: MESSAGE (HTTP CODE)` or `gh: HTTP CODE` on stderr (`pkg/cmd/api/api.go` of
  `cli/cli` at `v2.107.0`, lines 564 to 570 and 696, read with `gh api` on 2026-12-17);
  a network error prints `Get "https://api.github.com/repos/o/r": proxyconnect tcp: dial
  tcp 127.0.0.1:9: connect: connection refused` and exits 1 (run on the PC with
  `HTTPS_PROXY=http://127.0.0.1:9`, so no request left it); with no token, "To get
  started with GitHub CLI, please run:  gh auth login", exit 4.
- Proof, red without the change and green with it, in the scratch copy, with the pinned
  `gh`, `GH_TOKEN=dummy`, `GH_REPO=o/r` and a proxy at `127.0.0.1:9` that refuses:
  `scripts/settings --check --read-only`:
  - the script of `HEAD`: exit 69, "settings: error: GitHub refused to give
    repos/{owner}/{repo}: the token cannot read it", below the error of `gh` that says
    the connection was refused;
  - the new script, after the critic: exit 69, "settings: error: the request for
    repos/{owner}/{repo} failed: the error of gh above says why", below the same error
    of `gh`; and with no token (no `GH_TOKEN`, an empty `GH_CONFIG_DIR`), exit 69 with
    the same message below "gh auth login".
- That is a manual trial, not a test in `task check`: no level of test runs the root
  scripts with stubs, an open point of `claude_docs/topics/ci.md` (a new level would
  need an ADR, principle 13). The workflow Settings shows the message only when a GET
  fails in CI.

## Surface on each host

None changed: the change touches no module, role, host, contract, core, installer or
input of the flake (`git diff HEAD --stat` names none of those paths), so `surface.nix`
was not run.

## Rollout

- Nothing reaches a machine: no `switch`, no `boot`.
- After the merge, `task check` in CI runs the new rule: the pull request of this change
  is green only if the group of the `alert` of `ci.yml` is still the one string.
- The message of `scripts/settings` shows only when a GET of Settings fails; the signal
  to go back would be a Settings red for another reason than before, which a message
  cannot cause.

## What `task check` and `task test:unit` said

- `task check` from the root of the worktree: exit 0, "all checks passed!" (`checks`, with
  shellcheck and the formatters, actionlint and zizmor, `maps`, `monados`).
- `task check` from `monados/`: exit 0, "all checks passed!".
- `task test:unit` from `monados/`: "95/95 successful", exit 0.
- The same three after the fixes of the critic: exit 0, exit 0, "95/95 successful".
- `claude_docs/checks`: exit 0, no output, before the report and after it.
- Left to CI: none of these points shows anything new in CI but the rule in `task check`;
  that the group queues on GitHub stays an open point of `claude_docs/topics/ci/alerts.md`.

## Verified, and not

- Verified: each source named above, at its commit, tag or line; the new rule red on four
  groups and green on the tree; the old and the new message of `scripts/settings` on a
  refused connection, and the new one with no token.
- Not verified: the message of `scripts/settings` on a real refusal of GitHub (an HTTP
  status), which only the source of `gh` shows; and on a real timeout, which was seen on
  2026-12-17 by the session of #98 and not reproduced.

## How to undo

Revert the lines of these 8 files (`git checkout -- FILE` on each, before a commit), or
revert their commit; no state is left anywhere.

## To decide

- How an ADR in force takes a correction, for findings 6 to 8 and the line of ADR 0107
  of finding 9. (a) Leave ADRs 0107 and 0101 as written, photos of their date, with the
  open point of `claude_docs/topics/ci.md`: the Decision of each is right, and the facts
  of today are in the doc. (b) A rule in `claude_docs/README.md` that lets an ADR in
  force take a correction of a fact wrong on its own date, never a change of its
  decision, then the four edits: a change to how the folder is made, with an ADR of
  `claude_docs`, in the lane that edits that file now (`landing`) or after it. (c)
  Supersede 0107 and 0101 with a new ADR: loses, the decisions did not change, and it
  leaves two ADRs for one decision. Recommended: (a), the cheapest and true to the
  rule; (b) when a fault reaches the Decision of an ADR in force.

## Independent critique

- Level: normal, because the change is a two-way door that reaches the pipeline, a rule of
  `tools/maps` and the message of a script of the workflow Settings, and changes no
  permission, step, key or command of a job that writes or holds a key ("The level of a
  run" of `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal; 0 settled later by the user. Cost: 84,077 tokens, 4.6 minutes.

### Brief

The brief as it was sent, word for word:

````text
Find what is wrong. Each finding with evidence anyone can rerun.

## The work

An uncommitted change of the monad monorepo, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors` (branch `lane/ci-minors`, `HEAD` 30b2e4b5d2ea2abba74744f56a51af99ac2a4467, which is `main` right after the merge of pull request #98). The work is the whole uncommitted diff, code and docs:

    git -C /home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors diff HEAD

The same diff, 185 lines, is saved at `/home/andreaaazo/.claude/jobs/99798c58/tmp/ci-minors.diff`. Nothing is untracked. It touches `tools/maps/templates/workflows.tmpl`, the root `scripts/settings`, the root `CONTRIBUTING.md`, and in `monados/claude_docs/`: `topics/ci.md`, `topics/ci/alerts.md`, `topics/ci/github.md`, `topics/release.md`, `skills.md`.

## What was agreed

The change must implement, and nothing else:

- the minor findings 1, 3, 5, 6, 7, 8 and 9 of `monados/claude_docs/reports/reviews/2026-12-17-lane-ci.md` (read the report: each finding says where, what, and the fix it proposes);
- a tenth finding, named in the body of pull request #98 (`gh pr view 98 --json body`, item 10 of "Known and open"): the root `scripts/settings` (its function `read_api`) reports any failed GET as "GitHub refused to give …: the token cannot read it", a network timeout included; exit 69 is right, the stated cause is not.

Out of this change, by the request: finding 2 (it goes to another lane later) and finding 4 (another lane edits "The register" of `monados/claude_docs/README.md`). ADR 0107 merged with #98, so it may be edited only as `monados/claude_docs/README.md` allows for an ADR in force. No new ADR may be written in this change: if one is needed, the change must stop on that point and say so. The user asked for a fast and lean round: `task check` and `task test:unit` only.

Judge: does the diff implement each agreed point as agreed, or, where it does not, is the reason it gives right? Does it do anything that was not agreed? Is each rule and message it changes correct, and does each new or changed doc say what the code does?

Attack by risk: the rule of `tools/maps/templates/workflows.tmpl` on the concurrency of the job `alert` of `.github/workflows/ci.yml` (a job with `issues: write`), and whether it now holds what its message says; then the root `scripts/settings`, run in CI by the workflow Settings with the token of the GitHub App `monad-settings`, its message and its usage text; then the boundary sentences of `monados/claude_docs/topics/ci/alerts.md` on who reaches the token of that job; then the handling of findings 6, 7, 8 and the ADR part of 9 against the rules of `monados/claude_docs/README.md`; then the other docs.

Fidelity of the docs: for each path the change touched, read its doc first (`monados/CLAUDE.md`, "Where to look": for paths outside `monados/`, the topics of `monados/claude_docs/topics/` that name them), write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding. Check that each source a doc cites (a file of `github/docs` at a commit, a file of `cli/cli` at a tag, a setting in `.github/settings.json`, an ADR) says what the doc claims.

## The bar

Read each whole before you judge:
- `monados/claude_docs/principles.md`;
- the "Design Characteristics" of `monados/README.md`;
- `monados/.claude/skills/revisiona/checklist.md`, every section, with its "Scale of gravity" for the gravity of each finding;
- `monados/claude_docs/README.md`, for what may change in an ADR on `main` and in the docs;
- the ADRs in force of each area you judge: `monados/claude_docs/checks --decisions ci release claude_docs monados`, run from `monados/` of the worktree.

## Rules

- No `WebFetch`. Read sources as `monados/claude_docs/sources.md` says: `gh api` (every call a GET) for GitHub.
- No long test: no `task test`, `task test:slice`, `task test:host`, `task test:iso`, `task iso:build`, `task bench`, no image build, no VM. Commands of a couple of minutes at most (`grep`, `bash -n`, `shellcheck`, `task docs:check` of `tools/maps`, `task check`, `task test:unit`).
- Write nothing in the worktree, in the main checkout `/home/andreaaazo/Dev/monad`, or in any other worktree. A trial runs in a scratch copy under `/home/andreaaazo/.claude/jobs/99798c58/tmp/critic/` only (set `MISE_TRUSTED_CONFIG_PATHS` to the copy; `git add` every file of it). No request leaves the PC but GET requests of `gh api` to read sources. No sudo.

Return your findings in the table of your definition.
````

### Reply

The reply of the critic, word for word:

````text
- What I was given: the uncommitted diff of `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors` against `HEAD` 30b2e4b (8 files, the same as `/home/andreaaazo/.claude/jobs/99798c58/tmp/ci-minors.diff`), the agreed scope (findings 1, 3, 5, 6, 7, 8 and 9 of `monados/claude_docs/reports/reviews/2026-12-17-lane-ci.md`, plus item 10 of PR #98), the bar and the rules. What I was not given: the author's verdict or report. The brief does not say what to conclude.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. I did not use WebSearch. I read sources with `gh api -X GET` only. Trials ran in `/home/andreaaazo/.claude/jobs/99798c58/tmp/critic/repo`, a clone at 30b2e4b with the diff applied and every file staged, with `MISE_TRUSTED_CONFIG_PATHS` set to it. Nothing was written in the worktree.

**Verdict: nothing blocking or important.** Every agreed point is done as agreed, or, for the ADR points, left alone for a reason that holds. Nothing outside the scope was changed. The three findings below are all minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The new error of `read_api`, and the matching sentence of `topics/ci/github.md`, offer two cases: "an HTTP status when GitHub answered and none when no answer came". There is a third common case: `gh` has no token. Then `gh` prints neither an HTTP status nor a network error, and exits 4. Read literally, the message points at the network. The `gh` line printed just above the message is clear, so the practical harm is small. A second gap, inferred: when GitHub answers with `errors` as a string, `gh` prints `"<error> (<message>)"` with no HTTP status. Fix: say "the error of gh above says why" and drop the two cases, or name all three. | minor | Run in scratch, pinned gh 2.107.0: `env -u GH_TOKEN -u GITHUB_TOKEN GH_CONFIG_DIR=$(mktemp -d) gh api --method GET -- repos/cli/cli` prints "To get started with GitHub CLI, please run: gh auth login", exit 4. `pkg/cmd/api/api.go` of `cli/cli` at `v2.107.0`, lines 565-575 and 696 (the `(HTTP %d)` form), and the string-error branch just above 696, which has no status. The auth check is on for `api`: no `DisableAuthCheck` in `api.go`; `pkg/cmdutil/auth_check.go` at `v2.107.0`. | reproduced (no token); inferred (string errors) | `gh api` at v2.107.0 printing an HTTP status, or a `dial` error, when it has no token |
| 2 | Item 10 is fixed only in `read_api`. The same script's other GET path, `status_of` (`scripts/settings:306-317` and `:355-369`), still says "GitHub does not say whether …" when no answer came. It does append the `gh` log, so the cause is visible. `github.md` now says "A request that fails exits 69 and names its endpoint only". That does not hold for those two requests: they name the setting and print the log, not the endpoint. The agreed item names line 234 only, so this is not a defect of the scope. It is a sentence of the doc that does not match the code. | minor | `scripts/settings:243` (`|| true`, so the answer is empty on a network error), `:317`, `:369`; `monados/claude_docs/topics/ci/github.md:51` in the diff | verified on the code | a network failure in `status_of` that reaches a branch other than the `*)` one |
| 3 | Finding 9's reflow of `topics/ci.md` left a ragged paragraph. Line 97 stops at about 70 characters ("…a permission `write` or a secret; and, for each job but"). Line 99, two lines below, is 90. The other lines wrap at 88-89. This is cosmetic, but it is the defect finding 9 was about. | minor | `awk 'length>88{print FNR": "length}' monados/claude_docs/topics/ci.md` in scratch gives `99: 90`; `sed -n 95,99p` shows line 97 short | verified | — |

- Runner-up:
  - For the ADR part of findings 6 to 9, the strongest alternative is to correct ADRs 0107 and 0101 in place. They are errata (a score label, a row's wording, a line wrap, a scope name), not a change of decision, and only ADRs from 0089 on are shape-checked anyway. It loses on the text of the rules. `claude_docs/README.md:162-163` says "An ADR on `main` … only its status line changes, and its `Details:` line". Row 182 of the table says "in the old ADR only the status changes". Superseding with a new ADR is forbidden in this change. So the author was right to stop and record the faults under "Open points" of `topics/ci.md` (README table: "A new open point → the Open points of its doc"). I checked each fault the note lists against the ADRs: 0107 row B "(4.50)" at :57, row D "as each step of an `alert`" at :59, :71 is 116 characters and inside "## Decision", and 0101:95 has the old scope. All four hold. The note's statement of what holds matches `workflows.tmpl:82-85` (`if ne $name "alert"`).
  - For the rule on the group, the alternative is to accept equivalent forms (for example a folded scalar, or a context list). It loses on the review's own argument: a list of forbidden contexts never closes. The exact string is the strictest check, and the YAML matches it.
- Right as it is:
  - Finding 3, the rule: in scratch, `task docs:check` of `tools/maps` exits 0 on the YAML as it stands. It fails with exit 201, with the new message, for `…-${{ github.run_id }}`, for `${{ github.ref }}` and for `x-alert-${{ github.ref }}`. The message renders `${{ … }}` literally, and it now says exactly what the rule checks.
  - The group matches the title of the issue: `scripts/ci/alert:134-151` derives "place" from `GITHUB_REF` and the title from `GITHUB_WORKFLOW`, one to one with the workflow and the ref.
  - Finding 1, `alerts.md`: the fork bound quotes `data/reusables/actions/forked-write-permission.md` at `dc428f9a2c66` correctly. Its exception links to the section "Enabling workflows for forks of private repositories" of `managing-github-actions-settings-for-a-repository.md` at the same commit. `.github/settings.json` has `repository.visibility: "public"`. The ruleset `side-branches` there excludes `main` and `stable`, restricts creation and update, and lets only RepositoryRole 5 (admin) and two Integrations bypass, as ADR 0105 option B says. The new sentence that the `if` and the checkout bound no one else is correct.
  - Finding 5: `CONTRIBUTING.md` takes the review's proposed text word for word. It sits outside the generated maps (`<!-- map: ci -->` starts at :208), and it agrees with `topics/release.md:52-54`.
  - Item 10, the core: the old wording "refused … cannot read it" is gone from the code and the docs (`grep` finds no other copy outside `reports/`). Exit 69 is kept. The usage text matches the new cause. `bash -n` passes. The doc's network-error form is reproduced: through a proxy on 127.0.0.1:9, pinned gh prints `Get "https://api.github.com/…": proxyconnect tcp: dial tcp 127.0.0.1:9: connect: connection refused`, exit 1. The `gh: … (HTTP 403)` form is at `api.go:568`/`:696` at v2.107.0. `mise.toml:16` pins gh 2.107.0, as the doc says.
  - Finding 9, the other lines: `release.md:193` and `skills.md:297` are wrapped. `skills.md` stays at 300 lines; the wrap dropped the word "the", with no loss of meaning.
  - Scope: no change to finding 2 (`lead.md`), to finding 4 ("The register"), to any ADR, or to the register. No new ADR.
  - Checks: root `task check` in scratch exits 0 with "all checks passed!". `claude_docs/checks` exits 0 with no output. `task docs:check` of `tools/maps` exits 0. I did not run `task test:unit`: the diff touches no Nix file and no file that the unit tests read.

Files: `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors/scripts/settings`, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors/monados/claude_docs/topics/ci/github.md`, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors/monados/claude_docs/topics/ci.md`, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors/tools/maps/templates/workflows.tmpl`, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-minors/monados/claude_docs/topics/ci/alerts.md`.
````

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | rerun on the pinned `gh` 2.107.0 with no token: "To get started with GitHub CLI, please run:  gh auth login", exit 4. Fix: the message is "the request for ENDPOINT failed: the error of gh above says why", with no cases; `claude_docs/topics/ci/github.md` names the case of no token. Proof: the new script with no token, exit 69, that message below the line of `gh` |
| 2 | Accepted | `scripts/settings:306` and `:355` call `status_of`, whose `*)` branches (`:317`, `:369`) die with "GitHub does not say whether …" and the log of `gh`. Fix: `claude_docs/topics/ci/github.md` says that those two GETs exit 69 with their own message and the error of `gh`; their code, outside line 234, is kept |
| 3 | Accepted | `awk 'length>88'` gave `99: 90` in that paragraph, with line 97 short. Fix: the paragraph reflowed, its longest line now 88; `task check` exit 0 after it |

### Rebuttal

None: no finding was rejected.

## Sources

- `github/docs` at `dc428f9a2c666be6295a23ea3e1dc63a5e5634ca`, read with `gh api` on
  2026-12-17: `data/reusables/actions/forked-write-permission.md`.
- `cli/cli` at `v2.107.0`, read with `gh api` on 2026-12-17: `api/client.go` and
  `pkg/cmd/api/api.go` (lines 564 to 570 and 696).
- The pinned `gh` 2.107.0 of the root `mise.lock`, run on the PC with a proxy at
  `127.0.0.1:9` and with no token.
- The body of #98, item 10 of "Known and open", read with `gh pr view 98` on 2026-12-17.
- The worktree: `.github/settings.json`, `.github/workflows/ci.yml`, `scripts/ci/alert`,
  `monados/scripts/release/choose`, ADRs 0101, 0105 and 0107, `claude_docs/README.md`.
- Trials in the scratch copy `/home/andreaaazo/.claude/jobs/99798c58/tmp/scratch/repo`,
  with `MISE_TRUSTED_CONFIG_PATHS` set to it, as each point says.
