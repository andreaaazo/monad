<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# From a merge to the machines

- Budget: 2500 words (the user decided, 2026-12-19)

How a commit of `main` becomes a release and reaches the machines: monadOS, monadOS
Release, the branch `stable` and the tags. What each script of `scripts/release/` does:
`claude_docs/code/scripts.md`; the benchmarks:
`claude_docs/code/benchmarks.md`; what holds for every workflow:
`claude_docs/topics/ci.md`.

## The three speeds

Three speeds, so each new test has its place (the user decided):

| Workflow | When | What it stops when it is red |
| --- | --- | --- |
| CI | every pull request, and after every merge | the merge into `main`, and `stable` |
| monadOS | after a merge; of those during a run, the last | `stable`, which moves only to a commit green in both |
| monadOS Release | Sunday evening, again Monday morning, and by hand | nothing: it publishes, and `stable` stays where it is |

- One rule says where a test goes: without a virtual machine in CI, with one in monadOS
  (the user decided). A slice or a host that changed is also tested in CI, on the pull
  request and after the merge (`claude_docs/topics/ci/slices.md`). The price: a fault only the
  others show can enter `main`. Rejected: all on each pull request, or in `task verify`.
- `stable` is the branch the machines update from: a pointer to the last release, on
  which nobody works. Work goes on a short branch and into `main`.
- Renovate updates `main` only (`claude_docs/topics/ci/renovate.md`); `stable` takes all
  of it at the next release.
- `test:host` starts every host of `hosts/`, so `stable` moves only to a commit where they
  all work; no test does the update itself, from one release to the next.

## monadOS

- `../.github/workflows/monados.yml` runs after a merge, whatever changed (the user
  decided): no list of what can break a machine to keep right. `tools/maps` compares its
  trigger, with two exceptions (the user decided):
  - a push of `../armorer/` alone, which only the ISO holds, as a copy (ADR 0186): its
    commit is never released, and the next run tests it with the rest;
  - one of `docs/benchmarks/` and `benchmarks/results/` alone: CI writes them, and a
    result would measure again without end.
- It is never started by hand (the user decided): "Re-run failed jobs" repeats a red one.
- One job for each kind of test, all at once, so the name of the red one says what is
  broken (the user decided): VM (slices) runs `test:slice`, VM (hosts) `test:host`, ISO
  `test:iso`.
- VM (slices) is one job for each test, as `VM (slices) (boot)`, from the list the flake
  gives (the user decided, ADR 0056): a new test changes no workflow, and "Re-run failed
  jobs" repeats the red one alone.
- Each has 60 minutes, ISO 120, over its tests: `limits.nix` checks.
- No job of monadOS reads the cache or installs the tools of a module, since its green
  moves `stable` (the user decided, ADR 0057).
- Benchmark runs the seven benchmarks through
  `../.github/workflows/monados-benchmarks.yml`, which measures each and proposes its
  result. Rejected: one matrix for all the long tests.
- Once it has measured, Measure checks out the latest `main` beside its commit, adds the run
  to the history there and hands on that file, since `main` can have got an entry during the
  run (ADR 0073); a red run too, marked (ADR 0264). A fault of these steps holds `stable` back.
- Propose has a branch for each commit, `benchmarks/<name>-<commit>`: on one for each
  benchmark, the next result would replace one still open. One that cannot merge waits for
  the owner (`../CONTRIBUTING.md`).
- While it waits, the next run is compared without it: it may open one in conflict, or
  none, which the first run after it merges opens.
- So `../scripts/ci/auto-merge` updates it for 25 minutes; the gate and the next run
  wait too, even for a red one.
- It closes the result while a pull request of a person is up to date (ADR 0154): the next
  run opens it again if it still differs.
- When `main` moves again before Propose, `history:check` turns the pull request red.
- `monadOS Gate` is green only when all the others are (the user decided): one name says
  that a commit can be published (`claude_docs/topics/ci.md`, "The gates"). It stops no
  merge.
- The seven benchmarks are part of the green (the user decided), a new one from its first
  entry (ADR 0092): machines get what was measured. One red by chance keeps its commit
  back, security fixes included, until "Re-run failed jobs".
- A run that started always ends, and of the merges that come meanwhile only the last one
  waits (the user decided): stopping a run at each merge could leave no commit green. A
  run takes 50-110 minutes.
- VM (hosts) and VM (slices) run through `../scripts/ci/raise-open-files 524288`, with
  `sudo`: `virtiofsd` keeps open every file of the store it has read, more than the 65536
  of a runner. `test:host` refuses a lower limit.

## The ISO

- A release holds no file: a person builds the ISO from `stable` or from a tag, by
  `installer/README.md`, and CI keeps and signs none (the user decided, ADR 0066).
- The job ISO only runs `test:iso`: what a person builds has the recipe it tried, since
  `github:` and Git give one derivation (evaluated before ADR 0159).
- `tools/maps` compares that job whole: without it nobody would try the installer.
- The disk of the runner limits its size, never shown before; its repository, 64 MiB (ADR 0159).

## monadOS Release

- Tested once, then published (the user decided), as NixOS does with its channels:
  `../.github/workflows/monados-release.yml` runs no test, and publishes a commit already
  green.
- Rejected: the jobs of the release inside monadOS; `release-please` or
  `semantic-release`, for a program others depend on.
- It runs on Sunday at 20:17 and on Monday at 08:17, Europe/Zurich, and by hand: the
  schedule of GitHub drops runs. Monday chooses as Sunday.
- Choose, only on `main` of `andreaaazo/monad`, runs `scripts/release/choose`: the last
  commit of `main` green in both CI and monadOS, among their last 200 runs of a push, whose
  `Speed judged` passed, or `Speed past the common limits` with no `disks-server` red
  since (ADRs 0153, 0160).
- Only of a push: `--branch main` also takes the pull request of a fork's `main` (trial),
  and nothing after `choose` would stop its release.
- It asks three times what GitHub does not answer, and reads the jobs of a run, a cancelled one too,
  only when they can change the answer (compared with reading all, on each history of four runs).
  It reads 30 jobs a page: of a run tried three times, 243 jobs, GitHub answered a page of 100 with a
  502 in five tries of five, and a page of 30 in none of two (2027-01-02).
- A commit red, running or not tested does not keep back the one before. When `stable` is
  there, Publish is skipped; when no commit is green, or each one after `stable` waits for
  its speed, Choose fails: known within a week.
- monadOS Release Token (`../.github/workflows/monados-release-token.yml`) takes the token
  of `monad-release` after each merge into `main` that changes `monados-release.yml` or
  itself, and publishes nothing: its one step is the one of Publish, but for its `id`.
- It is a workflow of its own, so that no merge can ever start a release (ADR 0018, the
  user decided).
- A permission the installation does not grant, or a broken new version of the action,
  turns it red within minutes, and its `alert` opens an issue; once the cause is gone,
  "Re-run failed jobs" proves it, for 30 days.
- `tools/maps` compares its trigger, jobs, keys, step and environment with what they must
  be, Choose and Publish whole, started only by the schedule or by hand.
- One release at a time, by the concurrency group of the workflow: a merge
  changes nothing.
- Publish checks out the chosen commit, and runs `task release:publish` with the token of
  `monad-release`, from its environment.
- `release:publish` does not ask whether the commit is green: only `choose` does before the
  release, and the ruleset `stable-branch` before `stable` moves.
- It creates the release in one call, with no file (pinned source, `create.go`), by the `gh` of the
  root `mise.toml`: no Nix beside the key. The tag is named after the date in
  UTC and the commit: `monados-20261214.7e15659d58b2`.
- When that tag exists, the release is not made again, and only `stable` moves. A tag with
  no release fails, as when GitHub does not answer: start again before deleting anything.
- Without Workflows write, GitHub answers 403 to a commit with a workflow `main` no longer
  holds as it is (`rest/releases`; by `http.go` of `gh`, no branch). `release:publish` names
  each, and a newer green commit goes.
- Before a start by hand, on the commit of `choose`, nothing printed means it can go: `git
  fetch origin && git diff --name-only --diff-filter=a <commit> origin/main -- :/.github/workflows`.
- `scripts/release/test_release.py` holds what both scripts ask GitHub, word for word
  (`claude_docs/code/tests.md`).
- The tag of a deleted immutable release can never be used again; a tag is deleted only
  with `all-tags` set to Disabled, and to Active again after.
- Last, it moves `stable` to that commit through the API of GitHub, without forcing: an
  older commit is refused, and the task fails. A second attempt moves it when the first
  stopped after the release.
- It stops without `GH_TOKEN`, which only the workflow has (the user decided): `gh` would
  otherwise use the login saved on the PC, and publish a commit that nobody has tested.
- GitHub writes what changed since the last release (`--generate-notes`), below our link
  to `installer/README.md` at the tag (ADR 0067). No test holds that the page is there.
- `../.github/release.yml` leaves out the pull requests of `monad-bench[bot]` and those of
  armorer, which no machine gets, and groups
  the others by type: one category for each type of commitlint (the user decided, one for
  each type), then `dependencies`, chores without that label, and "Other changes".
- GitHub groups by labels, which Labels sets
  (`claude_docs/topics/ci/labels.md`). Rejected: notes written by `release:publish`
  from `git log`; git-cliff, one more tool.
- `release:publish` fails when the immutable releases of the repository are off: with
  them GitHub signs the tag and its commit (`gh release verify`), and no key is kept.

## stable and the tags

- Only monadOS Release can create or move `stable`, and not the owner either (the user
  decided): `stable` must hold the very commit that was tested.
- Rejected: Renovate on `stable`; a pull request from `main` to `stable`, whose squash
  would put there another commit than the one tested; `stable` as the default branch; a
  `develop` branch or channels; the merge queue of GitHub, for organizations only.
- Publish acts as `monad-release`, a GitHub App whose token asks to write contents, and
  nothing else (`claude_docs/topics/ci/github.md`, "The GitHub Apps and their keys").
- Not the token of the workflow: any workflow, on any branch, can ask it.
- Two rulesets guard `stable`. `stable-branch-release` forbids everybody to create or
  update it, but `monad-release`, "Exempt" in its bypass list.
- `stable-branch` has an empty bypass list, so it holds for `monad-release` too: the
  branch is never deleted or moved back, its commits are signed and in a line, and `Gate`
  and `monadOS Gate` are green on them.
- So GitHub refuses a commit that failed a test or a benchmark, even if `choose` had a
  mistake (the user decided).
- `stable-branch` names the two gates, not each test (`claude_docs/topics/ci.md`, "The
  gates"); `choose` wants the whole run green.
- Those rules bind a check by its name and its app, GitHub Actions, not by its workflow
  (`available-rules-for-rulesets.md` of `github/docs`): a job named `Gate` in a workflow
  of any branch reports it.
- So they hold only while no key that can move `stable` can add a workflow:
  `monad-release` gets no Workflows write until a design binds the gates to a source a
  side branch cannot produce (the user decided).
- It does not need it to move `stable` past changed workflows that `main` holds (trial).
- They also trust every change that reaches `main`: `monad-deps` writes workflows and
  merges its own pull requests without a review (the user decided); `side-branches` keeps
  every other key off the branch of such a pull request
  (`claude_docs/topics/ci/github.md`).
- The rules of `main` cannot be copied: its squash would put on `stable` a commit that
  nobody tested. The owner can still change the rules themselves: GitHub cannot forbid
  that on a personal repository.
- The tag ruleset `all-tags` lets no key but `monad-release`, the owner included, create,
  move or delete any tag, so make any release (the user decided). Its price: the owner
  sets it to Disabled to make or delete a tag.
- Every tag, not only `monados-*`: Nix resolves `stable` by a bare name, where a tag
  `stable` could stand (pinned source, `github.cc` of Nix).
- While `all-tags` holds, `release:publish` does not compare the author of a release made
  before with `monad-release[bot]`, nor the commit of its tag with the one it publishes
  (the user decided on 2026-12-16).
- If the ruleset is ever turned off for long, `/implementa` adds that check.

## How a machine gets a release

- A workstation updates when its user runs `nh os switch --update`, from the `stable` its folder
  follows (`claude_docs/code/modules/nix.md`), so a merge reaches it within about a week.
- In a fork no workflow moves `stable`: its owner pushes `main` there once CI and monadOS
  are green (`../CONTRIBUTING.md`); GitHub starts them only once turned on.
- It rolls back by booting one of the last three versions that the menu of GRUB keeps
  (`claude_docs/code/modules/boot.md`).

## Open points

- 25 minutes suffice while CI takes 8.5 at most (replayed); "still open" in Propose reopens
  this.
- `monad-release` may still hold Attestations read, which nothing asks any more: the owner
  sets it to "No access".
- A key of `monad-release` renewed, or a permission taken away from its installation,
  changes no file, so monadOS Release Token does not run: the next release shows it, or
  "Re-run all jobs" on its last run, within 30 days.
- GitHub would refuse the last green commit 22% of the time from 2026-12-14 to 2026-12-26
  (replayed). No automatic way: each gives one more job a key that writes (the manager session, for the user).
- Before Workflows write for `monad-release`, a design by `/progetta` at the full level (the
  user decided). Its candidates, not weighed: a rule "Require deployments to succeed" on
  `stable`; a GitHub App that only writes checks, as the source of `monadOS Gate`; a check on
  each machine, before `nh os switch`, that `stable` is a signed release.
- After 30 runs in a row with no slice red in monadOS alone, monadOS leaves the slices to
  the CI of the same commit (the user decided, ADR 0188): 2 by 2027-01-01.
  `/devops-analizza` counts them, first by 2027-01-15.
- GitHub promises a runner 14 GB of disk; the build and the test take about 20 (not
  verified).
