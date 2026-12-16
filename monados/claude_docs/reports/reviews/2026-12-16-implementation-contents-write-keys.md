<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of contents-write-keys, 2026-12-16

The commit of `HEAD`: `e81ae006236b85866d7be0521a4bfe57c9af0b15`, the branch `lane/ci`,
with the uncommitted work of the lane kept as it was. It implements proposals 1 to 5 of
the security audit `claude_docs/reports/security/2026-12-16-contents-write-keys.md`, and
the two docs its "Next" gives to this lane, all approved by the user on 2026-12-16 for
the first batch, each with the option the audit chose, with these answers of the user:
(1) the ruleset on every branch but `main` and `stable`, option B, made by the owner
before the batch while #79 is open; (2) the tag ruleset covers every tag, a new ADR that
supersedes the pattern of ADR 0104, decided by the user; (3) `modules: false` on Compare
and Publish, and its rule in `tools/maps`; (4) the option of `scripts/settings` for a
key that only reads, never Administration write, a new ADR against ADR 0096, decided by
the user; (5) `monad-settings` stops writing contents, a new ADR against the Contents
write of ADR 0096, decided by the user. Started by `/lead-coordina`. Nothing is
committed.

## Steps for the owner: the ruleset `side-branches` (proposal 1), before the batch

This needs no code, and closes T1 of the audit while #79 is open (read on 2026-12-16:
#79, `renovate/dependencies`, auto-merge enabled by `monad-deps[bot]`). The decision is
ADR 0105.

1. Open `https://github.com/andreaaazo/monad/settings/rules` (Settings, Rules,
   Rulesets), then "New ruleset", "New branch ruleset".
2. "Ruleset Name": `side-branches`. "Enforcement status": "Active".
3. "Bypass list", "Add bypass": select the app `monad-deps`, the app `monad-bench` and
   the role "Repository admin", then "Add selected". Leave each one on "Always allow".
   Do not choose "For pull requests only": a push to a branch is not a pull request.
4. "Target branches", "Add target", "Include all branches". Then "Add target", "Exclude
   by pattern", `main`; and again "Exclude by pattern", `stable`.
5. "Branch rules": tick "Restrict creations" and "Restrict updates". Untick "Restrict
   deletions" and "Block force pushes", which GitHub ticks by default
   (`available-rules-for-rulesets.md:33-35` and `:207` of `github/docs` at
   `dc428f9a2c66`): deletions stay free, so the head branch of a merged pull request is
   still deleted, and "Restrict updates" already covers every push. If GitHub offers an
   option under "Restrict updates", leave it unticked. Leave every other rule unticked.
6. "Create".
7. Check it, with GET requests only:

   ```bash
   gh api repos/andreaaazo/monad/rulesets --jq '.[] | select(.name == "side-branches") | .id'
   gh api repos/andreaaazo/monad/rulesets/ID --jq '{target, enforcement, conditions, rules: [.rules[].type], bypass_actors}'
   ```

   It must give `"target": "branch"`, `"enforcement": "active"`, `conditions.ref_name`
   with `"include": ["~ALL"]` and `"exclude": ["refs/heads/main", "refs/heads/stable"]`,
   `"rules": ["creation", "update"]`, and three bypass actors, each with
   `"bypass_mode": "always"`: two of `"actor_type": "Integration"` with the ids
   `5867230` and `6191965`, the two Apps of `main-branch-review`, and one of
   `"actor_type": "RepositoryRole"`, the role Repository admin (its id is in no pinned
   doc; the answer shows it). Inferred, not read in a doc: that "Exclude by pattern"
   `main` is recorded as `refs/heads/main`, and that the UI's default is `"always"`, as in
   `main-branch-review` today; the answer shows both.
8. See it work, in this order:
   - your next `git push` of a lane branch passes: the role is in the bypass list;
   - the next push of Renovate to `renovate/dependencies`, which comes only when the
     branch must change (`rebaseWhen: behind-base-branch` in `.github/renovate.json`):
     `gh api "repos/andreaaazo/monad/rulesets/rule-suites?ref=refs/heads/renovate/dependencies&time_period=month&per_page=5" --jq '.[] | {actor_name, result, pushed_at}'`
     must show, after the time the ruleset was made, `monad-deps[bot]` with
     `"result": "bypass"`. No entry after that time means no push yet, neither a pass nor
     a refusal (`time_period` reads one day when left out, `repos.json`). A refused push
     turns Renovate red, and its `alert` opens an issue;
   - the next benchmark that proposes a result: the same GET with
     `ref=refs/heads/benchmarks/NAME` must show `monad-bench[bot]` with `"bypass"`. Its
     job, Propose the result, is `continue-on-error`, so a refusal shows only in its log
     and here: read it once after the first benchmark.
   If a bot is refused under "Always allow", edit the ruleset, and in the bypass list
   set that app to "Exempt" with its "…" menu.
9. Record it: in this lane, `task settings`, then `task settings:check` must exit 0;
   `.github/settings.json` then goes with the batch.

Undo: set the ruleset to "Disabled", or delete it, then `task settings`.

## Level

Full: the change touches jobs of CI that hold a key (Compare, Publish), the keys of the
GitHub Apps, and the release ("The level of a run" of `claude_docs/critique.md`: "a job
of CI that writes or holds a key", "keys and secrets", "the release"; between two levels
the higher wins). One `critic` on the whole diff, as `claude_docs/skills.md` says for
this skill at every level above light.

## What was touched, in order

1. The root `scripts/settings`: the option `--read-only`, its help, and the help on what
   `monad-settings` can see (proposals 4 and 5, and the "Next" of the audit).
2. The root `Taskfile.yml`: the task `settings:check:read-only` (proposal 4).
3. `.github/workflows/settings.yml`: Compare runs `task settings:check:read-only`, with
   `modules: false`, and the reason of the zizmor ignore says the App only reads
   (proposals 3, 4, 5).
4. `.github/workflows/monados-release.yml`: Publish with `modules: false` (proposal 3).
5. `tools/maps/templates/workflows.tmpl`: the template `setup`, the rule on each job with
   an `environment`, and the rule of the alert on the same template (proposal 3).
6. `monados/scripts/release/publish`: the message of a tag with no release names the
   ruleset `all-tags` (proposal 2).
7. `CONTRIBUTING.md`: the paragraph on Settings, the rows of Publish and Compare, and the
   map of the workflows, regenerated by `task docs` (proposals 2 and 4).
8. Docs: `claude_docs/topics/ci/github.md`, `claude_docs/topics/ci.md`,
   `claude_docs/topics/release.md`, `claude_docs/code/scripts.md`,
   `claude_docs/overview.md`.
9. ADRs: 0105 (proposal 1), 0106 (proposal 2, supersedes 0104), 0107 (proposal 3), 0108
   (proposal 4, supersedes 0096), 0109 (proposal 5); 0101, a draft of this lane, amended
   in I5, I6, I7, its risks and its confirmation; the status of 0096 and 0104; the
   register.
10. On GitHub, for the owner: the rulesets `side-branches` and `all-tags`, and the
    permissions of `monad-settings`. `.github/settings.json` is not touched: `task
    settings` records the rulesets once the owner made them.

## The proposals

### 1. `side-branches`: done in the repo, left to the owner on GitHub

- Files: ADR 0105; `claude_docs/topics/ci/github.md`, `claude_docs/topics/release.md`;
  I7 of ADR 0101.
- Proof: a setting. Its steps and the GET that shows it applied are above. Once
  recorded, Settings fails when GitHub leaves its conditions or rules, and the owner's
  `task settings:check` when it leaves its bypass list (ADR 0108).
- Verified again today: "Restrict creations", "Restrict updates" and "Restrict
  deletions" (`available-rules-for-rulesets.md:25-35` of `github/docs` at
  `dc428f9a2c66`, the latest on 2026-12-16); `exclude` takes ref names or patterns, and
  only `include` documents `~DEFAULT_BRANCH` (`repos.json`), so the steps exclude
  `refs/heads/main` by name; "When `bypass_mode` is `exempt`, rules will not be run for
  that actor and a bypass audit entry will not be created" (`repos.json`); the rule
  insights answer the owner's login (`gh api "repos/andreaaazo/monad/rulesets/rule-suites?per_page=3"`
  gave three `pass` of `monad-bench[bot]` on 2026-12-16). Every writer of a branch is
  one of the bots: `grep` of `.github/`, the root `scripts/`, the `scripts/` of each
  module and `monados/scripts/` for `git push`, `create-pull-request`, `update-branch`,
  `/git/refs`, `refs/heads`, `git tag`, `refs/tags` and `release create` finds
  `create-pull-request` (Propose), `pr update-branch` (`scripts/ci/auto-merge`) and the
  writes of `release:publish` on `stable` and its tag; Renovate writes its own branches.

### 2. `all-tags`: done in the repo, left to the owner on GitHub

- Files: ADR 0106, which supersedes ADR 0104; `monados/scripts/release/publish` (one
  message); the row of Publish in `CONTRIBUTING.md`; `claude_docs/topics/release.md`.
- The name: ADR 0104 left the ruleset unnamed, so the message and the row could not name
  it; a ruleset needs a name on GitHub, and ADR 0106 fixes it, `all-tags`, beside
  `all-branches`.
- Steps for the owner:
  1. `https://github.com/andreaaazo/monad/settings/rules`, "New ruleset", "New tag
     ruleset".
  2. "Ruleset Name": `all-tags`. "Enforcement status": "Active".
  3. "Bypass list", "Add bypass": the app `monad-release`; then, in its "…" menu,
     "Exempt", as in `stable-branch-release`.
  4. "Target tags", "Add target", "Include all tags".
  5. "Tag rules": tick "Restrict creations" and "Restrict updates"; leave "Restrict
     deletions" ticked; untick "Block force pushes", which GitHub ticks by default;
     nothing else.
  6. "Create".
  7. Check it: the two GET requests of proposal 1 with the name `all-tags`. It must give
     `"target": "tag"`, `"enforcement": "active"`, `"include": ["~ALL"]` (inferred: the
     UI's "Include all tags" as the API records it for branches; the answer shows it),
     `"exclude": []`, `"rules": ["creation", "update", "deletion"]`, and one bypass
     actor, `"actor_id": 6205763`, `"actor_type": "Integration"`,
     `"bypass_mode": "exempt"`, the App of `stable-branch-release`.
  8. `task settings`, then `task settings:check` must exit 0.
  The next run of monadOS Release, on Sunday 2026-12-20 at the latest, makes its tag as
  `monad-release`; a refusal stops it before `stable` moves, and its `alert` opens an
  issue.
- Proof: a setting, as proposal 1. The check of `release:publish` is unchanged (ADR
  0104, carried into ADR 0106).

### 3. `modules: false` on Compare and Publish, and its rule: done

- Files: `.github/workflows/settings.yml`, `.github/workflows/monados-release.yml`,
  `tools/maps/templates/workflows.tmpl`; ADR 0107; I5 of ADR 0101;
  `claude_docs/topics/ci.md`.
- The rule: in the `docs:check` of `tools/maps`, the template `setup` reads a step that
  uses the setup action, by the end of its path with its `@ref` dropped, as `root` when it
  passes `modules: false` and `every` otherwise; each step of a job with an `environment`
  must not be `every`. The rule of the alert now reads the same template.
- Proof, red on the breach, in a scratch clone of the lane with this change
  (`$CLAUDE_JOB_DIR/tmp/scratch`, every file added to git,
  `MISE_TRUSTED_CONFIG_PATHS` set to it), `cd tools/maps && scripts/docs --check`:

  | Breach | Exit | Message |
  | --- | --- | --- |
  | M1: Compare without `modules: false` | 65 | "the job check of settings.yml holds the key of its environment, and the step Set up the pinned tools of the root installs the tools of every module beside it: set modules: false on each step that uses the setup, so only the tools of the root run in the job" |
  | M2: Publish with no `with` | 65 | the same, for "the job publish of monados-release.yml" and its step |
  | M3: Publish with `modules: true` | 65 | the same |
  | M5: Publish with the setup named `andreaaazo/monad/.github/actions/setup@<sha>` and no `modules` | 65 | the same |
  | M6: Publish with `modules: ${{ github.event_name == 'schedule' }}` | 65 | the same |
  | M7: Publish with a second setup step at `./.github//actions/setup/` | 65 | the same, for that step |
  | M8: the alert of Settings without `modules: false` | 65 | "the alert of settings.yml installs the tools of every module: set modules: false on each step that uses the setup, and use it at least once…" |
  | M9: the alert of Settings with no setup step | 65 | the same |
  | M4: Publish with `modules: "false"` | 0 | none: the same value as a string |
  | M0: the tree as it is | 0 | none |

  Green in the working tree: `task check` passed, its `maps:docs:check` among the rest.
- Proof that the jobs still run: with the mise CI pins (2026.12.4, from
  `scripts/ci/install-mise --print-version`, installed by that script into a scratch
  folder), an empty data folder, `scripts/bootstrap` (the root tools only: `gh`, `jq`,
  `task`), and Go missing (`mise ls --current` in `monados/`: `go 1.27.4 (missing)`),
  `task release:publish -- --help` ran in `monados/`, exit 0. The PC's own
  `~/.config/mise` was ignored for the run, as a runner has none. Compare runs the root
  `scripts/settings`, which resolves only the root `gh` and `jq`. Past `--help` only the
  next run of monadOS Release and of Settings show it.
- A window: Publish checks out the commit it publishes and runs that commit's
  `.github/actions/setup`. Until a commit that holds this change is published, the action
  has no input `modules`; the runner only warns (`Unexpected input(s)`,
  `src/Runner.Worker/ActionRunner.cs:235` of `actions/runner` v2.339.1) and the action
  runs `task bootstrap` beside the key, as today. The release of 2026-12-20 may be the
  last one so (ADR 0107, "Consequences").

### 4. `--read-only` for a key that only reads: done

- Files: the root `scripts/settings`, the root `Taskfile.yml`,
  `.github/workflows/settings.yml`, `CONTRIBUTING.md`; ADR 0108, which supersedes ADR
  0096; I6 of ADR 0101; `claude_docs/topics/ci/github.md`, `claude_docs/code/scripts.md`,
  `claude_docs/overview.md`.
- What it does: with `--check`, it reads every section but the Actions policies, whose
  endpoint must answer 403 or 404 (a 200 exits 65, another answer 69); it fails with exit
  65 when a ruleset holds `bypass_actors` or the repository a merge setting; it leaves
  those three out of both sides of the diff, the file through the same program of jq
  (`HIDDEN`, `readable`), and prints one line that says so. `--read-only` without
  `--check` exits 64.
- Verified again today: the App permission of each endpoint the script reads
  (`src/github-apps/data/fpt-2026-03-10/server-to-server-permissions.json` of
  `github/docs` at `dc428f9a2c66`): Administration write for `actions/policies` and
  `actions/policies/{id}`; Administration read for the permissions of Actions, the
  approval of forks, the immutable releases and the vulnerability alerts; Actions read
  for the environments and their branch policies; Variables read; Issues read for the
  labels; Metadata read for the repository and private vulnerability reporting;
  Rulesets read for the rulesets; Administration write for `PUT` and `DELETE` of a
  ruleset. "the `bypass_actors` property is only returned if the user making the API
  request has write access to the ruleset", and "To view merge-related settings, you
  must have the `contents:read` and `contents:write` permissions" (`repos.json`, same
  commit). A GET without a token on 2026-12-16 had no `bypass_actors` key in the ruleset
  `stable-branch-release`, none of the eight merge settings nor `security_and_analysis`
  in the repository, and 401 on the Actions policies. `gh` 2.107.0 with `--include`
  prints the status line on an error, exit 1 (`HTTP/2.0 404 Not Found`, tried).
- Proof, with a stub `gh` over the real answers of GitHub (the owner's login, GET only,
  `--method GET` checked by the stub), in the scratch clone, `GH_REPO=andreaaazo/monad`,
  `bash scripts/settings --check --read-only`:

  | Trial | Exit | What it printed |
  | --- | --- | --- |
  | T1: the answers of a reader (no merge settings, no `bypass_actors`, 403 on the policies), the file in line | 0 | the one line: "compared without the Actions policies, the bypass lists of the rulesets and the merge settings…" |
  | T2: the token sees the merge settings | 65 | "the token sees the merge settings, which GitHub shows only to a token with Contents write: allow_auto_merge, …: take that permission away from its GitHub App" |
  | T3: the token sees the bypass list of `stable-branch-release` | 65 | "the token sees the bypass lists of the rulesets, which GitHub shows only to a token with Administration write: stable-branch-release: …" |
  | T4: the policies answer 200 | 65 | "the token sees the Actions policies, which GitHub shows only to a token with Administration write: …" |
  | T5: the policies answer 500 | 69 | "GitHub does not say whether the token sees the Actions policies: gh: Server Error (HTTP 500)" |
  | T6: the file changes the colour of the label `red` | 1 | the diff of that line, and the message to run `task settings` |
  | T7: the file changes `allow_auto_merge`, the bypass list of `stable-branch-release` and the policies | 0 | the one line; the same file with `--check` and the owner's login: exit 1, 40 lines of diff |
  | T8: `--read-only` without `--check` | 64 | "--read-only only compares: add --check", and the usage |
  | T9: `--check --read-only` with the owner's login, no stub | 65 | "the token sees the Actions policies…" |

  `task settings:check` with the owner's login, in the working tree: exit 0. No test in
  `task check`: a test of a Bash script with a stub `gh` would be a new level of test
  (principle 13, as ADR 0104 and `claude_docs/topics/ci.md` say). Only the first run of
  Settings on GitHub shows what GitHub answers the App: 403 or 404 on the policies, and
  whether it sees `security_and_analysis` and the environments whole.

### 5. `monad-settings` writes no contents: done in the repo, left to the owner on GitHub

- Files: ADR 0109; the root `scripts/settings` (its help, and the check of the merge
  settings under `--read-only`); `.github/workflows/settings.yml` (the reason of the
  zizmor ignore); `claude_docs/topics/ci/github.md`.
- Steps for the owner, before the batch merges: its merge changes
  `.github/settings.json`, which starts Settings, red while the App writes contents.
  1. Open `https://github.com/settings/apps/monad-settings/permissions` (Settings,
     Developer settings, GitHub Apps, `monad-settings`, "Permissions & events").
  2. Under "Repository permissions", "Administration" must be "Read-only". If it is
     "Read and write", set it to "Read-only" first.
  3. "Contents": "No access". No endpoint the script reads needs it.
  4. The rest: "Actions", "Issues", "Metadata", "Variables" and "Rulesets" on
     "Read-only"; every other permission "No access".
  5. "Save changes". A removed permission takes effect at once, with no approval on the
     installation ("If you remove permissions or webhooks from your GitHub App, the
     changes will take effect immediately", `modifying-a-github-app-registration.md:82`
     of `github/docs` at `dc428f9a2c66`). A permission that step 4 added waits for
     approval ("Updated permissions won't take effect on an installation … until the
     new permissions are approved", line 80): if GitHub asks, approve it at
     `https://github.com/settings/installations`, `monad-settings`, "Configure".
- Proof: no GET shows the permissions of a private App to the owner's login
  (`user/installations` answered 403 in the audit; `gh api apps/monad-settings`
  answered 404 on 2026-12-16). The proof is the first run of Settings after the merge:
  `gh run list --repo andreaaazo/monad --workflow settings.yml --limit 1 --json conclusion,headSha,url`
  must give `"conclusion": "success"`, and its log the line "compared without the Actions
  policies…". A run that ends 65 names what the token sees: the merge settings, Contents
  write still on; the policies or a bypass list, Administration write.

### Optional, before the merge: what a token that only reads sees

The first run of Settings is the proof of what GitHub answers the App. Whether an App
with Administration read sees `security_and_analysis` is not documented ("admin
permissions", "Get a repository"); if not, every run of Settings is red with exit 65
from the first morning. A fine-grained token with the same permissions shows it before
the merge. It is indicative only: a token of the owner is not a token of an App, and
GitHub may read "admin permissions" against the owner's role.

1. `https://github.com/settings/personal-access-tokens/new`: name
   `settings-read-only-trial`, expiration the next day, resource owner `andreaaazo`,
   "Only select repositories": `monad`. "Repository permissions": "Administration",
   "Actions", "Variables" and "Issues" on "Read-only" ("Metadata" comes with them);
   nothing else. "Generate token". The rulesets need no permission of their own:
   `fine-grained-pat.json` of `github/docs` at `dc428f9a2c66` lists the GET of a ruleset
   among the endpoints a fine-grained token may call, and
   `fine-grained-pat-permissions.json` asks no permission for it.
2. In this lane, so the token stays out of the shell history:
   `read -rs GH_TOKEN && export GH_TOKEN && task settings:check:read-only; unset GH_TOKEN`.
3. Run it after step 3 of "Order" below, so the file holds the new rulesets; else it
   exits 1 on them. Read it one way only. Exit 65 with "GitHub did not return" and
   `security_and_analysis`: an App with the same permissions will not see it either, so
   `security_and_analysis` joins what `--read-only` leaves out, a change of this lane
   before the merge, within ADR 0108. Exit 0, or 65 with "the token sees…": it proves
   nothing of the App, since GitHub may weigh the owner's role behind the token; the
   first run of Settings tells.
4. Delete the token at `https://github.com/settings/personal-access-tokens`.

## Order

One pull request, the batch (`e81ae00`, `ci` and `skills`), as `/lead-coordina` set it:
the five proposals share `scripts/settings`, `settings.yml` and the ADRs of `ci`, and the
batch is reviewed whole. On GitHub, in this order:

1. `side-branches` now (proposal 1), then watch Renovate on #79 and the next benchmark.
2. `all-tags` (proposal 2) and the permissions of `monad-settings` (proposal 5), before
   the batch merges.
3. `task settings` in this lane, which records both rulesets into
   `.github/settings.json`, and `task settings:check`, exit 0: without it, the first run
   of Settings after the merge is red on the rulesets the file does not hold. Then the
   optional trial above, if wanted.
4. The batch merges; its change to `.github/settings.json` starts Settings, whose first
   run is the proof of proposals 4 and 5.

## What `task check` said

- `task check` from the root: exit 0, `all checks passed!`; zizmor 1.33.1 completed on
  the setup action and the six workflows; actionlint, shellcheck, shfmt, biome, the
  `docs:check` of `tools/maps` and of monados, and `flake:check` passed.
- `task test:unit`: exit 0, `95/95 successful`.
- `claude_docs/checks`: it printed `scripts/settings: named by a doc, and missing` once,
  for two paths of `claude_docs/topics/ci/github.md` without "the root"; fixed, then it
  printed nothing.
- After the fixes of the critique, which changed docs, ADRs and `CONTRIBUTING.md` and no
  code: `task check` again, exit 0, `all checks passed!`; `claude_docs/checks`, exit 0,
  nothing printed. `task test:unit` was not run again: no code changed since its 95/95.
- `task lock:check` was not run: no lock changed.

## Verified, and not

- Verified: each check red on its breach and green without it, as above; the docs of
  GitHub of today on every permission, rule and field used; `create-github-app-token`
  v3.4.0, the latest (2026-11-18, full commit `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc`),
  still has no input for Rulesets or Variables (its `action.yml`); `task release:publish`
  starts with the root tools only, under the mise CI pins.
- Not verified: what GitHub answers the App `monad-settings` on the Actions policies (403
  or 404, as `--read-only` expects) and on `security_and_analysis`; that "Always allow"
  lets the bots push through the API and with `git` (inferred from the docs, which name
  no limit); that the UI records "Include all tags" as `~ALL`; the end-to-end path T1,
  which only a write would prove; `release:publish` past `--help` with `modules: false`;
  when Renovate next pushes its branch, since it pushes only when the branch must change.
  Each shows at its first run, loudly, but a refused push in Propose the result, which
  the rule insights show (step 8 of `side-branches`). The trial with a fine-grained
  token can show, before the merge, only that the App will not see
  `security_and_analysis`, never that it will.

## How to undo

- The code: revert the hunks of the files above; `--read-only` and its task go, and
  Settings runs `task settings:check` again, which needs Administration write for the
  App, so it stays red until the policies and the bypass lists leave the file or the App
  gets that permission, which ADR 0108 forbids.
- The rulesets: set each to "Disabled" or delete it, then `task settings`.
- The App: grant Contents write again on its page; Settings then fails with exit 65
  under `--read-only`, by design.

## Independent critique

- Level: full, because the change touches jobs of CI that hold a key (Compare, Publish),
  the keys of the GitHub Apps, and the release ("a job of CI that writes or holds a
  key", "keys and secrets", "the release").
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings, 7 in the first round and 6 in the second, on the owner's steps it
  had not seen: 13 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal; 0
  settled later by the user for the critic. Cost: 141,664 tokens, 9.2 minutes (552,026
  ms, 51 tool calls) in the first round; 165,120 tokens, 2.4 minutes (145,716 ms, 10
  tool calls) in the second, as the completions of the subagent report them.

The critic said it ran with Read, Bash, WebSearch, Yield and SubagentHandback, not with
the Grep and Glob that `claude_docs/critique.md` gives it: the harness set them. Bash
covers what Grep and Glob do; no finding rests on the difference.

### Brief

The first round, as it was sent:

~~~text
You are the critic of an implementation run of the skill `/devops-implementa` in monados. Work in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados` (the repo root is its parent, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci`). The level of the run is full: the change touches jobs of CI that hold a key, the keys of GitHub Apps, and the release.

## The work

The uncommitted change of this run, on top of earlier uncommitted work of the lane `lane/ci` (HEAD `e81ae00`), which was reviewed before and is not under judgment except where this run touches it. Read each with `git diff HEAD -- <path>` from the repo root, and the new files whole:

- Code: the root `scripts/settings` (new option `--read-only`), the root `Taskfile.yml` (new task `settings:check:read-only`), `.github/workflows/settings.yml` (Compare: `modules: false`, the new task, the zizmor reason), `.github/workflows/monados-release.yml` (Publish: `modules: false`), `tools/maps/templates/workflows.tmpl` (template `setup`, and a rule on jobs with an `environment`), `monados/scripts/release/publish` (one message: the ruleset `all-tags`), `CONTRIBUTING.md` (the paragraph on Settings, the rows of Publish and of Compare, a line of a generated map).
- Docs: `monados/claude_docs/topics/ci/github.md`, `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/release.md`, `monados/claude_docs/code/scripts.md`, `monados/claude_docs/overview.md`.
- ADRs (in `monados/claude_docs/decisions/`): new `0105-*.md`, `0106-*.md`, `0107-*.md`, `0108-*.md`, `0109-*.md`; `0101-*.md` amended (it is a draft of this lane, not yet on `main`); the status lines of `0096-*.md` and `0104-*.md`; five lines at the end of `README.md`. The ADRs name a report `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, which is written after your critique: it does not exist yet.
- `.github/settings.json` is not changed by this run: the rulesets are made by the owner on GitHub first, then recorded by `task settings`.

What was approved, by the user on 2026-12-16, from the security audit `monados/claude_docs/reports/security/2026-12-16-contents-write-keys.md` (read its proposals 1 to 5 and its "Next"), each with the option the audit chose:
1. A branch ruleset on every branch but `main` and `stable` (option B), made by the owner on GitHub; this run writes its steps for the owner.
2. The tag ruleset of ADR 0104 covers every tag (`~ALL`), not only `monados-*`: a new ADR that supersedes the pattern of ADR 0104, decided by the user; the owner makes it.
3. `modules: false` on the setup of Compare and Publish, and its rule in `tools/maps`.
4. `scripts/settings` gets an option for a key that only reads, Settings uses it, the owner's `task settings:check` compares everything, never Administration write: a new ADR against ADR 0096, decided by the user.
5. `monad-settings` stops writing contents: a new ADR against the Contents write of ADR 0096, decided by the user; the owner drops it on the App page, after checking that the App has no Administration write.
Also the docs the audit names in its "Next" as this lane's: `topics/ci/github.md`, and the help of the root `scripts/settings` on what `monad-settings` can see. Every GitHub setting is the owner's.

## The bar

Read each whole before you judge:
- `monados/CLAUDE.md`, `monados/claude_docs/principles.md`, `monados/claude_docs/README.md` (sections "Reports", "An argued choice", "The register", "When to write what"), `monados/claude_docs/critique.md`, `monados/claude_docs/sources.md`, `monados/claude_docs/code/scripts.md`.
- `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/ci/github.md`, `monados/claude_docs/topics/release.md`.
- The ADRs in force of the areas `ci` and `release` (`monados/claude_docs/checks --decisions ci release` lists them), in particular 0027, 0094, 0101, 0102, and the superseded 0096 and 0104.
- The two sections of rules of `/devops-implementa`, quoted here:

```text
## Rules of this repo for CI/CD
- An action is pinned by its full commit, with its version after it (`uses: owner/action@<sha>  # v1.2.3`), so Renovate updates it. A tool is pinned in a `mise.toml` with its lock, and covered by `bootstrap`, `lock:check`, `outdated` and Renovate.
- CI runs the tasks a developer runs. Logic lives in a task and its script, never only in workflow YAML. What concerns the whole repo runs from the root `Taskfile.yml`; a workflow of one module runs from its folder (principle 14).
- A task enters a Taskfile with its script, which follows the template of `monados/claude_docs/code/scripts.md`.
- Least privilege: `permissions` read-only at the top of every workflow, widened on a job only when that job needs it. A job that writes uses the token of its own GitHub App, whose key is in an environment that only `main` can use (ADR 0027).
- What only one workflow does stays in that workflow (the user decided).
- No comments, except the SPDX header and directives with their reason (principle 7).
- What no file holds (a required check, a ruleset, an environment, a GitHub App, a setting) is the user's: write the steps one by one, with where to click or the exact `gh` command. Never change a GitHub setting yourself.
- One proposal, one pull request, when they can go apart: say in which order they go, and what to wait for between them.

## Built to last (ADR 0062)
- Nothing floats: every job names its runner image by version and its `timeout-minutes`; every workflow sets its `permissions`, its `concurrency` and the shell of its `run` steps (`defaults.run.shell`).
- A list is derived, never kept by hand: a matrix comes from the flake or the tasks, and a gate covers every job by construction, or a check fails when one is missing.
- Each invariant of the target architecture gets its check, in `task check` and so in CI: a change that breaks one fails there, not years later.
- The settings of GitHub live in files of the repo where the API allows, with a check that compares them with GitHub and only reads; applying them stays the user's.
- Over-engineer the structure, never the quantity: no tool, job or service without a present use.
```

## Rules you keep by words

- No WebFetch. Read sources as `monados/claude_docs/sources.md` says: GitHub through `gh api`, GET only (no `--method` other than GET; `-f`/`-F` only with `--method GET`); `github/docs` at commit `dc428f9a2c666be6295a23ea3e1dc63a5e5634ca` (the latest on 2026-12-16) or `c5b9dcb2f554dc5c34011f3f26935f7babeae2a2` (the audit's); `actions/create-github-app-token` at `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc`; `cli/cli` at `v2.107.0`. No GraphQL (it is a POST).
- No long test: no `task test`, `task test:slice`, `task test:host`, `task test:iso`, `task bench`, no image, no VM, no sudo. `task check`, `task test:unit` and `tools/maps` (`cd tools/maps && scripts/docs --check`) are short and allowed. Write nothing in the working tree; a trial goes in a scratch copy made with `mktemp -d` (a `git clone` of the worktree plus `git diff HEAD --binary | git apply` and the untracked files, then `git add -A`; set `MISE_TRUSTED_CONFIG_PATHS` to the copy).
- Change nothing on GitHub. `task settings:check` and `scripts/settings --check` only read, with GET requests, and are allowed.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. For the fidelity of the docs: read the doc of each path the change touched before its code, write what the doc says the change does, then find where the code does otherwise; a doc that misleads the next session is a finding. Attack first: whether `--read-only` compares and refuses what it claims (both sides of the diff, the three hidden parts, the exit statuses, what GitHub really answers an App that only reads), whether the rule in `tools/maps` can be passed by a job that holds a key and installs every module, whether `task release:publish` and Compare still work with `modules: false`, whether the steps the ADRs give the owner would break the bots, Renovate, the benchmarks, the owner's own pushes, the release or the deletion of head branches, whether each new ADR passes "An argued choice" and keeps the user's decisions, whether amending the draft ADR 0101 in place instead of superseding it is right, and what is claimed as verified that is only inferred.
~~~

The second round, sent to the same critic after the first, for its finding 1, with the
owner's steps as they then stood (the sections "Steps for the owner" of proposals 1, 2
and 5, "Optional, before the merge" and "Order" of this report, before the fixes of the
second round):

Finding 1: here are the owner's steps, for you to attack. They are in the file /home/andreaaazo/.claude/jobs/aab789ae/tmp/steps-for-critic.md (read it whole). It holds the steps for side-branches, all-tags and the App page of monad-settings, an optional trial with a fine-grained token (your finding 3), and the order of the steps against the merge. The report that will hold them is not in the tree yet. Same question as before: find what is wrong, each finding with evidence anyone can rerun. Above all: whether any step, or its order, would break Renovate on #79, the benchmarks' Propose, the owner's pushes, the deletion of head branches, the release of Sunday 2026-12-20, or the first run of Settings after the merge. Whether each expected GET answer is right, or only inferred. And whether the token trial is safe and reads its result correctly. Same rules as before: GET only, nothing written in the working tree, no long test. Since your reply, the work also changed for your findings 2 and 4 to 7 (git diff HEAD on monados/claude_docs/decisions/0101-*, 0105-*, 0107-*, 0108-*, monados/claude_docs/topics/ci.md, topics/ci/github.md, topics/release.md, CONTRIBUTING.md). Say whether each change closes its finding. Keep it short: only what is wrong, and for each change whether it closes its finding.

### Reply

The first round:

- First line: I got the uncommitted diff of this run on `lane/ci` (HEAD `e81ae00`): `scripts/settings --read-only`, the task `settings:check:read-only`, `modules: false` on Compare and Publish, the rule in `tools/maps`, the message in `publish`, the CONTRIBUTING lines, the five docs, the new ADRs 0105 to 0109, the amended draft 0101, and the status lines of 0096 and 0104. I also had the bar files and the approved security audit. I did not get the report `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, which holds the owner's steps and the stub trials the ADRs cite, because it is not written yet. The brief gave no verdict from the author.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. This is not the set that `claude_docs/critique.md` gives the critic (Read, Grep, Glob, Bash, WebSearch): Grep and Glob were missing, and Yield and SubagentHandback were added.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The owner's steps for proposals 1, 2 and 5 are not in the work. ADRs 0105, 0106 and 0109 send the owner to a report that does not exist, so nobody has attacked the order and content of the steps that touch the bots, the release and the App. My review of their safety rests on the ADR text only. The steps must cover at least: make `side-branches` and `all-tags` and record them with `task settings` in the lane's PR, or else the first Settings run after the merge is red on the ruleset diff; check that Administration is "Read-only" before dropping Contents; drop Contents before the merge (0109); read the log of the first Propose under "Always" by hand, since its refusal is silent. | important | `ls monados/claude_docs/reports/reviews/` shows no `implementation-contents-write-keys.md`. ADR 0105 Decision and 0106 Decision say "The steps are in …"; 0109 says the same | verified | the report, with those steps in that order, attacked before anything is handed to the owner |
| 2 | The `tools/maps` rule only reads steps that use the setup action. A job with an environment that installs every module some other way passes `task check`. So 0107 overclaims: its driver says "a job with a key that brings the toolchain back fails `task check`". ci.md and 0101 I5 describe it the same way ("a job that holds a key installs only the tools of the root"). | important | In a scratch copy I added a step `run: task bootstrap` to Compare in `settings.yml`. `scripts/docs --check` failed only because the CI map changed; after `scripts/docs` regenerated the map it exited 0. A step `run: mise install --locked` with `working-directory: monados` exited 0 straight away, and the map did not change | reproduced | a run of `scripts/docs --check` that fails on either step with the message of the rule |
| 3 | `--read-only` ends with `given` on `security_and_analysis`. GitHub shows that block only with "admin permissions for the repository". For the bypass lists ("write access to the ruleset") the work read that kind of wording as Administration write, but for this block it did not. If an App with Administration read is refused it, every run of Settings goes red with exit 65 from the first morning. The open point waits for that red run, but a test before the merge exists: a fine-grained PAT with only the App's permissions (Administration, Actions, Issues, Variables, Rulesets, Metadata: read) run through `GH_TOKEN=… scripts/settings --check --read-only`. That would also settle the 403/404 on the policies and whether the environments come back whole. | important | `repos.json` at `github/docs` `dc428f9a2c66`, "Get a repository", note: "In order to see the `security_and_analysis` block … you must have admin permissions". `gh api repos/cli/cli` (a token without write) has no `security_and_analysis`. `topics/ci/github.md` "Open points": "Not verified: whether Administration read is enough" | inferred | a green `--read-only` run with a token that has Administration read only, or a GitHub doc saying that Administration read shows the block |
| 4 | Exit 65 means two opposite things: "the token sees too much" (policies, bypass lists, merge settings) and "GitHub did not return a setting" (`given`). 0108's Confirmation and the Compare row of CONTRIBUTING tell the reader of a 65 only to take a permission away from the App, which is the wrong fix for finding 3. The messages differ, but the documented reading of the status is wrong. | minor | `scripts/settings`: `die "${EX_DATAERR}"` on the 200 of the policies, `error()` in `given` and in `unseen`, all turned into 65 by the `die` after jq. `CONTRIBUTING.md:331`. 0108 Confirmation | verified | a separate status for each case, or docs that name both |
| 5 | The line "each green run proves `monad-settings` writes neither administration nor contents" is a fact about the token, not the App. It holds only while the token step asks no `permission-*`. 0108 "Revisit when" plans exactly that change (inputs for Rulesets and Variables) and does not say the proof is lost then. | minor | `settings.yml`, the token step with no `permission-*`. 0108 "Revisit when", second bullet. github.md "Each green run proves…" | verified | a revisit line, or a check, saying the proof stops once the token asks named permissions |
| 6 | Amending the draft 0101 is consistent with the lane: 0101 is untracked, and three earlier reviews already changed it in place. Superseding 0104 is right too, because it carried a choice of the user. But 0101's Critique has no `PENDING` for the new I5 and I7 text, so `checks --open-points` lists 0105 to 0109 and not 0101. The amended I7 also says, in the present tense, that `side-branches` "keeps every other key" out, and release.md says "No other key can push…". Neither ruleset exists yet. | minor | `checks --open-points` in a scratch copy lists 0105 to 0109 only. `gh api repos/andreaaazo/monad/rulesets` shows `all-branches`, `main-branch`, `main-branch-review`, `stable-branch`, `stable-branch-release`. `git status` shows 0101 as `??` | verified | a `PENDING` line in 0101, or the critique of this run recorded there |
| 7 | 0105 accepts that under "Always" a refused push of `monad-bench` shows up only in the log of a `continue-on-error` job, and calls that a hope. Then benchmark proposals stop in silence (principle 11). A step "read the first Propose log" in the owner's steps, or making `monad-bench` Exempt from the start, closes it. | minor | 0105 Risks, first row. `monados-benchmarks.yml`, job `propose` | verified (the gap); inferred (whether Always refuses an App's push) | a doc saying that "Always" lets an Integration push through the API without prompting |

- Runner-up: For 0106, ADR 0104's `monados-*` is the strongest. Only the owner installs the ISO, and runs `gh attestation verify --signer-workflow` on the tag scheme the owner knows, so a rogue release under another tag reaches no host. `~ALL` adds friction to every future tag, and the notes of the real release stay editable by any contents key anyway. The new fact that Nix resolves a bare `stable` gives `~ALL` its edge; one string (`heads/stable` in `modules/nix/updates.nix`, from the audit's "Next") would remove that doubt without the friction. For 0108, "No App, the owner by hand" removes a key from CI. But a read-only key leaks nothing a stolen key could use, so the daily check is worth keeping. For 0107, option C (no rule) is weaker still, given finding 2.
- Right as it is:
  - `--read-only` compares both sides with the same three parts left out. A stub `gh` shaped like a reader (policies 404, no `bypass_actors`, no merge keys) gave exit 0 with the one-line notice. The owner's login with `--read-only` gave 65 on the policies. `--read-only` alone gave 64. The owner's `--check` gave 0, so the write path is unchanged.
  - What GitHub answers a reader matches the code. `actions/policies` gave 404 for a token without admin (cli/cli) and 200 for the owner. A ruleset read without write has no `bypass_actors` key. A repo read without write has none of the eight merge keys, and `has()` stays false. The App permissions of every endpoint read match `server-to-server-permissions.json` at `dc428f9a2c66` (policies: Administration write; the rest: read).
  - The `tools/maps` rule catches the setup action in every form I tried: a remote ref, an unclean path, `"false"` as a string, an expression. `scripts/docs --check` and `task check` pass on the work, and `claude_docs/checks` prints nothing.
  - Compare and Publish with `modules: false`: no root Taskfile include uses a dynamic `sh:` var. `publish` builds its own `gh` with Nix and calls no `mise`. `settings` uses only the root `gh` and `jq`.
  - The setup action under `cache-mode: none` gets no cache, and the steps that run `task` or save the cache are guarded by `inputs.modules == 'true'`.
  - Renovate and Propose, the other jobs with an environment, run no setup.
  - `side-branches` breaks no writer I found: only Renovate, `create-pull-request` and `scripts/ci/auto-merge` write branches, all as the two bots. Dependabot security updates are off (`settings.json`). Deletion is not restricted, so head branches are still deleted after a merge. `stable` and `main` are excluded. The owner is covered by the role Repository admin.
  - `all-tags`: only `release:publish` makes a tag, through `gh release create`, as `monad-release`. The new message names the ruleset and the Disabled/Active steps.
  - ADRs 0106, 0108 and 0109 carry "Decided by: user" and supersede 0104 and 0096 properly; the register only had lines added.

Scratch copy (`mktemp -d`) and stubs were removed; nothing was written in the working tree or on GitHub.

The second round:

Second round. I read the owner's steps (`/home/andreaaazo/.claude/jobs/aab789ae/tmp/steps-for-critic.md`) and checked the fixes for findings 2 and 4 to 7. Nothing in the steps or their order breaks Renovate on #79, Propose, the owner's pushes, the deletion of head branches, the release of Sunday 2026-12-20 or the first run of Settings. What is wrong is below, then whether each change closes its finding. Tools this run: Read, Bash, WebSearch, Yield, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A | In step 8 of `side-branches`, the rule-suites GET says Renovate "must show `monad-deps[bot]` with bypass", but it can come back empty with nothing wrong. The GET has no `time_period`, and the default is `day`, the past 24 hours. Renovate pushes `renovate/dependencies` only when the branch must change (`rebaseWhen: behind-base-branch`), so "within the hour" is not certain. The same holds for the Propose check in 0105's Risks. Add `time_period=month` (allowed: hour, day, week, month), and read an empty answer as "no push yet", not as a pass or a refusal. | important | `repos.json` at `github/docs` `dc428f9a2c66`, rule-suites: `time_period` `{"default":"day","enum":["hour","day","week","month"]}`; `jq .rebaseWhen .github/renovate.json` gives `"behind-base-branch"` | verified (the default); inferred (when Renovate pushes) | a Renovate run that pushes its branch on every run |
| B | The token trial runs at step 2 of the Order, after both rulesets are made and before `task settings` records them (step 3). If the token sees `security_and_analysis` and nothing it should not, the script reaches its diff and exits 1 on the two new rulesets. Step 3 of the trial reads only 0 and 65, so the owner has no reading for 1. Either run the trial after `task settings`, or add: exit 1 means the block was returned. | important | `scripts/settings`: `given` and `writes_nothing` fail in jq (65) before `diff` runs (1); Order, steps 2 and 3 | verified | a trial placed after step 3, or a reading for exit 1 |
| C | Step 5 of `side-branches` names only "Restrict deletions" as ticked by default. GitHub ticks "Block force pushes" by default too. "Leave every other rule unticked" then reads as "leave it as it is". This breaks nothing: bypass actors skip every rule, and step 7 expects `["creation","update"]`. But the step should say to untick it. | minor | `available-rules-for-rulesets.md:207` at `dc428f9a2c66`: "This rule is enabled by default." | verified | none |
| D | The App page, step 4, sets the five permissions to "Read-only". If one of them, for example Rulesets, is not on the App today, setting it adds a permission. An added permission does not apply until the installation approves it, so the first Settings run would fail on the endpoint it reads. Step 5 quotes only the sentence on removed permissions. Add: approve the new permissions on the installation page, if GitHub asks. | minor | `modifying-a-github-app-registration.md:80`: "Updated permissions won't take effect on an installation … until the new permissions are approved" | verified (the doc); inferred (whether any permission is missing today) | the App page showing all five already granted |
| E | The release can still install every module beside the key after the merge. Publish checks out the chosen commit, so `uses: ./.github/actions/setup` runs that commit's action. If Choose picks a commit from before the batch, its action has no `modules` input (`git show HEAD:.github/actions/setup/action.yml` has only `kvm` and `nix`). That action ignores `modules: false`, so it runs `task bootstrap` beside the key. The release does not break, but 0107's "Compare and Publish no longer install the tools of every module" is not true until the first green commit after the batch. | minor | `monados-release.yml`, Publish: checkout `ref: needs.choose.outputs.commit`, then `uses: ./.github/actions/setup`; `git show HEAD:.github/actions/setup/action.yml` | verified (the code); inferred (which commit Choose picks) | 0107's Consequences naming that window |
| F | Some expected GET answers are inferred, and the steps should say so like the `~ALL` one: `exclude: ["refs/heads/main","refs/heads/stable"]` for the UI's "Exclude by pattern" `main`, and `bypass_mode: "always"` as the default of the UI. Step 7 shows the real answer, so this costs only wording. | minor | `repos.json`: `actor_id` "Required for … RepositoryRole" gives no id; no pinned doc maps a UI pattern to an API value | inferred | the GET after the owner makes the ruleset |

The rest of the steps hold:
- The order on GitHub is safe. `monad-settings` is used nowhere on `main` (`gh api …/actions/workflows` lists no Settings workflow), so dropping Contents now breaks nothing.
- Every App the steps name is ready. `all-tags` exempts `monad-release` (id `6205763`), and the release makes its tag through `gh release create` as that App. The environment `monad-settings` and the variable `SETTINGS_APP_CLIENT_ID` exist (GET).
- Deletions stay free, so head branches are still deleted after a merge.
- The token trial is safe: a read-only, one-repository token with a one-day expiry, read with `read -rs`, which zsh supports, then deleted.
- The trial's rulesets GET needs no permission. `fine-grained-pat-permissions.json` has no row for `GET /rulesets/{id}`, and `fine-grained-pat.json` lists the endpoint as callable.
- Its reading of a 65 on `security_and_analysis` holds: a token of an admin owner with Administration read that cannot see the block makes it very unlikely that an App with Administration read can.

Whether each change closes its finding:
- Finding 2: closed in 0107 (the driver is now "whose setup step", and the `run:` bypass is a risk named a hope) and in `topics/ci.md:140`. Still open in 0101: the I5 row still claims "a job that holds a key installs only the tools of the root", with `tools/maps` as its check.
- Finding 4: closed. 0108's Confirmation and the Compare row of CONTRIBUTING now tell "the token sees" apart from "GitHub did not return".
- Finding 5: closed, by the new line in 0108's "Revisit when".
- Finding 6: only half closed. The present tense is fixed ("once the owner makes it" in 0101 I7 and `release.md:169`). But 0101's Critique still has no `PENDING` for the amended I5 and I7, and `claude_docs/checks --open-points` still does not list 0101.
- Finding 7: closed in substance, since 0105's Risks now names a rule-suites GET for Propose. Its proof has the same `time_period` gap as finding A.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | The steps were written in this report and sent to the same critic, whose second round attacked them (A to F); their order is under "Order" |
| 2 | Accepted | Rerun: a step `run: mise install --locked`, `working-directory: monados`, in Compare of a scratch clone, then `cd tools/maps && scripts/docs --check`: exit 0. ADR 0107 (driver, decision, risks, confirmation), I5 and the "Confirmation" of ADR 0101, and `claude_docs/topics/ci.md` now say the rule reads the setup action only; a rule on `run:` was not approved, so it is an open point of `claude_docs/topics/ci.md` |
| 3 | Accepted | `repos.json` at `dc428f9a2c66`, "Get a repository": "admin permissions"; `gh api repos/cli/cli --jq 'has("security_and_analysis")'` with the owner's login, which cannot push there: `false`. The risk is in ADR 0108 and `claude_docs/topics/ci/github.md`, with the trial of "Optional, before the merge" above. The code stays: to leave the field out on a guess would drop a setting from the check; a red run names it, loud (principle 11) |
| 4 | Accepted | `scripts/settings:64` says "GitHub did not return", `:68` "the token sees"; the "Confirmation" of ADR 0108, `claude_docs/topics/ci/github.md` and the row of Compare in `CONTRIBUTING.md` now give both readings of exit 65 |
| 5 | Accepted | `.github/workflows/settings.yml`, the token step asks no `permission-*`; "Revisit when" of ADR 0108 and `claude_docs/topics/ci/github.md` now say the proof holds only while it asks none |
| 6 | Accepted | `gh api repos/andreaaazo/monad/rulesets --jq '.[].name'`: five rulesets, neither new one. I7 of ADR 0101, `claude_docs/topics/release.md` and `claude_docs/topics/ci/github.md` now say "once the owner makes it" or "not yet made"; the "Critique" of ADR 0101 names this report |
| 7 | Accepted | `monados-benchmarks.yml`, Propose `continue-on-error`; `rule_suite_result` (`pass`, `fail`, `bypass`) in `repos.json`. The risk of ADR 0105 and step 8 of `side-branches` make the owner read the rule insights after the first benchmark; "Exempt" stays the fallback |
| A | Accepted | `time_period`, default `day`, enum `hour`, `day`, `week`, `month` (`repos.json` at `dc428f9a2c66`); `rebaseWhen: behind-base-branch` (`.github/renovate.json`). Step 8 and the risk of ADR 0105 ask `time_period=month`, and read no entry after the ruleset as no push yet |
| B | Accepted | `scripts/settings`: jq fails with 65 before the diff, which exits 1. The trial now runs after `task settings` (step 3 of "Order"), and says why |
| C | Accepted | `available-rules-for-rulesets.md:207` at `dc428f9a2c66`: "This rule is enabled by default." Step 5 of `side-branches` and of `all-tags` now untick "Block force pushes" |
| D | Accepted | `modifying-a-github-app-registration.md:80` at `dc428f9a2c66`. Step 5 of the App page now asks the owner to approve an added permission at the installation |
| E | Accepted | `git show HEAD:.github/actions/setup/action.yml`: inputs `kvm` and `nix` only, `task bootstrap` with no `if`; Publish checks out `needs.choose.outputs.commit` and runs `./.github/actions/setup`; `src/Runner.Worker/ActionRunner.cs:235` of `actions/runner` v2.339.1 only warns of an unexpected input. The window is in the "Consequences" of ADR 0107, an open point of `claude_docs/topics/ci.md`, and proposal 3 above |
| F | Accepted | Step 7 of `side-branches` now marks the `exclude` values and `"always"` as inferred, as the `~ALL` of `all-tags` was; the GET after the owner makes the ruleset shows them |

### Rebuttal

None: no finding was rejected.

## Sources

- The approved proposals: `claude_docs/reports/security/2026-12-16-contents-write-keys.md`,
  proposals 1 to 5 and "Next".
- `github/docs` at `dc428f9a2c666be6295a23ea3e1dc63a5e5634ca`, the latest on
  2026-12-16 (20:26:50Z): `src/github-apps/data/fpt-2026-03-10/server-to-server-permissions.json`,
  `fine-grained-pat-permissions.json` and `fine-grained-pat.json` (the permission of
  each endpoint); `src/rest/data/fpt-2026-03-10/repos.json` ("Get a repository", "Get a
  repository ruleset", `bypass_mode`, `ref_name`, rule suites: `rule_suite_result`,
  `time_period`) and `actions.json` ("List repository Actions policies");
  `content/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets.md`,
  lines 25-35 and 207; `content/apps/maintaining-github-apps/modifying-a-github-app-registration.md`,
  lines 80 and 82.
- `actions/create-github-app-token` v3.4.0, `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc`,
  the latest on 2026-12-16 (released 2026-11-18): its `action.yml`.
- `actions/runner` v2.339.1, the latest on 2026-12-16:
  `src/Runner.Worker/ActionRunner.cs:235`, an unexpected input is a warning.
- `cli/cli` v2.107.0, the `gh` of the root `mise.toml`: `gh api --include` on an error,
  tried.
- GitHub, read with `gh`, GET only, on 2026-12-16: `repos/andreaaazo/monad/rulesets`
  (five rulesets, ids 27803655, 27803603, 28764020, 29452222, 29452301);
  `pulls/79` (open, auto-merge by `monad-deps[bot]`); `branches/main` (`860fccc5cc32`);
  `rulesets/rule-suites?per_page=3` (three `pass` of `monad-bench[bot]`);
  `apps/monad-settings` (404); `repos/cli/cli` (no `security_and_analysis`, no push);
  and, without a token, the ruleset `stable-branch-release`, the repository and the
  Actions policies (401).
- `scripts/ci/install-mise --print-version`: mise 2026.12.4, the pin of CI.
