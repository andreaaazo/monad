<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# From a merge to the machines

- Budget: 2500 words (the user decided, 2026-12-19)

How a commit of `main` becomes a release and reaches the machines: monadOS, monadOS
Release, the branch `stable`, the tags and the attestation of the ISO. What each script
of `scripts/release/` does: `claude_docs/code/scripts.md`; the benchmarks:
`claude_docs/code/benchmarks.md`; what holds for every workflow:
`claude_docs/topics/ci.md`.

## The three speeds

Three speeds, so each new test has its place (the user decided):

| Workflow | When | What it stops when it is red |
| --- | --- | --- |
| CI | every pull request, and after every merge | the merge into `main`, and `stable` |
| monadOS | after every merge | `stable`, which moves only to a commit green in both |
| monadOS Release | Sunday evening, again Monday morning, and by hand | nothing: it publishes, and `stable` stays where it is |

- One rule says where a test goes: without a virtual machine in CI, with one in monadOS
  (the user decided). A test of a slice also runs in CI, on the pull request that changes
  it (`claude_docs/topics/ci/slices.md`). The price: a fault only the others show can enter
  `main`. Rejected: all on each pull request, or in `task verify`.
- `stable` is the branch the machines update from: a pointer to the last release, on
  which nobody works. Work goes on a short branch and into `main`.
- Renovate updates `main` only (`claude_docs/topics/ci/renovate.md`); `stable` takes all
  of it at the next release.
- A fix that cannot wait: merge it, wait until monadOS is green, then start monadOS
  Release by hand.
- `test:host` starts every host of `hosts/`, so `stable` moves only to a commit where they
  all work; no test does the update itself, from one release to the next.

## monadOS

- `../.github/workflows/monados.yml` runs after every merge, whatever changed (the user
  decided): no list of what can break a machine to keep right.
- The one exception is a merge that changes only `docs/benchmarks/` and
  `benchmarks/results/` (the user decided): CI writes those files, and the merge of a
  result would otherwise measure again and propose another, without end.
- It is never started by hand (the user decided): "Re-run failed jobs" repeats a red one.
- One job for each kind of test, all at once, so the name of the red one says what is
  broken (the user decided): VM (slices) runs `test:slice`, VM (hosts) `test:host`, ISO
  `test:iso` then `release:build`.
- VM (slices) is one job for each test, as `VM (slices) (boot)`, from the list the flake
  gives (the user decided, ADR 0056): a new test changes no workflow, and "Re-run failed
  jobs" repeats the red one alone.
- Each has 60 minutes, over the longest `globalTimeout`, the 40 of `boot`; nothing checks
  it.
- No job of monadOS reads the cache or installs the tools of a module, since its green
  moves `stable` (the user decided, ADR 0057).
- Benchmark runs the five benchmarks through
  `../.github/workflows/monados-benchmarks.yml`, which measures each and proposes its
  result. Rejected: one matrix for all the long tests, full of conditions.
- `monadOS Gate` is green only when all the others are (the user decided): one name says
  that a commit can be published (`claude_docs/topics/ci.md`, "The gates"). It stops no
  merge.
- The five benchmarks are part of the green (the user decided), so what reaches the
  machines is what was measured. The price: one red by chance keeps its commit back,
  security fixes included, until "Re-run failed jobs".
- A run that started always ends, and of the merges that come meanwhile only the last one
  waits (the user decided): stopping a run at each merge could leave no commit green. A
  run takes about 46 minutes.
- VM (hosts) runs `test:host` through `../scripts/ci/raise-open-files 524288`, with
  `sudo`: `virtiofsd` keeps open every file of the store it has read, more than the 65536
  of a runner. `test:host` refuses a lower limit.
- ISO keeps the files of the release for 14 days: two Sundays, so a release that failed
  can be started again.

## The ISO

- `task release:build` writes the ISO and `SHA256SUMS`. It stops when a tracked file is
  not committed, or when the ISO has 2 GiB or more, the limit of GitHub for a file of a
  release (`claude_docs/code/installer.md`).
- Its last line gives the size and the margin, which the job ISO writes in the summary of
  its run, so the margin is seen before it runs out.
- The job ISO attests the ISO with `actions/attest`: a SLSA provenance, Build Level 2,
  that names the workflow, the commit and the ref, signed through Sigstore.
- The signature GitHub gives an immutable release proves that the files did not change
  after they were published, not that monadOS built the ISO from that commit.
- `tools/maps` fails when the job ISO loses the step, or attests a path outside the one
  it uploads.
- Rejected: a reusable workflow for SLSA Build Level 3, a level one consumer does not
  use; a key of ours to sign the ISO, a secret to keep, to renew and to lose.

## monadOS Release

- Tested once, then published (the user decided), as NixOS does with its channels:
  `../.github/workflows/monados-release.yml` runs no test, and publishes a commit already
  green with the very ISO that was installed in the test.
- Rejected: the jobs of the release inside monadOS; a task that runs `release:build` and
  `release:publish`, which from the PC would publish an ISO nobody has installed;
  `release-please` or `semantic-release`, for a program others depend on.
- It runs on Sunday at 20:17 and on Monday at 08:17, Europe/Zurich, and by hand: the
  schedule of GitHub drops runs. Monday chooses as Sunday does, and does nothing when
  `stable` is already on the last green commit.
- Choose, only on `main` of `andreaaazo/monad`, runs `scripts/release/choose`: the last
  commit of `main` green in both CI and monadOS, among their last 50 runs, and the run
  that holds its ISO.
- A commit that is red, still runs or was not tested does not keep back the one before.
  When `stable` is already there, Publish is skipped; when no commit is green, Choose
  fails.
- monadOS Release Token (`../.github/workflows/monados-release-token.yml`) takes the token
  of `monad-release` after each merge into `main` that changes `monados-release.yml` or
  itself, and publishes nothing: its one step is the one of Publish, but for its `id`.
- It is a workflow of its own, so that no merge can ever start a release (ADR 0018, the
  user decided).
- A permission the installation does not grant, or a broken new version of the action,
  turns it red within minutes, and its `alert` opens an issue; once the cause is gone,
  "Re-run failed jobs" proves it, for 30 days.
- `tools/maps` compares its trigger, jobs, keys, step and environment with what they must
  be, and fails when `monados-release.yml` starts on anything but its schedule or by hand.
- One release at a time, by the concurrency group of the workflow; a merge meanwhile
  changes nothing, since the commit is already chosen.
- Publish checks out the chosen commit, takes the ISO from the run that tested it, and
  runs `task release:publish` with the token of `monad-release`, from its environment.
- `release:publish` checks the files against their checksum and the commit, and the
  attestation with `gh attestation verify`: signed by `.github/workflows/monados.yml`, on
  `refs/heads/main`, from the commit it releases, and not on a self-hosted runner.
- Then it creates the release with the `gh` of the pinned nixpkgs. The tag and the ISO
  are named after the date and the commit: `monados-20261214.7e15659d58b2`.
- When that tag exists, the release is not made again, and `gh release verify-asset`
  must show that it holds the ISO just verified, or the task fails before `stable` moves
  (the user decided); a tag with no release fails too.
- Both fail the same way when GitHub does not answer: `verify-asset` reports any error of
  the API as "no attestations found" (pinned source, `verify_asset.go`). So start again
  before deleting anything.
- The tag of a deleted immutable release can never be used again; a tag is deleted only
  with `all-tags` set to Disabled, and to Active again after.
- Last, it moves `stable` to that commit through the API of GitHub, without forcing: an
  older commit is refused, and the task fails. A second attempt moves it when the first
  stopped after the release.
- It stops without `GH_TOKEN`, which only the workflow has (the user decided): `gh` would
  otherwise use the login saved on the PC, and publish an ISO that nobody has installed.
- GitHub writes what changed since the last release (`--generate-notes`), below our link
  to `installer/README.md` at the tag (ADR 0067). No test holds that link.
- `../.github/release.yml` leaves out the pull requests of `monad-bench[bot]` and groups
  the others by type: one category for each type of commitlint (the user decided, one for
  each type), then `dependencies`, chores without that label, and "Other changes".
- GitHub groups only by labels, which Labels sets on each merged pull request
  (`claude_docs/topics/ci.md`, "Labels"). Rejected: notes written by `release:publish`
  from `git log`; git-cliff, one more tool.
- `release:publish` fails when the immutable releases of the repository are off: with
  them and the attestation, two signatures and no key to keep.

## stable and the tags

- Only monadOS Release can create or move `stable`, and not the owner either (the user
  decided): `stable` must hold the very commit that was tested and put in the ISO.
- Rejected: Renovate on `stable`; a pull request from `main` to `stable`, whose squash
  would put there another commit than the one tested; `stable` as the default branch; a
  `develop` branch or channels; the merge queue of GitHub, for organizations only.
- Publish acts as `monad-release`, a GitHub App that writes contents and reads
  attestations, and nothing else: its token asks both, so its installation must hold both
  (`claude_docs/topics/ci/github.md`, "The GitHub Apps and their keys").
- The token of the workflow is not used: any workflow can ask for it, on any branch.
- Two rulesets guard `stable`. `stable-branch-release` forbids everybody to create or
  update it, but `monad-release`, "Exempt" in its bypass list.
- `stable-branch` has an empty bypass list, so it holds for `monad-release` too: the
  branch is never deleted or moved back, its commits are signed and in a line, and `Gate`
  and `monadOS Gate` are green on them.
- So GitHub refuses a commit that failed a test or a benchmark, even if `choose` had a
  mistake (the user decided).
- `stable-branch` names the two gates, not each test, so a new or renamed job changes
  nothing on GitHub. A new job of `monados.yml` goes in the `needs` of `monadOS Gate`; if
  forgotten, `choose` still wants the whole run green.
- Those rules bind a check by its name and its app, GitHub Actions, not by its workflow
  (`available-rules-for-rulesets.md` of `github/docs`): a job named `Gate` in a workflow
  of any branch reports it.
- So they hold only while no key that can move `stable` can add a workflow:
  `monad-release` gets no Workflows write until a design binds the gates to a source a
  side branch cannot produce (the user decided).
- It does not need it to move `stable`: its token moved it past six changed workflow
  files (trial).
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
- Every tag, not only `monados-*`: `verify-asset` would pass on a release under another
  tag, marked latest, and Nix resolves `stable` by a bare name, where a tag `stable`
  could stand (pinned source, `github.cc` of Nix).
- While `all-tags` holds, `release:publish` does not compare the author of a release made
  before with `monad-release[bot]`, nor the commit of its tag with the one it publishes
  (the user decided on 2026-12-16).
- If the ruleset is ever turned off for long, `/implementa` adds that check.

## How a machine gets a release

- A machine updates when its user runs `nh os switch`, from
  `github:andreaaazo/monad/stable?dir=monados` (`claude_docs/code/modules/nix.md`), so a
  merge reaches it within about a week.
- It rolls back by booting one of the last three versions that the menu of GRUB keeps
  (`claude_docs/code/modules/boot.md`).

## Open points

- Not yet seen on GitHub: the split of VM (slices), and its jobs beside the others of a
  merge, 20 at once, the limit of the Free plan (ADR 0056).
- Not yet tried: the check of a release already published by `release:publish`
  (`gh release verify-asset`), which runs only when a release stopped before `stable`
  moved.
- No test fails when a check is taken out of `release:publish`: a test of a Bash script
  with a stub `gh` would be a new level of test, a decision with its ADR (principle 13,
  `claude_docs/code/tests.md`).
- A key of `monad-release` renewed, or a permission taken away from its installation,
  changes no file, so monadOS Release Token does not run: the next release shows it, or
  "Re-run all jobs" on its last run, within 30 days.
- GitHub refuses a release on a commit whose workflows `main` has changed since, without
  Workflows write (`rest/releases`); one passed on 2026-12-21, its file the same on `stable`
  (inferred why). If GitHub refuses, a newer green commit goes.
- Then `monad-release` still gets no Workflows write, and a design by `/progetta` at the
  full level comes first (the user decided).
- Its candidates, not weighed: a rule "Require deployments to succeed" on `stable`; a
  GitHub App that only writes checks, as the source of `monadOS Gate`; a check on each
  machine, before `nh os switch`, that `stable` is an attested release.
- With kitty the ISO passes 2 GiB by about 97 MiB (measured apart, ADR
  0064), so `release:build` stops and `stable` stays. The user accepted it (2026-12-23):
  the ISO leaves the release (ADR 0066, not yet built).
- The link of `installer/README.md` to `stable` is dead until a release holds that page.
- `monad-release`, its environment and the rulesets of `stable` were made by hand on
  GitHub; `../.github/settings.json` records them. Settings checks them every day, but
  for the bypass lists, which only the owner's `task settings:check` sees.
- GitHub promises 14 GB of disk to a runner and usually gives more; the build and the test
  take about 20 (not verified).
