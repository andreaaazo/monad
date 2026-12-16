<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of chore-claude-docs-and-skills, 2026-12-16

Written on `HEAD` `e81ae006236b85866d7be0521a4bfe57c9af0b15` of the lane `lane/ci`, local
and not pushed, on top of the uncommitted work of the same lane: proposals 1 to 4 of
`claude_docs/reports/devops/2026-12-16-workflow-alignment.md`, whose record is
`claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`. That work
is kept, and built on. Every change is left uncommitted. Started by `/lead-coordina`.
GitHub was read with `gh`, GET only, on 2026-12-16; nothing was written there.

It implements findings of the review of `e81ae00`,
`claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md` (verdict "not
ready", level full): 3; 5, its part in `release:publish` only; 6; 7; 8; 9; 10 to 14.
Finding 1 was done by the lane before (its proposal 1). The user decided on 2026-12-16:

- (a) `e81ae00` and the lanes ship as one pull request, against the review's
  recommendation of six: finding 2 is settled so;
- (b) the ruleset on the tags `monados-*` is made now, by the owner on GitHub, and `task
  settings` records it once it exists; `.github/settings.json` is not written by hand.

Out of this run: finding 4 and the ruleset of finding 5, actions of the owner on GitHub,
listed below in "For the owner, on GitHub" with the probe of proposal 2; whether
`monad-settings` keeps writing contents, which goes to `/security-analizza` in a later
session.

The level of the run is full, by "The level of a run" of `claude_docs/critique.md`: it
changes the release (`release:publish`, which moves `stable`) and jobs of CI that write
(every `alert`, with `issues: write`).

## Sources read again

| Fact | Source | Result |
| --- | --- | --- |
| The pinned `gh` | `nix eval --raw --inputs-from path:. nixpkgs#gh.version` in `monados/` | 2.106.1 |
| `gh release verify-asset [<tag>] <file-path>` | `cli/cli` at `v2.106.1`, `pkg/cmd/release/verify-asset/verify_asset.go` | resolves the tag, fetches its release attestation (`PredicateType: "release"`), and fails when the digest of the file is not a subject: "attestation for %s does not contain subject %s" |
| It works on the release of 14 December | the pinned `gh`, from the root of the worktree, on a file of 12 bytes: `gh release verify-asset -- monados-20261214.7e15659d58b2 FILE` | "attestation for monados-20261214.7e15659d58b2 does not contain subject sha256:53e0d4d5…", exit 1: `--` is accepted, and the release has its attestation |
| A tag of an immutable release cannot be reused | `github/docs`, `content/code-security/concepts/supply-chain-security/immutable-releases.md` at `81e32d6ea3c9` | "If you delete the immutable release, you can delete the tag, but you cannot reuse the same tag name" |
| Rulesets on tags | `available-rules-for-rulesets.md` at `1e6ab0ef577d`; `src/rest/data/fpt-2026-03-10/repos.json`, "Create a repository ruleset" | "Restrict creations", "Restrict updates", "Restrict deletions" hold for tags; `target` takes `tag`; `bypass_mode` takes `always`, `pull_request` (branches only) or `exempt` |
| No tag ruleset yet | `gh api repos/andreaaazo/monad/rulesets` | five rulesets, all `branch` |
| Notifications of runs | `github/docs`, `content/actions/concepts/workflows-and-actions/notifications-for-workflow-runs.md` at `25d85ce313f1` | the user who triggered a run; for a schedule the user who created it, or last changed its cron, or enabled it again |
| The result of a caller of a reusable workflow | `contexts.md` at `28d27064d49f`, the `jobs` context | only the results of the jobs inside the reusable workflow are documented |
| `mise install` at the root installs only its tools | mise 2026.12.4, the version of the root `scripts/ci/install-mise`: `src/cli/install.rs` at `v2026.12.4`; `mise ls --current` at the root with 2026.12.6 | the tools of `[monorepo].config_roots` only with `--monorepo` or `MISE_MONOREPO`; the root holds `gh`, `jq`, `task` |
| actionlint checks the inputs of a local action | actionlint 1.7.12 of `tools/checks`, with the input `modules` removed from the action in a scratch copy | `input "modules" is not defined in action "Set up the pinned tools and nix"`, once for each of the five `alert` |
| The functions of the template | gomplate 5.3.1 of `tools/maps` | `strings.Contains`, `strings.HasPrefix`, `data.ToJSON`, `conv.ToString` behave as used |

No action and no tool changed pin.

## The points

### Finding 3: a commit tested before the attestation

- Done. `claude_docs/topics/release.md`, its first open point: until a commit after the
  merge is green in CI and monadOS, `choose` can pick an older green commit, whose own
  `release:publish` releases its ISO with neither check. ADR 0073, its "Consequences",
  says the same. Not a check in the YAML, as the review says.
- Door: two-way, docs only. No test: it changes no code.

### Finding 5, its part in `release:publish`

- Done. `monados/scripts/release/publish`: the tag counts as published only by its exact
  name (`select(. == "refs/tags/${tag}")`, as `move_channel` does for the branch); on that
  path, after the check of immutability and before `stable` moves,
  `gh release verify-asset -- TAG FILE` must pass, or the script stops with 65. Its help,
  `claude_docs/topics/release.md`, and the row of Publish in `CONTRIBUTING.md` say so.
  ADR 0104 records the decision of the user on the ruleset and this check.
- Door: two-way: a revert of the script; it only adds a way to stop before `stable`.
- Proof, in a scratch copy, with a stub `gh` that runs the real `jq` filter on a fixture
  and a stub `nix` that gives it (`publish-trial.sh`, kept in the job directory of this
  session, not in the repo):

  | Scenario | Without the change | With it |
  | --- | --- | --- |
  | no tag | create, `stable` moves, exit 0 | the same |
  | the exact tag, `verify-asset` passes | "already published", `stable` moves, exit 0 | `verify-asset` runs, `stable` moves, exit 0 |
  | the exact tag, `verify-asset` fails | "already published", `stable` moves, exit 0 | exit 65, "… gh release verify-asset does not find in it the … .iso that monadOS attested: stable does not move", no move |
  | only a longer tag with the same prefix | "already published", `stable` moves with no release made, exit 0 | the release is made, `stable` moves, exit 0 |

  And the pinned `gh` on the real release, above. No test of the repo fails when the
  check is taken out: a test of a Bash script with a stub `gh` would be a new level of
  test, a decision with its ADR (principle 13); it is an open point of
  `claude_docs/topics/release.md`. Only CI shows the rest: the job Publish of monadOS
  Release, whose log on a normal release shows no `verify-asset`, since the tag is new; red,
  exit 65 and the message above.

### Finding 6: the help of the root `scripts/settings`

- Done: it says that `monad-settings` reads the settings and writes contents, since GitHub
  shows the merge settings only to a token that writes contents.
- Door: two-way, a help text. No test.

### Finding 7: each `alert` installs only the tools of the root

- Done. `.github/actions/setup/action.yml` has the input `modules`, default `"true"`. The
  install is two steps: `scripts/bootstrap`, the tools of the root, always; `task
  bootstrap`, the tools of every module, only with `modules == 'true'`. The save of the
  cache runs only with `modules == 'true'` too, so a partial install is never saved under
  the key of the whole one. The five `alert` ask `modules: false`.
- Door: two-way.
- Proof: actionlint fails when the action loses the input while an `alert` still passes it
  (above); `tools/maps` fails when an `alert` drops `modules: false` or sets it `true`, and
  when the action runs `task bootstrap` or saves the cache whatever the input, or has no
  `task bootstrap` (see finding 8). Only CI shows the install itself: the next `alert`, whose
  log shows "Install the pinned tools of every module" skipped.

### Finding 8: checks for the attestation and the alert

- Done, in `tools/maps/templates/workflows.tmpl`, with the datasource `setup` in
  `tools/maps/config/gomplate.yml`: every `alert` runs `scripts/ci/alert` and asks the setup
  `modules: false`; the setup action governs `task bootstrap` and the save of the cache by
  that input; the job `iso` of `monados.yml` has a step `actions/attest` whose
  `subject-path` is inside the `path` of its step `actions/upload-artifact`. The usage of
  `tools/maps/scripts/docs`, `claude_docs/topics/ci.md` and ADR 0101 (I7, I8, the risks,
  the confirmation) name them. The check in `release:publish`: the open point above.
- Door: two-way.
- Proof: each breach in a scratch copy, against the template without this run's rules and
  with them, `tools/maps/scripts/docs --check`:

  | Breach | Without | With |
  | --- | --- | --- |
  | the alert of `renovate.yml` runs `scripts/ci/alert --help` | exit 0 | exit 65, "the alert of renovate.yml does not run scripts/ci/alert" |
  | the alert of `settings.yml` without `modules: false` | exit 0 | exit 65, "the alert of settings.yml installs the tools of every module" |
  | the alert of `ci.yml` with `modules: true` | exit 0 | exit 65, the same for ci.yml |
  | the job ISO without its step `actions/attest` | exit 0 | exit 65, "the job ISO of monados.yml does not attest the ISO it keeps" |
  | `subject-path` on `${{ runner.temp }}/other/*.iso` | exit 0 | exit 65, the same |
  | the upload of `${{ runner.temp }}/kept` | exit 0 | exit 65, the same |
  | the setup runs `task bootstrap` with no `if` | exit 0 | exit 65, "the step Install the pinned tools of every module of the setup action runs whatever its input modules" |
  | the save of the cache without `inputs.modules == 'true'` | exit 0 | exit 65, the same for "Save mise and the pinned tools" |
  | the setup with no step `task bootstrap` | exit 0 | exit 65, "the setup action has no step that runs task bootstrap and one that saves the cache" |

  And on the tree: exit 0.

### Finding 9: what `monadOS Gate` sees of a skipped Propose

- Done: an open point of `claude_docs/topics/release.md`, with its signal and what to do.
- Door: two-way, docs only.

### Finding 10: the critique of the ADRs still in force

- Done. ADR 0091 is superseded by ADR 0101, 0093 by 0097, 0095 by 0096; the "Critique" of
  the four in force, 0092, 0094, 0096 and 0097, names the review and its strongest
  objection, and how it ended. The open point of `claude_docs/topics/ci.md` on the critic
  of 0091 to 0095 is gone. The three superseded ADRs keep `PENDING`: their decisions no
  longer hold, and the ADRs that replace them were attacked.
- Door: two-way, docs only.

### Findings 11 to 14

- 11, done: `claude_docs/topics/ci.md` says whom GitHub notifies, with its source.
- 12, done: `claude_docs/topics/release.md` gives the reason of the identity in the job
  ISO: another job would attest the artifact the job ISO uploads; Build Level 3, the
  isolation that changes it, ADR 0073 rejected.
- 13, done: `monad-release` "can write contents and read attestations, and nothing else",
  and the last bullet that said it apart is folded into that line.
- 14, done: a job counts as holding a key when its text names `secrets.`
  (`data.ToJSON` of the job), as well as by an environment or a permission `write`; ADR
  0094 and `claude_docs/topics/ci.md` say so. Proof: the job Test of `ci.yml` with
  `env: PROBE: ${{ secrets.PROBE_KEY }}` passed without the change and failed with it,
  "the job test of ci.yml writes or holds a key, and can read the cache: set cache-mode:
  none"; with `cache-mode: none` it passed. Only a job with steps is read: the caller job
  `benchmark` of `monados.yml`, which passes a secret to the reusable workflow, has none, as
  the review notes.
- Doors: two-way.

## Mutation trial

A general-purpose subagent at effort `medium`, in its own scratch clone, made six mutants
of the code and ran `tools/maps/scripts/docs --check` and
`tools/checks/scripts/github/lint .` on each:

| # | Mutant | Result | Rerun and verdict |
| --- | --- | --- | --- |
| M1 | `modules: true` in the alert of `monados.yml` | caught by `tools/maps` | the same breach on `ci.yml` failed in my trials above |
| M2 | `modules: false` deleted in the alert of `renovate.yml` | caught by `tools/maps` | as M1, on `settings.yml` |
| M3 | `subject-path: ${{ runner.temp }}/*.iso`, outside the uploaded folder | caught by `tools/maps` | my trial "another path" failed the same way |
| M4 | the `if` of `task bootstrap` deleted in the action | survived | accepted: the template did not read the action. Killed by the rule of the setup action, added after it: rerun, exit 65 with the rule, 0 without |
| M5 | `publish` back to matching by prefix | survived | rerun with the stub: a longer tag makes it call `verify-asset` on a tag with no release, and `stable` moves. No unit test can see it: no test of the repo runs a Bash script with a stub `gh`, a new level of test with its ADR (principle 13), the open point of `claude_docs/topics/release.md`. CI: the job Publish of monadOS Release, only when a longer tag exists |
| M6 | `if [[ -z ${published} ]]` in the new block | survived | rerun: a release without the ISO exits 0 and `stable` moves. No unit test, for the same reason. CI: the job Publish, whose log of a new release would show a `verify-asset` it should not run |

### Fixes from the critique

- `monados/scripts/release/publish`: a tag with no release exits 65 with its message, not
  70 with a line of the trap; the messages of that check and of `verify-asset` say that
  GitHub not answering fails the same way, and to start again before deleting anything;
  "exists already: the release is not made again" replaces "already published"; the
  help names both and its broken wrap is fixed. Proof with the stub, before and after:
  the tag with no release went from exit 70 to exit 65, "gh release view finds no
  release for the tag …"; the four other scenarios kept their result.
- `tools/maps/templates/workflows.tmpl`: a secret is `secrets` followed by `.`, `[`, `)`
  or `}`, in the job or in the `env` of its workflow; the alert and the two steps of the
  ISO count only with no `if`; the attested path ends in `.iso` and holds no `..`; a
  trailing `/` of the upload is dropped. Each breach without and with: `secrets['X']`,
  `toJSON(secrets)`, a secret in the `env` of `ci.yml`, an attestation of `SHA256SUMS`,
  the attest step or the upload under `if: false`, a path out by `..`, the alert step of
  `renovate.yml` under `if: false`: exit 0 without, exit 65 with; an upload path ending
  in `/`, valid: exit 65 without, exit 0 with; the tree: 0 and 0; the six earlier
  breaches still fail. A step whose name says "secrets." still counts as holding a key:
  a false positive that asks only for `cache-mode: none`.
- ADR 0104 (drivers, options, risks, consequences, sources), ADR 0101, ADR 0094,
  `claude_docs/topics/release.md`, `claude_docs/topics/ci.md`, the row Publish of
  `CONTRIBUTING.md`, the `description` of the setup action and the help of
  `tools/maps/scripts/docs` say so.

## To decide

- Finding 1b of the critic: whether `release:publish` also compares the author of a
  release made before with `monad-release[bot]`, and the commit of its tag with the
  commit it publishes. Both are readable (`gh api repos/andreaaazo/monad/releases/tags/…`
  gave `author` `monad-release[bot]`, the tag a `commit` object at that sha). It is more
  than the agreed fix. Recommendation: make the ruleset first, which stops such a
  release; add the check through `/implementa` if the ruleset is ever turned off for
  long, since it is cheap and holds when the ruleset does not.

## The surface on each host

None changes: no file of `modules/`, `core/`, `roles/`, `hosts/` or `installer/` changed, so
no derivation of a host or of the ISO changes by this run. The blast radius is the
pipeline: the alerts, the setup action that every job uses, and the release, which moves
`stable`.

## Rollout

No machine updates for this run. On GitHub, after the merge:

- the first red of a workflow on `main` or on a schedule: its `alert` log shows the step
  "Install the pinned tools of every module" skipped, then the issue;
- the next run of monadOS Release: on a new tag, no `verify-asset` in its log; on a tag
  that exists, `verify-asset` passes, or exit 65 and its message;
- the first run of monadOS where a benchmark adds no entry: `monadOS Gate` green, or the
  open point of finding 9 applies.

The signal to go back: an `alert` red at its setup (revert the action and the five
workflows), or a release stopped by `verify-asset` on a release that `monad-release`
made itself (revert `publish`).

## For the owner, on GitHub

Three actions, none done by this run.

### 1. Attestations read for `monad-release` (finding 4), before the merge

Without it, `create-github-app-token` cannot create the token that asks
`permission-attestations: read`, and every run of monadOS Release fails.

1. Your avatar, Settings, Developer settings, GitHub Apps, `monad-release`, Edit.
2. Permissions & events, Repository permissions, Attestations: Read-only. Nothing else
   changes. Save changes (`github/docs`,
   `content/apps/maintaining-github-apps/modifying-a-github-app-registration.md`,
   "Changing the permissions of a GitHub App").
3. Accept the new permission on the installation: a new repository permission takes effect
   only once the account where the App is installed approves it, and GitHub sends the
   request by email (same page).
4. No GET shows the permissions of a private App (`gh api apps/monad-release` answers
   404): read it on the page of the App. The first green run of monadOS Release after the
   merge proves it.

### 2. The ruleset on the tags `monados-*` (finding 5, decided by the user)

Run from the main checkout, with your login. The body takes its bypass list from
`stable-branch-release`, whose only actor is `monad-release`, so no number is copied by
hand.

1. Check the source of the bypass list. It only reads:

   ```bash
   gh api repos/andreaaazo/monad/rulesets/29452301 --jq '.name, .bypass_actors'
   ```

   It must give `stable-branch-release` and one actor, `"actor_type":"Integration"`,
   `"bypass_mode":"exempt"`.
2. Look at the ruleset to make. It only reads:

   ```bash
   gh api repos/andreaaazo/monad/rulesets/29452301 --jq '{name: "monados-tags-release", target: "tag", enforcement: "active", bypass_actors: .bypass_actors, conditions: {ref_name: {include: ["refs/tags/monados-*"], exclude: []}}, rules: [{type: "creation"}, {type: "update"}, {type: "deletion"}]}'
   ```

3. Make it:

   ```bash
   gh api repos/andreaaazo/monad/rulesets/29452301 --jq '{name: "monados-tags-release", target: "tag", enforcement: "active", bypass_actors: .bypass_actors, conditions: {ref_name: {include: ["refs/tags/monados-*"], exclude: []}}, rules: [{type: "creation"}, {type: "update"}, {type: "deletion"}]}' | gh api --method POST repos/andreaaazo/monad/rulesets --input -
   ```

   The same on the page: Settings, Rules, Rulesets, New ruleset, New tag ruleset; name
   `monados-tags-release`; enforcement Active; bypass list `monad-release`, set to Exempt
   as in `stable-branch-release`; target tags, include by pattern `monados-*`; Restrict
   creations, Restrict updates, Restrict deletions; Create.
4. Probe that it refuses you, by SSH. No workflow runs: every trigger on `push` names the
   branch `main`.

   ```bash
   git push origin 7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f:refs/tags/monados-probe
   ```

   It must be rejected, naming the rules of the repository. If it is accepted, the
   ruleset is wrong: delete the tag (`git push origin --delete refs/tags/monados-probe`),
   and look at step 3 again.
5. Record it, from the root of the lane: `task settings`, then `git diff --
   .github/settings.json` shows the new ruleset, with `"target": "tag"`, the include, the
   three rules and `"bypass_mode": "exempt"`; `task settings:check` exits 0. Then the open
   point "Not yet made" of `claude_docs/topics/release.md` goes, and the section on the
   rulesets of `stable` names the third one: give it to the lane `ci`.

To delete a tag `monados-*` later, set the ruleset to Disabled first (ADR 0104).

### 3. The probe of proposal 2

Before Sunday 2026-12-20 at 20:17, Europe/Zurich: the steps are in
`claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`, "The probe,
step by step, for the owner". Make the ruleset of step 2 before or after it: the probe
moves a branch, never a tag.

## What `task check` and `task test:unit` said

- Root `task check` (with `tools/maps`, actionlint, zizmor, ShellCheck, monad-yamlfmt):
  "all checks passed!", exit 0, 33 s, after monad-yamlfmt reflowed the `description` of
  the setup action.
- `task check` in `monados/`: "all checks passed!", exit 0, 22 s.
- `task test:unit` in `monados/`: "95/95 successful", exit 0, 24 s.

## Verified, and not verified

- Verified on the PC: every proof above; the sources in "Sources read again".
- Not verified: the setup action on a runner (only its log shows the step skipped);
  `verify-asset` with the token of `monad-release`, which asks `attestations: read`; that
  the bypass "Exempt" made through the API matches the one of `stable-branch-release` (it
  copies it); what `monadOS Gate` sees of a skipped Propose; the label of the button that
  approves the new permission of an App.
- `claude_docs/topics/ci.md` is at 300 lines, the limit, after this run compressed it: its next growth splits it, by
  "Limits" of `claude_docs/README.md`.

## How to undo it

- Before the merge: `git checkout -- <file>` for each file of this run, and delete ADR 0104
  and its line in the register; the earlier work of the lane stays.
- After the merge: revert the pull request. The ruleset, once made, is deleted or set to
  Disabled by the owner; the permission of the App is set back to No access.

## Independent critique

- Level: full, because the run changes the release, `release:publish` moves `stable`, and
  jobs of CI that write, each `alert` with `issues: write`.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 1 to decide (finding 1 split: 1a accepted,
  1b to decide; finding 2 split: 2a and 2b accepted); 0 withdrawn after the rebuttal; 0
  settled later by the user for the critic. Cost: 106,866 tokens, 7 minutes, as the
  completion of the subagent reports them.
- Trials, when they ran: the mutation trial, 6 mutants, 3 caught, 3 survived: M4 became
  a rule of `tools/maps`; M5 and M6 have no unit test (above). Cost: 56,456 tokens, 1
  minute.

### Brief

```markdown
Find what is wrong. Each finding with evidence anyone can rerun.

## The work

An implementation, in the monad monorepo (monados is its NixOS flake in `monados/`), of findings of a review. The repo is the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci`, branch `lane/ci`, at `HEAD` `e81ae00`, local and not pushed. The worktree holds uncommitted changes of two runs: an earlier one (proposals 1 to 4 of `monados/claude_docs/reports/devops/2026-12-16-workflow-alignment.md`, already critiqued) and this one. The work you judge is only this run. It is isolated in a scratch repository with two commits, `lane before this run` and `this run`:

- `git -C /home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo diff HEAD~1 HEAD` (21 files, also saved as `/home/andreaaazo/.claude/jobs/a6645981/tmp/run.diff`);
- `git -C /home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo show HEAD:PATH` for a whole file as this run leaves it; the same files are in the worktree.
- The new file `monados/claude_docs/decisions/0104-release-tags-only-by-monad-release.md`, an ADR, is part of the work; read it whole.

What was agreed: the review `monados/claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md` (in the worktree), its section "Findings". This run was to implement findings 3, 5 (only its part in `release:publish`: the exact tag, and `gh release verify-asset` on the published path before `stable` moves), 6, 7, 8, 9 and 10 to 14, each as the review's "Fix" says, checked against what the earlier run already changed. Settled by the user on 2026-12-16, and so constraints, not defects: (a) the commit `e81ae00` and the lane ship as one single pull request (finding 2 is settled: nothing is written about a cut); (b) the ruleset on the tags `monados-*` is made now by the owner on GitHub, and `task settings` records it once it exists, so `.github/settings.json` is not written by hand; findings 4 and the ruleset of 5 are actions of the owner on GitHub, out of this diff; whether `monad-settings` keeps writing contents goes to `/security-analizza` later. ADR 0091 is superseded by ADR 0101 in the earlier run, so finding 10 names only the ADRs of 0091 to 0097 still in force. Does the change do what was agreed, no less and no more?

## The bar

Judge by, one by one:
- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/principles.md`, whole.
- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/.claude/skills/revisiona/checklist.md`, whole, with its "Scale of gravity".
- The ADRs in force of the areas `ci` and `release`: `cd /home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados && claude_docs/checks --decisions ci release monados` lists them. A choice marked "Decided by: user" or "(the user decided)" is a constraint, not a defect.
- `monados/claude_docs/README.md`, the sections "An argued choice", "Writing" and "Limits", for the shape of an ADR and of a doc; `monados/claude_docs/code/scripts.md` for the template every script follows.
- How sources are read: `monados/claude_docs/sources.md` (GitHub through `gh api` GET only; the pinned nixpkgs path from `nix --extra-experimental-features 'nix-command flakes' eval --raw --inputs-from path:. nixpkgs#path` run in `monados/`; the pinned `gh` is the one of that nixpkgs).

For the fidelity of the docs: for each path the change touches, read its doc first (`monados/claude_docs/topics/ci.md` for the workflows, the setup action, `tools/maps` and the root `scripts/`; `monados/claude_docs/topics/release.md` for `monados/scripts/release/publish`; `CONTRIBUTING.md`, "When a Check Fails"), write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

In particular: does the new check in `release:publish` behave on a runner as the help and the docs say (which `gh`, its arguments, the order against the check of immutability, exit codes, a tag made by another key with no release); does the new input of `.github/actions/setup/action.yml` change what any other job installs or caches; does each new rule of `tools/maps/templates/workflows.tmpl` miss a breach it claims to catch, or fail on a valid tree; does any ADR break the shape of "An argued choice", contradict an ADR in force, or claim a check or a proof that does not exist; is a fact of GitHub stated without a source anyone can read.

## Rules you keep by your words

- No WebFetch. Read GitHub with `gh api` GET calls only, never `--method` other than GET; never `gh pr`, `gh run rerun`, `git push`, nothing that writes on GitHub.
- No long test: no `task test` but `task test:unit`, no `test:slice`, `test:host`, `test:iso`, `iso:build`, `bench`, nothing that builds an image or starts a VM. `task check` and `task test:unit` are allowed.
- Write nothing in `/home/andreaaazo/Dev/monad` or its worktrees, nor in `/home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo`: no file, no git command that writes. Trials go in your own `mktemp -d` scratch copy (for example `git clone --quiet /home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo DIR`), with `MISE_TRUSTED_CONFIG_PATHS` set to that copy for its mise configs, and every new file added to git there.
- Do not delete Docker volumes or touch the git stash.

Reply with: the tools you have; a table of findings (#, gravity blocking/important/minor, finding, evidence, how sure: verified/reproduced/inferred, what would refute it); the strongest option the change missed for its weakest part; and what you found right, one line each.
```

### Reply

- What I was given: the diff of this run only (`git -C /home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo diff HEAD~1 HEAD`, 21 files), the review's "Findings" as the agreement, the user's settlements (a) and (b) as constraints, and the bar files. What I was not given: the author's verdict. The implementation report that ADRs 0094 and 0101 cite does not exist yet.
- Tools: Read, Bash, WebSearch, SubagentHandback. I wrote nothing in the repo, the worktree or runrepo. All trials ran in my scratch clone `/tmp/tmp.ALUUZDF3rw/repo`. GitHub was read with GET only.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | `gh release verify-asset` only proves that the ISO is in the release. It does not prove who made the release, or which commit its tag points at. Another key that writes contents can make the release first with the real ISO: the workflow artifact of a public repo can be downloaded. Its title, its extra assets and its tag commit are then chosen by that key. `release:publish` passes and `stable` moves. Driver 2 of ADR 0104 says "a release made by another key stops `stable` ... never passes in silence", which the code does not do. The Options table also leaves out the cheapest check that would make it true: the author of the release. | important | Reproduced: scenario B, a stub `gh` (its `release view` answers `true`, its `verify-asset` exits 0) with the real script from the scratch clone. It printed "already published", then "stable is on 49de75d…", and exited 0. Verified: gh `v2.106.1` `pkg/cmd/release/verify-asset/verify_asset.go:145-190` filters only by the tag and the file digest. `pkg/cmd/release/shared/fetch.go:25,56,65-68` exposes `author` and `targetCommitish`. The real release attestation (`gh api repos/andreaaazo/monad/attestations/sha256:7005ab4e…?predicate_type=release`) has subjects and tag but no author. The real release has `author: monad-release[bot]`, so a check on the author is possible. | reproduced (code path); inferred (attack) | A rule that stops other keys from making a release with the real ISO. Or the ADR rewording Driver 2 to "another ISO" and saying the same-ISO case is accepted. |
| 2 | Exit codes and messages differ from what the help, `topics/release.md`, CONTRIBUTING and ADR 0104 say. (a) If a tag `monados-…` exists with no release (contents write can create a bare tag), the script prints "already published" and then dies at `gh release view`. That is exit 70 with a generic ERR-trap line, not 65 with a message naming the cause. (b) `verify-asset` turns any error of the attestation API into "no attestations found" (5xx, rate limit). The script then says "published before with another ISO", exit 65. ADR 0104 "Consequences" tells the owner they can delete that release, but the tag name of a deleted immutable release can never be reused. So a transient error can lead the owner to burn the release of a good commit. | important | Reproduced: scenario A printed `publish: error: line 255: command exited with status 1: "${gh}/bin/gh" release view …` and exited 70. Help: `monados/scripts/release/publish:81-84` (65 only for "holds another ISO"). Verified: `verify_asset.go:165-166` drops `err`: `return fmt.Errorf("no attestations found for tag %s …")`. Tag reuse: `immutable-releases.md:22` of `github/docs` at `81e32d6ea3c9`. | reproduced (a); verified (b, at the source) | The gh source returning a different error for API failures. Or the help and docs saying "65 when verify-asset fails, for any reason; 70 when a tag has no release". |
| 3 | The new `secrets.` rule in `workflows.tmpl` misses three ways a job can hold a key: `${{ secrets['X'] }}`, `${{ toJSON(secrets) }}`, and a workflow-level `env:` that names a secret. It also fails on a valid read-only job whose step name contains the text "secrets.". The help of `tools/maps/scripts/docs` claims "an environment, a permission write or a secret". ADR 0094 is accurate ("`secrets.` in its text"). | minor | Reproduced in scratch with `bash tools/maps/scripts/docs --check`. The three misses exited 0. The control (`secrets.FOO` in the env of job check) and the step named "…which holds no secrets." both exited 65 with "the job check of ci.yml writes or holds a key". | reproduced | — |
| 4 | The attestation rule and the alert rule check the wrong things in some cases. The attestation rule passes when the job ISO attests `…/iso/SHA256SUMS` instead of the ISO, when the attest step has `if: false`, and with `…/iso/../other.iso`. Yet ADR 0101 I7 says "`tools/maps`: the job ISO attests the ISO it keeps". The alert rule passes when the `scripts/ci/alert` step has `if: false`. The attestation rule also fails a valid upload `path:` that ends in `/`. `release:publish` would still fail loudly at the release, so nothing passes silently to `stable`. | minor | Reproduced in scratch (each edit confirmed with `git diff`): exit 0 for SHA256SUMS, `if: false` on the attest step, the traversal path and `if: false` on the alert step. Exit 65 for `path: ${{ runner.temp }}/iso/`. | reproduced | — |
| 5 | ADR 0104's risk "verify-asset refuses a good release" cites as proof that it refused a file that was not the ISO. That proves the opposite case, not that a good ISO passes. The fact holds: the real release attestation lists the ISO digest. The proof cell should cite that. | minor | `0104…md`, Risks row 2. The `gh api …/attestations/sha256:7005ab4e…` payload has the subject `monados-20261214.7e15659d58b2.iso` with that sha256. | verified | A trial where the pinned gh accepts the real ISO. |
| 6 | ADRs 0094 (Critique: "It ended accepted") and 0101 (Risks proof) cite `claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`, which does not exist. The six breaches it is meant to record do hold: I reran all six and each failed with its message. | minor | `ls monados/claude_docs/reports/reviews/` shows two files. `grep -rn implementation-chore` finds `0094…:86` and `0101…:94`. | verified | The report written before hand-off. |
| 7 | A GitHub fact in ADR 0104 has no pinned source. `available-rules-for-rulesets.md` is named without a commit (`sources.md:28` asks for one). "The owner can turn a ruleset off" and "GitHub let a personal repository lock its own rulesets" have no source at all. The ruleset claim itself is right: lines 25-35 of that page at HEAD say only bypass actors may create, update or delete matching tags. | minor | `0104…md`, Options and Rejected tables. `gh api repos/github/docs/contents/content/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets.md` | verified | — |
| 8 | Docs of the setup action fall behind the new input. The `description:` of `.github/actions/setup/action.yml` still says "Install mise and every pinned tool". The section "The jobs" of `topics/ci.md` (lines 71-77, 91-98) does not name `modules`, nor why the cache is saved only when `modules` is true. Without that gate, a cache holding only the root tools would be saved under the full key. Every later job on `main` would then hit it and reinstall the module tools cold until the locks change. The next session has to work this out again from the code. | minor | `git show HEAD:.github/actions/setup/action.yml` (lines 5-6 and the `if:` of the save step). `topics/ci.md:68-98`. | verified | — |
| 9 | The new sentence in `topics/ci.md` "Alerts" ends with "…: nobody of a run that a bot started, while an issue stays open". It is garbled, and it drops the review's reason that a notification depends on one person's settings. The source it cites is right. | minor | `topics/ci.md:425-431` of the diff. `notifications-for-workflow-runs.md:18-20` at `25d85ce313f1`. | verified | — |

- Runner-up: the weakest part is what `release:publish` checks on a release that already exists (findings 1 and 2). The strongest option missed: before `stable` moves, also check `gh release view --json author,targetCommitish` against `monad-release[bot]` and the tag commit against `${commit}`. Treat "a tag with no release" as its own exit 65 with its own message. The steelman for the digest option ADR 0104 rejected: both it and `verify-asset` trust the same GitHub API the script already trusts for `isImmutable` and `matching-refs`. Against the threat in scope, another key of the repo, the Sigstore signature adds nothing. The digest comparison also keeps "API error" apart from "different asset" (`verify_asset.go:165` merges them), and needs no Sigstore trust root over the network. Together with the author check it covers what `verify-asset` misses.
- Right as it is:
  - Exact tag: a longer tag with the same prefix no longer counts as published. Scenario D created the release.
  - Argument order and `--` of `gh release verify-asset` match the pinned gh 2.106.1 (`verify_asset.go:42-72`; nixpkgs `pkgs/by-name/gh/gh/package.nix:17`).
  - `verify-asset` runs only when the release existed before, after the check of immutability. The path that creates never calls it (scenario D log).
  - A release with another ISO exits 65 with its message before `stable` moves (scenario C).
  - `modules` defaults to `"true"`, so every other job installs as before. Only the alerts pass `modules: false`. The root `scripts/bootstrap` installs only gh, jq and task (`mise ls --current` in scratch). `scripts/ci/alert` needs only the root `gh` through mise.
  - The save step is gated on `modules == 'true'`, so a cache holding only the root tools is never saved under the full key.
  - The six breaches ADR 0101 claims each fail with their message. A quoted `modules: "false"` passes.
  - `task check` passes on the tree of this run (scratch, exit 0).
  - Findings 3, 6, 9, 11, 12 and 13 are done as the review's Fix says. The sources of 11 and 12 read true at their pinned commits (`25d85ce313f1`, attest `1e69f48`).
  - Finding 10 covers 0092, 0094, 0096 and 0097. 0091, 0093 and 0095 are superseded. The open point in `topics/ci.md` is gone.
  - The diff stays within scope: `.github/settings.json` is not edited by hand, and finding 2 gets no text, as the user decided.
  - ADR 0104 follows the shape of "An argued choice". "Cannot reuse the tag name" is sourced at `immutable-releases.md:22`.
  - No tag ruleset exists on GitHub yet (`gh api repos/andreaaazo/monad/rulesets`). The docs call it "not yet made", which is honest.

Files: `/home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo/monados/scripts/release/publish`, `/home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo/monados/claude_docs/decisions/0103-release-tags-only-by-monad-release.md`, `/home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo/tools/maps/templates/workflows.tmpl`, `/home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo/.github/actions/setup/action.yml`, `/home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo/monados/claude_docs/topics/ci.md`. Scratch with the stub `gh` (scenarios A-D, logs `log.A`…`log.D`): `/tmp/tmp.ALUUZDF3rw`.

Sources: [REST API endpoints for rules](https://docs.github.com/en/rest/repos/rules). The search only located the page. It played no part in any finding.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1a | Accepted | ADR 0104 claimed that a release made by another key stops `stable`; `verify_asset.go` at `v2.106.1` filters only by tag and file digest, and the release attestation payload names no author. Driver 2, the reason it wins, the Both row and a new risk now say that only the ruleset stops a release made first with the attested ISO; an open point of `claude_docs/topics/release.md` says so |
| 1b | To decide | the check of the author and of the tag commit is more than the agreed fix; see "To decide" |
| 2a | Accepted | reproduced: the stub scenario "the exact tag, with no release" exited 70 with the line of the trap; now 65 with its message |
| 2b | Accepted | `verify_asset.go` at `v2.106.1` returns "no attestations found" on any error of the API; the message, the help, the row Publish and ADR 0104 now say to start again before deleting a release whose tag cannot be used again |
| 3 | Accepted | reproduced the three misses; the rule now sees them, each exit 65 with and 0 without; the false positive on a step name is kept, fail-safe |
| 4 | Accepted | reproduced; the rules now fail on `SHA256SUMS`, `..`, and an `if` on either step of the ISO or on the alert, and pass an upload path ending in `/` |
| 5 | Accepted | the release attestation of 14 December (`gh api …/attestations/sha1:7e15659d…?predicate_type=release`) names the ISO with `sha256:7005ab4e…`; the proof cell of ADR 0104 cites it |
| 6 | Accepted | this report now exists and records the breaches |
| 7 | Accepted | ADR 0104 cites `available-rules-for-rulesets.md` at `1e6ab0ef577d`, `about-rulesets.md` at `82fb420ff85c` and the `enforcement` enum of `repos.json` for turning a ruleset off; the "would win" and "revisit" lines are conditions now |
| 8 | Accepted | the `description` of the setup action and "The jobs" of `claude_docs/topics/ci.md` name `modules`, the skipped `task bootstrap` and the skipped save of the cache |
| 9 | Accepted | the sentence of "Alerts" rewritten: GitHub notifies only who started a run or owns its schedule, as that user's settings ask; nobody for a run a bot started |

### Rebuttal

None: no finding was rejected, so none went back to the critic.

## Sources

- The review: `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`,
  "Findings".
- The record of the lane before this run:
  `claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`.
- The sources in "Sources read again", all read on 2026-12-16.
