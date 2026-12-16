<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of chore/claude-docs-and-skills, 2026-12-16

The commit of `HEAD` read: `e81ae006236b85866d7be0521a4bfe57c9af0b15`, the branch
`chore/claude-docs-and-skills` of the main checkout, against its parent `1991644`: 201
files, header `chore(repo): add the claude docs, the skills and the github settings`.
GitHub `main` is at `f417d66`, six commits past `1991644` (lock maintenance and the
pages of the benchmarks), with no file in common with this commit (`gh api
repos/andreaaazo/monad/compare/1991644...f417d66`). This is the review that `/consegna`
needs before the commit ships. It was started by `/lead-coordina`, and the user allowed
it in the main checkout on the condition that it writes this report only.

## Verdict

- **Not ready.** One blocking finding stands: `.github/settings.json` contradicts GitHub
  and ADR 0097, so the Settings workflow turns red on the merge (1). Seven important
  findings are neither fixed nor written as open points, and the cut into pull requests
  is left to decide (2).
- Level: full, because the commit holds jobs of CI that write or hold a key (`alert`,
  Settings with `monad-settings`, the job ISO with `id-token: write`) and changes the
  release (`critique.md`, "The level of a run"). Two critics ran, one per half of the
  checklist.

Terms used below: a *GitHub App* is an identity of its own with a private key, whose
token a workflow creates; an *environment* is a set of secrets that only the branches it
names may read; an *attestation* is a statement signed through Sigstore that a named
workflow built a file from a commit; a *ruleset* is a set of rules GitHub enforces on
branches or tags, with a *bypass list* of who may skip them.

What the commit does not touch: no NixOS module, `core/`, role, host, boot, disk or
persistence code. The derivation of the host `vader` differs between `1991644` and
`e81ae00` only through `system.configurationRevision`, the commit itself: of its input
derivations only `etc`, `system-path`, `boot.json` and `activate` change, and inside
`system-path` only `nixos-version` (reproduced: `nix derivation show` on both, in a
scratch clone). So no machine changes behaviour, and the attack surface of the hosts is
the same before and after; `surface.nix` was not run for that reason. The derivation of
the ISO differs too, and was not decomposed. The blast radius is the pipeline: CI, the
GitHub settings, Renovate, and the release, which moves `stable`, from which every
machine updates.

## Findings

### 1. `.github/settings.json` records the admin bypass of `monad-release` that GitHub no longer has

- Where: `.github/settings.json:85`, `"can_admins_bypass": true` on `monad-release`.
- What breaks: GitHub has `false` (`gh api repos/andreaaazo/monad/environments`), as
  ADR 0097 decides (`claude_docs/decisions/0097-github-settings-five-events.md:48`) and
  `claude_docs/topics/ci.md` says was applied. The workflow Settings runs on a push to
  `main` that changes `.github/settings.json` (`.github/workflows/settings.yml:73-74`),
  so the merge of this commit runs `task settings:check`, which fails; its `alert` opens
  an issue `red`, and so does every daily run after. The file is also the record of the
  protection in force, and it records a weaker one.
- Fix: run `task settings` with the owner's login, so the generated file says `false`,
  and commit it in the same pull request; `scripts/settings --check` then exits 0. Not by
  hand on line 85: the file is generated, and its owner is the script (principle 9). It
  is proposal 1 of the lane `ci`, not yet committed there.
- Gravity: blocking (a check fails; it breaks ADR 0097).
- How sure: reproduced. `scripts/settings --check` run from the main checkout, GET
  requests only, printed one hunk, `-      "can_admins_bypass": true,` and
  `+      "can_admins_bypass": false,`, and exited 1. It is the only difference: the rest of
  the file matches GitHub.
- Found by: the reviewer, critic A (1) and critic B (1).

### 2. One commit holds about nine increments that could ship and be reverted apart

- Where: the whole commit, 201 files under one header.
- What breaks: "One change, one increment" of the checklist: the docs of Claude and the
  skills (no effect on CI or machines), the settings as code, the alerts, `cache-mode`,
  the attestation of the ISO, Renovate (hourly, `prHourlyLimit`, the image of Docker Hub,
  the root relock, the rules of `go`), the benchmarks (a proposal only for a new entry,
  the checks of their lists), the release (the size line, the notes, the Monday run) and
  `SECURITY.md` ship as one. A squash merge makes them one commit on `main`: reverting the
  Renovate image, or the check of the attestation after a red Sunday release, would take
  back the alerts and the docs too, against principle 17 ("undone by ... reverting its
  commit, with nothing lost"). The two pull requests that the first `/consegna` planned
  still leave several increments in one.
- Fix: cut by blast radius, each pull request green alone (`task verify`) and leaving
  `claude_docs/checks` silent, each carrying the lines of `claude_docs/` and the ADRs of
  what it changes (`monados/CLAUDE.md`: the doc of a path changes with its code). The
  recommended cut, to decide:
  1. the docs of Claude, `monados/CLAUDE.md` and `monados/.claude/`, with `topics/ci.md`
     and `topics/release.md` as they stand on `main` after it;
  2. the settings as code: `.github/settings.json` regenerated (finding 1),
     `settings.yml`, the root `scripts/settings`, its two tasks, `gh` and `jq` in the root
     `mise.toml`, the line of `REUSE.toml`, and `SECURITY.md`, which sends reports to the
     private reporting this file records;
  3. the guards of CI: the root `scripts/ci/alert` and every `alert`, `cache-mode: none`
     and its ignore of actionlint, the cache of mise saved from `main` only, and
     `tools/maps/templates/workflows.tmpl`, which demands the first two, so it lands with
     them or after them;
  4. the release, alone, after finding 4 is done: the attestation in the job ISO, its
     check in `release:publish`, the permission of the token, the size line, the notes of
     `.github/release.yml`, the Monday run;
  5. Renovate: the hourly run, `prHourlyLimit`, the image of Docker Hub, the root relock,
     the rules of `go` and the `go.mod` of `tools/monad-yamlfmt`, and the root
     `scripts/outdated`;
  6. the benchmarks: the proposal only for a new entry, `benchmarks/tests.nix` and its
     wiring, `tools/maps/templates/benchmarks.tmpl`.
  The release goes alone because it has the widest blast radius and the one change that
  can stop `stable` (findings 3, 4, 9): it must revert alone. Critic A proposed nine pull
  requests; six keep the same reverts where they matter, with fewer runs of CI and fewer
  orders to keep.
- Gravity: important. Left "To decide": the number of pull requests is a trade-off of
  reverts against runs of CI and the work of the cut.
- How sure: verified (`git diff --stat=200 1991644 e81ae00`, and the dependencies read
  in the workflows and `workflows.tmpl`).
- Found by: the reviewer and critic A (4).

### 3. A commit tested before the attestation is released without its check, while the docs say it cannot be

- Where: `.github/workflows/monados-release.yml:72` and `:93`: the job `publish` checks
  out the chosen commit and runs that commit's own `task release:publish`; the check
  `gh attestation verify` is new in this commit (`monados/scripts/release/publish:226`).
  The docs: `claude_docs/topics/release.md:158-161` ("A commit tested before the
  attestation cannot be released") and ADR 0073, "Consequences"
  (`claude_docs/decisions/0073-iso-tested-once-attested-then-published.md:59`).
- What breaks: until a commit after the merge is green in CI and monadOS, `choose` can
  pick an older green commit (`e3b73c9` on GitHub `main` is one), whose script releases
  the ISO with no check of its attestation. The next session trusts a gate that does not
  hold in that window.
- Fix: correct both texts: an older commit is released by its own `release:publish`,
  without the check, until a commit after the merge is green; ADR 0073 is a draft until
  its pull request merges, so its line can still change. Not a check in the YAML of the
  workflow on `main`, the runner-up of critic A: principle 14 keeps logic out of workflow
  YAML (I2 of ADR 0091), and the code on `main` governs the workflow and the script alike,
  so the YAML gains only the window of one release.
- Gravity: important (a doc and an ADR that say what the code does not do).
- How sure: verified (the two files at `e81ae00`, and
  `git diff 1991644 e81ae00 -- monados/scripts/release/publish`).
- Found by: critic A (2).

### 4. The release needs a permission of `monad-release` that nothing shows is granted

- Where: `.github/workflows/monados-release.yml:87`, `permission-attestations: read`.
- What breaks: if the installation of `monad-release` has not been granted Attestations
  read, `create-github-app-token` cannot create the token, and every run of monadOS
  Release fails, for any chosen commit, since the workflow of `main` asks the
  permission. ADR 0073 says the user sets it "before this reaches `main`"
  (`claude_docs/decisions/0073-iso-tested-once-attested-then-published.md:57`), and
  `.github/settings.json` cannot record the permissions of an App.
- Fix: before the pull request of the release merges, the owner grants Attestations,
  read only, to `monad-release` on GitHub, and accepts the new permission on its
  installation; `/consegna` lists it as the step before that merge, and the first green
  run of monadOS Release proves it. The input itself exists in the pinned
  `create-github-app-token` (its `action.yml:43` at `f418cff`).
- Gravity: important (fails at the next release).
- How sure: not verified. `gh api repos/andreaaazo/monad/installation` needs the JSON web
  token of the App and answered 401; critic A got 404 from `gh api apps/monad-release`.
- Found by: the reviewer and critic A (3).

### 5. Any token that writes contents can create the tag of a release first, and `release:publish` then trusts it

- Where: `monados/scripts/release/publish:238-249`; the five rulesets of
  `.github/settings.json`, all with `"target": "branch"`.
- What breaks: no ruleset covers tags, so any token with `contents: write` can create a
  tag or a release (`monad-deps`, `monad-bench`, and from this commit `monad-settings`,
  whose token gets every permission of its App, `.github/workflows/settings.yml:58`).
  When the tag `monados-<date>.<commit>` exists, `release:publish` prints "already
  published", checks only `isImmutable`, and moves `stable`, without comparing the asset
  of that release with the ISO it has just verified against the attestation. A release
  made first by another key would carry another ISO; `gh release verify-asset`, the
  first check of the notes, would pass on it, and only `gh attestation verify` would
  catch it. `matching-refs` also matches by prefix, so a longer tag with the same prefix
  counts as published. The machines update from the branch `stable`, not from the ISO,
  so what is exposed is a new install from that release. The path existed before; this
  commit adds a key that can take it, and makes the attestation the proof of who built
  the ISO.
- Fix: both, since one stops the creation and the other fails loudly if a tag appears
  anyway:
  - a ruleset on `refs/tags/monados-*` that forbids creating, updating and deleting the
    tags to all but `monad-release`, "Exempt" in its bypass list, as
    `stable-branch-release` does for the branch; the owner makes it on GitHub, and
    `task settings` records it;
  - in `release:publish`, the exact tag (`select(. == "refs/tags/${tag}")`, as
    `move_channel` does for the branch), and on the published path
    `gh release verify-asset "${tag}" "${release_dir}/${file}"` before `stable` moves.
    The pinned `gh` 2.106.1 returns the digest of each asset
    (`pkg/cmd/release/shared/fetch.go:76`), and the release of 14 December has one
    (`sha256:7005ab4e…`).
  The runner-up of critic B, a `monad-settings` that only reads, is the option ADR 0096
  rejected, a decision of the user; its context changed by the tags no ruleset protects,
  which ADR 0096 did not weigh, so it goes to `/security-analizza`, which owns the threat
  model.
- Gravity: important.
- How sure: verified for the rulesets and the code; inferred for the attack, which needs
  a key that writes contents.
- Found by: critic B (2).

### 6. The help of `scripts/settings` says that `monad-settings` can only read

- Where: `scripts/settings:130`, "the GitHub App monad-settings, which can only read".
- What breaks: the App writes contents (the user decided, ADR 0096;
  `claude_docs/topics/ci.md`, "The GitHub Apps"), and its token asks no `permission-*`, so
  it gets every permission of the App (`.github/workflows/settings.yml:58`). A reader of
  the help, where principle 7 puts the explanation, gets the blast radius of the key
  wrong, and a token that writes contents can create tags (finding 5).
- Fix: say that the App reads the settings and writes contents, since GitHub shows the
  merge settings only to such a token.
- Gravity: important (a doc that says what the code does not, about a key).
- How sure: verified (`scripts/settings:130` against `topics/ci.md` and `settings.yml:58`).
- Found by: the reviewer, critic A (6) and critic B (3).

### 7. Every `alert` installs every pinned tool of the repo, cold, to run one `gh`

- Where: each job `alert` uses `./.github/actions/setup` with `nix: false`, which runs
  `scripts/bootstrap` and `task bootstrap` without condition
  (`.github/actions/setup/action.yml:48-51`): the tools of the root and of every module,
  about 27 pins, 18 of them in `tools/checks`, cold under `cache-mode: none`. The root
  `scripts/ci/alert` needs only the root `gh`.
- What breaks: when a run is red because a tool cannot be installed (its forge, the
  registry of aqua, PyPI for the tools of `tools/checks`), the `alert` fails at the same
  step, and the red of a schedule (Renovate, Settings, monadOS Release), which no person
  watches, opens no issue: the alert shares the failure it reports. It also costs a minute
  of installs per alert.
- Fix: an input of the setup action that installs only the root tools (`task`, `gh`,
  `jq`, by `scripts/bootstrap`), which every `alert` asks for. An input and not a step in
  each workflow: the alert is in every workflow, so it stays in one place. Not the `gh`
  of the runner image: it is not pinned (principle 6).
- Gravity: important (fails silently in the case it exists for).
- How sure: verified for what the setup runs; inferred for the outage.
- Found by: the reviewer.

### 8. No check fails when the attestation, its check or the alert logic is taken out

- Where: the step `actions/attest` of the job ISO (`.github/workflows/monados.yml:114`),
  the check in `monados/scripts/release/publish:226`, the root `scripts/ci/alert`.
- What breaks: removing any of them breaks no unit test and no rule of `tools/maps`
  ("Tests" of the checklist). Only a run on GitHub would show it, and none has run yet
  (`topics/release.md` and `topics/ci.md`, "Open points"). The live run is written there;
  the revert is not.
- Fix: two rules in `tools/maps/templates/workflows.tmpl`, the check that keeps ADR 0091:
  the job ISO of `monados.yml` has a step that uses `actions/attest` on the ISO it
  uploads, and every `alert` runs `scripts/ci/alert`. For the check in `release:publish`,
  an open point of `topics/release.md` that no test fails when it is removed, until the
  first release shows it: a test of a Bash script with a stub `gh` would be a new level
  of test, a decision with its ADR (principle 13; the levels are in
  `claude_docs/code/tests.md`).
- Gravity: important (a test missing at the level that would catch it).
- How sure: verified (no file under `monados/tests/`, no template of `tools/maps` names
  them).
- Found by: critic B (4).

### 9. Whether `monadOS Gate` sees a skipped proposal of a benchmark as skipped is not known

- Where: the job `propose` of `.github/workflows/monados-benchmarks.yml:59` is skipped
  when the history gets no new entry; `monadOS Gate` fails on a need `skipped`
  (`.github/workflows/monados.yml:66`).
- What breaks: if the caller job `benchmark` of the reusable workflow reports `skipped`
  when one of its jobs is skipped, the gate is red on most runs, and `stable` stops
  moving. GitHub documents the results of the jobs inside a reusable workflow
  (`contexts.md`, the `jobs` context) but not what the caller reports then; a web search
  found no source either. The gate would fail loudly, with an `alert`, but the risk is
  in no open point.
- Fix: an open point of `topics/release.md`, with its signal: the first run of monadOS
  after the merge where a benchmark adds no entry. If the gate is red there, move the
  test of the entry from the job `propose` to its steps, the step that creates the token
  included, so no key is read when nothing is proposed.
- Gravity: important (can stop `stable`; not written).
- How sure: inferred.
- Found by: critic A (8).

### 10. ADRs 0091 to 0097 ship with "Critique: PENDING" on a change of the full level

- Where: the "Critique" of each of the seven ADRs, and the first open point of
  `claude_docs/topics/ci.md`.
- What breaks: nothing on GitHub; the gate of `claude_docs/README.md` allows `PENDING`.
  This review is the first critique of their code.
- Fix: once the verdicts of this report are settled, the "Critique" of each names this
  report and its strongest objection (finding 5 for ADR 0096, finding 1 for ADR 0097), and
  the open point of `topics/ci.md` goes. They are drafts until their pull request merges.
- Gravity: minor.
- How sure: verified (`grep` of "PENDING" in the seven files).
- Found by: the reviewer.

### 11. `topics/ci.md` says GitHub tells nobody of a red schedule

- Where: `claude_docs/topics/ci.md:100`, "GitHub tells nobody of a run that a bot
  started, or of a schedule".
- What breaks: GitHub notifies the user who created the scheduled workflow, or who last
  changed its cron (`github/docs`,
  `content/actions/concepts/workflows-and-actions/notifications-for-workflow-runs.md:18-20`).
  The reason of the alerts on a schedule is wrong; the alerts still hold, since an issue
  stays open and a notification depends on the settings of one person.
- Fix: say so.
- Gravity: minor (a fact of GitHub, not of the code).
- How sure: verified.
- Found by: critic A (5) and critic B (7).

### 12. `topics/release.md` gives a false reason for the identity in the job ISO

- Where: `claude_docs/topics/release.md:97-98`, "as GitHub mints that identity only for
  the job that builds".
- What breaks: another job could sign, by the input `subject-digest` of `actions/attest`
  (`action.yml:18` at `1e69f48`). The right reason: a separate job would attest the
  digest of the artifact that the job ISO uploads, so code in the job ISO decides what is
  attested either way; the isolation that changes this, Build Level 3, ADR 0073 rejected.
- Fix: write that reason.
- Gravity: minor.
- How sure: verified.
- Found by: critic A (7a) and critic B (6a).

### 13. `topics/release.md` says `monad-release` writes contents "and nothing else"

- Where: `claude_docs/topics/release.md:120`.
- What breaks: its token now also reads attestations
  (`.github/workflows/monados-release.yml:87`); the last bullet of the same section says
  so, so the doc as a whole holds the fact.
- Fix: "that can write contents and read attestations, and nothing else".
- Gravity: minor.
- How sure: verified.
- Found by: critic B (8).

### 14. The rule "no cache in a job that holds a key" sees only environments and permissions

- Where: `tools/maps/templates/workflows.tmpl:15`, `$writes := has $job "environment"`.
- What breaks: a job that reads a secret outside an environment would pass without
  `cache-mode: none`, while I5 of ADR 0091 says "holds a key". No job does today: every
  key is an environment secret, and the repository has no secret of its own (`gh api
  repos/andreaaazo/monad/actions/secrets`). Outside this change: the caller job
  `benchmark` passes `secrets.BENCHMARK_APP_PRIVATE_KEY` (`monados.yml:41`), a secret of
  the environment `monad-bench`, which is empty in a job without that environment.
- Fix: count as holding a key a job whose text names `secrets.` (`data.ToJSON` of the job
  in the template).
- Gravity: minor (latent).
- How sure: verified for the template; the gap is latent.
- Found by: critic B (5).

### What is right

- `cache-mode` is a key of GitHub at the workflow and the job level, and `none` refuses
  restore and save (`github/docs`,
  `content/actions/reference/workflows-and-actions/dependency-caching.md`, "Controlling
  cache access with `cache-mode`"); a called workflow may ask less than its caller, as
  `propose` does.
- The pins: `actions/attest` `1e69f48…` is v4.2.2; the image `renovate/renovate:44.257.9`
  on Docker Hub has the pinned digest `sha256:d6b65ff3…aa75`.
- `gh` 2.106.1 of the pinned nixpkgs has `--signer-workflow`, `--source-ref`,
  `--source-digest` and `--deny-self-hosted-runners`, and `create-github-app-token`
  v3.4.0 has `permission-attestations`.
- Dropping the rules of `go` in `renovate.json` is right: Renovate leaves the `go` line
  alone by default (`lib/modules/manager/gomod/readme.md:1-6` at 44.257.9).
- The `alert` of CI checks out `main` without credentials, so no code of a pull request
  gets `issues: write`; the root `scripts/ci/alert` passes the ref and the workflow as
  arguments, never through a shell.
- The secrets, variables and label the new jobs need exist on GitHub: each environment
  holds its key, the five variables are there, and so is the label `red`.

## Doors

None of the commit's changes is a one-way door: each is undone by a revert, or on
GitHub by the setting it changed. The settings applied through the API on 2026-12-16
(ADR 0097) and the address of `SECURITY.md` can be set back. The next release is a
one-way door by principle 17 (an immutable release, and `stable` moves forward only),
and this commit changes how it is checked: findings 3, 4, 5 and 9 bear on it, so the
pull request of the release ships alone, after finding 4.

## Since the last review

No earlier review of this branch or of these paths: `claude_docs/reports/reviews/` did
not exist before this report. The audit `claude_docs/reports/devops/2026-12-16-all.md`
is in the commit itself. The lane `ci` holds an uncommitted report,
`claude_docs/reports/devops/2026-12-16-workflow-alignment.md` in its worktree, whose
proposal 1 is the fix of finding 1, and whose proposal 2 asks whether a token without
the permission Workflows can move `stable` past a change to a workflow: that question
belongs to it and is not weighed here (`git log 7e15659d58b2..1991644 --
.github/workflows` shows such a change, `f2617e8`, before this commit).

## Tasks

In a scratch clone at `e81ae00`, with `MISE_TRUSTED_CONFIG_PATHS` on the clone:

- `task check` from `monados/`: "all checks passed!", exit 0, 22.5 seconds.
- `task test:unit` from `monados/`: "95/95 successful", exit 0, 23.3 seconds; the four
  new tests `benchmarks.*` among them.
- `task check` from the root, which runs actionlint, zizmor and `tools/maps` on the
  workflows: exit 0, 33.1 seconds.
- `claude_docs/checks`: no output, exit 0, before and after this report.

Nothing longer ran: the tests in a virtual machine, the ISO and the benchmarks are left
to monadOS in CI.

## Independent critique

- Level: full, because the commit holds jobs of CI that write or hold a key and changes
  the release (`claude_docs/critique.md`, "The level of a run").
- Critic A, first half of the checklist: `.claude/agents/critic.md`.
- Count: 8 findings from critic A, 9 rows once finding 7 is split: 8 accepted, 1
  rejected, 0 to decide; 1 withdrawn after the rebuttal; 0 settled later by the user.
  Cost: 122,325 tokens and 8 minutes, then 124,480 tokens and 16 seconds for the
  rebuttal.
- Critic B, second half of the checklist: `.claude/agents/critic.md`.
- Count: 8 findings from critic B, 9 rows once finding 6 is split: 8 accepted, 1
  rejected, 0 to decide; 0 withdrawn after the rebuttal, since the rejected one is minor
  and did not go back; 0 settled later by the user. Cost: 121,519 tokens and 7 minutes.
- Both critics listed Read, Bash, WebSearch, Yield and SubagentHandback: `critic.md`
  names Grep and Glob too, which this build lacks, as `critique.md` records.
- The reply of critic B arrived before the reviewer had written its own findings into a
  draft. The reviewer then wrote, before reading that reply further, the findings it had
  already verified: 1, 2, 4, 6, 7 and 10 of this report. Findings 3, 5, 8, 9, 11, 12, 13
  and 14 come from the critics.

### Brief of critic A

```markdown
Find what is wrong. Each finding with evidence anyone can rerun.

## The work

The commit e81ae006236b85866d7be0521a4bfe57c9af0b15 of the monad monorepo, against its parent 1991644, on the branch `chore/claude-docs-and-skills` of the main checkout `/home/andreaaazo/Dev/monad` (monados is `/home/andreaaazo/Dev/monad/monados`). 201 files, header `chore(repo): add the claude docs, the skills and the github settings`. It holds: `monados/claude_docs/` (docs, ADRs 0001 to 0100, reports, evals, the script `claude_docs/checks`), `monados/CLAUDE.md`, the skills and agents of `monados/.claude/`, the CI and GitHub settings of `.github/` (workflows, `settings.json`, `renovate.json`, `release.yml`), root scripts `scripts/ci/alert`, `scripts/outdated`, `scripts/settings`, the root `Taskfile.yml`, `mise.toml`, `mise.lock`, `CONTRIBUTING.md`, `SECURITY.md`, `REUSE.toml`, `tools/maps/`, `tools/checks/config/github/actionlint.yaml`, `tools/monad-yamlfmt/go.mod`, and in monados `benchmarks/tests.nix`, `flake-modules/tests.nix`, `tests/default.nix`, `scripts/release/build`, `scripts/release/publish`. GitHub `main` is at f417d66, six commits past 1991644 (lock maintenance and benchmark pages), with no file in common with this commit. The commit is meant to ship as pull requests.

How to read it, from `/home/andreaaazo/Dev/monad`:
- `git diff --stat=200 1991644 e81ae00`
- `git diff 1991644 e81ae00 -- PATH` for one path; `git show e81ae00:PATH` for a whole new file.
- The code paths first (everything outside `monados/claude_docs/decisions/` and `monados/claude_docs/reports/`); the ADRs and reports only where a doc or the code points to them.

For the fidelity of its docs: before the code of each path, read the doc of that path (`monados/claude_docs/code/<path>.md`, the CI and the release in `monados/claude_docs/topics/ci.md` and `topics/release.md`, the skills in `monados/claude_docs/skills.md`, the agents in `monados/claude_docs/critique.md`), write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding, since that session trusts the doc and does not read the code again.

## The bar

Judge by, one by one:
- `/home/andreaaazo/Dev/monad/monados/claude_docs/principles.md`, whole.
- `/home/andreaaazo/Dev/monad/monados/.claude/skills/revisiona/checklist.md`: its sections "Reversibility and blast radius", "Module system", "State and impermanence", "Boot and disks", "Switch and update" (your half), and its "Scale of gravity". For the pipeline, the doors and blast radius of "Reversibility and blast radius" cover what reaches `stable`, the release, the branch protections and the repository settings, and "One change, one increment" covers how this commit should be cut into pull requests.
- The design characteristics of `/home/andreaaazo/Dev/monad/monados/README.md`.
- How sources are read: `/home/andreaaazo/Dev/monad/monados/claude_docs/sources.md` (GitHub through `gh api` GETs only; the pinned nixpkgs path from `nix --extra-experimental-features 'nix-command flakes' eval --raw --inputs-from path:. nixpkgs#path` run in `monados/`).

## Rules you keep by words

- No `WebFetch`. Read GitHub with `gh api` GET calls only, never `--method` other than GET.
- No long test: no `task test`, `test:slice`, `test:host`, `test:iso`, `iso:build`, `bench`, nothing that builds an image or starts a VM. `task check` and `task test:unit` in a scratch clone are allowed if you need them, nothing longer.
- Write nothing in `/home/andreaaazo/Dev/monad` or its worktrees: no file, no git command that writes (no checkout, stash, fetch, commit, worktree add). A scratch clone goes under `/home/andreaaazo/.claude/jobs/5ea6b4df/tmp/critic-a/` (`git clone --quiet /home/andreaaazo/Dev/monad DIR && git -C DIR checkout --quiet e81ae00`).
- Do not delete Docker volumes or touch the git stash.

Return each finding as a row of a table: number, `file:line`, what breaks and where, gravity by the "Scale of gravity" (blocking, important, minor), how sure (verified, reproduced, inferred), and the evidence as a command and its output or a source and its line. Then what you found right, in one line each.
```

### Brief of critic B

The same brief, word for word, but for two lines. Its second bullet of "The bar":

- `/home/andreaaazo/Dev/monad/monados/.claude/skills/revisiona/checklist.md`: its sections "Services", "Security", "Closure and cost", "Tests" (your half), and its "Scale of gravity". For the pipeline, "Security" covers the jobs that write or hold a key or a token (GitHub Apps, `secrets.*`, `permissions:`, `persist-credentials`, caches in jobs that write, pinning of actions by commit, untrusted input in `run:` scripts, `pull_request_target`, environments and branch protections in `.github/settings.json`), and "Tests" asks, for each script and workflow change, which check fails when it is reverted.

And its scratch clone: under `/home/andreaaazo/.claude/jobs/5ea6b4df/tmp/critic-b/`.

### Reply of critic A

- I was given commit e81ae00 against 1991644 (201 files), the bar files, and the rules for reading sources. I was not given the author's verdict or how sure the author is. I read the code paths and the docs of those paths (`topics/ci.md`, `topics/release.md`, `code/benchmarks.md`, `code/tests.md`, `code/scripts.md`, `critique.md`). I read ADRs only where a doc pointed to them (0070). I did not read the reports. I did not attack the skill texts line by line.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. `critic.md` declares Read, Grep, Glob, Bash and WebSearch; Grep and Glob were absent in this run, which `critique.md:74` already records.

**What I reran.** In a scratch clone at e81ae00 (`/home/andreaaazo/.claude/jobs/5ea6b4df/tmp/critic-a/repo`):
- `task check`: "all checks passed!", exit 0.
- `task test:unit`: "95/95 successful", exit 0.
- `claude_docs/checks`: no output, exit 0.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **`.github/settings.json` is already out of line with GitHub.** It records `can_admins_bypass: true` on `monad-release`, but GitHub has `false`. `ci.md:200` says the owner set it to false. The Settings workflow runs on any push to `main` that changes `.github/settings.json`, and this commit changes it. So the first merge turns Settings red, and its `alert` opens an issue. The fix is to run `task settings` and commit the result. | blocking (a check fails) | `.github/settings.json:85` has `"can_admins_bypass": true`. `gh api repos/andreaaazo/monad/environments/monad-release --jq .can_admins_bypass` gives `false`. In the scratch clone, `GH_REPO=andreaaazo/monad bash scripts/settings --check` prints `-      "can_admins_bypass": true,` / `+      "can_admins_bypass": false,` and "settings: the settings on GitHub are not those of .github/settings.json". | reproduced | `scripts/settings --check` showing no diff on the commit that ships |
| 2 | **The attestation check can be skipped by the commit being released, and the doc says the opposite.** The publish job checks out `needs.choose.outputs.commit` and runs that commit's own `task release:publish`. The publish script at 1991644 has no `gh attestation verify`. So a commit tested before the attestation is released without the check, and any later commit that drops the check releases unchecked too. Yet `release.md:161` says "A commit tested before the attestation cannot be released". The next session will trust a gate that the workflow on `main` does not enforce. | important | `.github/workflows/monados-release.yml`, publish job: `ref: ${{ needs.choose.outputs.commit }}`, then `task release:publish`. `git diff 1991644 e81ae00 -- monados/scripts/release/publish` shows that the verify call is new in this commit. The `main` commits e3b73c9a and f2617e84 are green in monadOS and older than the attestation. | verified | the workflow on `main` itself checking the attestation before it runs the script of the commit |
| 3 | **The release depends on an App permission that nothing checks.** The release workflow on `main` now asks for `permission-attestations: read`. That step runs for every chosen commit, old ones included. If the `monad-release` installation has not been granted Attestations read, `create-github-app-token` fails and every release fails. `.github/settings.json` cannot hold App permissions. The docs only say "must have" (`release.md`, last bullet of "The release of the ISO"). No check confirms it, and no step orders "grant first, then merge". | important | `monados-release.yml`: `permission-attestations: read`. `gh api apps/monad-release` returns 404, so I could not read the App's permissions. | inferred | the App's permission page showing Attestations: read, or a green run of monadOS Release |
| 4 | **The commit is not cut into increments.** One commit holds at least nine steps that could ship and revert on their own. The ordering constraints between them are written nowhere. A revert of any one step takes back all the others. The proposed cut and its constraints are listed below the table. | important | `git diff --stat=200 1991644 e81ae00`: 201 files, a single `chore(repo)` header. Checklist "One change, one increment". | verified | — |
| 5 | **A doc gives a false reason for the alerts.** `ci.md:100` says "GitHub tells nobody of a run that a bot started, or of a schedule". GitHub notifies the user who last changed the cron of a scheduled workflow. ADR 0070's own Context says the same thing. The reason for the alerts on Renovate, Settings and Release is therefore unsourced, and those alerts partly duplicate GitHub's notifications. | important (doc out of line) | `github/docs` `content/actions/concepts/workflows-and-actions/notifications-for-workflow-runs.md`: "Notifications for scheduled workflows are sent to the user who initially created the workflow… If a different user updates the cron syntax… sent to that user". `decisions/0070…md:16-17`. | verified | — |
| 6 | **The help of `scripts/settings` misleads about the token.** Its help says the token of `monad-settings` "can only read". `ci.md:237` and `settings.yml:58` say the App writes Contents and that its token gets every App permission, since no `permission-*` input is passed. A contents:write token can create tags and releases. The text under-states that surface (principle 16). | minor | `scripts/settings:130` "monad-settings, which can only read". `.github/workflows/settings.yml:58`: "monad-settings writes only contents". | verified | — |
| 7 | **The OIDC token is open to every step of the ISO job.** The job has `id-token: write`, so `ACTIONS_ID_TOKEN_REQUEST_TOKEN` and `ACTIONS_ID_TOKEN_REQUEST_URL` are set for all its steps. That includes `task test:iso` and `release:build`, which run the VM test driver and other built code as the runner user. Any such code could mint an attestation for any file. `release.md:97` says the job that builds must hold the permission ("as GitHub mints that identity only for the job that builds"), and names no source. `--signer-workflow` checks the workflow file, not the job. So a separate job in `monados.yml` (`needs: iso`, no build, `subject-digest` of the artifact) would pass the same verify with a smaller surface. | important | `github/docs` `content/actions/reference/security/oidc.md:597-604`: any step can `curl -H "Authorization: bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN" "$ACTIONS_ID_TOKEN_REQUEST_URL…"`. `.github/workflows/monados.yml`, permissions of the `iso` job. | verified (mechanism); inferred (that the alternative verifies) | a source that GitHub requires the attestation to come from the job that built the file |
| 8 | **An untested gate path.** "Propose the result" is now skipped in most runs (`code/benchmarks.md`: 9 of 10 add no entry). `monadOS Gate` fails when any need is `skipped`. No run shows that the caller job `benchmark` of a reusable workflow, with one inner job skipped, reports `success` and not `skipped`. If it reports `skipped`, `stable` stops moving. This risk is not in the Open points of `ci.md` or `release.md`. | important | `monados.yml` gate: `contains(needs.*.result, 'skipped')`. `monados-benchmarks.yml`: `propose.if` includes `needs.measure.outputs.entry == 'true'`. `github/docs` `contexts.md:475` lists `skipped` as a possible result of a reusable job. | inferred | the first monadOS run on `main` after the merge where a benchmark adds no entry and `monadOS Gate` is green |

**Proposed cut for finding 4.** The pull requests that could ship apart:
1. `claude_docs/`, `CLAUDE.md` and `.claude/`, which change no machine and no CI.
2. `settings.json`, `scripts/settings`, `settings.yml`, and gh and jq in the root mise.
3. The alerts: `scripts/ci/alert`, every `alert` job, and their rule in `workflows.tmpl`.
4. `cache-mode` with its actionlint ignore.
5. The attestation: the attest step, the verify in `publish`, and the token permission.
6. Renovate: hourly cron, `prHourlyLimit`, the Docker Hub image, the root relock, and the removed golang rules.
7. Benchmarks: the entry gating and `benchmarks/tests.nix`.
8. Release: size line, notes, `release.yml`, and the Monday cron.
9. `SECURITY.md`.

Constraints between them:
- Step 2 must come before step 3, because the alert uses the root `gh`.
- Step 3 must come before the `workflows.tmpl` rule that demands an `alert` in every workflow.
- In step 5, the attest step and the verify must land in the same pull request, and only after the App is granted Attestations read (finding 3).

**Runner-up: verify in the workflow, not in the script.** The strongest case against the current design is a step in `monados-release.yml` on `main` that runs `gh attestation verify` before the commit's own script. This is what finding 2 asks for. That way the gate holds for old commits and for a commit that edits `publish`, because the YAML on `main` is the one the schedule runs. The reason given against it, I2 "thin YAML", loses here: one verify line in YAML costs less than a gate that the code under release can opt out of. For finding 7, a separate attest job is the runner-up. It loses only if GitHub required the build job to sign, and the work names no source for that.

**Right as it is:**
- `cache-mode` is a real key at both workflow and job level, and `none` blocks restore and save (`github/docs` `workflow-syntax.md:421-439`).
- A cache step that the mode skips logs and goes on (`dependency-caching.md:315`).
- The pinned gh 2.106.1 of nixpkgs has `--signer-workflow`, `--source-ref`, `--source-digest` and `--deny-self-hosted-runners` (`gh attestation verify --help`).
- `actions/attest` v4.2.2 resolves to `1e69f48…`, and with only `subject-path` it writes SLSA build provenance (its README:53).
- The image `renovate/renovate:44.257.9` on Docker Hub has the pinned digest `sha256:d6b65ff…aa75` (registry manifest HEAD).
- Dropping the golang `rangeStrategy: bump` rules is right: Renovate leaves the `go` line alone by default (`renovatebot/renovate@44.257.9` `lib/modules/manager/gomod/readme.md:1-6`).
- The `RENOVATE_ALLOWED_COMMANDS` regex matches the new `mise -C . lock --bump`.
- In `ci.yml`, `alert` checks out `main`, so no code of the pull request runs with `issues: write`. `monados.yml` runs only on push to `main`.
- The Monday 08:17 retry of Release does nothing when `stable` is already on the last green commit.
- The `entry` test with `git diff --quiet` is sound: `benchmarks/tests.nix` makes every history a tracked file, so a first entry shows as a diff.
- The commit touches no NixOS module, persistence, boot or disk code, so the module-system, state, boot and switch items of the checklist have nothing to judge. `task check` and `task test:unit` pass.

Sources:
- [Control GitHub Actions cache access with cache-mode (changelog)](https://github.blog/changelog/2026-09-10-control-github-actions-cache-access-with-cache-mode), used only to find where the source lives; read in `github/docs` through `gh api`.
- github/docs, read with `gh api`: `content/actions/reference/workflows-and-actions/workflow-syntax.md`, `dependency-caching.md`, `contexts.md`, `content/actions/concepts/workflows-and-actions/notifications-for-workflow-runs.md`, `content/actions/reference/security/oidc.md`.
- renovatebot/renovate@44.257.9 `lib/modules/manager/gomod/readme.md`; actions/attest@1e69f48 `action.yml` and `README.md`.

### Reply of critic B

- What I got: commit e81ae00 compared with 1991644, the bar (principles.md, the checklist of /revisiona, README.md, sources.md) and the rules for this run. No verdict from the author came with it. I read the code paths and the topic docs (ci.md, release.md, benchmarks.md). I opened the ADRs (0073, 0094, 0096) only where a doc pointed to them. I did not review the text of the skills, the evals, or the 100 ADRs in full.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. `.claude/agents/critic.md` lists Grep and Glob; this run did not have them.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | `.github/settings.json` does not match GitHub. It records `can_admins_bypass: true` on `monad-release`; GitHub has `false`. The first run of the new Settings workflow fails (it starts on the merge that adds the file) and its `alert` opens an issue `red`. The file also records a weaker protection than the one in force, which contradicts `topics/ci.md:200` ("applied the same day"). Fix: run `task settings` and commit the result. | blocking (the scale says "a check fails") | `.github/settings.json:85`. I ran `PATH=<shim that maps mise which to the installed gh 2.107.0 / jq 1.8.2>:$PATH GH_REPO=andreaaazo/monad bash scripts/settings --check` in a scratch clone (GET only). Output: `-      "can_admins_bypass": true,` `+      "can_admins_bypass": false,` … `exit=1`. Also `gh api repos/andreaaazo/monad/environments --jq '.environments[]\|{name,can_admins_bypass}'` returns `false` for `monad-release`. | reproduced | `task settings:check` exits 0 on this commit with the token of `monad-settings` |
| 2 | A token that can write contents can block or fake a release. No ruleset covers tags (all five rulesets target `branch`). When the tag `monados-<date>.<sha>` already exists, `release:publish` prints "already published", checks only `isImmutable`, and then moves `stable`. It never compares the assets of that release with the ISO it has just checked against the attestation. This commit adds a second key that writes contents, `monad-settings`; its token asks for no `permission-*`, so it gets every permission of the App. Either that key or `monad-deps` could create the tag or release first with another ISO. `gh release verify-asset`, the first check in the release notes, would pass. Only `gh attestation verify` would catch it. ADR 0096 "Risks" lists only the branch rulesets as protection. Also, `matching-refs` matches by prefix, so any longer tag with the same prefix counts as "published". | important | `monados/scripts/release/publish:238-259`; `.github/settings.json` (every `"target": "branch"`); `.github/workflows/settings.yml:58`; ADR 0096 line 74 | inferred | a tag ruleset on `refs/tags/monados-*` that only `monad-release` may create, or the "already published" path checking the asset digests against `${release_dir}` |
| 3 | `scripts/settings` says the App "can only read". ADR 0096 replaced that: the App writes Contents, and the zizmor comment at `settings.yml:58` says the same. A session that trusts the usage text gets the blast radius of the key wrong. | important (doc out of line) | `scripts/settings:130` "monad-settings, which can only read"; ADR 0096 "Decision" ("writes Contents") | verified | — |
| 4 | Nothing fails if the new security gate is reverted. Deleting the `gh attestation verify` block in `publish`, or the `actions/attest` step, or the `alert` script logic, breaks no check: no unit test, nothing in `tools/maps`. Only a live run on `main` would show it, and that is not yet seen (`release.md` "Open points"; `ci.md` "Not tried on GitHub"). The checklist "Tests" section says a change with no test that fails on its revert is untested. | important | `monados/scripts/release/publish:226-230`; `.github/workflows/monados.yml` attest step; `scripts/ci/alert`; no test under `monados/tests` or `tools/maps/templates/workflows.tmpl` names them | inferred | a test or check that fails when one of these is removed |
| 5 | The rule "no cache in a job that holds a key" is only partly checked. The `workflows.tmpl` detector counts a job as writing only when it has an `environment` or a `write` permission. A job that reads `secrets.*` with no environment passes without `cache-mode: none`, yet invariant I5 of ADR 0091 says "holds a key". | minor | `tools/maps/templates/workflows.tmpl:15` (`$writes := has $job "environment"`) | inferred | the template is changed to flag jobs that reference `secrets.` |
| 6 | The OIDC signing identity is exposed to the whole ISO job, including the long `task test:iso` VM step. `release.md:97` justifies this with "GitHub mints that identity only for the job that builds". That is not a GitHub constraint: `id-token: write` can be granted to a separate job that attests a digest passed on from the build. ADR 0073 never compares that option. | minor | `.github/workflows/monados.yml` job `iso` (`id-token: write`); `monados/claude_docs/topics/release.md:97` | inferred | a GitHub source saying that `actions/attest` must run in the job that produced the subject |
| 7 | `ci.md` says GitHub "tells nobody … of a schedule". GitHub sends notifications for scheduled workflows to the user who created the workflow or last changed its cron. | minor | `monados/claude_docs/topics/ci.md:100`; `github/docs` `content/actions/concepts/workflows-and-actions/notifications-for-workflow-runs.md` ("Notifications for scheduled workflows are sent to the user who initially created the workflow") | verified | — |
| 8 | `release.md` says `monad-release` "can write contents and nothing else". The token now also asks for `attestations: read` (`monados-release.yml`, `permission-attestations: read`), and the same doc says so 50 lines further down. | minor | `monados/claude_docs/topics/release.md:120` | verified | — |

- Runner-up: ADR 0096 rejected "a read-only App, with the merge settings left out of the file". Its strongest case: it removes the only key this commit adds that can write. That key ends up with every permission of the App, because the token cannot be narrowed; it runs every day next to third-party tools; and it can write tags and releases, which no ruleset protects (finding 2). What it gives up is small. Squash-only is already enforced by the ruleset `main-branch` (`allowed_merge_methods: ["squash"]`). Drift in auto-merge, branch deletion or the squash message cannot put code on `main` or `stable`.
- Right as it is:
  - `cache-mode` is a real GitHub key; `data/features/actions-cache-mode.yml` and the `workflow-syntax.md` section confirm it. The pinned actionlint 1.7.12 with the scoped ignores, and zizmor 1.33.1 `--offline`, both pass on these workflows (I ran both in scratch; actionlint merges every matching `paths` entry, `config.go:74`).
  - The flags `gh attestation verify --source-ref/--source-digest/--signer-workflow/--deny-self-hosted-runners` exist in the gh of the pinned nixpkgs, 2.106.1 (`pkg/cmd/attestation/verify/verify.go:259-268`).
  - The new `benchmarks` unit tests pass. All four are true via `nix eval git+file://…?dir=monados#lib.tests.benchmarks`.
  - `claude_docs/checks` exits 0 on the commit.
  - The CI `alert` checks out `main` and uses `persist-credentials: false`, so no code from a pull request gets `issues: write`. The other alerts run only on `push`, `schedule` or `workflow_dispatch`.
  - The `alert` script passes untrusted values (ref, workflow) as gh arguments, never through a shell, so there is no injection.
  - The Renovate `RENOVATE_ALLOWED_COMMANDS` regex (`\\.` inside JSON inside YAML) matches `mise -C . lock --bump` exactly and nothing wider.
  - Dropping the gomod `go`-directive rules is right: Renovate does not bump `go` by default (`lib/modules/manager/gomod/readme.md` at 44.257.9).
  - The exclusion `monad-bench[bot]` in `.github/release.yml` matches the real author login (`gh api …/pulls/85`).
  - Saving the setup cache only on `main` and adding `cache-mode: none` on jobs that write: both hold, and `tools/maps` checks the second.
  - The rest of `.github/settings.json` matches GitHub (the diff of finding 1 was the only difference).

Scratch clone: /home/andreaaazo/.claude/jobs/5ea6b4df/tmp/critic-b/repo (shim in /home/andreaaazo/.claude/jobs/5ea6b4df/tmp/critic-b/bin). Nothing was written in /home/andreaaazo/Dev/monad.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| A1 | Accepted | Finding 1. Rerun: `scripts/settings --check` from the main checkout, exit 1, the one hunk on line 85. |
| A2 | Accepted | Finding 3, the fix in the docs and the draft ADR 0073, not in the YAML: `monados-release.yml:72` and `:93` read; principle 14 and I2 of ADR 0091 keep logic out of workflow YAML, and the code on `main` governs both, so the YAML gains one release. |
| A3 | Accepted | Finding 4. `gh api repos/andreaaazo/monad/installation` answered 401 (it needs the JSON web token of the App), so it stays not verified; ADR 0073:57 makes it a step before the merge. |
| A4 | Accepted | Finding 2; the cut goes to "To decide". `git diff --stat=200 1991644 e81ae00`, and `workflows.tmpl` read for the order. |
| A5 | Accepted | Finding 11, minor: a fact of GitHub, not of the code. Rerun: `notifications-for-workflow-runs.md:18-20` of `github/docs`. |
| A6 | Accepted | Finding 6, important rather than minor: a usage text that says what the code does not, about a key. `scripts/settings:130` against `settings.yml:58`. |
| A7a | Accepted | Finding 12. `actions/attest` `action.yml:18` at `1e69f48` has `subject-digest`. |
| A7b | Rejected | The subject comes from the job ISO either way: code in `task test:iso` can replace `${RUNNER_TEMP}/iso/*.iso` before the upload a separate job would attest; `release:publish` verifies only that ISO (`publish:226`); ADR 0073 rejected Build Level 3, the isolation that changes this, with the user's approval. Withdrawn after the rebuttal. |
| A8 | Accepted | Finding 9. `monados.yml:66` and `monados-benchmarks.yml:59` read; `contexts.md` documents only the jobs inside a reusable workflow, and a web search found no source for the caller. |
| B1 | Accepted | Finding 1, the same rerun as A1. |
| B2 | Accepted | Finding 5. Rerun: the targets of the five rulesets (`jq '.rulesets[] \| .target'` gives `branch` five times), `publish:238-249` read, and the digest of an asset readable by the pinned `gh` (`fetch.go:76` at v2.106.1). |
| B3 | Accepted | Finding 6, the same evidence as A6. |
| B4 | Accepted | Finding 8, with the live run already an open point and the revert not. No test under `monados/tests/` and no template of `tools/maps` names the three. |
| B5 | Accepted | Finding 14, minor. `workflows.tmpl:15` read; no job holds a key outside an environment (`git grep 'secrets\.' e81ae00 -- .github/workflows`). |
| B6a | Accepted | Finding 12, the same evidence as A7a. |
| B6b | Rejected | The same counter-evidence as A7b, which critic A withdrew; minor, so not sent back. |
| B7 | Accepted | Finding 11, the same evidence as A5. |
| B8 | Accepted | Finding 13. `release.md:120` against `monados-release.yml:87`. |

### Rebuttal

Sent to critic A, its finding 7b of gravity important; the rejected 6b of critic B is
minor and did not go back.

Rebuttal, one finding, as `claude_docs/critique.md` "The verdicts" says: withdraw it or keep it with new evidence. Same rules as before (read only, no WebFetch, nothing written in the working tree).

Your finding 7 is split:
- 7a, the reason in `monados/claude_docs/topics/release.md:97-98` ("as GitHub mints that identity only for the job that builds") is unsourced and false: Accepted, minor. `actions/attest` at 1e69f48 has the input `subject-digest` (`action.yml:18`), so another job can sign.
- 7b, "a separate job in `monados.yml` (`needs: iso`, no build, `subject-digest` of the artifact) would pass the same verify with a smaller surface", gravity important: Rejected. Counter-evidence:
  1. The subject of the attestation comes from the build job in both designs. In the separate job, the digest is the digest of the artifact that the job ISO uploaded (`monados.yml`, job `iso`, step "Keep the ISO for the release", `path: ${{ runner.temp }}/iso`). Code that runs as the runner user in `task test:iso` can replace `${RUNNER_TEMP}/iso/*.iso` before that upload, so it decides what the separate job attests. The attacker you describe gets an attested malicious ISO either way; the separation takes away only the power to attest other files, which `release:publish` never reads: it verifies the one ISO it downloaded from the chosen run (`monados/scripts/release/publish`, the call to `gh attestation verify "${release_dir}/${file}"`).
  2. The isolation that does change this is SLSA Build Level 3, where the builder that signs is out of reach of the build steps. ADR 0073 weighed it ("The same in a reusable workflow, for Build Level 3", in its "Rejected"), and the ADR is "Decided by: Claude, approved by user".
  3. The code that runs in `task test:iso` is the commit on `main` and the nixpkgs closure it builds; a compromise of either already reaches the content of the ISO itself, attested or not.
So I keep 7b rejected unless you show a path where the separate job stops an attack that the current job lets through, with evidence anyone can rerun.

The answer of critic A:

I withdraw finding 7b. 7a stays as you accepted it: minor, about the doc only.

**Your evidence holds; I reran it:**
- `actions/attest` at 1e69f48 does have the `subject-digest` input (`action.yml:18`), so another job can sign. That part of 7a stands.
- ADR 0073 at line 49 rejects "The same in a reusable workflow, for Build Level 3". Line 13 says "Decided by: Claude, approved by user". The isolation that would change the outcome was weighed and rejected there.
- The bytes the attestation covers come from the job ISO in both designs. `task test:iso` runs in that job before "Keep the ISO for the release" uploads `${RUNNER_TEMP}/iso`, so code there decides the digest a separate job would sign.
- The only power a separate job removes is attesting *other* files. Nothing ever checks other files:
  - `release:publish` runs `gh attestation verify` only on the ISO it downloaded from the chosen run.
  - The release notes tell users to verify only that release's ISO.
  - No workflow of the repo uses the OIDC token for anything except `actions/attest`.

So I cannot show an attack that the separate job stops and the current job lets through. 7b's "smaller surface" protects nothing anyone reads, and my gravity of important does not hold.

**What remains of finding 7:** 7a, minor. The reason at `monados/claude_docs/topics/release.md:97-98` ("as GitHub mints that identity only for the job that builds") has no source and is false. The right reason is the one in your rebuttal: separating jobs would not change what gets attested, and Build Level 3 was rejected by ADR 0073.

Findings 1 to 6 and 8 stand as reported.

## To decide

1. The cut of the commit into pull requests (finding 2): the six of the recommendation,
   the nine of critic A, or the two that the first `/consegna` planned. Recommended: six,
   with the release alone, so that a red Sunday release is reverted without taking the
   alerts, the settings or the docs along.
2. A ruleset on the tags `monados-*`, and whether `monad-settings` keeps writing
   contents now that tags are unprotected (finding 5): a choice on the settings of GitHub
   and on ADR 0096, a decision of the user. Recommended: the ruleset and the check in
   `release:publish` now, and the question of the key to `/security-analizza`.

## Sources

All read on 2026-12-16.

- The repo at `e81ae00` and `1991644`: the diff, `.github/` (workflows, `settings.json`,
  `renovate.json`, `release.yml`, the setup action), the root `scripts/settings`,
  `scripts/ci/alert`, `scripts/outdated`, `scripts/bootstrap`, `Taskfile.yml`,
  `mise.toml`, `mise.lock`, `tools/maps/`, `monados/scripts/release/`,
  `monados/benchmarks/tests.nix`; the docs `topics/ci.md`, `topics/release.md`,
  `critique.md`, `skills.md`, `sources.md`, `README.md`, `principles.md`, the checklist of
  `/revisiona`, ADRs 0073 and 0097, and the "Critique" of ADRs 0090 to 0100.
- GitHub, through `gh` 2.107.0 with GET requests: the environments, their secret names,
  the variables, the labels, the rulesets, the secrets of the repository, the branch
  `stable` (`7e15659d58b2`), the releases (`monados-20261214.7e15659d58b2` and the digests
  of its assets), the runs of monadOS Release, and
  `repos/andreaaazo/monad/compare/1991644...f417d66`. The root `scripts/settings --check`
  with the owner's login, GET only.
- `github/docs` at `main`: `data/features/actions-cache-mode.yml`;
  `content/actions/reference/workflows-and-actions/dependency-caching.md`, "Controlling
  cache access with `cache-mode`"; `content/actions/reference/workflows-and-actions/contexts.md`,
  the `jobs` context; `content/actions/concepts/workflows-and-actions/notifications-for-workflow-runs.md:18-20`.
- `cli/cli` at `v2.106.1`, the `gh` of the pinned nixpkgs
  (`nix eval --raw --inputs-from path:. nixpkgs#gh.version`):
  `pkg/cmd/attestation/verify/verify.go:249-268`, `pkg/cmd/attestation/verify/policy.go:140-141`,
  `pkg/cmd/release/shared/fetch.go:76`.
- `actions/attest` at `1e69f48acb82d1966a394da916b4c1698aa569d6`, which `gh api
  repos/actions/attest/commits/v4.2.2` resolves: `action.yml:18`.
- `actions/create-github-app-token` at `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc`:
  `action.yml:43`.
- `renovatebot/renovate` at `44.257.9`: `lib/modules/manager/gomod/readme.md:1-31`.
- Docker Hub, `hub.docker.com/v2/repositories/renovate/renovate/tags/44.257.9`: digest
  `sha256:d6b65ff3562dd499240b23d34ef806ec7e5fd2675e4236a027dfb36774f2aa75`, pushed
  2026-11-21.
- The derivations of `vader` and of the ISO at both commits, from a scratch clone, with
  `nix eval` and `nix derivation show`.
- A web search, only to look for a source on the result of a caller of a reusable
  workflow: none found.

Not verified: whether `monad-release` holds Attestations read (finding 4); what the
caller job of a reusable workflow reports when one of its jobs is skipped (finding 9);
an outage that the alert shares (finding 7); why the derivation of the ISO differs, which
was not decomposed.
