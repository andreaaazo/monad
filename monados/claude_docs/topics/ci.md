<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# CI

- Budget: 2200 words (the user decided, 2026-12-19)

The pipeline of the repo on a pull request and after each merge: its workflows, how a job
is set up, which job holds which key, and the architecture every workflow keeps. Its parts:

- `claude_docs/topics/ci/checks.md`: what the root `task check` runs on the whole repo;
- `claude_docs/topics/ci/slices.md`: the slices and hosts CI tests;
- `claude_docs/topics/ci/thirty-runs.md`: how to count the runs of ADR 0188;
- `claude_docs/topics/ci/compare.md`: how two commits are measured side by side;
- `claude_docs/topics/ci/alerts.md`: how a red workflow reaches the owner;
- `claude_docs/topics/ci/contributors.md`: what a contributor from a fork meets;
- `claude_docs/topics/ci/labels.md`: how a pull request gets its type and product;
- `claude_docs/topics/ci/renovate.md`: how Renovate keeps every pin up to date;
- `claude_docs/topics/ci/github.md`: the settings of the repository on GitHub, its
  rulesets, environments and GitHub Apps.

From a merge to the machines, monadOS and monadOS Release: `claude_docs/topics/release.md`.

## The workflows

- Nine files in `../.github/workflows/`: CI, on every pull request into `main` and after
  each merge; monadOS, monadOS Benchmarks, monadOS Release and monadOS Release Token
  (`claude_docs/topics/release.md`); monadOS Compare, Labels, Renovate and Settings, in their parts.
- Their map is in "How CI Works" of `../CONTRIBUTING.md`, drawn by `../tools/maps/`.
- CI runs the tasks of the root `task verify` in six jobs: Checks, Commits, Lockfiles
  and each Test. Commits has the whole history, so it runs `history:check` and `steps:words` against the commit
  before (ADRs 0073, 0271), and `lint:title` (ADR 0184).
- An edit of a pull request runs CI again and lints its title; a `Gate` skipped there
  would cover a red
  (`claude_docs/reports/devops/2026-12-27-an-edit-of-a-pull-request-runs-all-of-ci-again.md`).
- A new push to a pull request cancels the CI of the one before. On `main` each commit
  has its own group, which nothing cancels, not even a newer one (the user decided, and
  again on 2026-12-31, option B of ADR 0166): the ruleset of `stable` wants `Gate` green on
  the commit released.

## The gates

- `Gate` in CI and `monadOS Gate` in monadOS need every other job of their workflow but
  `alert`, `Speed judged`, `Speed past the common limits` and `Ask for limits`, run `always()`,
  and fail unless each one succeeded. The last three run beside another benchmark's red too.
- No other job may hide a red, or be green on other code: `tools/maps` refuses a
  `continue-on-error`, `defaults`, an `if` but the guard of `main`, a `shell`, a `ref` or
  `repository`, a `task` with a flag, and a `run` of more than one command but a pipe: a
  `|| true` or an `echo $(…)` hides a failure (trial).
  Each exception names what its job has, and why, or fails.
- A Taskfile has only the keys and forms in `templates/modules.tmpl`: Task has more that run
  nothing, in green, as `status` (trial).
- Only the gate catches a skipped job: a ruleset counts it as passed
  (`skipped-job-status-checks-passing.md` of `github/docs`).
- A gate is no check of the pull request until the jobs it needs end: a merge right after
  `gh pr checks --required --watch` is refused as `BLOCKED`. `gh pr merge --auto` waits
  for it.
- The rulesets name the gates, not each job: a new or renamed job changes only the `needs`
  of the gate, which `tools/maps` checks.
- monadOS Release, monadOS Release Token, Labels, Renovate and Settings have no gate, since
  no ruleset requires them: their `alert` needs every other job. monadOS Compare
  has neither.

## The setup of a job

- Every job that runs a task prepares itself with `../.github/actions/setup`: mise, the
  cache, the tools of the root (`task`, `gh`, `jq`), then the tools of every module unless
  `modules: false`, and Nix unless `nix: false`, with KVM when `kvm: true`.
- The automatic installs of mise are off, so a tool the setup did not install fails
  instead of being fetched; Nix is no trusted user.
- mise is installed by `../scripts/ci/install-mise`, pinned by version and sha256, and the
  cache keyed by `../scripts/ci/cache-key` (the user decided): `jdx/mise-action` is not
  proposed again.
- A download of mise that fails or stands still is tried up to six times more.
- A checkout that, once connected, gets under 1,000 bytes a second for 60 seconds is tried
  up to twice more, by the `env` that `tools/maps` wants in each workflow.
- Five kinds of job run no setup: the gates, which run only `exit 1`; Take the token,
  which runs one action; Renovate, which runs its image; Choose and Propose, which run the
  `gh` of the runner, which moves with the image. Rejected (the manager session, for the
  user, 2026-12-30): the setup there, for the pinned `gh`. No red came from its version; it
  puts more code beside the key of Propose, and in Choose a download that can stop a release.
- What only one workflow does stays there, not in an action (the user
  decided): the setup is the one action, since every job needs it.
- Every checkout passes `persist-credentials: false`, so no later step finds the token in
  `.git/config` (zizmor's audit `artipacked`).

## The cache

- Its key is the sha256 that `cache-key` prints, of `install-mise` and of every
  `mise.toml`, `mise.lock` and dependency lock that Git tracks; it holds `~/.ci` and the
  data of mise.
- Only Checks, Commits, Lockfiles and each Test restore it; only `main` saves it, on a miss: the
  entries of pull requests passed the 10 GB of GitHub.
- A pull request that changes a file of mise installs its tools cold: 75 seconds, 62 for Rust,
  now gone (job 163210722271), against 20 to restore. Rejected: a larger, paid cache.
- A job that writes or holds a key, tests slices or hosts, or is in monadOS reads none:
  `cache-mode: none` takes it from its token, or a tool planted there by a job on `main`
  would run beside the key, or turn green what `stable` takes (ADR 0057). Its setup takes 8
  seconds, not 25.
- Rejected: an input of the setup that skips the restore, since the token keeps its
  access; a key for each job, since `main` still writes every key; no cache, 50 seconds
  more a job.
- The pinned `actions/cache` does not read the mode: GitHub always refuses it, and it logs
  `Failed to restore: ... cache read denied`, then goes on.

## Which job holds which key

| Job, workflow | Credential |
| --- | --- |
| Checks, Commits, Lockfiles, each Test (CI); VM (slices), VM (hosts) (both); List, ISO, each Measure (monadOS); all of monadOS Compare; Time servers (Settings) | the `GITHUB_TOKEN`, read only |
| List (CI), Choose (monadOS Release) | the `GITHUB_TOKEN`, with `actions: read` for the runs |
| each `alert` | the `GITHUB_TOKEN`, with `actions: read` for the failed jobs, their logs, and `issues: write` |
| Label the pull requests (Labels) | the `GITHUB_TOKEN`, with `pull-requests: write` |
| Propose the result (monadOS Benchmarks) | the token of `monad-bench`: contents and pull requests |
| Renovate | the token of `monad-deps`, workflows write among its permissions; the `GITHUB_TOKEN`, read only |
| Compare (Settings) | the token of `monad-settings`, which only reads |
| Publish (monadOS Release) | the token of `monad-release`: contents write |
| Take the token (monadOS Release Token) | the same, which the action revokes when the job ends |

- Every workflow asks only to read at its top; a job asks what it writes.
- A job that writes uses the token of its own GitHub App, whose key is a secret of an
  environment that only `main` may use (the user decided): a workflow changed on another
  branch cannot read it (`claude_docs/topics/ci/github.md`).
- Rejected: the `GITHUB_TOKEN` for the pull requests of the results, on which CI would
  wait for an approval; `monad-deps` for the results too, whose key can also change the
  workflows.
- Two exceptions write with the `GITHUB_TOKEN`: each `alert`
  (`claude_docs/topics/ci/alerts.md`) and Label, which runs only the code of `main` and
  needs no key (`claude_docs/topics/ci/labels.md`).
- Any code in a job can read its key: a runner of GitHub has passwordless `sudo`
  (`github-hosted-runners.md` and `secure-use.md` of `github/docs`). So each job that
  writes or holds a key passes `modules: false`.
- Beside its key run only mise, the `task`, `gh` and `jq` of the root, and, for Publish,
  Nix. Renovate, Propose and Take the token run no setup: the code of others beside their
  keys is the job itself.
- Publish runs the setup action of the commit it publishes, so a change to the setup
  reaches Publish only with the first release of a commit that holds it.

## Built to last

- The CI/CD is built to last (the user decided): every change is automatic, small and
  cheap, since GitHub retires its images and its versions of Node, and a pipeline nobody
  touches would stop.
- Automatic: Renovate moves every version and commit. Small: a new slice, host, benchmark
  or tool changes no CI file. Cheap: the logic lives in tasks and scripts, and the YAML,
  the setup too, is a thin shell that another CI could replace.
- The structure is over-engineered, never the quantity: a check for every rule, never a
  tool, a job or a service without a present use (principle 10).
- Ten invariants, each with its check, are the target architecture (ADR 0023, the user
  decided).
- Each row of "When a Check Fails" of `../CONTRIBUTING.md` starts with a job and its
  workflow: `Checks, in the CI workflow`.

## The time servers

- Time servers, a job of Settings, runs `clocks:check` each day at 06:23, and by hand: each address of
  `modules/network/clocks.json` must be in the answer of the DNS for its name (ADR 0233). An address
  that the DNS has and the file has not is no fault.
- It asks Quad9 by its own address: the resolver of a monadOS machine answers with that very file,
  always green (`claude_docs/code/modules/network/time.md`). By HTTPS, on the port of the checkout.
- An address is gone, exit 1, only when Cloudflare says so too: Quad9 answers NXDOMAIN for a name it
  filters (trial).
- No answer, a SERVFAIL or a certificate refused, for which `dig` exits 0 (trial), is asked again, three
  times each in at most five minutes. Then it is red by other words, "no answer", exit 69.
- Of an answer the log gets the status and the addresses alone: `dig` prints other words of it as they
  are, and a runner reads commands in its log.
- It writes nothing. Its message has the command that a new address must pass: the certificate of the
  name on port 4460.
- `tools/maps` lets no other task or workflow run it: a time server that moves stops no merge.

## What tools/maps checks of every workflow

- The `docs:check` of `../tools/maps/`, so the root `task check`, fails when a workflow
  breaks a rule of `templates/workflows.tmpl`: the rules of this doc and of its parts,
  which its usage text lists.
- `scripts/test_docs.py` there, in `task test:unit`, breaks one thing at a time
  and wants its rule's message. A rule nothing breaks fails (ADR 0106).
- A job writes or holds a key when it has an environment, a permission `write`, or a
  secret named in the job or in the `env` of its workflow.
- Each job of monadOS keeps the same rules; each Test, ISO, Measure, Propose, Commits, Choose, Publish,
  Renovate, Compare, Time servers, the three of monadOS Compare, each `alert`, those of slices and hosts,
  and CI's `on` are compared whole.
- In the setup, each step that runs `task` and each save of the cache must be guarded by
  `inputs.modules == 'true'`.
- Guarded is a test of text, since gomplate parses no expression: the `if` is the test
  alone or followed by ` &&`, with no `||`.

## Open points

- Test (builds) has no run yet: `test-monad-folder`, started first, took 452 to 699 s. Past 600 s `scripts/test/unit` warns
  on the page of the run (ADR 0249), without what Test (Nix) runs before it.
- A task can still hide a failure in its script, or by `--help`.
- Not yet seen on GitHub: `Speed judged` beside another benchmark's red (`reuse-workflows.md` of
  `github/docs`).
- `tools/maps` accepts another key or step in the keyless Checks and Lockfiles, as `TASK_DRY`, and
  another `read` at the top of a workflow, but `labels.yml`.
- The `Gate` of CI on `main` moves `stable` too, yet its jobs read the cache.
- With no test: the strict options of yamllint and Biome, since no rule only warns;
  `cache-key`, `raise-open-files` and `renovate-constraints`, harmless or red elsewhere.
- No check holds that a key that can move `stable` cannot write workflows
  (`claude_docs/topics/release.md`): `permission-workflows` asked with the key of
  `monad-release` would pass, and no file has the permissions of the Apps.
- No limit reaches the git of Renovate, in a container: a stall lasts 55 minutes, then alerts.
- The rule of `modules: false` reads only the setup: a `mise install` beside a key passes in
  a new job.
- zizmor and ShellCheck could do without actionlint, which mise marked deprecated: weighed
  again at its third ignore (`claude_docs/topics/ci/checks.md`), or on 2027-06-30.
