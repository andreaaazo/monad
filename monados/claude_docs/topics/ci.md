<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# CI

The pipeline of the repo on a pull request and after each merge: its workflows, how a job
is set up, which job holds which key, and the architecture every workflow keeps. Its parts:

- `claude_docs/topics/ci/checks.md`: what the root `task check` runs on the whole repo;
- `claude_docs/topics/ci/alerts.md`: how a red workflow reaches the owner;
- `claude_docs/topics/ci/renovate.md`: how Renovate keeps every pin up to date;
- `claude_docs/topics/ci/github.md`: the settings of the repository on GitHub, its
  rulesets, environments and GitHub Apps.

From a merge to the machines, monadOS and monadOS Release: `claude_docs/topics/release.md`.

## The workflows

- Eight files in `../.github/workflows/`: CI (`ci.yml`), on every pull request into `main`
  and after each merge; monadOS (`monados.yml`), which calls monadOS Benchmarks
  (`monados-benchmarks.yml`), monadOS Release (`monados-release.yml`), monadOS Release
  Token (`monados-release-token.yml`), in `claude_docs/topics/release.md`; Labels
  (`labels.yml`), below; Renovate (`renovate.yml`) and Settings (`settings.yml`), in their
  parts. The map of all of them is
  in "How CI Works" of `../CONTRIBUTING.md`, drawn from the workflows by `../tools/maps/`
  (`claude_docs/topics/ci/checks.md`).
- CI runs the four tasks of the root `task verify`, one job each: Checks (`task check`),
  Commits (`task lint:commits`), Lockfiles (`task lock:check`) and Test
  (`task test:unit`). Commits also lints the title of a pull request with
  `task lint:title`, the one thing `task verify` cannot run, since it needs the title. So
  a developer runs on the PC what CI runs (principle 14).
- A pull request runs CI again when its title is edited (`edited`), so a title fixed on
  GitHub, as "When a Check Fails" of `../CONTRIBUTING.md` says, is linted again.
- In a pull request a new push cancels the CI of the one before. On `main` each commit has
  a concurrency group of its own, which nothing cancels (the user decided): the ruleset of
  `stable` wants `Gate` green on the very commit that is released, not on a later one.

## The gates

- `Gate` in CI and `monadOS Gate` in monadOS need every other job of their workflow but
  `alert`, run `always()`, and fail unless each one succeeded: a failed, cancelled or
  skipped job turns them red. A ruleset counts a skipped job as passed ("A job that is
  skipped will report its status as Success", `skipped-job-status-checks-passing.md` of
  `github/docs`, read on 2026-12-18), so only the gate catches it.
- A gate is no check of the pull request until the jobs it needs end: GitHub starts its
  job only then. So `gh pr checks --required --watch` ends on the checks that exist, and
  a merge right after is refused as `BLOCKED` (seen on #108, 2026-12-18). What waits for
  it: the auto-merge of GitHub, `gh pr merge --auto`, which the repository allows.
- The rulesets name the gates, not each job: GitHub knows a required check by its name
  only, so a new job or a renamed one changes nothing on GitHub, only the `needs` of the
  gate, which `tools/maps` checks.
- monadOS Release, monadOS Release Token, Labels, Renovate and Settings have no gate: no
  ruleset requires them, so their `alert` needs every other job.

## The setup of a job

- Every job that runs a task prepares itself with `../.github/actions/setup`: it exports
  the environment of mise, with its automatic installs off, so a tool the setup did not
  install fails instead of being fetched on the fly; restores the cache; installs mise with
  `../scripts/ci/install-mise`, pinned by version and sha256; the tools of the root
  (`task`, `gh`, `jq`) with `../scripts/bootstrap`; unless `modules: false`, the tools of
  every module with `task bootstrap`; saves the cache; and unless `nix: false`, Nix with
  `cachix/install-nix-action`, not as a trusted user of Nix, with KVM when `kvm: true`.
- mise is installed by the root script and the cache keyed by `../scripts/ci/cache-key`
  (the user decided): `jdx/mise-action` is not proposed again.
- `kvm: true` on each job that starts a virtual machine: VM (slices), VM (hosts), ISO and
  each Measure. `nix: false` on Commits, Compare, Label and each `alert`, which need no
  Nix.
  `modules: false` on each `alert` (`claude_docs/topics/ci/alerts.md`) and on each job
  that writes or holds a key (below).
- Five kinds of job run no setup: the gates, which run only `exit 1`; Take the token of
  monadOS Release Token, which runs one action; Renovate, which runs its image; Choose of
  monadOS Release and Propose of the benchmarks, which run the `gh` of the runner (see
  "Open points").
- What only one workflow does stays in that workflow, not in an action (the user
  decided): the setup is the one action, since every job needs it.
- Every checkout passes `persist-credentials: false`, so no later step finds the token in
  `.git/config` (zizmor's audit `artipacked`).

## The cache

- Its key is the sha256 that `cache-key` prints, of `install-mise` and of every
  `mise.toml`, `mise.lock` and dependency lock that Git tracks; it holds `~/.ci` and the
  data of mise.
- Every job that uses the setup restores it. It is saved only on `main`, on a miss, by a
  job that installs every module: on 2026-12-16 the cache held
  10.87 GB, over the 10 GB past which GitHub evicts the least used, 9 of its 16 entries,
  about 650 MB each, came from pull requests, and the four jobs of a pull request raced to
  save one key. A pull request restores the cache of `main`; one that changes a file of
  mise installs its tools cold, about 70 seconds instead of 20. Rejected: a larger cache,
  which costs money for no reason.
- A job that writes or holds a key reads no cache: `cache-mode: none` on the job or on its
  whole workflow, so GitHub gives its token no access to the cache. Without it, a tool
  planted in the cache by any job on `main` would run with the identity that signs the ISO
  or with the key that moves `stable`. They are ISO, Propose, every `alert`, and the whole
  of monadOS Release, monadOS Release Token, Labels, Renovate and Settings; each installs
  its tools cold, about 50 seconds more, none on the critical path. Rejected: an input of
  the setup that skips the restore, since the token keeps its access; a key for each job,
  since `main` still writes every key; no cache at all, 50 seconds more on every job of
  every pull request.
- `actions/cache` v6.1.0, the latest on 2026-12-18, does not read the mode: it asks,
  GitHub refuses, and it logs one warning, `Failed to restore: ... cache read denied`,
  then goes on (seen in Compare and ISO on 2026-12-17). Its save never runs there, since
  those jobs pass `modules: false`. `@actions/cache` 6.2.0 reads the mode and skips the
  request (its `RELEASES.md`, read on 2026-12-16); Renovate brings it with the next
  release of `actions/cache`.

## Which job holds which key

| Job, workflow | Credential |
| --- | --- |
| Checks, Commits, Lockfiles, Test (CI); VM (slices), VM (hosts), each Measure (monadOS) | the `GITHUB_TOKEN`, read only |
| Choose (monadOS Release) | the `GITHUB_TOKEN`, with `actions: read` for the runs of monadOS and their ISO |
| each `alert` | the `GITHUB_TOKEN`, with `issues: write` |
| Label the merged pull request (Labels) | the `GITHUB_TOKEN`, with `pull-requests: write`, to add a label |
| ISO (monadOS) | `id-token: write` and `attestations: write`, to sign the attestation of the ISO |
| Propose the result (monadOS Benchmarks) | the token of `monad-bench`: contents and pull requests |
| Renovate | the token of `monad-deps`, workflows write among its permissions |
| Compare (Settings) | the token of `monad-settings`, which only reads |
| Publish (monadOS Release) | the token of `monad-release`: contents write, attestations read |
| Take the token (monadOS Release Token) | the same, which the action revokes when the job ends |

- Every workflow asks only to read at its top; a job asks what it writes. A job that
  writes uses the token of its own GitHub App, whose private key is a secret of an
  environment named after the App, which only `main` may use (the user decided): each
  token can do its job and nothing else, and a workflow changed on another branch cannot
  read the key, as it could a secret of the repository. Rejected: the `GITHUB_TOKEN` for
  the pull requests of the results, on which CI would wait for an approval; `monad-deps`
  for the results too, whose key can also change the workflows. The Apps and the
  environments: `claude_docs/topics/ci/github.md`.
- Three exceptions use the `GITHUB_TOKEN` for a write: each `alert`, since an environment
  that only `main` may use is out of reach of a pull request
  (`claude_docs/topics/ci/alerts.md`); ISO, which signs with the identity of the workflow
  (`claude_docs/topics/release.md`); and Label, which only adds a label, runs only after a
  merge into `main`, and so needs no key to keep (the user decided, ADR 0021).
- Any code in a job can read its key: every step of a runner of GitHub has passwordless
  `sudo`, and a compromised action "would have access to all secrets"
  (`github-hosted-runners.md:80` and `secure-use.md:131-133` of `github/docs` at
  `c5b9dcb2f554`, read on 2026-12-16). So each job that writes or holds a key passes
  `modules: false` to the setup: beside its key run only mise, the `task`, `gh` and `jq`
  of the root, and, for Publish and ISO, Nix. They need no more: `../scripts/settings`
  resolves only that `gh` and `jq`, `release:publish` builds its own `gh` with Nix, and
  `test:iso` and `release:build` need only Nix and git. Renovate, Propose and Take the
  token run no setup: the code of others beside their keys is the job itself, the image of
  Renovate and `create-pull-request`.
- Publish runs the setup action of the commit it publishes, so a change to the setup
  reaches Publish only with the first release of a commit that holds it.
- Every action is pinned by its full commit, which GitHub enforces and Renovate moves
  (`claude_docs/topics/ci/github.md`, `claude_docs/topics/ci/renovate.md`).

## Labels

- Labels (`../.github/workflows/labels.yml`) runs after each push to `main`, for the notes
  of the next release (`claude_docs/topics/release.md`). Its job Label runs
  `../scripts/ci/label`: the ` (#N)` that GitHub puts at the end of the header of a squash
  commit names the pull request; its title, which the notes show, gives the type, read by
  `../tools/commits/scripts/type`, the parse that `task lint:title` runs before the merge;
  and the label of that name is added to it. The script calls `type` by its path: the root
  composes the modules, as the root Taskfile includes them, and `type` is the one script
  of `../tools/commits/` that needs none of its tools, which this job does not install.
- It reads the title, not the header: `squash_merge_commit_title` is `COMMIT_OR_PR_TITLE`
  in `../.github/settings.json`, "the commit's title (if only one commit)"
  (`src/rest/data/fpt-2022-11-28/repos.json` of `github/docs` at `92b5c4d58ad6`).
- It writes with the `GITHUB_TOKEN` and `pull-requests: write` alone (ADR 0021, the user
  decided): "`pull-requests: write` permits an action to add a label to a pull request"
  (`data/reusables/actions/github-token-scope-descriptions.md:30` of `github/docs` at
  `92b5c4d58ad6`), and the three endpoints it calls take `pull_requests` among their
  permissions (`src/github-apps/data/fpt-2022-11-28/server-to-server-permissions.json`,
  the same commit). Through `gh api`, not `gh pr edit`, which also asks for the reviewers,
  the projects, the milestone and the assignees of the pull request
  (`pkg/cmd/pr/edit/edit.go:302` and `316-320` of `cli/cli` at v2.107.0), each one more
  thing that a token or a deprecation can refuse.
- It reads the label before it adds it, so a type with no label fails and no label is ever
  created by the job. A red opens an issue through its `alert`; a pull request left
  without its label lands in "Other changes".
- One run at a time: its concurrency is the whole workflow with `queue: max`, so a burst
  of merges waits in line, and GitHub cancels only the runs past 100 that wait
  (`actions-group-concurrency.md:18` of `github/docs` at `92b5c4d58ad6`); and two alerts
  never race. Rejected: a group for each commit, as CI on `main`, which needs a second
  group for its `alert` (`claude_docs/topics/ci/alerts.md`, "Order").
- `tools/maps` compares whole the keys of its top, its permissions and defaults, its
  trigger, its concurrency, its jobs, the keys, permissions and steps of Label, and its
  `if` with the one of monadOS Release Token, and fails on any secret.

## Built to last

- The CI/CD is built to last (the user decided): every change is automatic, small and
  cheap, so the structure stays while what runs inside it moves. Automatic: Renovate moves
  every version and every commit. Small: a new slice, host, benchmark or tool changes no
  CI file. Cheap: the logic lives in tasks and scripts, and the YAML is a thin shell that
  another CI could replace. Why: the platforms under it do not stay, as GitHub retired its
  Ubuntu 20.04 image on 2025-04-15, Node 16 for actions on 2024-11-12 and Node 20 on
  2026-09-23 (GitHub changelog, read on 2026-12-16), so a pipeline nobody touches would
  stop, not last, and the simplest one that works today costs a rework at each change of
  scale or platform.
- The structure is over-engineered, never the quantity: seams, automation, a check for
  every rule, the settings of GitHub as a file, lists derived from the repo; never a tool,
  a job or a service without a present use (principle 10). `/devops-analizza` audits the
  CI/CD against it, and `/devops-implementa` applies what the user approves.
- Ten invariants, each with its check, are the target architecture of ADR 0023 (the user
  decided): small, thin YAML, automatic, pinned, least privilege, the settings of GitHub
  in a file, a verifiable release, loud, local parity, and labels by type. A change to the
  list is a new ADR. Thin YAML keeps what a step decides where ShellCheck lints it and
  another CI could call it; the setup stays in YAML as the seam to the files of GitHub
  and the install of mise, the part another CI replaces. The first cell of each row of
  "When a Check Fails" of `../CONTRIBUTING.md` names the job and its workflow as GitHub
  shows them: `Checks, in the CI workflow`, `Benchmark (…) / Measure, in the monadOS
  workflow`.

## What tools/maps checks of every workflow

- The `docs:check` of `../tools/maps/`, so the root `task check` and the job Checks, fails
  when a workflow breaks a rule of `templates/workflows.tmpl`; its usage text lists them:
  the permissions, shell, concurrency, names, timeouts and runners above; the `needs` of
  each gate and `alert`; an `alert` in each workflow that runs on `main` or on a schedule;
  `cache-mode: none` and `modules: false` on each job that writes or holds a key; the
  attestation of the job ISO, what starts monadOS Release, the workflow that takes its
  token, and Labels (`claude_docs/topics/release.md`); the guards of Propose
  (`claude_docs/code/benchmarks.md`); the concurrency of the `alert` of `ci.yml`; a row
  for each job.
- A job writes or holds a key when it has an environment, a permission `write`, or a
  secret named in the job or in the `env` of its workflow: `secrets` followed by `.`, `[`,
  `)` or `}`, so `secrets['X']` and `toJSON(secrets)` count. The rule of `modules: false`
  skips each `alert`, held to the same by its own rule with its own reason: an alert must
  not fail where the red it reports failed.
- A step uses the setup when its `uses`, its `@ref` dropped and its path cleaned, ends in
  `.github/actions/setup`, so `./.github/actions//setup` and
  `OWNER/REPO/.github/actions/setup@SHA` count. In the setup, each step that runs `task`
  and each save of the cache, at least one of each, must be guarded by
  `inputs.modules == 'true'`.
- Guarded is one test of text: the `if`, its `${{ }}` trimmed, is the test alone or the
  test followed by ` &&`, and holds no `||`. In the expressions of GitHub `&&` and `||`
  bind less than every comparison (`Precedence` in
  `src/Sdk/DTExpressions2/Expressions2/Tokens/Token.cs` of `actions/runner` at
  `55f52e57985a`: `||` 5, `&&` 6, `==` 10, `<` 11, read on 2026-12-18), so what follows
  `&&` only narrows the test, while a comparison after it rebinds it:
  `needs.measure.outputs.entry == 'true' == false` inverts it. gomplate has no parser of
  expressions, so another spelling of the same test fails, on the safe side. The `if` of
  a job is read in lower case, since GitHub reads the names of contexts in any case
  (`ExpressionParser.cs` of the same commit; actionlint 1.7.12 the same, `expr_parser.go`).

## Open points

- The title of a merged pull request can change until Label runs: its author, or anyone
  who can triage, can then make the job add any label that exists, such as `red` or
  `dependencies`, since `type` takes any lower-case word before `(` and the job does not
  install commitlint to check it. Such a label only moves the pull request in the notes,
  or tags it. Seen by the critic on 2026-12-19; not fixed.
- The rule of each `alert` compares its `needs` and its step, not its `if`: an `alert`
  whose `if` never holds passes `task check` (tried by the critic on 2026-12-19).
- The pull requests merged before the one that adds Labels carry no label of their type,
  so the next notes list them under "Other changes". The owner can label each, with
  `GH_TOKEN=$(gh auth token) GITHUB_REPOSITORY=andreaaazo/monad GITHUB_SHA=<commit>
  ../scripts/ci/label` for each commit; not done on 2026-12-19.
- Not yet seen on GitHub: a run of Labels. The permission is read in the docs, not tried;
  the first merge after the change proves it, with the label on its pull request.

- Two pinned `gh`: the root `mise.toml`, for `../scripts/ci/alert` and
  `../scripts/settings`, and the nixpkgs of monados, for `release:publish`, both 2.107.0
  on 2026-12-18. Choose (`scripts/release/choose`) and `../scripts/ci/auto-merge` take the
  `gh` of the runner, which moves with the image, not with a lock.
- Thin YAML has no check, by choice: a new step of logic in YAML is seen at the next
  audit.
- `../scripts/ci/auto-merge`, `changed`, `label`, `raise-open-files` and
  `renovate-constraints`, and `lint --title` of `../tools/commits/scripts/lint`, have no
  test. They were tried with stubs on 2026-12-16, `label` on 2026-12-19, and all but
  `label` ran green on GitHub on 2026-12-17 (in Propose the result, Measure, VM (hosts),
  Renovate and Commits), but no test fails when one is reverted: a
  test of a Bash script with stubs would be a new level of test, a decision with its ADR
  (principle 13, `claude_docs/code/tests.md`), which the user left to a later
  `/qa-analizza` (2026-12-19); `type` of `../tools/commits/scripts/` has none either, but
  `task lint:title` runs it on every pull request. Two would fail in silence: a `changed` that
  always printed `changed=false` would propose no result and turn nothing red, and
  `auto-merge` runs in Propose the result, which is `continue-on-error`.
- The rules of `tools/maps` have no test of their own: a rule relaxed or dropped still
  passes `task check` on a tree that keeps it, and each was proven only by breaches made
  in a scratch copy, on 2026-12-16 and 2026-12-17. A test with workflows broken on purpose
  would be a new level of test, a decision with its ADR; not proposed.
- No check holds that a key that can move `stable` cannot write workflows
  (`claude_docs/topics/release.md`): a job that asked `permission-workflows` with the key
  of `monad-release` would pass `task check`, and the permissions of the Apps are in no
  file.
- The rule of `modules: false` reads only the setup: a job that writes or holds a key and
  runs `task bootstrap` or `mise install` in a `run:` step passes `task check` (tried by a
  critic on 2026-12-16), since gomplate has no parser of the shell; each audit reads them.
- zizmor alone, without actionlint, could do: the shell is out of YAML, so ShellCheck
  reads it, and mise marked actionlint deprecated on 2026-12-03 (read by the audit of
  2026-12-16, not read again). Not proposed; weighed again when actionlint needs a third
  ignore (`claude_docs/topics/ci/checks.md`), or on 2027-06-30.
