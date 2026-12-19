<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The settings of GitHub

The settings of the repository on GitHub, kept in a file and compared every day; its
rulesets, environments and GitHub Apps; `../.github/CODEOWNERS`. A part of
`claude_docs/topics/ci.md`.

## The file

- `../.github/settings.json` holds the settings of the repository that no other file holds
  (the user decided): merging and security, the permissions and policies of Actions, the
  approval of forks, the rulesets, the environments and their branch rules, the immutable
  releases, private vulnerability reporting, the vulnerability alerts, the labels and the
  variables. So a change to them is seen in a pull request, and a drift by the workflow
  Settings.
- `../scripts/settings` writes it from GitHub with GET requests only, through the `gh` and
  `jq` of the root `mise.toml`, and drops what is not a choice: ids, URLs, dates. The list
  of the policies gives only their name and mode, so it reads each policy, as each
  ruleset, to record its rules too. The file is generated, so its license is in
  `../REUSE.toml`; `jq --sort-keys --indent 2` writes what Biome writes, so Biome agrees.
- No code writes the settings of GitHub (the user decided): the owner changes one by hand
  on GitHub, runs `task settings`, and commits the file.
- `task settings` writes the file and `task settings:check` compares every setting, both
  with the login of the owner, which sees them all; `task settings:check:read-only` is the
  comparison of a token that only reads, which Settings runs.

## The workflow Settings

- It runs `task settings:check:read-only` every morning at 06:23 Europe/Zurich, after a
  merge that changes the file, and by hand, with the token of `monad-settings`: a change
  without its commit turns it red, and its `alert` opens an issue.
- `--read-only` is for a token that only reads (the user decided). GitHub shows the
  Actions policies only to an App with Administration write ("List repository Actions
  policies", `actions.json`), the bypass list of a ruleset only with "write access to the
  ruleset" ("Get a repository ruleset", `repos.json`), which for an App is Administration
  write since the Rulesets permission only reads, and eight merge settings only with
  Contents write ("Get a repository"), all read in `github/docs` at `dc428f9a2c66` on
  2026-12-16. So it leaves those three out of both sides of the comparison, prints one line
  that says so, and fails with exit 65 when GitHub shows the token one of them, with a
  message that says "the token sees". Exit 65 also comes when GitHub leaves out a setting
  the token should read, "GitHub did not return": the App lacks a permission that reads.
- While the token asks no `permission-*`, so every permission of the App, each green run
  proves that `monad-settings` writes neither administration nor contents. The runs of
  2026-12-17, after the merge of `30b2e4b` and on the schedule, were green and printed that
  line: GitHub refused the token the Actions policies as `--read-only` expects, the App
  holds no Contents write, and Administration read shows `security_and_analysis`.
- With the login of the owner `--read-only` fails on the Actions policies, so on the PC
  the owner runs `task settings:check`, which compares what Settings compares and the
  rest. A drift of the three waits for that run: the owner runs `task settings` after each
  change made on purpose.
- Rejected: Administration write for `monad-settings`, a key in CI that could delete
  every ruleset, never (the user decided); the token of the owner in CI, with admin rights
  on every repository and an end date; the policies and the bypass lists out of the file,
  since the bypass lists say who may move `stable` and skip the review, and nobody would
  compare them.
- A GET that fails exits 69 and names its endpoint, and no cause, since the script cannot
  tell one from another: the error of `gh` printed just above says it, such as
  `gh: … (HTTP 403)` for an answer of GitHub (`pkg/cmd/api/api.go` of `cli/cli` at
  `v2.107.0`), `Get "…": … dial tcp …` for none, or "gh auth login" for no token (both
  tried on 2026-12-17). A token of a workflow, or none, reads the rulesets without their
  bypass list, the environments and the labels; the rest answers 401 (tried on
  2026-12-16). So `--read-only` needs `monad-settings`, and the rest the owner.

## The settings chosen

- Each with its reason, applied on 2026-12-16 by Claude through the API with the login of
  the owner, at the owner's request:
  - "Require actions to be pinned to a full-length commit SHA" (`sha_pinning_required`),
    so GitHub refuses an action that is not pinned, and not only zizmor;
  - private vulnerability reporting, where `../SECURITY.md` sends reports;
  - the label `red`, which `../scripts/ci/alert` needs;
  - the labels `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`,
    `revert`, `style` and `test`, one for each type of commitlint, which
    `../scripts/ci/label` adds (`claude_docs/topics/ci.md`, "Labels"), created by the owner
    on 2026-12-19 and read back by `task settings:check`; a type with no label fails
    `task check` (`claude_docs/topics/ci/checks.md`, "The maps");
  - no rule `code_quality` in `main-branch`: Code Quality is for Team or Enterprise Cloud
    only (`data/reusables/gated-features/code-quality-availability.md` of `github/docs`);
  - `can_admins_bypass: false` on every environment; the REST API has no field for it
    ("Create or update an environment"), so the owner unticked it on `monad-release`;
  - approval of the workflows of every outside contributor: GitHub warns that a first
    contribution can be a typo fix (`workflows-from-public-fork-setting.md`);
  - Dependabot security updates off, its alerts on: Dependabot never alerts on an action
    pinned by SHA (`content/actions/reference/security/secure-use.md`), and the
    dependency graph submits only the Go modules, where Renovate acts on the same alerts;
  - the Actions policy `monad-events`, which allows only `push`, `pull_request`,
    `schedule`, `workflow_dispatch` and `workflow_call`, the events of the workflows, the
    last for the benchmarks, which monadOS calls. It stays in "Evaluate" until its
    insights show a week with nothing blocked, then "Active"
    (`control-workflow-execution.md`). Rejected: no event policy, which would leave a new
    `workflow_run` or `issue_comment` to a linter alone. A new trigger needs the policy
    changed first, then `task settings`.

## The rulesets

- Seven, all active (`gh api` on 2026-12-18):
  - `main-branch`: the default branch is never deleted or forced, its history is linear
    and signed, and it changes only by a pull request merged by squash, its threads
    resolved, with `Gate` and `GitGuardian Security Checks` green on a branch up to date.
    Its bypass list is empty.
  - `main-branch-review`: a review of a code owner; `../.github/CODEOWNERS` names the owner
    for every path. `monad-bench` and `monad-deps` are "Exempt" in its bypass list (the
    user decided), so the auto-merge of GitHub does not wait for the review of the owner.
    With "For pull requests only" it would wait for good: that bypass counts only when the
    App merges by itself. So Renovate no longer runs again when CI ends on its pull
    requests: when it opens two together, the second falls behind `main` and waits for its
    next run to be rebased.
  - `all-branches`: signed commits on every branch. A commit made through the API, which
    GitHub signs, passes it.
  - `side-branches`: no key but `monad-deps`, `monad-bench` and the role Repository admin
    may create or update a branch other than `main` and `stable`. Without it, any key that
    writes contents could push to the branch of a pull request of a bot whose auto-merge
    the bot enabled, and GitHub would merge it as that bot without review. Its bypasses
    are "Always allow", which leaves an entry in the rule insights at each one, as Exempt
    does not (`bypass_mode` in `repos.json` at `dc428f9a2c66`); the reason
    `main-branch-review` needs Exempt, the auto-merge, does not apply to a push. Deletions
    stay free, so GitHub deletes the head branch after a merge. Made on 2026-12-17; the
    pushes of `monad-bench` and `monad-deps` passed it the same day. Rejected: dropping the
    Exempt bypass of the bots on `main-branch-review`, which the user decided against.
  - `stable-branch`, `stable-branch-release` and `all-tags`: the branch `stable` and every
    tag, in `claude_docs/topics/release.md`.

## The GitHub Apps and their keys

- Four Apps, one for each job that writes (the user decided): `monad-deps` for Renovate,
  `monad-bench` for the results of the benchmarks, `monad-release` for the release,
  `monad-settings` for Settings. Each `alert`, ISO and Label write with the `GITHUB_TOKEN`
  instead (`claude_docs/topics/ci.md`, "Which job holds which key"). Their permissions are
  on the page of each App, in no file.
- A permission added to an App waits for its owner to accept it on the installation:
  "Updated permissions won't take effect on an installation … until the new permissions are
  approved" (`modifying-a-github-app-registration.md:80` of `github/docs` at
  `92b5c4d58ad6`, read on 2026-12-19). Until then GitHub answers 422, "The permissions
  requested are not granted to this installation", to a token that asks it, as it did to
  `monad-release` on 2026-12-19, whose request was still waiting. So the proof is the page
  of the installation (Settings, Applications, Installed GitHub Apps, Configure), never
  the page of the App. The login of the owner reads neither through the API (404, 403 and
  401, tried on 2026-12-19): `GET /repos/{owner}/{repo}/installation` shows them only to a
  JWT signed with the key of the App (`apps.json` at the same commit). The same page says
  that GitHub sends the request by email; the owner did not see one. For `monad-release`,
  monadOS Release Token shows it at the merge (`claude_docs/topics/release.md`).
- The private key of each is a secret of an environment named after it:
  `RENOVATE_APP_PRIVATE_KEY` in `monad-deps`, `BENCHMARK_APP_PRIVATE_KEY` in
  `monad-bench`, `RELEASE_APP_PRIVATE_KEY` in `monad-release`, `SETTINGS_APP_PRIVATE_KEY`
  in `monad-settings` (the user decided); the repository has no secret of its own
  (`gh api` on 2026-12-18). The client IDs are not secret, and are variables of the
  repository.
- Only `main` may use these environments, so a workflow changed on another branch cannot
  read a key, and admins cannot bypass that rule. `deployment: false` in the workflows
  keeps the list of deployments empty. An environment that does not exist is created by
  the first run without any rule, so it is made before the workflow that names it.
- `monad-settings` reads Administration, Metadata, Actions, Issues, Variables and
  Rulesets, the permissions of the endpoints `../scripts/settings` reads
  (`server-to-server-permissions.json` of `github/docs` at `dc428f9a2c66`), and writes
  nothing: no Administration write, and no Contents write, which reached releases, tags,
  branches and merges for eight merge settings that guard nothing (both the user decided).
  It is installed on this repository only. Its token asks no `permission-*`:
  `create-github-app-token` v3.4.0, the latest on 2026-12-16, has no input for Rulesets or
  Variables, so the audit `github-app` of zizmor is ignored on that line, with the reason.
  Once the action has those inputs, a token that asks named permissions proves only what
  it asked, not what the App holds.
- No App reviews the pull requests (the user decided, ADR 0022): the AI review stays in
  `/revisiona`, before them. CodeRabbit asks Checks, code, commit statuses, issues, pull
  requests and Workflows, read and write
  (`docs.coderabbit.ai/platforms/github-com.md:94-106`, read on 2026-12-19), and the
  Claude App more (`code.claude.com/docs/en/github-actions.md:157-175`): with code write
  either could edit the notes of a release or delete it (`immutable-releases.md:22,25` of
  `github/docs` at `92b5c4d58ad6`, inferred from the permission), and with issues write
  close a `red` issue, which no ruleset holds.
- GitGuardian, whose check `main-branch` requires, is an App of a third party; its
  permissions are in no file, and the installations cannot be read with the login of the
  owner (above).

## Open points

- `monad-events` is in "Evaluate" since 2026-12-16 (`gh api` on 2026-12-18): "Active"
  once its insights show a week with nothing blocked, on 2026-12-23 at the earliest.
  Until then nothing of ours is known to block `pull_request_target`: GitHub blocks it by
  default in public repositories since 2026-12-02 (GitHub changelog of 2026-11-02, read on
  2026-12-19), but that default "does not replace an applicable event policy that you
  have already configured" (`securely-using-pull_request_target.md:60` of `github/docs`
  at `92b5c4d58ad6`), and whether it holds beside a policy in "Evaluate" is not verified.
- The bypass lists, who may move `stable`, skip the review, write a side branch or make a
  tag, are compared only when the owner runs `task settings:check`.
- Once, on 2026-12-16, `task settings:check` exited 201 with its output hidden; three runs
  after it passed. If Settings turns red with no diff, its log says why.
- Not verified: that `sha_pinning_required` holds inside composite actions; whether the
  admin bypass of an environment would cover its branch rule.
