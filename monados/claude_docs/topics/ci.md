<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Checks and CI

In line with: e07aa6a

The pipeline of the repo: its jobs, and the architecture they keep. Its parts:

- `claude_docs/topics/ci/checks.md`: what `task check` runs on the whole repo;
- `claude_docs/topics/ci/alerts.md`: how a red workflow reaches the owner;
- `claude_docs/topics/ci/renovate.md`: how Renovate keeps the dependencies up to date;
- `claude_docs/topics/ci/github.md`: the settings of GitHub, and the GitHub Apps.

## The jobs

- CI installs Nix with `cachix/install-nix-action`, pinned by commit.
- Every job that runs a task prepares itself with `.github/actions/setup`: mise, the
  pinned tools and Nix. Four kinds of job do not: the gates, which run only `exit 1`;
  Renovate, which runs its image; and the jobs that choose the commit of monadOS Release
  and propose a benchmark, which run the `gh` of the runner (see "Open points"). A job
  that starts a virtual machine asks for `kvm: true`, one that needs no Nix `nix: false`,
  and each `alert` `modules: false`: no `task bootstrap`, the tools of every module, and
  no save of the cache, whose key names them all. So does each job that writes or holds
  a key (ADR 0107): Compare of Settings, Publish of monadOS Release and the job ISO of
  monadOS, whose `id-token: write` lets any of its steps ask for the token that signs
  the attestation of the ISO. Any code in a job can read its key, since every step has
  passwordless `sudo`, so only the tools of the root and, for Publish and ISO, Nix run
  beside it. What only one workflow does stays in that workflow, and not in an action
  (the user decided).
- Each `run:` calls one task or one script, at most piped to `tee` or redirected into a
  `GITHUB_*` file (I2 of ADR 0101): what a step decides lives where ShellCheck lints it,
  and another CI could call it. The scripts that only CI runs are in
  the root `scripts/ci/`. Three exceptions stay in YAML: the `exit 1` of each gate, the
  page of a benchmark shown in the summary, and the steps of the setup action, the part
  another CI replaces: its seam to the files of GitHub (`GITHUB_ENV`, `GITHUB_PATH`, and
  the key of the cache in `GITHUB_OUTPUT`) and the install of mise. No check keeps the
  rule (see "Open points").
- The job Commits lints the title of a pull request with `task lint:title`, which reads
  it from `PR_TITLE`, and with `PR_NUMBER` the header of its squash commit too. Anybody
  who opens a pull request writes its title, so it passes through the environment, which
  the shell of Task expands as one word: Task runs the templates in `CLI_ARGS` and
  `CLI_ARGS_LIST`, so a title after `--` would be linted with its `{{…}}` already run
  (tried with Task 3.55.0 on 2026-12-16: `{{.HOME}}` became the home folder).
- The setup installs mise with the root `scripts/ci/install-mise`, and keys its cache
  with the root `scripts/ci/cache-key` (the user decided): `jdx/mise-action` is not
  proposed again.
- It saves the cache of mise and the pinned tools only on `main` (ADR 0075); a pull
  request restores the cache of `main`. On 2026-12-16 the cache held 10.87 GB, over the
  10 GB past which GitHub evicts, and 9 of its 16 entries, about 650 MB each, came from
  pull requests. So a pull request that changes a file of mise installs its tools cold,
  about 70 seconds instead of 20.
- A job that writes or holds a key reads no cache (ADR 0094): `cache-mode: none`, on the
  job or on its whole workflow, so GitHub gives its token no access to the cache. They
  are the job ISO of monadOS, which signs the attestation, every job of monadOS Release,
  Renovate and Settings, the job that proposes a benchmark, and every `alert`. Each one
  installs the pinned tools cold. Without it, a tool planted in the cache by any job on
  `main` would run with the identity that signs the ISO, or with the key that moves
  `stable`. The `actions/cache` pinned, v6.1.0, does not read the mode yet: it asks,
  GitHub refuses, and it logs a warning for the restore and one for the save, then goes
  on; its next release reads the mode and skips both with one line.

## Built to last

- The CI/CD is built to last (the user decided, ADR 0062): every change is automatic,
  small and cheap, and the structure is over-engineered, never the quantity.
  `/devops-analizza` audits it against that, and `/devops-implementa` applies what the
  user approves. Both read their sources as `claude_docs/sources.md` says, through `gh`
  for what lives on GitHub; `WebSearch` only reaches the GitHub changelog and
  NIST SP 800-218, which are not on GitHub (the user decided, ADR 0100). Each audit
  leaves its report in `claude_docs/reports/devops/`, and the latest is the baseline of
  the next (ADR 0100).
- The target architecture is ADR 0101: nine invariants, each with the check that keeps it,
  but thin YAML. `tools/maps/templates/workflows.tmpl` checks the rules of every workflow
  in the `docs:check` of `tools/maps`, so in `task check` and in CI: permissions read only
  at its top, `defaults.run.shell`, a `concurrency` (a reusable workflow inherits the one
  of its caller); a `name` on each job; for each job with steps a `timeout-minutes` and a
  runner `ubuntu-NN.04`; a gate that needs every other job but `alert`; a job `alert` in
  each workflow that runs on `main` or on a schedule, which needs the gate, or else every
  other job, and runs the root `scripts/ci/alert`, with `modules: false` on each step that
  uses the setup, its `@ref` dropped and its path cleaned (`./.github/actions//setup` and
  `OWNER/REPO/.github/actions/setup@SHA` count, the template `setup`), and at least one
  such step; `modules: false`, by the same template, on each step that uses the setup in
  a job with an environment, a permission `write` or a secret, the template `writes` of
  the rule of `cache-mode` (ADR 0107), but in an `alert`, which the rule before holds
  with its own message, while a `run:` that installs the tools itself passes; in the
  setup, each step that runs `task` at the start of a line or after `;`, `&`, `|` or
  `(`, and each save of the cache, at least one of each, guarded by
  `inputs.modules == 'true'`; `actions/attest` on the `.iso` that the job ISO of
  `monados.yml` keeps; no `needs`, in any case, in the `if` of the job that proposes a
  benchmark, and each of its steps guarded by `needs.measure.outputs.entry == 'true'`
  (see `claude_docs/code/benchmarks.md`); on the job `alert` of `ci.yml`, a
  `concurrency` of its own, `cancel-in-progress: false` and `queue: max`, whose group is
  `${{ github.workflow }}-alert-${{ github.ref }}` and nothing else (see
  `claude_docs/topics/ci/alerts.md`); `cache-mode: none` on each job with an
  environment, a permission `write` or a secret; and, for each job but the gate and
  `alert`, a row of "When a Check Fails" in `CONTRIBUTING.md` whose first cell names the
  job and its workflow, as GitHub shows them: `Checks, in the CI workflow`,
  `Benchmark (…) / Measure, in the monadOS workflow`.
- In those two rules, guarded is one test, the template `guarded`: the `if`, its
  `${{ }}` trimmed, is the test alone or the test followed by ` &&`, and holds no `||`.
  In the expressions of GitHub `&&` and `||` bind less than every comparison (`Token.cs`
  of `actions/runner` at `55f52e57985a`, `Precedence`: `||` 5, `&&` 6, `==` 10, `<` 11),
  so what follows `&&` only narrows the test, while a comparison after it rebinds it:
  `needs.measure.outputs.entry == 'true' == false` inverts it. A test of text, as
  gomplate has no parser of expressions: another spelling of the same test fails, on the
  safe side. The job's `if` is read in lower case because GitHub reads the names of
  contexts in any case (`ExpressionParser.cs` of the same commit, `ExtensionNamedValues`
  with `StringComparer.OrdinalIgnoreCase`; actionlint 1.7.12 the same, `expr_parser.go`).
- A job that writes uses the token of its own GitHub App, but `alert` and the job ISO of
  monadOS; every action is pinned by its full commit, which Renovate updates.
- The lists of the benchmarks are checked too (ADR 0076, see
  `claude_docs/code/benchmarks.md`).

## Open points

- Not yet seen on GitHub: the warnings of `actions/cache` v6.1.0 under
  `cache-mode: none`.
- Two pinned `gh`: the root `mise.toml` for the root `scripts/ci/alert` and for the
  root `scripts/settings`, the nixpkgs of monados for `release:publish`;
  `scripts/release/choose` and the root `scripts/ci/auto-merge`, which merges the result
  of a benchmark, take the one of the runner.
- I2 of ADR 0101, thin YAML, has no check, by choice: no step of logic is left in YAML
  outside the setup action, and a new one is seen at the next audit.
- The root `scripts/ci/auto-merge`, `changed`, `raise-open-files` and
  `renovate-constraints`, and `lint --title` of `tools/commits/scripts/lint`, were tried
  only with stubs, on 2026-12-16, by their author and by the two critics of their review.
  No test fails when one is reverted: a test of a Bash script with stubs would be a new
  level of test, a decision with its ADR (principle 13, `claude_docs/code/tests.md`). The
  job that shows each: Measure (`changed`), Propose the result (`auto-merge`), VM (hosts)
  (`raise-open-files`), Renovate (`renovate-constraints`), Commits (`lint --title`). Two
  would fail in silence: a `changed` that always printed `changed=false` would propose no
  result and turn nothing red, and `auto-merge` runs in Propose the result, which is
  `continue-on-error`.
- The rules of `tools/maps` have no test of their own: a rule relaxed or dropped still
  passes `task check` on a tree that keeps it, and each was proven only by breaches made
  in a scratch copy (the "Risks" of ADR 0101, and the reports it names). A test with
  workflows broken on purpose would be a new level of test, a decision with its ADR
  (principle 13); not proposed, so not done.
- No check holds the condition of I7 (ADR 0101): a job that asked `permission-workflows`
  with the key of `monad-release` would pass `task check`, and the permissions of the
  Apps are in no file. A rule of `tools/maps` that only the job of `monad-deps` asks it
  was not proposed, so not done.
- The rule of ADR 0107 reads only the setup action: a job that writes or holds a key and
  runs `task bootstrap` or `mise install` in a `run:` step passes `task check` (tried by
  the critic of `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`).
  A rule on `run:` was not proposed, so not done; each audit reads them, as for I2.
- Publish runs the setup action of the commit it publishes: until the first published
  commit that holds ADR 0107, its setup has no input `modules` and runs `task bootstrap`
  beside the key of `monad-release`, as before (ADR 0107, "Consequences").
- ADR 0101 met the condition on which zizmor alone, without actionlint, would win (I2
  took the shell out of YAML); dropping actionlint was not proposed, so not done.
- ADR 0107 and ADR 0101 keep four faults that findings 6 to 9 of
  `claude_docs/reports/reviews/2026-12-17-lane-ci.md` found: in 0107, the row D of
  "Options" says that the rule fails on each `alert`, the row B keeps the score that the
  audit gave before it weighed the job ISO, and a line of its Decision is not wrapped; in
  0101, the row of "Risks" on the rule of I5 names its scope before ADR 0107. Both
  merged on `main` on 2026-12-17, where an ADR changes only its status line and its
  `Details:` line (`claude_docs/README.md`, "Order"), so they stay as written, photos of
  their date (the user decided on 2026-12-17). What holds is in this doc: the rule of
  ADR 0107 skips the jobs `alert`, which the rule of I8 holds, and reads each job that
  writes or holds a key.
