<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# From a change to the machines

In line with: e07aa6a

## The three speeds

- Three speeds, so each new test has its place (the user decided):

  | Workflow | When | What it stops when it is red |
  | --- | --- | --- |
  | CI | every pull request, and after every merge | the merge into `main`, and `stable` |
  | monadOS | after every merge | `stable`, which moves to the last green commit |
  | monadOS Release | on Sunday evening, again on Monday morning, and by hand | nothing: it publishes, and `stable` stays where it is |

- In a pull request a new push stops the CI of the one before. On `main` each commit has
  a CI of its own, which nothing stops (the user decided): `stable` wants `Gate` green
  on the very commit that is released, and not on the last one.
- One rule says where a test goes: without a virtual machine in CI, with one in
  monadOS (the user decided). nixpkgs does the same: its pull requests run no
  test of NixOS, and `nixos-unstable` moves only after them. The price: a fault that
  only a virtual machine shows can enter `main`. It is seen after the merge, and
  `stable` does not move.
- `stable` is the branch the machines update from. It is a pointer to the last
  release and nobody works on it, as `nixos-unstable` of nixpkgs, which moves only
  after the tests of NixOS. Work still goes on a short branch and into `main`.
- Renovate updates `main` only. It waits 7 days before it takes a new version of a
  tool or of an action. It does not wait for nixpkgs, because `nixos-unstable` is
  already tested. Then `stable` takes all of it at the next release, so within a
  week.
- A fix that cannot wait: merge it, wait until monadOS is green, then start monadOS
  Release by hand.
- `test:host` builds and starts every host of `hosts/`, so `stable` moves only to a
  commit where they all work. What no test does is the update itself, from the
  release before to the new one.
- The map of every workflow is in `CONTRIBUTING.md`, next to the one of the commands.
  Both are drawn from the workflows and the Taskfiles by `tools/maps`: `task docs` of
  the root writes them, and its `task check` fails when one is not in line (the user
  decided). So a new task or a new workflow needs that command too.

## The release of the ISO

- Tested once, then published (the user decided), as NixOS does with its channels.
  `.github/workflows/monados.yml`, named monadOS, tests every commit that reaches `main`
  and keeps its ISO. `.github/workflows/monados-release.yml`, named monadOS Release, runs
  no test: on Sunday evening, or by hand, it publishes a commit that is already green,
  with the very ISO that was installed in the test. The same commit holds the same
  versions, so a second test would only add the chance of a red by accident.
- It runs again on Monday at 08:17 (ADR 0071): the schedule of GitHub starts late or
  drops runs, and a missed Sunday would wait a week. It chooses as the run of Sunday
  does, so a commit that turned green since Sunday evening is published on Monday
  morning too, a second release within about 12 hours (ADR 0071, "Consequences"); it
  does nothing when `stable` is already on the last green commit
  (`scripts/release/choose`). The cadence stays weekly (ADR 0041), with that second
  release in some weeks.
- monadOS has one job for each kind of test, all at once: the name of the red one says
  what is broken. They are "VM (slices)", "VM (hosts)", "ISO" and the five benchmarks.
  They only read, but the job ISO, which signs the attestation of the ISO, and the job of
  each benchmark that proposes its result, which holds the key of `monad-bench`; the job
  `alert` writes issues. It is never started by hand (the user decided): "Re-run failed
  jobs" repeats a red one.
- "monadOS Gate" is green only when all the others are (the user decided), as `Gate` does
  for CI: one name says that a commit can be published. It has a name of its own, because
  GitHub knows a required check by its name only. It stops no merge: a pull request is
  merged long before monadOS ends.
- It runs after every merge, whatever changed (the user decided): no list of what can
  break a machine to keep right. The runners are free for a public repository. The one
  exception is a merge that changes only `docs/benchmarks/` and `benchmarks/results/`
  (the user decided): CI writes those files and no machine reads them. Without it the
  merge of a result would measure again and propose another one, without end.
- A run that started always ends, and of the merges that come meanwhile only the last
  one waits (the user decided): the changes of the others are in it. If a merge stopped
  the run before, many merges in a row would leave no commit green. The price: the last
  merge can wait for the whole run before its own, about 45 minutes.
- The job of the ISO keeps the files of the release for 14 days: two Sundays, so a
  release that failed can be started again.
- `scripts/release/choose` gives monadOS Release the last commit of `main` where both CI
  and monadOS are green, and the run that has its ISO. It is not always the last commit
  of `main`: one that is red, still runs or was not tested does not keep back the one
  before. When `stable` is already there, the rest is skipped and nothing fails. When no
  commit is green, it fails.
- A merge during a release changes nothing: the commit is already chosen. One release at
  a time.
- The five benchmarks are part of the green (the user decided), so what reaches the
  machines is what was measured, dependencies included. The price: a benchmark that is
  red by chance keeps its commit back, security fixes included, until "Re-run failed
  jobs" or the next green commit.
- The job of `test:host` runs it through the root `scripts/ci/raise-open-files`, which
  raises the limit of open files with sudo, then runs the task in its place. `virtiofsd`
  shows the store to the machine that installs the host, and keeps every file it has
  read open: nixpkgs alone has 96000, and a runner of GitHub allows 65536. `test:host`
  refuses a limit lower than the one of the PC, 524288.
- `task release:build` writes the ISO and `SHA256SUMS`. It stops when a tracked
  file is not committed, or when the ISO has 2 GiB or more, the limit of GitHub for
  a file of a release. The ISO of 14 December had 82 MiB left. Its last line gives the
  size, rounded up to the MiB, and the margin; the job ISO writes it in the summary of
  its run, so the margin is seen before it runs out (ADR 0071).
- The job ISO attests the ISO with `actions/attest` (ADR 0073): a SLSA provenance that
  names the workflow, the commit and the ref, signed through Sigstore with the identity
  of the workflow. Only that job has `id-token: write` and `attestations: write`, from
  the `GITHUB_TOKEN`: an exception to ADR 0027. Another job could sign, by the input
  `subject-digest` of `actions/attest` (`action.yml` at `1e69f48`), but it would attest
  the artifact that the job ISO uploads, so code in the job ISO decides what is attested
  either way; the isolation that changes this, SLSA Build Level 3, ADR 0073 rejected.
  `tools/maps` fails when the job loses that step, or attests a path outside the one it
  uploads (ADR 0101).
- The job ISO and every job of monadOS Release read no cache (`cache-mode: none`, ADR
  0094): the tools that build, sign and publish come from their locks, not from what
  another job on `main` left in the cache, so each installs them cold. The job ISO, as
  Publish, installs only the tools of the root, then Nix (`modules: false`, ADR 0107):
  any of its steps can ask for the token that signs the attestation, and `test:iso` and
  `release:build` need only Nix and git. So the cold install costs less than the 50
  seconds that ADR 0094 counted for the tools of every module; not measured.
- When monadOS Release fails, its job `alert` opens an issue with the label `red`, or
  comments on the open one (ADR 0101), as monadOS does after its gate.
- `task release:publish` checks the files against their checksum and the commit, and
  the attestation of the ISO with `gh attestation verify`: signed by
  `.github/workflows/monados.yml`, on `refs/heads/main`, from the commit it releases,
  and not on a self-hosted runner. It stops when one does not hold. Then it creates the
  release with the `gh` of the pinned nixpkgs. The tag and the ISO
  are named after the date and the commit: `monados-20261214.5127031a2b3c`. When that
  tag already exists, by its exact name, the release is not made again, and
  `gh release verify-asset` must show that it holds the ISO just verified, or the task
  fails before `stable` moves (ADR 0106): a key that writes contents could have
  published another ISO under that tag first, while the ruleset `all-tags` is not made
  or is turned off. A tag with no release fails too, with its
  own message. Both fail the same way when GitHub does not answer, since `verify-asset`
  reports an error of the API as "no attestations found" (`verify_asset.go` of
  `cli/cli` at `v2.106.1`): the message says to start again before deleting anything,
  as the tag of a deleted immutable release can never be used again. The message of a
  tag with no release, and the row of Publish in `CONTRIBUTING.md`, also say to set the
  ruleset `all-tags` to Disabled before the tag is deleted, and to Active again after:
  its rule on deletions holds for the owner too (ADR 0106).
- Last, it moves the branch `stable` to that commit, through the API of GitHub and
  without forcing: an older commit is refused, and the task fails. A second attempt
  moves it when the first one stopped after the release. The first release,
  `monados-20261214.7e15659d58b2`, created `stable` on 14 December 2026, as
  `monad-release`; `stable-branch` names `Gate` and `monadOS Gate` (both read with
  `gh api` on 2026-12-16).
- Only monadOS Release can create or move `stable`, and not the owner either (the user
  decided). The job that publishes acts as `monad-release`, a GitHub App of its own
  that can write contents and read attestations, and nothing else: its token asks both,
  so the App must hold both. The tag ruleset `all-tags`, once the owner makes it, lets
  no other key, the owner included, create, move or delete any tag, so any release (ADR
  0106, the user decided): include `~ALL`, the rules "Restrict creations", "Restrict updates" and
  "Restrict deletions", `monad-release` "Exempt" in its bypass list. Every tag, not only
  `monados-*`: GitHub attests a release made by any key, so `verify-asset`, the first
  check of the notes, would pass on a release under another tag, marked latest; and Nix
  resolves `stable` by asking GitHub for a bare name (`src/libfetchers/github.cc:412-430`
  of `NixOS/nix` at `2.35.6`), where a tag `stable` could stand. Two rulesets of the
  repository guard the branch:
  - `stable-branch-release` forbids everybody to create or update the branch, except
    `monad-release`, "Exempt" in its bypass list;
  - `stable-branch` has an empty bypass list, so it holds for `monad-release` too: the
    branch is never deleted or moved back, its commits are signed and in a line, and
    `Gate` and `monadOS Gate` are green on them. So GitHub refuses a commit that failed a
    test or a benchmark, even if `choose` had a mistake (the user decided).

  The second one names the two gates and not each test, so a new benchmark or another name
  for a job changes nothing on GitHub. A new job of `monados.yml` goes in the `needs` of
  `monadOS Gate`. If it is forgotten there, `choose` still sees it, because it wants the
  whole run green. A job that is skipped counts as green for a ruleset, and as red for the
  gate.

  Those rules bind a check by its name and its app, GitHub Actions, and not by its
  workflow (`github/docs`, `available-rules-for-rulesets.md`, line 185 at
  `1e6ab0ef577d`): a job named `Gate` in a workflow of any branch reports it. So they hold
  only while no key that can move `stable` can also add a workflow, and `monad-release`
  gets no Workflows write until a design binds the gates to a source that a workflow on
  a side branch cannot produce (ADR 0102). They also trust every change that reaches
  `main`: `monad-deps` writes workflows and merges its own pull requests without a review
  (ADR 0027, the user decided), and on a pull request GitHub runs its own workflow files.
  Once the owner makes the ruleset `side-branches`, no other key can push to the branch
  of such a pull request: it lets only the two bots and the owner create or update a
  branch other than `main` and `stable` (ADR 0105, `claude_docs/topics/ci/github.md`);
  until then any key that writes contents can.

  The rules of `main` cannot be copied: a pull request would put on `stable` a commit
  that nobody tested, because the merge is a squash, and GitGuardian checks pull
  requests only, so it would be missing for good. The token of the workflow is not
  used: any workflow can ask for it, on any branch. The owner can still change the
  rules themselves; GitHub has no way to forbid that on a personal repository.
- It stops without `GH_TOKEN`, which only the workflow has. `gh` would otherwise use
  the login saved on the PC, and publish by accident an ISO that nobody has
  installed (the user decided).
- GitHub writes what changed since the last release, from the pull requests
  (`--generate-notes`), below our text on how to check and use the ISO, which gives the
  size of the USB stick it needs, and `gh attestation verify` with the flags and the
  commit that `release:publish` passes, from the one list the script keeps for both, so
  an ISO attested on another ref or commit fails for the user too.
  `.github/release.yml` leaves out the pull requests of `monad-bench[bot]`, and groups
  those with the label `dependencies`, which Renovate sets, under "Dependencies"
  (ADR 0071). The first release listed about 50 pull requests, every update among them.
- Two signatures, and no key to keep. GitHub signs an immutable release by itself: the
  tag, the commit and the files, which nobody can change afterwards;
  `gh release verify-asset` checks it. Read on the release of 14 December, it names no
  builder, so it proves the files did not change, not who built them: the attestation
  of monadOS does (ADR 0073). The setting of the immutable releases is of the
  repository and is on; `release:publish` fails when it is not.

## Open points

- Not yet tried: the attestation, its check and the check of a release already
  published, which only a run of monadOS and of monadOS Release shows; the release notes
  of `.github/release.yml`; the line of the size in the summary. No test fails when the
  check of the attestation or of the asset is taken out of `release:publish`: a test of
  a Bash script with a stub `gh` would be a new level of test, a decision with its ADR
  (principle 13, `claude_docs/code/tests.md`). Until a commit after the merge of the
  attestation is green in CI and monadOS, `choose` can pick an older green commit, whose
  own `release:publish` releases its ISO with neither check.
- Not checked: who made a release already published, and the commit under its tag.
  `verify-asset` proves only that the release holds the attested ISO, and its
  attestation names no author, so a release made first by another key with that ISO,
  its own notes, other assets or another commit under the tag, passes; only the ruleset
  stops it. `release:publish` does not compare the author with `monad-release[bot]`, nor
  the commit of the tag with the one it publishes, while the ruleset holds; `/implementa`
  adds that check if the ruleset is ever turned off for long (the user decided on
  2026-12-16, ADR 0106).
- Not yet made: the ruleset `all-tags`, which lets only `monad-release` create, update
  or delete any tag; the owner makes it on GitHub (the user decided on 2026-12-16, ADR
  0106), by the steps of
  `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, and
  `task settings` records it. Until it exists, any key that writes contents
  (`monad-deps`, `monad-bench`, and `monad-settings` until the owner drops its Contents
  write, ADR 0109) can create a tag and a release under any name: `release:publish`
  stops rather than move `stable` past another ISO under its own tag, and nothing stops
  a release under another tag.
- The ISO grows towards 2 GiB. The next step is to measure in CI the filter
  `-Xbcj x86` of xz, which stays within ADR 0054; only if that is not enough, the ISO in
  two files of the release.
- Not verified: whether GitHub lets `monad-release`, which has no Workflows permission,
  move `stable` past a change to a workflow. "Update a reference" takes either Contents
  write, or Contents and Workflows write (`github/docs`,
  `src/rest/data/fpt-2026-03-10/git.json` at `59e1cdd2c227`, the latest on 2026-12-16),
  and does not say when; no run of the release has failed on it. `stable` is at
  `7e15659`, and on 2026-12-16 `choose` gave `e3b73c9`, past the change to
  `renovate.yml` of #80: so the run of Sunday 2026-12-20 tries the move, whether `e81ae00`
  is merged or not. The owner probes it before, with a token that cannot write
  workflows (ADR 0102; the steps are in
  `claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`); without
  the probe, that run is the trial.
  Accepted: this point goes. Refused: `monad-release` still gets no Workflows write, a
  design by `/progetta` at the full level comes first, and until it lands `stable` stays
  behind after each change to a workflow.
- `monad-release`, its environment and the two rulesets of `stable` were made by hand on
  GitHub, by the user; `.github/settings.json` records them. Settings checks every day
  that GitHub still holds them, but for the bypass list of `stable-branch-release`, who
  may move `stable`, which only the owner's `task settings:check` sees (ADR 0108).
- GitHub promises 14 GB of disk to a runner
  and usually gives more; the build and the test take about 20.
