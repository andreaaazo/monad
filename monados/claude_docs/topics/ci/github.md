<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The settings of GitHub

- Budget: 1500 words (the user decided, 2026-12-19)

The settings of the repository on GitHub, kept in a file and compared every day; its
rulesets, environments and GitHub Apps; `../.github/CODEOWNERS`. A part of
`claude_docs/topics/ci.md`.

## The file

- `../.github/settings.json` holds the settings of the repository that no other file holds
  (the user decided), so a change to them is seen in a pull request, and a drift by the
  workflow Settings.
- `../scripts/settings` writes it from GitHub with GET requests only, through the `gh` and
  `jq` of the root `mise.toml`, without ids, URLs and dates; it reads each policy and
  each ruleset to record its rules.
- The file is generated, so its license is in `../REUSE.toml`, and `jq --sort-keys
  --indent 2` writes what Biome writes.
- No code writes the settings of GitHub (the user decided): the owner changes one by hand
  on GitHub, runs `task settings`, and commits the file.
- `task settings` writes the file and `task settings:check` compares every setting, both
  with the login of the owner; `task settings:check:read-only` is the comparison of a
  token that only reads, which Settings runs.

## The workflow Settings

- Its job Compare runs `task settings:check:read-only` at 06:23 Europe/Zurich, after a
  merge that changes the file, and by hand, with the token of `monad-settings`: a change
  without its commit turns it red. Time servers: `claude_docs/topics/ci.md`.
- `--read-only` is for a token that only reads (the user decided). It leaves out of both
  sides what GitHub shows only to a token that writes: the Actions policies, the bypass
  lists of the rulesets and six merge settings (`github/docs`). The two of the squash, on
  which ADR 0184 rests, GraphQL shows to this token too (run 52840632010).
- It exits 65 when GitHub shows the token one of the three, "the token sees", and when
  GitHub leaves out a setting the token should read, "GitHub did not return": the App
  lacks a permission that reads.
- While the token asks no `permission-*`, each green run proves that `monad-settings`
  writes neither administration nor contents.
- With the login of the owner `--read-only` fails on the Actions policies: on the PC the
  owner runs `task settings:check`. A drift of the three waits for that run, so the owner
  runs `task settings` after each change.
- Rejected: Administration write for `monad-settings`, which could delete every ruleset,
  never (the user decided); the token of the owner in CI, an admin of every repository;
  the bypass lists out of the file, which say who may move `stable`.
- A GET that fails exits 69 and names its endpoint; `gh` says the cause just above.
- A token of a workflow, or none, reads only the rulesets without their bypass list, the
  environments and the labels (trial): `--read-only` needs `monad-settings`, the rest the
  owner.
- Who has access is not in the file while the user is alone (the user decided,
  2026-12-31); the first person with access brings back proposal 5 of
  `claude_docs/reports/devops/2026-12-30-the-repository-for-many-developers.md`.

## The settings chosen

- Each with its reason:
  - `sha_pinning_required`, so GitHub refuses an action that is not pinned, and not only
    zizmor;
  - private vulnerability reporting, where `../SECURITY.md` sends reports;
  - the label `red`, which `../scripts/ci/alert` needs;
  - one label for each type of commitlint, which `../scripts/ci/label` sets
    (`claude_docs/topics/ci/labels.md`); a type with no label fails `task check`
    (`claude_docs/topics/ci/checks.md`, "The maps");
  - `monados` and `armorer`, for the pull requests and the forms of the issues, and
    `needs-triage`, for the forms (`claude_docs/topics/ci/contributors.md`);
  - no rule `code_quality` in `main-branch`: Code Quality is for Team or Enterprise Cloud
    only;
  - `can_admins_bypass: false` on every environment; the REST API has no field for it, so
    the owner unticked it on `monad-release`;
  - approval of the workflows of every outside contributor: a first contribution can be a
    typo fix;
  - Dependabot security updates off, its alerts on: it never alerts on an action pinned by
    SHA, and the dependency graph submits only the Go modules, where Renovate acts;
  - the Actions policy `monad-events`, which allows only `push`, `pull_request`,
    `schedule`, `workflow_dispatch` and `workflow_call`: a new trigger needs the policy
    changed first, then `task settings`. Rejected: no event policy, which leaves a new
    trigger to a linter.

## The rulesets

- Seven, all active:
  - `main-branch`: no delete or force, a linear and signed history, and only pull
    requests merged by squash, their threads resolved, with `Gate` and `GitGuardian
    Security Checks` green on a branch up to date; no bypass.
  - `main-branch-review`: a review of a code owner; `../.github/CODEOWNERS` names the owner
    for every path.
  - `all-branches`: signed commits on every branch. A commit made through the API, which
    GitHub signs, passes it.
  - `side-branches`: only `monad-deps`, `monad-bench` and the role Repository admin may
    create or update a branch other than `main` and `stable`.
  - `stable-branch`, `stable-branch-release` and `all-tags`: the branch `stable` and every
    tag, in `claude_docs/topics/release.md`.
- `monad-bench` and `monad-deps` are "Exempt" in the bypass list of `main-branch-review`
  (the user decided), so the auto-merge of GitHub does not wait for the review of the
  owner; "For pull requests only" counts only when the App merges by itself. An auto-merge
  that a person turns on again waits for that review (#305, inferred).
- Without `side-branches`, any key that writes contents could push to the branch of a pull
  request of a bot, which its auto-merge would merge as that bot without review.
- The bypasses of `side-branches` are "Always allow", which leaves an entry in the rule
  insights, as Exempt does not; deletions stay free, so GitHub deletes the head branch
  after a merge.
- Rejected: dropping the Exempt bypass of the bots on `main-branch-review`, which the user
  decided against.

## The GitHub Apps and their keys

- Four Apps, one for each job that writes (the user decided): `monad-deps` for Renovate,
  `monad-bench` for the results of the benchmarks, `monad-release` for the release,
  `monad-settings` for Settings. Their permissions are on the page of each App, in no
  file.
- Each `alert` and Label write with the `GITHUB_TOKEN` instead
  (`claude_docs/topics/ci.md`, "Which job holds which key").
- A permission added to an App waits for its owner to accept it on the installation
  (`modifying-a-github-app-registration.md` of `github/docs`); until then GitHub answers
  422, "The permissions requested are not granted to this installation".
- So the proof is the page of the installation (Settings, Applications, Installed GitHub
  Apps, Configure), never the page of the App; the API does not show it to the owner, and
  no email came.
- For `monad-release`, monadOS Release Token shows a permission not yet accepted at the
  merge (`claude_docs/topics/release.md`).
- The private key of each is a secret of an environment named after it (the user
  decided). The repository has no secret of its own; the client IDs are its variables.
- Only `main` may use these environments, so a workflow changed on another branch cannot
  read a key, and admins cannot bypass that rule. `deployment: false` in the workflows
  keeps the list of deployments empty.
- An environment that does not exist is created by the first run without any rule, so it
  is made before the workflow that names it.
- `monad-settings` reads Administration, Metadata, Actions, Issues, Variables and
  Rulesets, what the endpoints of `../scripts/settings` need, on this repository only.
- It writes nothing: no Administration write, and no Contents write, which reached
  releases, tags, branches and merges for merge settings that guard nothing (both the user
  decided).
- Its token asks no `permission-*`: `create-github-app-token` has no input for Rulesets or
  Variables, so the audit `github-app` of zizmor is ignored on that line. With those
  inputs, a token would prove only what it asked, not what the App holds.
- No App reviews the pull requests (the user decided, ADR 0022): the AI review stays in
  `/revisiona`. CodeRabbit and the Claude App ask code write, which could delete a
  release, and issues write, which could close a `red` issue.
- GitGuardian, whose check `main-branch` requires, is an App of a third party; its
  permissions are in no file.

## Open points

- An organization of GitHub: not now (the user decided, 2026-12-31). Decided before Armorer
  1.0.0 or the first person with access, whichever comes first, from `/progetta`: GitHub can
  retire the name `andreaaazo/monad`, so a transfer may have no way back.
- `monad-events` is in "Evaluate": "Active" once its insights show a week with nothing
  blocked, on 2026-12-23 at the earliest. Until then nothing of ours is known to block
  `pull_request_target`: whether the default of GitHub holds beside it is not verified.
- Once `task settings:check` exited 201 with its output hidden, and passed after. If
  Settings turns red with no diff, its log says why.
- Settings does not compare how long GitHub keeps an artifact, 90 days: set lower, the runs
  of the benchmarks (ADR 0120) go sooner, with a warning alone.
- Not verified: that `sha_pinning_required` holds inside composite actions; whether the
  admin bypass of an environment would cover its branch rule.
