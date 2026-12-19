<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# From a merge to the machines

How a commit of `main` becomes a release and reaches the machines: monadOS, monadOS
Release, the branch `stable`, the tags and the attestation of the ISO. What each script
of `scripts/release/` does: `claude_docs/code/scripts.md`; the benchmarks:
`claude_docs/code/benchmarks.md`; what holds for every workflow:
`claude_docs/topics/ci.md`.

## The three speeds

- Three speeds, so each new test has its place (the user decided):

  | Workflow | When | What it stops when it is red |
  | --- | --- | --- |
  | CI | every pull request, and after every merge | the merge into `main`, and `stable` |
  | monadOS | after every merge | `stable`, which moves only to a commit green in both |
  | monadOS Release | Sunday evening, again Monday morning, and by hand | nothing: it publishes, and `stable` stays where it is |

- One rule says where a test goes: without a virtual machine in CI, with one in monadOS
  (the user decided). nixpkgs does the same: its pull requests run no test of NixOS, and
  `nixos-unstable` moves only after them. Rejected: a test in a virtual machine on the
  pull request, or in `task verify`, for which every pull request would wait. The price:
  a fault that only a virtual machine shows can enter `main`; it is seen after the merge,
  and `stable` does not move.
- `stable` is the branch the machines update from: a pointer to the last release, on
  which nobody works, as `nixos-unstable` of nixpkgs. Work goes on a short branch and into
  `main`.
- Renovate updates `main` only, and waits 7 days for a new version of a tool or of an
  action, not for nixpkgs (`claude_docs/topics/ci/renovate.md`). `stable` takes all of it
  at the next release, so within a week.
- A fix that cannot wait: merge it, wait until monadOS is green, then start monadOS
  Release by hand.
- `test:host` builds and starts every host of `hosts/`, so `stable` moves only to a commit
  where they all work. What no test does is the update itself, from the release before to
  the new one.

## monadOS

- `../.github/workflows/monados.yml` runs after every merge, whatever changed (the user
  decided): no list of what can break a machine to keep right, and the runners are free
  for a public repository. The one exception is a merge that changes only
  `docs/benchmarks/` and `benchmarks/results/` (the user decided): CI writes those files
  and no machine reads them, and without it the merge of a result would measure again and
  propose another, without end. On 2026-12-17 the merges of results #104, #106 and #107
  started no run.
- It is never started by hand (the user decided): "Re-run failed jobs" repeats a red one.
- One job for each kind of test, all at once, so the name of the red one says what is
  broken (the user decided): VM (slices) runs `test:slice`, VM (hosts) `test:host`, ISO
  `test:iso` then `release:build`, and Benchmark runs the five benchmarks through
  `../.github/workflows/monados-benchmarks.yml`, which measures each and proposes its
  result. Rejected: a matrix for the long tests, which differ in files, limits, time, the
  history or a token, so it would be full of conditions; only the benchmarks share one
  reusable workflow.
- `monadOS Gate` is green only when all the others are (the user decided): one name says
  that a commit can be published (`claude_docs/topics/ci.md`, "The gates"). It stops no
  merge: a pull request is merged long before monadOS ends.
- The five benchmarks are part of the green (the user decided), so what reaches the
  machines is what was measured, dependencies included. The price: a benchmark red by
  chance keeps its commit back, security fixes included, until "Re-run failed jobs" or the
  next green commit.
- A run that started always ends, and of the merges that come meanwhile only the last one
  waits (the user decided): the changes of the others are in it, while a merge that
  stopped the run before would leave no commit green after many merges in a row. The
  price: the last merge waits for the whole run before its own; the run of 2026-12-17 on
  `9bd1732` took 46 minutes, the benchmark of the disks the longest at 42.
- VM (hosts) runs `test:host` through `../scripts/ci/raise-open-files 524288`, which
  raises the limit of open files with `sudo`, then runs the task in its place:
  `virtiofsd` shows the store to the machine that installs the host and keeps every file
  it has read open, nixpkgs alone about 96000, while a runner of GitHub allows 65536
  (counts of 2026-12-16, not taken again). `test:host` refuses a limit lower than 524288,
  the one of the PC.
- ISO keeps the files of the release for 14 days: two Sundays, so a release that failed
  can be started again.

## The ISO

- `task release:build` writes the ISO and `SHA256SUMS`. It stops when a tracked file is
  not committed, or when the ISO has 2 GiB or more, the limit of GitHub for a file of a
  release; the ISO stays under it compressed with xz (`claude_docs/code/installer.md`).
  Its last line gives the size and the margin, and the job ISO writes it in the summary of
  its run, so the margin is seen before it runs out; the last margins are in
  `claude_docs/code/installer.md`.
- The job ISO attests the ISO with `actions/attest`: a SLSA provenance that names the
  workflow, the commit and the ref, signed through Sigstore with the identity of the
  workflow. Why: GitHub signs an immutable release by itself, but that signature
  (predicate `https://in-toto.io/attestation/release/v0.2`) names the commit of the tag
  and the digests of the files, and no builder, workflow or run: it proves that the files
  did not change after they were published, not that monadOS built the ISO from that
  commit. An artifact attestation gives SLSA Build Level 2, free for a public repository.
  The first was made on 2026-12-17, for the ISO of `9bd1732`, and logged in Rekor.
- Only that job has `id-token: write` and `attestations: write`, from the
  `GITHUB_TOKEN`. Another job could sign, by the input `subject-digest` of
  `actions/attest` (`action.yml` at `1e69f48`), but it would attest the artifact that the
  job ISO uploads, so code in the job ISO decides what is attested either way. Rejected:
  the same in a reusable workflow, for SLSA Build Level 3, which restructures the
  workflows for a level that one consumer does not use; a key of ours to sign the ISO, a
  secret to keep, to renew and to lose. `tools/maps` fails when the job loses the step, or
  attests a path outside the one it uploads.
- The job ISO, as every job of monadOS Release, reads no cache and installs only the tools
  of the root, then Nix (`claude_docs/topics/ci.md`, "Which job holds which key").

## monadOS Release

- Tested once, then published (the user decided), as NixOS does with its channels:
  monadOS tests every commit that reaches `main` and keeps its ISO;
  `../.github/workflows/monados-release.yml` runs no test, and publishes a commit already
  green with the very ISO that was installed in the test. The same commit holds the same
  versions, so a second test would only add the chance of a red by accident. Rejected:
  the jobs of the release inside monadOS, one workflow doing two things, where a release
  would wait in line with the tests; a task that runs `release:build` and
  `release:publish`, which from the PC would publish an ISO that nobody has installed;
  `release-please` or `semantic-release`, since a version such as `v1.2.0` is for a
  program others depend on.
- It runs on Sunday at 20:17 and on Monday at 08:17, Europe/Zurich, and by hand. The run
  of Monday is there because the schedule of GitHub starts late or drops runs, and a
  missed Sunday would wait a week. It chooses as the run of Sunday does, so a commit that
  turned green since Sunday evening is published on Monday too, a second release within
  about 12 hours; it does nothing when `stable` is already on the last green commit. The
  cadence stays weekly.
- Choose, only on `main` of `andreaaazo/monad`, runs `scripts/release/choose`: the last
  commit of `main` green in both CI and monadOS, among their last 50 runs, and the run
  that holds its ISO. A commit that is red, still runs or was not tested does not keep
  back the one before. When `stable` is already there, Publish is skipped and nothing
  fails; when no commit is green, Choose fails.
- monadOS Release Token (`../.github/workflows/monados-release-token.yml`) takes the token
  of `monad-release` after each merge into `main` that changes `monados-release.yml` or
  itself, and publishes nothing: its one step is the one of Publish, word for word but for
  its `id`, and the action revokes the token when the job ends. A workflow of its own, so
  that no merge can ever start a release (ADR 0018, the user decided). A permission that
  the installation does not grant, or a new version of the action that breaks, turns it red
  within minutes, and its `alert` opens an issue, not at the next release as on 2026-12-19.
  Once the cause is gone, "Re-run failed jobs" proves it, for 30 days. `tools/maps`
  compares whole its trigger, its jobs, the keys of its job, its step and its environment
  with what they must be, and fails when `monados-release.yml` starts on anything but its
  schedule or by hand.
- A merge during a release changes nothing: the commit is already chosen. One release at
  a time, by the concurrency group of the workflow.
- Publish checks out the chosen commit, takes the ISO from the run that tested it, and
  runs `task release:publish` with the token of `monad-release`, from its environment.
  `release:publish` checks the files against their checksum and the commit, and the
  attestation of the ISO with `gh attestation verify`: signed by
  `.github/workflows/monados.yml`, on `refs/heads/main`, from the commit it releases, and
  not on a self-hosted runner. It stops when one does not hold. Then it creates the
  release with the `gh` of the pinned nixpkgs, 2.107.0 on 2026-12-18. The tag and the ISO
  are named after the date and the commit: `monados-20261214.7e15659d58b2`.
- When that tag already exists, by its exact name, the release is not made again, and
  `gh release verify-asset` must show that it holds the ISO just verified, or the task
  fails before `stable` moves (the user decided): a key that writes contents could have
  published another ISO under that tag first, were `all-tags` turned off. A tag with no
  release fails too, with its own message. Both fail the same way when GitHub does not
  answer, since `verify-asset` reports any error of the API as "no attestations found"
  (`pkg/cmd/release/verify-asset/verify_asset.go:165-166` of `cli/cli` at `v2.107.0`,
  read on 2026-12-18): the message says to start again before deleting anything, as the
  tag of a deleted immutable release can never be used again, and to set `all-tags` to
  Disabled before a tag is deleted, and to Active again after.
- Last, it moves `stable` to that commit through the API of GitHub, without forcing: an
  older commit is refused, and the task fails. A second attempt moves it when the first
  one stopped after the release. The first release, `monados-20261214.7e15659d58b2`,
  created `stable` on 14 December 2026, as `monad-release`.
- It stops without `GH_TOKEN`, which only the workflow has (the user decided): `gh` would
  otherwise use the login saved on the PC, and publish by accident an ISO that nobody has
  installed.
- GitHub writes what changed since the last release, from the pull requests
  (`--generate-notes`), below our text on how to check and use the ISO, which gives the
  size of the USB stick it needs and `gh attestation verify` with the flags that
  `release:publish` passes, from the one list the script keeps for both, so an ISO
  attested on another ref or commit fails for the user too. `../.github/release.yml`
  leaves out the pull requests of `monad-bench[bot]`, and groups the others by type: one
  category for each type of commitlint, features, fixes, performance and reverts first
  (the user decided, one for each type), then `dependencies`, which Renovate sets, and
  chores, which leave out that label, so that the `chore(deps)` of Renovate is listed
  under Dependencies alone, as the example of GitHub does
  (`automatically-generated-release-notes.md:95-100`), and last "Other changes" (`*`).
  GitHub groups the notes only by labels ("Labels that qualify a pull request for this
  category", `automatically-generated-release-notes.md:48` of `github/docs` at
  `92b5c4d58ad6`), so each pull request carries the label of its type, which Labels sets
  after its merge (`claude_docs/topics/ci.md`, "Labels"). The first release listed about
  50 pull requests, every update among them. Rejected: notes written by `release:publish`
  from `git log`, new code in a long script where the native file does it; git-cliff, one
  more tool.
- Two signatures, and no key to keep. GitHub signs an immutable release by itself, the
  tag, the commit and the files, which nobody can change afterwards; `verify-asset` checks
  it. The attestation of monadOS says who built the ISO. The setting of the immutable
  releases is of the repository and is on; `release:publish` fails when it is not.

## stable and the tags

- Only monadOS Release can create or move `stable`, and not the owner either (the user
  decided): `stable` must hold the very commit that was tested and put in the ISO.
  Rejected: Renovate on `stable`, which would skip the slow tests; a pull request from
  `main` to `stable`, whose squash would put there another commit than the one tested,
  with GitGuardian, which checks pull requests only, missing for good; `stable` as the
  default branch, since the rules of `main` and the schedules follow the default branch;
  a `develop` branch, or channels such as `rc` and `edge`, one more step without one more
  test; the merge queue of GitHub, for organizations only.
- Publish acts as `monad-release`, a GitHub App that writes contents and reads
  attestations, and nothing else: its token asks both, so its installation must hold both,
  or GitHub refuses the token and Publish fails before it publishes
  (`claude_docs/topics/ci/github.md`, "The GitHub Apps and their keys"). The token of the
  workflow is not used: any workflow can ask for it, on any branch.
- Two rulesets guard `stable`:
  - `stable-branch-release` forbids everybody to create or update it, but `monad-release`,
    "Exempt" in its bypass list;
  - `stable-branch` has an empty bypass list, so it holds for `monad-release` too: the
    branch is never deleted or moved back, its commits are signed and in a line, and
    `Gate` and `monadOS Gate` are green on them. So GitHub refuses a commit that failed a
    test or a benchmark, even if `choose` had a mistake (the user decided).
- `stable-branch` names the two gates, not each test, so a new benchmark or another name
  for a job changes nothing on GitHub. A new job of `monados.yml` goes in the `needs` of
  `monadOS Gate`; if it is forgotten there, `choose` still sees it, since it wants the
  whole run green.
- Those rules bind a check by its name and its app, GitHub Actions, not by its workflow
  (`available-rules-for-rulesets.md` of `github/docs`, line 185 at `1e6ab0ef577d`): a job
  named `Gate` in a workflow of any branch reports it. So they hold only while no key that
  can move `stable` can also add a workflow, and `monad-release` gets no Workflows write
  until a design binds the gates to a source that a workflow on a side branch cannot
  produce (the user decided). It does not need it to move `stable`: on 2026-12-19 its
  token, which asked contents write and attestations read only, moved it from `7e15659` to
  `d3c1e81`, past six changed workflow files (run 50422299203). They also trust every
  change that reaches `main`: `monad-deps` writes workflows and merges its own pull
  requests without a review (the user decided), and on a pull request GitHub runs its own
  workflow files; `side-branches` keeps every other key off the branch of such a pull
  request (`claude_docs/topics/ci/github.md`).
- The rules of `main` cannot be copied: the merge is a squash, so a pull request would put
  on `stable` a commit that nobody tested. The owner can still change the rules
  themselves; GitHub has no way to forbid that on a personal repository.
- The tag ruleset `all-tags` lets no key but `monad-release`, the owner included, create,
  move or delete any tag, so make any release (the user decided). Every tag, not only
  `monados-*`: GitHub attests a release made by any key, so `verify-asset`, the first
  check of the notes, would pass on a release under another tag, marked latest; and Nix
  resolves `stable` by asking GitHub for a bare name (`src/libfetchers/github.cc:412-430`
  of `NixOS/nix` at `2.35.6`), where a tag `stable` could stand. Its price: the owner sets
  it to Disabled to make or delete a tag; no other tag exists or is planned. Made on
  2026-12-17.
- While `all-tags` holds, `release:publish` does not compare the author of a release made
  before with `monad-release[bot]`, nor the commit of its tag with the one it publishes
  (the user decided on 2026-12-16): only `monad-release` makes a tag. If the ruleset is
  ever turned off for long, `/implementa` adds that check.

## How a machine gets a release

- A machine updates when its user runs `nh os switch`, from
  `github:andreaaazo/monad/stable?dir=monados` (`claude_docs/code/modules/nix.md`), and
  rolls back by booting one of the last three versions that the menu of GRUB keeps
  (`claude_docs/code/modules/boot.md`). So a merge reaches a machine within about a week,
  once monadOS is green and monadOS Release has run.

## Open points

- Not yet tried: the check of a release already published by `release:publish`
  (`gh release verify-asset`), which runs only when a release stopped before `stable`
  moved. The check of the attestation and the notes of `../.github/release.yml` ran on
  2026-12-19 (run 50422299203). No test fails when a check is taken out of
  `release:publish`: a test of a Bash script with a stub `gh` would be a new level of
  test, a decision with its ADR (principle 13, `claude_docs/code/tests.md`).
- A key of `monad-release` renewed, or a permission taken away from its installation,
  changes no file, so monadOS Release Token does not run: the next release shows it, or
  "Re-run all jobs" on its last run, within 30 days.
- Not tried: the move of `stable` to a commit whose workflows `main` has changed since. On
  2026-12-19 those of `d3c1e81` were still the ones of `main`, and for the OAuth scope
  `workflow` GitHub lets a file pass only "if the same file (with both the same path and
  contents) exists on another branch" (`scopes-for-oauth-apps.md:77` of `github/docs` at
  `92b5c4d58ad6`); that an App follows the same rule is inferred. If GitHub refuses, the
  release is published, stops before `stable`, and its `alert` opens an issue; then
  `monad-release` still gets no Workflows write, and a design by `/progetta` at the full
  level comes first (the user decided). The candidates named, not weighed: a rule "Require
  deployments to succeed" on `stable`; a GitHub App that only writes checks, as the source
  of `monadOS Gate`; a check on each machine, before `nh os switch`, that `stable` is the
  commit of an attested release.
- The ISO grows towards 2 GiB: 80 MiB left on 2026-12-17. The next step is to measure in
  CI the filter `-Xbcj x86` of xz, which keeps one offline ISO; only if that is not
  enough, the ISO in two files of the release.
- `monad-release`, its environment and the rulesets of `stable` were made by hand on
  GitHub, by the owner; `../.github/settings.json` records them. Settings checks every day
  that GitHub still holds them, but for the bypass lists, who may move `stable` or make a
  tag, which only the owner's `task settings:check` sees.
- GitHub promises 14 GB of disk to a runner and usually gives more; the build and the test
  take about 20 (not measured again on 2026-12-18).
