<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Settings of GitHub and its Apps

In line with: 5702a7a

The settings of the repository, kept in a file, and the GitHub Apps that write. A part
of `claude_docs/topics/ci.md`.

## Settings of GitHub

- `.github/settings.json` holds the settings of the repository that no other file holds
  (ADR 0108): merging and security, the permissions and policies of Actions, the
  approval of forks, the rulesets, the environments and their branch rules, the
  immutable releases, private vulnerability reporting, the vulnerability alerts, the
  labels and the variables. The root `scripts/settings` writes it from GitHub with GET
  requests only, through the pinned `gh` and `jq`, and drops what is not a choice: ids,
  URLs, dates. `task settings` writes it and `task settings:check` compares every
  setting, both with the login of the owner, which sees them all.
- The owner changes a setting on GitHub by hand, runs `task settings`, and commits the
  file, so the pull request shows the change. The workflow Settings runs
  `task settings:check:read-only` every morning at 06:23, after a merge that changes the
  file, and by hand, with the token of `monad-settings`: a change without its commit
  turns it red, and its `alert` opens an issue. No code writes the settings of GitHub.
- `--read-only` of the root `scripts/settings`, run as `--check --read-only`, is for a
  token that only reads (the user decided, ADR 0108). GitHub shows the Actions policies
  only to an App with Administration write ("List repository Actions policies",
  `actions.json`), the bypass list of a ruleset only with "write access to the ruleset"
  ("Get a repository ruleset", `repos.json`), which for an App is Administration write
  since the Rulesets permission only reads, and the eight merge settings only with
  Contents write ("Get a repository"): all read in `github/docs` at `dc428f9a2c66` on
  2026-12-16, and an answer without a token on that day had neither the bypass lists nor
  the merge settings. So it leaves those three out of both sides of the comparison,
  prints one line that says so, and fails with exit 65 when GitHub shows the token one
  of them: a 200 on the Actions policies, `bypass_actors` in a ruleset, a merge setting
  in the repository, each with a message that says "the token sees". Exit 65 also comes
  when GitHub leaves out a setting the token should read, with a message that says
  "GitHub did not return": then the App lacks a permission that reads, or the field
  needs more than reading, as `security_and_analysis` may. While the token asks no
  `permission-*`, so every permission of the App, each green run proves that
  `monad-settings` writes neither administration nor contents; a token that asked named
  permissions would prove it only of itself. With the login of the owner it fails on the
  Actions policies, so on the PC the owner runs `task settings:check`, which compares
  what Settings compares and the rest. A drift of the three waits for that run: the
  owner runs `task settings` after each change made on purpose.
- The file is generated, so its license is in `REUSE.toml`. `jq --sort-keys --indent 2`
  writes what the `expand: always` of biome writes, so biome checks it and agrees.
- A token that cannot read a setting makes the script fail and name it: the endpoint
  that refused, or the field GitHub left out. A GET that fails exits 69 and names its
  endpoint, and no cause, since the script cannot tell one from another: the error of
  `gh` printed just above says it, such as `gh: … (HTTP 403)` for an answer of GitHub
  (`pkg/cmd/api/api.go` of `cli/cli` at `v2.107.0`, the pinned `gh`), `Get "…": … dial
  tcp …` for none (tried with a proxy that refused, on 2026-12-17), or "gh auth login"
  for no token (exit 4 of `gh`, tried the same day). The two GETs whose status the
  script reads, the Actions policies with `--read-only` and the vulnerability alerts,
  exit 69 on a status they do not expect, or on none, with the error of `gh` in their
  message. A token of a workflow, or no token, reads the rulesets (without their bypass
  list), the environments and the labels; the permissions of Actions, the immutable
  releases, the merge settings and the policies answer 401 (tried without a token on
  2026-12-16). So `--read-only` needs `monad-settings`, which reads the administration,
  and the rest the login of the owner.
- Decided on 2026-12-16 (ADR 0097), and applied the same day through the API with the
  owner's login, at the owner's request:
  - "Require actions to be pinned to a full-length commit SHA" (`sha_pinning_required`),
    so GitHub refuses an action that is not pinned, and not only zizmor;
  - private vulnerability reporting, where `SECURITY.md` sends reports;
  - the label `red`, which the root `scripts/ci/alert` needs: without it the first
    `alert` fails;
  - no rule `code_quality` in `main-branch`: Code Quality is for Team or Enterprise Cloud
    only (`github/docs`, `data/reusables/gated-features/code-quality-availability.md`);
  - `can_admins_bypass: false` on `monad-release`, as on the other environments: the
    REST API has no field for it ("Create or update an environment"), so the owner
    unticks it on GitHub;
  - approval of the workflows of every outside contributor: GitHub warns that a first
    contribution can be a typo fix (`data/reusables/actions/workflows-from-public-fork-setting.md`);
  - Dependabot security updates off, its alerts on: Dependabot never alerts on an action
    pinned by SHA (`content/actions/reference/security/secure-use.md`), and the dependency
    graph submits only the Go modules, where Renovate acts on the same alerts;
  - the Actions policy `monad-events`, which allows only `push`, `pull_request`,
    `schedule`, `workflow_dispatch` and `workflow_call`, the last for the benchmarks,
    which monadOS calls; in "Evaluate" until its insights show a week with nothing
    blocked, then "Active"
    (`content/actions/how-tos/administer/control-workflow-execution.md`).
- The list of the policies gives only their name and mode, so the script reads each
  policy, as each ruleset, to record its rules too.

## The GitHub Apps

- `monad-bench` and `monad-deps` are "Exempt" in the bypass list of the ruleset
  `main-branch-review` (the user decided), so the auto-merge of GitHub does not
  wait for the review of the code owner. With "For pull requests only" it waits
  for good: that bypass counts only when the app merges by itself. The pull
  request, `Gate` and GitGuardian stay required by `main-branch`, whose bypass
  list is empty.
- So Renovate no longer runs again when CI finishes on its pull requests. When
  it opens two together, the second one falls behind `main` and waits for the
  next run, within the hour, to be rebased.
- The private key of each GitHub App is a secret of its own environment, named
  after the app: `BENCHMARK_APP_PRIVATE_KEY` in `monad-bench`,
  `RENOVATE_APP_PRIVATE_KEY` in `monad-deps`, `RELEASE_APP_PRIVATE_KEY` in
  `monad-release` (the user decided). Only `main` may
  use these environments, so a workflow changed on another branch cannot read a
  key; as a secret of the repository it could. `deployment: false` keeps the list
  of deployments empty. The client IDs are not secret and stay variables of the
  repository. An environment that does not exist is created by the first run
  without any rule, so it comes before the workflow that names it.
- `monad-settings` reads Administration, Metadata, Actions, Issues, Variables and
  Rulesets, the permissions of the endpoints the root `scripts/settings` reads
  (`server-to-server-permissions.json` of `github/docs` at `dc428f9a2c66`), and writes
  nothing: never Administration write, which would let a key in CI delete every ruleset
  (ADR 0108), and no Contents write, which reached releases, tags, branches and merges
  for eight merge settings that guard nothing (ADR 0109; both the user decided).
  `security_and_analysis` needs admin permissions ("Get a repository"), not known for an
  App. It is installed on this repository only. Its key is `SETTINGS_APP_PRIVATE_KEY` in
  the environment `monad-settings`, which only `main` may use; its client ID is the
  variable `SETTINGS_APP_CLIENT_ID`. Its token asks no `permission-*`, so it gets every
  permission of the App, all of which read: `create-github-app-token` v3.4.0, the latest
  on 2026-12-16, has no input for Rulesets or Variables (its `action.yml`), so the audit
  `github-app` of zizmor is ignored on that line, with the reason.
- No App but `monad-deps` and `monad-bench` is to create or update a branch other than
  `main` and `stable`, by the branch ruleset `side-branches` (ADR 0105), not yet made
  (see "Open points"): include `~ALL`,
  exclude `refs/heads/main` and `refs/heads/stable`, the rules "Restrict creations" and
  "Restrict updates", and in its bypass list the two bots and the role Repository admin,
  each "Always allow", so each bypass leaves an entry in the rule insights. Without it,
  any key that writes contents could push to the branch of a bot's pull request whose
  auto-merge the bot enabled, and GitHub would merge it as that bot without review.
  Deletions stay free, so GitHub deletes the head branch after a merge.
- No key but `monad-release` is to create, move or delete any tag, by the tag ruleset
  `all-tags` (ADR 0106, see `claude_docs/topics/release.md`), not yet made either.

## Open points

- Not yet made: the rulesets `side-branches` (ADR 0105) and `all-tags` (ADR 0106), and
  the drop of Contents write on the page of `monad-settings` (ADR 0109); the owner makes
  them on GitHub, by the steps of
  `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, then
  `task settings` records the rulesets. Until the App drops Contents write, Settings
  fails with exit 65 on the merge settings.
- Not yet seen: a push of `monad-deps` or `monad-bench` under "Always allow" of
  `side-branches`; if one is refused, that bot becomes Exempt there. The first run of
  Renovate after the ruleset shows it in its `alert`; a refusal in Propose the result
  shows only in its log, as that job is `continue-on-error`.

- Once, on 2026-12-16, `task settings:check` exited 201 with its output hidden; three
  runs after it passed. If Settings turns red with no diff, its log says why.
- Not verified: whether Administration read is enough for an App to see
  `security_and_analysis`; if not, the first run of Settings fails and names the field,
  and it joins what `--read-only` leaves out.
- Not yet seen on GitHub: the first run of Settings with the token of `monad-settings`:
  whether GitHub refuses it the Actions policies with 403 or 404, as `--read-only`
  expects, and whether Actions read shows the environments whole (`can_admins_bypass`,
  their branch policies).
- Not verified: that `sha_pinning_required` holds inside composite actions; whether the
  admin bypass of an environment covers its branch rule.
