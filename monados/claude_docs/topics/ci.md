<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# CI

- Budget: 2200 words (the user decided, 2026-12-19)

The pipeline of the repo on a pull request and after each merge: its workflows, how a job
is set up, which job holds which key, and the architecture every workflow keeps. Its parts:

- `claude_docs/topics/ci/checks.md`: what the root `task check` runs on the whole repo;
- `claude_docs/topics/ci/slices.md`: the tests of the slices a pull request changes;
- `claude_docs/topics/ci/alerts.md`: how a red workflow reaches the owner;
- `claude_docs/topics/ci/renovate.md`: how Renovate keeps every pin up to date;
- `claude_docs/topics/ci/github.md`: the settings of the repository on GitHub, its
  rulesets, environments and GitHub Apps.

From a merge to the machines, monadOS and monadOS Release: `claude_docs/topics/release.md`.

## The workflows

- Eight files in `../.github/workflows/`: CI, on every pull request into `main` and after
  each merge; monadOS, monadOS Benchmarks, monadOS Release and monadOS Release Token
  (`claude_docs/topics/release.md`); Labels, below; Renovate and Settings, in their parts.
- Their map is in "How CI Works" of `../CONTRIBUTING.md`, drawn by `../tools/maps/`.
- CI runs the four tasks of the root `task verify`, one job each: Checks, Commits,
  Lockfiles and Test. Commits also runs `task lint:title`, which needs the title.
- A pull request runs CI again when its title or its body is edited (`edited`), so a title
  fixed there is linted again.
- A new push to a pull request cancels the CI of the one before. On `main` each commit
  has its own group, which nothing cancels (the user decided): the ruleset of `stable`
  wants `Gate` green on the commit released.

## The gates

- `Gate` in CI and `monadOS Gate` in monadOS need every other job of their workflow but
  `alert`, run `always()`, and fail unless each one succeeded.
- Only the gate catches a skipped job: a ruleset counts it as passed
  (`skipped-job-status-checks-passing.md` of `github/docs`).
- A gate is no check of the pull request until the jobs it needs end: a merge right after
  `gh pr checks --required --watch` is refused as `BLOCKED`. `gh pr merge --auto`, which
  the repository allows, waits for it.
- The rulesets name the gates, not each job: a new or renamed job changes only the `needs`
  of the gate, which `tools/maps` checks.
- monadOS Release, monadOS Release Token, Labels, Renovate and Settings have no gate, since
  no ruleset requires them: their `alert` needs every other job.

## The setup of a job

- Every job that runs a task prepares itself with `../.github/actions/setup`: mise, the
  cache, the tools of the root (`task`, `gh`, `jq`), then the tools of every module unless
  `modules: false`, and Nix unless `nix: false`, with KVM when `kvm: true`.
- The automatic installs of mise are off, so a tool the setup did not install fails
  instead of being fetched; Nix is not installed as a trusted user.
- mise is installed by `../scripts/ci/install-mise`, pinned by version and sha256, and the
  cache keyed by `../scripts/ci/cache-key` (the user decided): `jdx/mise-action` is not
  proposed again.
- Five kinds of job run no setup: the gates, which run only `exit 1`; Take the token,
  which runs one action; Renovate, which runs its image; Choose and Propose, which run the
  `gh` of the runner ("Open points").
- What only one workflow does stays in that workflow, not in an action (the user
  decided): the setup is the one action, since every job needs it.
- Every checkout passes `persist-credentials: false`, so no later step finds the token in
  `.git/config` (zizmor's audit `artipacked`).

## The cache

- Its key is the sha256 that `cache-key` prints, of `install-mise` and of every
  `mise.toml`, `mise.lock` and dependency lock that Git tracks; it holds `~/.ci` and the
  data of mise.
- Only Checks, Commits, Lockfiles and Test restore it; only `main` saves it, on a miss: the
  entries of pull requests passed the 10 GB of GitHub.
- A pull request that changes a file of mise installs its tools cold, about 70 seconds
  instead of 20. Rejected: a larger cache, which costs money.
- A job that writes or holds a key, tests the slices or is in monadOS reads none:
  `cache-mode: none` takes it from its token, or a tool planted there by a job on `main`
  would run beside the key, or turn green what `stable` takes (ADR 0057). Its setup takes 8
  seconds, not 25.
- Rejected: an input of the setup that skips the restore, since the token keeps its
  access; a key for each job, since `main` still writes every key; no cache in CI, 50
  seconds more a job.
- The pinned `actions/cache` does not read the mode: GitHub refuses it, and it logs one
  warning, `Failed to restore: ... cache read denied`, then goes on.

## Which job holds which key

| Job, workflow | Credential |
| --- | --- |
| Checks, Commits, Lockfiles, Test (CI); List the slices, VM (slices) (both); VM (hosts), each Measure (monadOS) | the `GITHUB_TOKEN`, read only |
| Choose (monadOS Release) | the `GITHUB_TOKEN`, with `actions: read` for the runs of monadOS and their ISO |
| each `alert` | the `GITHUB_TOKEN`, with `actions: read` for the failed jobs and `issues: write` |
| Label the merged pull request (Labels) | the `GITHUB_TOKEN`, with `pull-requests: write`, to add a label |
| ISO (monadOS) | `id-token: write` and `attestations: write`, to sign the attestation of the ISO |
| Propose the result (monadOS Benchmarks) | the token of `monad-bench`: contents and pull requests |
| Renovate | the token of `monad-deps`, workflows write among its permissions |
| Compare (Settings) | the token of `monad-settings`, which only reads |
| Publish (monadOS Release) | the token of `monad-release`: contents write, attestations read |
| Take the token (monadOS Release Token) | the same, which the action revokes when the job ends |

- Every workflow asks only to read at its top; a job asks what it writes.
- A job that writes uses the token of its own GitHub App, whose key is a secret of an
  environment that only `main` may use (the user decided): a workflow changed on another
  branch cannot read it (`claude_docs/topics/ci/github.md`).
- Rejected: the `GITHUB_TOKEN` for the pull requests of the results, on which CI would
  wait for an approval; `monad-deps` for the results too, whose key can also change the
  workflows.
- Three exceptions write with the `GITHUB_TOKEN`: each `alert`
  (`claude_docs/topics/ci/alerts.md`); ISO, which signs with the identity of the workflow
  (`claude_docs/topics/release.md`); and Label, below.
- Label only adds a label and runs only after a merge into `main`, and so needs no key to
  keep (the user decided, ADR 0021).
- Any code in a job can read its key: a runner of GitHub has passwordless `sudo`
  (`github-hosted-runners.md` and `secure-use.md` of `github/docs`). So each job that
  writes or holds a key passes `modules: false`.
- Beside its key run only mise, the `task`, `gh` and `jq` of the root, and, for Publish
  and ISO, Nix. Renovate, Propose and Take the token run no setup: the code of others
  beside their keys is the job itself.
- Publish runs the setup action of the commit it publishes, so a change to the setup
  reaches Publish only with the first release of a commit that holds it.

## Labels

- Labels (`../.github/workflows/labels.yml`) runs after each push to `main`, for the notes
  of the next release (`claude_docs/topics/release.md`): `../scripts/ci/label` takes the
  pull request from the ` (#N)` of the squash header, and adds the label of its type.
- The type is read from its title by `../tools/commits/scripts/type`, the parse of
  `task lint:title`, called by its path: the root composes the modules, and `type` needs
  none of the tools of its own, which this job does not install.
- It reads the title, not the header: `squash_merge_commit_title` is `COMMIT_OR_PR_TITLE`
  in `../.github/settings.json`, so the header of a single commit may be its own.
- It writes with the `GITHUB_TOKEN` and `pull-requests: write` alone (ADR 0021, the user
  decided), through `gh api`: `gh pr edit` also asks for the reviewers, the projects, the
  milestone and the assignees, which a token can refuse.
- It reads the label before it adds it, so a type with no label fails and the job never
  creates one. A pull request left without its label lands in "Other changes".
- One run at a time, by the group of the whole workflow with `queue: max`: a burst of
  merges waits in line. Rejected: a group for each commit, which needs a second one for
  its `alert` (`claude_docs/topics/ci/alerts.md`, "Order").
- `tools/maps` compares whole its top, its trigger, its concurrency, its jobs and the
  steps of Label, its `if` with the one of monadOS Release Token, and fails on any secret.

## Built to last

- The CI/CD is built to last (the user decided): every change is automatic, small and
  cheap, since GitHub retires its images and its versions of Node, and a pipeline nobody
  touches would stop.
- Automatic: Renovate moves every version and commit. Small: a new slice, host, benchmark
  or tool changes no CI file. Cheap: the logic lives in tasks and scripts, and the YAML is
  a thin shell that another CI could replace.
- The structure is over-engineered, never the quantity: a check for every rule, never a
  tool, a job or a service without a present use (principle 10). `/devops-analizza` audits
  it, and `/devops-implementa` applies what the user approves.
- Ten invariants, each with its check, are the target architecture of ADR 0023 (the user
  decided): small, thin YAML, automatic, pinned, least privilege, the settings of GitHub
  in a file, a verifiable release, loud, local parity, and labels by type.
- The setup stays in YAML as the seam to GitHub, the part another CI replaces.
- Each row of "When a Check Fails" of `../CONTRIBUTING.md` starts with a job and its
  workflow: `Checks, in the CI workflow`.

## What tools/maps checks of every workflow

- What it checks of the modules is in `claude_docs/topics/ci/checks.md`, "The maps".
- The `docs:check` of `../tools/maps/`, so the root `task check`, fails when a workflow
  breaks a rule of `templates/workflows.tmpl`: the rules of this doc and of its parts,
  which its usage text lists.
- A job writes or holds a key when it has an environment, a permission `write`, or a
  secret named in the job or in the `env` of its workflow.
- Each job of monadOS keeps the same rules; the jobs of the slices are compared whole.
- The rule of `modules: false` skips each `alert`, held to the same by its own rule: an
  alert must not fail where the red it reports failed.
- In the setup, each step that runs `task` and each save of the cache must be guarded by
  `inputs.modules == 'true'`.
- Guarded is a test of text: the `if` is the test alone or followed by ` &&`, with no
  `||`. gomplate parses no expression, so another spelling of the same test fails.

## Open points

- The title of a merged pull request can change until Label runs: its author, or anyone
  who can triage, can make the job add any label that exists. It only moves the pull
  request in the notes. Not fixed.
- The rules compare the `needs` of an `alert` and of a gate, not their `if`: one that
  never runs or fails passes.
- The pull requests merged before Labels carry no label. The owner can label each:
  `GH_TOKEN=$(gh auth token) GITHUB_REPOSITORY=andreaaazo/monad GITHUB_SHA=<commit>
  ../scripts/ci/label`.
- Two pinned `gh`: the root `mise.toml`, for `../scripts/ci/alert` and
  `../scripts/settings`, and the nixpkgs of monados, for `release:publish`. Choose and
  `../scripts/ci/auto-merge` take the `gh` of the runner, which moves with the image.
- The `Gate` of CI on `main` moves `stable` too, yet its jobs read the cache.
- `../scripts/ci/alert`, `auto-merge`, `changed`, `label`, `raise-open-files` and
  `renovate-constraints`, `lint --title` and `type` of `../tools/commits/scripts/`, and
  `go/lint` of `../tools/checks/scripts/` have no test: none fails when one is reverted.
- A test of a Bash script with stubs would be a new level of test, a decision with its ADR
  (principle 13, `claude_docs/code/tests.md`), which the user left to a later
  `/qa-analizza` (2026-12-19).
- Two would fail in silence: a `changed` that always printed `changed=false` would propose
  no result, and `auto-merge` runs in Propose the result, which is `continue-on-error`.
- The rules of `tools/maps` have no test of their own: a rule relaxed or dropped still
  passes `task check`. A test with workflows or lists broken on purpose, a new
  level of test, is a work of its own, by `/qa-analizza` (the user decided, 2026-12-22).
- No check holds that a key that can move `stable` cannot write workflows
  (`claude_docs/topics/release.md`): a job that asked `permission-workflows` with the key
  of `monad-release` would pass, and the permissions of the Apps are in no file.
- The rule of `modules: false` reads only the setup: a job beside a key that runs
  `task bootstrap` or `mise install` in a `run:` step passes `task check`; each audit
  reads them.
- zizmor alone, without actionlint, could do: ShellCheck reads the shell, and mise marked
  actionlint deprecated. Not proposed; weighed again when actionlint needs a third ignore
  (`claude_docs/topics/ci/checks.md`), or on 2027-06-30.
