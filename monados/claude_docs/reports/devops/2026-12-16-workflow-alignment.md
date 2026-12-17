<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of workflow-alignment, 2026-12-16

Read at commit `e81ae006236b85866d7be0521a4bfe57c9af0b15` (`HEAD` of the lane `lane/ci`,
not yet pushed), whose parent is `1991644` of `main`. GitHub was read with `gh api` and
`gh run`, read only, on 2026-12-16 between 07:10 and 07:45 UTC; there `main` was at
`f417d66`, six commits past `1991644`. The focus: are the GitHub Actions workflows of
`e81ae00` aligned with each other, with the tasks a developer runs, with
`.github/settings.json` and the rulesets live on GitHub, with `CONTRIBUTING.md`, and with
`claude_docs/topics/ci.md` and `claude_docs/topics/release.md`?

The baseline is `claude_docs/reports/devops/2026-12-16-all.md`, of the same morning; its
proposals 1 to 5 were settled by ADRs 0091 to 0097, and `e81ae00` implements them. Its
"Next" items that no ADR settled are still open, and are counted below where the focus
reaches them.

Every matrix uses the weights of the baseline, so that the totals compare: security 20,
durability 20, essential only 15, effort to adopt 15, reproducibility 10, developer
experience 10, feedback speed 5, cost 5 (sum 100). An option scores 1 (worst) to 5 (best)
on each; its total is the weighted mean, out of 5. Columns: Sec, Dur, Repro, Speed, Ess,
DX, Cost, Effort.

Terms, defined once:

- **Drift**: a setting on GitHub that differs from what the repo records.
- **Ruleset**: GitHub's rules on a branch (required checks, signatures, who may push).
  A **required check** is named by its context, such as `Gate`, and by the app that
  reports it (`integration_id` 15368 is GitHub Actions). The **strict** policy wants the
  branch of a pull request up to date with its base before the merge.
- **Environment**: a named set of secrets with a rule on which branch may use it; its
  **admin bypass** (`can_admins_bypass`) lets an admin skip that rule.
- **GitHub App permission**: what the token of an App may do. **Workflows write** is the
  permission to create or change a file in `.github/workflows/`; GitHub asks it of any
  push or reference update that changes one.
- **Fast-forward**: moving a branch to a later commit of its own history, with no merge.
- **Thin YAML**: a workflow step that calls one task or one script, so that the logic
  lives in the repo and another CI could replace the YAML (I2 of ADR 0091).

## 1. Summary

- Mostly aligned: every workflow keeps the rules that `tools/maps` checks, every job of
  CI runs the task a developer runs, and `task verify` passes at `e81ae00` in 60 s; the
  required checks, environments, secrets and variables of GitHub match the workflows.
- Not aligned: `.github/settings.json` records `can_admins_bypass: true` on
  `monad-release`, while GitHub already has `false`; Settings turns red on the merge.
- Unproven: whether `monad-release`, which cannot write workflows, may fast-forward
  `stable` past the six workflow files that change after it. Giving it Workflows write
  is no plain fix: a stolen key could then report both gates on a commit of its own and
  move `stable` there (critic, finding 1).
- Smaller gaps: five steps keep logic in YAML; four jobs that can go red have no row in
  "When a Check Fails"; the threat model of the baseline already named, and this audit
  first missed, the path from a stolen `monad-deps` key to `stable` (user's decision);
  six claims of the topics were wrong, and are fixed in this run.
- The three changes worth the most: **1** regenerate `.github/settings.json` before the
  merge; **2** probe, with a token of one day that cannot write workflows, whether GitHub
  lets it fast-forward a branch past a workflow change; **3** move the five steps of logic
  out of YAML, into tasks and scripts.

## 2. Current map

```text
PR (owner, monad-deps, monad-bench)
  └─ CI: Checks, Commits, Lockfiles, Test → Gate              2–3 min, gates the merge
       main-branch: Gate + GitGuardian, strict, squash, threads resolved, signed
       main-branch-review: code owner; monad-deps and monad-bench exempt (ADR 0027)
       Alert → issue `red` on a push to main or on a bot's PR
main
  ├─ CI again on the push (each commit keeps its own Gate)
  ├─ Settings, when .github/settings.json changed (and 06:23 daily): Compare → Alert
  └─ monadOS: VM (slices), VM (hosts), ISO + attestation, Benchmark ×5 → monadOS Gate
       ~42 min; gates stable; Propose opens a PR when a history gets an entry
       Alert → issue `red` when the gate is red
monadOS Release: Sunday 20:17, Monday 08:17 (Zurich), by hand
  └─ Choose (last commit green in CI and monadOS) → Publish as monad-release:
     verify the attestation, immutable release, fast-forward stable
       stable-branch: Gate + monadOS Gate, signed, linear, no deletion
       stable-branch-release: only monad-release may create or update stable
     Alert → issue `red`
machines: `nh os switch` by hand, from stable (ADR 0039)
Renovate: every hour at :41, as monad-deps, from the Docker Hub image → Alert
```

| Workflow | Trigger | Jobs, and what each runs | Gates | Writes | Permissions |
| --- | --- | --- | --- | --- | --- |
| `ci.yml`, CI | `pull_request` to `main` (opened, reopened, synchronize, edited); `push` to `main` | Checks `task check`; Commits `task lint:commits`, and the title lint in YAML (`ci.yml:69-77`); Lockfiles `task lock:check`; Test `task test:unit`; Gate; Alert | the merge (`main-branch`), `stable` (`stable-branch`) | an issue | top `contents: read`; Alert `issues: write`, `cache-mode: none` |
| `monados.yml`, monadOS | `push` to `main`, but results and pages of the benchmarks | VM (slices) `task test:slice`; VM (hosts) `sudo prlimit` then `task test:host` (`:83-85`); ISO `task test:iso`, `task release:build`, attest, artifact of 14 days; Benchmark ×5; monadOS Gate; Alert | `stable`, and Choose | ISO, attestation, issue | ISO `id-token`, `attestations: write`, `cache-mode: none` |
| `monados-benchmarks.yml`, monadOS Benchmarks | `workflow_call` | Measure `task bench:<name>`, the entry test in YAML (`:28-33`); Propose (`continue-on-error`, `queue: max`), the merge wait in YAML (`:107-110`) | nothing: Propose never fails its caller | a pull request | Propose: environment `monad-bench`, `cache-mode: none` |
| `monados-release.yml`, monadOS Release | `schedule` ×2, `workflow_dispatch` | Choose `scripts/release/choose` with the runner's `gh`; Publish `task release:publish`; Alert | — | release, `stable` | top `actions: read`; whole workflow `cache-mode: none`; Publish: `monad-release` with contents write, attestations read (`:82-89`) |
| `renovate.yml`, Renovate | `schedule` hourly, `workflow_dispatch` | Renovate, after the mise version read with `sed` in YAML (`:52-57`); Alert | — | PRs, branches | `monad-deps`; whole workflow `cache-mode: none` |
| `settings.yml`, Settings | `push` to `main` of `.github/settings.json`; `schedule` daily; `workflow_dispatch` | Compare `task settings:check`, as `monad-settings`; Alert | — | an issue | `monad-settings` with every permission of the App; whole workflow `cache-mode: none` |

### The alignment, pair by pair

| Pair | Verdict | Evidence |
| --- | --- | --- |
| The workflows with each other | aligned, but for logic in YAML | read-only tops, `defaults.run.shell`, `concurrency`, `timeout-minutes`, `ubuntu-26.04`, gates, alerts and `cache-mode` all hold: `tools/maps/templates/workflows.tmpl` checks them in `task check`, which passed. Five steps keep logic in YAML (map above); `alert` jobs are not checked for their `if:` |
| The workflows and the tasks | aligned, but for the title lint and two scripts | the four jobs of CI are the four tasks of `task verify` (`Taskfile.yml:125-133`), which passed at `e81ae00` in 1 min 0.5 s, 95 of 95 unit tests. The title lint exists only in YAML; Choose and the gates run no task |
| The workflows and `.github/settings.json` | aligned | required checks `Gate` and `monadOS Gate` are the names of the two gate jobs (`settings.json:283-290`, `:369-377`); the four environments hold the four secret names the workflows read (`gh api …/environments/*/secrets`); the five variables are those the workflows read |
| `.github/settings.json` and GitHub | **one drift** | `scripts/settings --check`, exit 1: `monad-release` has `can_admins_bypass` `true` in the file (`settings.json:85`) and `false` on GitHub. Settings runs on the merge, since `e81ae00` adds the file (`settings.yml:70-74`) |
| The workflows and the App permissions, held in no file | **unproven** | Publish asks contents write and attestations read (`monados-release.yml:82-89`); "Update a reference" takes contents write, or contents and workflows write (`github/docs`, `src/rest/data/fpt-2026-03-10/git.json`), and the reference does not say when; `stable` is at `7e15659`, and six workflow files change between it and `e81ae00` (#80 and `e81ae00`); no run of this repository shows a refusal (P2) |
| The workflows and `CONTRIBUTING.md` | aligned, with two gaps | both maps are generated and checked; the merge conditions match `main-branch` (strict, threads, squash, `Gate` and GitGuardian). "When a Check Fails" has no row for Propose, Choose, Publish and Renovate; "the code owner has approved it" (`CONTRIBUTING.md:85`) does not hold for the owner's own pull requests, which merged with no review (#59 to #73, `gh pr list --author`) |
| The workflows and the two topics | six claims wrong or short, fixed in this run | `release.md:57` said the jobs of monadOS "can only read" (ISO signs, Propose holds a key, `alert` writes issues); `ci.md:71` said every job runs the setup (the gates, Choose, Propose and Renovate do not); `ci.md:143` said CI never runs the PRs of the group `renovate workflow` (it lints them); `ci.md:264` named only `choose` as taking the runner's `gh` (Propose does too); `release.md:165` stated a refusal no run shows, and gave no cause. See "Docs fixed in this run" |
| `e81ae00` and `main` | behind, no overlap | `main` is six commits ahead (#86 to #91: `flake.lock` and benchmark pages), none in the files of `e81ae00` (`gh api …/compare/1991644...main`); the strict policy asks a rebase before the merge |

### Docs fixed in this run

As `monados/CLAUDE.md` asks of every session, the docs that the code or a source proved
wrong:

- `claude_docs/topics/release.md`: the jobs of monadOS read only, but ISO, Propose and
  `alert`; the open point on refused releases says that no run shows the refusal, names
  the permission sets of the REST reference and their possible effect on `stable`, marked
  not verified, and warns that Workflows write is no plain fix (P2).
- `claude_docs/topics/ci.md`: the setup runs in every job that runs a task, and four
  kinds of job do not; the pull requests of `renovate workflow` are linted by CI, and
  Renovate runs from the file only on `main`; the open point on the runner's `gh` names
  Propose too.

## 3. Metrics

From the root on 2026-12-16 at about 07:15 UTC, with the commands of
`monados/.claude/skills/devops-analizza/metrics.md` (`PR_WORKFLOW` `ci.yml`,
`GATE_WORKFLOW` `monados.yml`, `DEPENDENCY_LABEL` `dependencies`). No rerun counts in any
value.

| Metric | Value | Window | Command | Latest report |
| --- | --- | --- | --- | --- |
| CI on a pull request, p50 / p90 | 2 / 3 min | 100 runs | Feedback, first | 2 / 3 min |
| monadOS after a merge, p50; reds (DORA change fail rate) | 42 min; 0 of 3 | 3 runs, 14–16 December | Feedback, second | 44 min; 0 of 2 |
| Failures / reruns on `main` | CI 0/79, Renovate 0/41, monadOS 0/3, monadOS Release 0/1, Dependency Graph 0/13, "Release" (old name) 2/5; reruns 0 | 200 runs | Stability, first | CI 0/73, Renovate 0/40, monadOS 0/2, monadOS Release 0/1, "Release" 2/5 |
| Time to restore (DORA) | 0 h, one restore, of the old "Release" | 200 runs | Stability, second | 0 h |
| Releases in 90 days; days since the last (DORA deployment frequency) | 1; 1 | 100 releases | Delivery, first | 1; 1 |
| Lead time merge → release (DORA), p50 / p90 | 100 / 494 h, a lower bound over the single release | 66 merged PRs | Delivery, second | 100 / 494 h |
| Renovate backlog: open PRs; oldest | 1 (#79, green at 04:37, `BEHIND` `main` since #86); 1 day | open PRs | Dependencies | 1; 0 days |

Measured beyond `metrics.md`, for the focus:

- `task verify` at `e81ae00`: exit 0 in 1 min 0.5 s on the PC, 95 of 95 unit tests
  (`(time task verify)`).
- Drift between `.github/settings.json` and GitHub: 1 field (`scripts/settings --check`).
- Distance of `e81ae00` from `main`: 6 commits behind, 0 files in common.
- Workflow files changed between `stable` (`7e15659`) and `e81ae00`: 6
  (`git diff --name-only 7e15659 e81ae00 -- .github/workflows`).
- The cache of Actions: 15 entries, 10,237,684,622 bytes, 9 of them from `refs/pull/*`
  (`gh api …/actions/caches`); ADR 0075 stops new ones once `e81ae00` is on `main`.

Nothing moved: no release and no change of a workflow reached `main` since the baseline.
The DORA numbers still rest on one release.

## 4. Threat model

Assets: `stable` and its commit; the release and its ISO; the keys of `monad-deps`
(contents and workflows write, exempt from review), `monad-bench` (contents, pull
requests), `monad-release` (contents write, attestations read) and `monad-settings`
(contents write, Administration read and more); the OIDC identity of the job ISO; the
`GITHUB_TOKEN` with `issues: write` of each `alert`; the cache of mise; and
`.github/settings.json` itself, whose truth makes the drift check mean something.

| # | Adversary → asset | Controls at `e81ae00` and live, with evidence | Missing | STRIDE |
| --- | --- | --- | --- | --- |
| A | A stolen login of the owner → a setting, a ruleset | Settings compares every recorded setting daily and after each change of the file (`settings.yml`), and its `alert` opens an issue; signed commits everywhere (`all-branches`) | the record is stale on one field, so Settings is red from its first run and a real drift would hide in a red already open (P1); the App permissions are in no file (`gh api apps/<slug>`: 404, private Apps) | T, R |
| B | A denial of delivery → `stable` stops moving, security fixes included | the `alert` of monadOS Release; the Monday run (ADR 0071) | unproven whether `monad-release` may fast-forward `stable` past a change to a workflow (P2); every release after the merge crosses six | D |
| C | A stolen `monad-release` key → `stable`, the release | the key lives in an environment only `main` may use, admin bypass off (live); `stable-branch` allows only a fast-forward to a signed commit with `Gate` and `monadOS Gate` green from GitHub Actions; `release:publish` verifies the attestation with `--source-ref refs/heads/main` (`publish:226-230`). Today the key cannot make a check run on a commit of its own: no workflow runs on a push to a side branch, and it cannot open a pull request | **with Workflows write**, the key could commit, through the API and so signed, a workflow on a side branch that descends from `main`, runs on `push` and has two jobs named `Gate` and `monadOS Gate`; GitHub Actions reports them, which is all that `stable-branch` binds (`settings.json:369-377`; `available-rules-for-rulesets.md:185`); then `PATCH` `stable` to that commit without `publish`. That workflow could also raise its own `GITHUB_TOKEN` to `actions: write` (disable monadOS Release or Settings, delete the ISO artifact) and `issues: write` (close the `red` issue). Contents write alone already lets the key delete releases (`releases.json`, "Delete a release") | E, T, D, R |
| D | A pull request from a fork → the token of `alert`, the cache | `alert` runs only on a push or on a bot's PR, and checks out `main` (`ci.yml:15-30`); approval of every outside contributor, the events policy in "Evaluate" (live, `settings.json:7`, `:10-37`); a fork restores the cache read only | nothing in the focus | E, T |
| E | A compromised tool in the cache → the signature of the ISO, the release key | `cache-mode: none` on every job that writes or holds a key, checked by `tools/maps` | live `main` still saves caches from pull requests (9 entries) until `e81ae00` merges | T, E |
| F | A stolen `monad-deps` key, or a tricked Renovate → `main` → `stable` | signed commits; `Gate` and GitGuardian required on `main`; zizmor and actionlint lint the workflows in `task check` | **user's decision** (ADR 0027): `monad-deps` writes workflows, is exempt from review and merges its own pull requests (#80: merged by `app/monad-deps`, no review). On `pull_request`, GitHub runs the workflow files of the pull request, so such a PR can replace `ci.yml` with a trivial `Gate`, and `monados.yml` too; once merged, monadOS runs the replaced file on `main`, and `publish` accepts its attestation, which names `.github/workflows/monados.yml` on `refs/heads/main`. The lint of row F runs inside the replaced `ci.yml`. The baseline named this path (its row C); live `main` also still runs the frozen image of `ghcr.io` until the merge (ADR 0092) | T, E |

The trade-off of row C is weighed in P2. Row F rests on a choice of the user: the better
practice is a review that no bot can skip for a change to `.github/workflows/`, which
this audit did not verify a personal repository can express ("Next").

## 5. Target architecture

ADR 0091 holds it (decided by Claude, approved by the user). Its invariants at `e81ae00`,
and the changes proposed:

| # | Invariant | Check | Holds at `e81ae00` | Proposed |
| --- | --- | --- | --- | --- |
| I1 | Small | `tools/maps`; the pattern `tools/[a-z][a-z0-9-]*` | yes: a slice, a host, a tool and a tool module change no workflow; a benchmark and a job change one list, checked | — |
| I2 | Thin YAML | none | no: five steps of logic (map) | P3 moves them; the check waits for a new step (P3, option B) |
| I3 | Automatic | the Dependency Dashboard, each audit | yes in the file (Docker Hub image, ADR 0092); not live until the merge | — |
| I4 | Pinned | zizmor, actionlint, `sha_pinning_required` (live `true`), `tools/maps`, `lock:check` | yes | — |
| I5 | Least privilege | zizmor, `tools/maps`, `.github/settings.json` | yes | P2: no Workflows write for `monad-release` without a binding of the gates of `stable` |
| I6 | Settings in a file, checked daily | Settings | the check exists and works (it found the drift); the file is stale on one field (P1); the App permissions are outside it | P1; the App permissions stay in `claude_docs/topics/ci.md` ("Next") |
| I7 | Verifiable release | the rulesets of `stable`, `release:publish` | defined; the move of `stable` past a change to a workflow is unproven; the gates of `stable` hold only while no key that can move it can also add a workflow (row C), and while every change to `main` passes a review or the bots are trusted (row F, user's decision) | P2 probes it |
| I8 | Loud | `tools/maps` | yes; a failed Propose stays silent by a documented choice (`claude_docs/code/benchmarks.md`) | — ("Next") |
| I9 | Local parity | the maps of `CONTRIBUTING.md` | yes; the title lint is a script in no task (P3); the table of failures misses four jobs, unchecked | P4: the check of I9 reaches the table of failures |

A change to ADR 0091 waits for the approval of P4: then one ADR that supersedes it
extends the check of I9, and writes the condition of I7 named above (To decide 2).

## 6. Scorecard

A focused audit: the dimensions outside the focus keep the level of the baseline, with
their evidence read again where the focus touched it. Levels are of `e81ae00` once it is
on `main`.

| # | Dimension | Level | Latest report | Evidence | Verdict |
| --- | --- | --- | --- | --- | --- |
| 1 | Feedback speed | 3 | 3 | CI p50 2 min, four jobs at once; monadOS 42 min | Unchanged |
| 2 | Correctness and coverage | 3 | 3 | 0 reruns in 200 runs; the table of failures misses four jobs (P4) | Holds; a red Propose, Choose, Publish or Renovate says nothing of what to do |
| 3 | Local parity and DX | 3 | 3 | `task verify` = the four jobs, 60 s, passed; the title lint only in YAML | Holds (I9), but for the title (P3) |
| 4 | Reproducibility | 3 | 3 | SHA pins enforced live; Choose and the merge wait of Propose take the runner's `gh` | Unchanged |
| 5 | Security of the pipeline | 3 | 3 | the platform now enforces what the files say (pinning, fork approval, events in "Evaluate", admin bypass off); `cache-mode` checked | Up within the level: files and GitHub agree but for one field (P1); row F stands by the user's decision |
| 6 | Supply chain | 2 | 2 | the attestation is in `e81ae00`, untried | SLSA Build L2 at the first release after the merge |
| 7 | Governance | 3 | 2 | rulesets, environments and policies recorded and checked daily (ADR 0096); the check caught the one drift today | Up: defined, automated and checked; P1 makes its first run green |
| 8 | Release and delivery | 3 | 3 | weekly release and Monday retry; one release | Unproven at the next release (P2) |
| 9 | Operations | 1 | 1 | `nh os switch` by hand (user's decision, ADR 0039) | Unchanged |
| 10 | Dependencies | 3 | 2 | Renovate from Docker Hub, hourly, its own `alert` (ADRs 0069, 0092) | Up once merged: defined and its failures loud |
| 11 | Cost and limits | 3 | 3 | 10.24 GB of cache, PR entries stop at the merge | Unchanged |
| 12 | Maintainability | 3 | 3 | one setup, generated maps; logic in five steps of YAML | Unchanged |
| 13 | Durability and scale | 3 | 2 | two of the three seams of the baseline closed (settings, gates); I2 still open; actionlint deprecated by mise | Up; see below |

### Durability, measured

- **CI files to change**: a slice 0; a host 0; a tool 0; a tool module 0 workflows, but
  `.github/renovate.json`, whose `postUpgradeTasks` names each module (`renovate.json:152-160`);
  a benchmark 1, the matrix, checked (ADR 0076); a job 1 to 2, checked (ADR 0091).
- **Logic only in YAML**: the title lint (`ci.yml:69-77`), the open-file limit
  (`monados.yml:84`), the entry test and the merge wait (`monados-benchmarks.yml:28-33`,
  `:107-110`), the version of mise (`renovate.yml:52-57`).
- **Vendor defaults that can change**: `require_extra_approval_for_unattributed_changes`,
  on by default and in public preview, without effect at zero approvals
  (`available-rules-for-rulesets.md`); recorded, so a change shows as drift.
- **Only on GitHub, with no file**: the permissions and installations of the four Apps.
- **Calendar of the deprecations ahead**, beside that of the baseline:

  | Date | What | Source | Effect here |
  | --- | --- | --- | --- |
  | 2026-12-03 | mise marks `actionlint` deprecated for its fork `jactionlint` | `jdx/mise`, `registry/actionlint.toml` at `3c04fb6d05ff` | each install warns (seen in run 49215263183); the "Revisit when" of ADR 0091 has a new context ("Next") |
  | 2026-12-02 | `pull_request_target` blocked by default in public repositories | GitHub changelog, 2026-11-02 | none: no workflow uses it, and `monad-events` does not allow it |
  | 2026-10-28 | Linux jobs may run on AWS too | GitHub changelog, 2026-10-28 | not verified whether KVM is there for the VM jobs ("Next") |

- **What stops when the maintainer is away**: as in the baseline; and, if GitHub refuses
  the probe of P2, every release after a change to a workflow, until the design lands.

## 7. Proposals

### 1. Regenerate `.github/settings.json` before the merge

- **Problem**: `scripts/settings --check`, run on 2026-12-16, exits 1 with one difference:
  `monad-release` has `"can_admins_bypass": true` in `.github/settings.json:85`, and
  `false` on GitHub. ADR 0097 decided `false` (line 48), and the owner unticked it after
  the file was written; `task settings:check` was already red on it at 06:57:46 UTC, in
  the postmortem of the lane `skills` (message of the coordinator). `settings.yml:70-74`
  runs on every push to `main` that changes the file, and `e81ae00` adds it: the first
  run is red, its `alert` opens an issue, and the schedule comments on it every morning.
- **Cost in practice**: a red issue from the first hour, which teaches to ignore it; a
  real drift would then hide in it (row A).
- **Invariant**: I6.
- **Drivers**: 1 the drift check means what it says (principle 11, fail loud, not
  falsely); 2 a generated file has one owner (principle 9); 3 essential only.

| Option | Sec | Dur | Repro | Speed | Ess | DX | Cost | Effort | Total |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A. Keep it, and regenerate after the first red | 3 | 2 | 3 | 3 | 5 | 1 | 5 | 5 | 3.30 |
| **B. `task settings` with the owner's login, commit the file in the same pull request, and rebase on `main`; the merge then runs Settings by itself** | 5 | 5 | 5 | 3 | 5 | 5 | 5 | 4 | **4.75** |
| C. Edit the field by hand, then `task settings:check` | 5 | 3 | 4 | 3 | 5 | 4 | 5 | 5 | 4.30 |
| D. Tick the admin bypass back on GitHub, so the file is right | 1 | 3 | 4 | 3 | 5 | 3 | 5 | 5 | 3.40 |

  Evidence and certainty: A, the trigger and the diff above, sure; B and C write the
  same bytes, and C differs only by a generated file edited by hand (principle 9 and
  "generated files never edited by hand" of `monados/CLAUDE.md`), sure; D, against ADR
  0097, sure.
- **Choice B.** It serves Declarative and Verifiable, and breaks nothing. The squash
  commit changes `.github/settings.json`, so Settings runs on the merge
  (`settings.yml:70-74`), and that first run answers the open point of
  `claude_docs/topics/ci.md`: whether `monad-settings` reads every field the owner's login
  reads.
- **Rejected**: A loses on DX and durability, a known red merged on purpose; it would win
  if no one were alerted. C loses on durability, by principle 9 alone: the file gets a
  second, manual owner; it would win if `task settings` could not run. D loses on
  security, it undoes ADR 0097; it would win only if the user reversed that ADR.
- **Case for the runner-up, C**: one character, no login, and `task settings:check` gives
  the same proof that nothing else drifted. B still wins: it costs the same, since the
  check needs the owner's login too, and it keeps the one owner of the file.
- **Risks**: the `monad-settings` token may lack a field the owner's login reads; the
  first run after the merge shows it and names the field (`scripts/settings`,
  `given()`). A drift made between `task settings` and the merge; the same run catches it.
- **Confirmation**: Settings is green on its run of the merge, and
  `scripts/settings --check` exits 0 from the PC.
- **Effort S**, risk low, undo: none needed. **Touches**: `.github/settings.json`
  (regenerated); no doc.

### 2. Probe, before the merge, whether a token without Workflows write may fast-forward a branch past a workflow change

- **Problem**: Publish fast-forwards `stable` with `PATCH /git/refs/heads/stable`
  (`monados/scripts/release/publish:144-168`), as `monad-release`, whose token asks
  contents write and attestations read (`monados-release.yml:82-89`). The REST reference
  gives "Create a reference" and "Update a reference" two permission sets, Contents
  write, or Contents and Workflows write (`github/docs`,
  `src/rest/data/fpt-2026-03-10/git.json` at `59e1cdd2c227`), and "Create a release" the
  same two (`releases.json`, same commit). It does not say when the second applies. GitHub
  refuses an App or a token without Workflows write that pushes a change to a workflow:
  `monad-bench` on "Update branch", which writes a new merge commit
  (`claude_docs/code/benchmarks.md`), and a fork sync, which pushes new objects
  (`aormsby/Fork-Sync-With-Upstream-action` issue 44). Neither is a fast-forward to
  commits already in the repository, and no run of this repository shows the refusal
  that `claude_docs/topics/release.md` records (critic, finding 3). `stable` is at
  `7e15659`; six workflow files change between it and `e81ae00` (#80, then `e81ae00`).
- **Cost in practice**: unknown until probed. If GitHub refuses, the first release after
  the merge publishes its immutable release and stops before `stable`, and so does every
  release after a change to a workflow, which Renovate made three times in December 2026
  alone (#24, #39, #80): the machines stay behind, security fixes included.
- **Why Workflows write is no plain fix** (critic, finding 1, accepted): with it, a stolen
  `monad-release` key could commit through the API, so signed, a workflow on a side
  branch that descends from `main`, runs on `push`, and has two jobs named `Gate` and
  `monadOS Gate`; GitHub Actions reports them, which is all `stable-branch` binds; the key
  then moves `stable` there without `publish` (row C). Today it cannot make any check run
  on a commit of its own. Inferred from the rulesets and the docs; only a write proves it.
- **Invariant**: I7, and I5 for the permission.
- **Drivers**: 1 security: least privilege, a surface only for a need (principle 16), and
  a `stable` that moves (security fixes); 2 durability: a release path that survives a
  change to a workflow; 3 evidence before a change (principle 15; principle 18 in spirit).
- **Constraint**: only monadOS Release moves `stable`, as `monad-release` (the user
  decided, ADR 0040); one App per writing job (the user decided, ADR 0027).

| Option | Sec | Dur | Repro | Speed | Ess | DX | Cost | Effort | Total |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A. Keep it; the Sunday run is the trial | 3 | 2 | 4 | 3 | 5 | 2 | 5 | 5 | 3.50 |
| B. Give `monad-release` Workflows write and ask `permission-workflows: write` in Publish now | 1 | 4 | 4 | 4 | 3 | 5 | 5 | 4 | 3.40 |
| C. Start monadOS Release by hand after the merge, watched; if GitHub refuses, apply B | 2 | 4 | 4 | 3 | 4 | 4 | 5 | 4 | 3.60 |
| **D. Probe now, by the owner, with a fine-grained token of one day, this repository only, Contents write only: push `probe` at `7e15659` by SSH, `PATCH` it with the token to the head of `main` (`f417d66`, past #80's change to `renovate.yml`), then delete it. Accepted: nothing changes. Refused: no Workflows write until a design binds the gates of `stable` to a source that a workflow on a side branch cannot produce** | 5 | 4 | 4 | 4 | 5 | 4 | 5 | 4 | **4.40** |
| E. Move `stable` with `monad-deps`, which writes workflows | 1 | 3 | 4 | 3 | 4 | 3 | 5 | 3 | 2.95 |
| F. The machines follow the tag of the release, not a branch | 3 | 3 | 4 | 3 | 3 | 2 | 5 | 1 | 2.80 |

  Evidence and certainty: A, the refusal possible, not verified (sources above); B and C,
  the path of finding 1, inferred from `settings.json:369-377` and
  `available-rules-for-rulesets.md:185`, likely; D, a fine-grained token takes the same
  two permission sets as an App on these endpoints (`git.json`, `progAccess`:
  `fineGrainedPat`), likely that GitHub checks it the same way; E breaks ADR 0027 and the
  bypass of `stable-branch-release`, sure; F, a tag is a reference, with the same two
  sets, sure, and ADR 0040 keeps `stable` a branch.
- **Choice D** (critic, finding 4, accepted). It wins on security and essential only: no
  permission is granted, and the question is answered before the merge, with no red
  release and no immutable release left behind. The push by SSH needs no token
  permission and starts no workflow (every `push` trigger names `main`); only the `PATCH`
  is tested. It loses to B on DX: the owner makes a token and three commands.
- **If GitHub refuses**, the candidates for the design, for `/progetta`, none weighed
  here: a rule "Require deployments to succeed" on `stable` to an environment only `main`
  may deploy to (whether it holds for a reference update and not only a merge is not
  verified, `available-rules-for-rulesets.md:70-80`); a GitHub App that only writes
  checks, as the source of `monadOS Gate` (the critic's runner-up); a check on each
  machine, before `nh os switch`, that `stable` is the commit of an attested release
  (`/security-analizza`, `/sre-analizza`, ADR 0039).
- **Rejected**: A loses on durability and DX: an unwatched red on Sunday; it would win if
  no workflow had changed since `7e15659`. B and C lose on security: they end in the path
  of finding 1; they would win if `stable-branch` bound its checks to a source that a
  side branch cannot produce. E loses on security: Renovate's key would move `stable`.
  F loses on effort and DX, and does not remove the rule; it would win if the machines
  had to follow a signed tag for another reason.
- **Case for the runner-up, A**: no token, no command; the Sunday run answers the same
  question, and its `alert` says so. D still wins: A answers after the immutable release
  is out and with `stable` behind for days, and if the answer is a refusal the design
  then starts under pressure, which is when B would be taken without the control.
- **Risks**: a fine-grained token handled by the owner; mitigation: one day, one
  repository, Contents only, deleted after; proof: its settings page. The probe could
  differ from the App: both take the same two sets on the endpoint (`git.json`); if they
  differ, the first release after the merge still shows it, and its `alert` opens an
  issue. The branch `probe` left behind; proof: `gh api repos/andreaaazo/monad/branches/probe`
  answers 404 after the delete.
- **Confirmation**: the `PATCH` answers 200 or 422 with its message, kept in the ADR or
  the open point it settles; accepted, the open point of `claude_docs/topics/release.md`
  is removed; refused, a design opens before the first release after the merge.
- **Effort S**, risk low, undo: delete the branch and the token. **Touches**: GitHub only
  (one token, one branch made and deleted); `claude_docs/topics/release.md`; if refused, a
  design and an ADR of `release`.

### 3. Move the five steps of logic out of YAML, into tasks and scripts

- **Problem**: the workflows hold 24 `run:` steps; 16 call one task or one script.
  Of the other eight, two are the gates, `exit 1` under an `if:`, which every CI writes
  its own way; one shows a page in the summary (`monados-benchmarks.yml:35-37`); five are
  logic: the title lint (`ci.yml:75-77`), the open-file limit (`monados.yml:84`), the
  entry test and the merge wait (`monados-benchmarks.yml:30-33`, `:107-110`), the version
  of mise (`renovate.yml:55-57`). The setup action holds four more, its glue to
  `GITHUB_ENV` and `GITHUB_PATH`. I2 of ADR 0091 has no check yet (open point of
  `claude_docs/topics/ci.md`); the baseline listed the same five in its "Next".
- **Cost in practice**: the merge wait and the entry test cannot be tried on the PC; the
  title lint is a script anyone can run, but in no task and in no doc
  (`tools/commits/scripts/lint --stdin .`), while `CONTRIBUTING.md:109-110` asks the title
  to be right; another CI would have to copy shell out of YAML.
- **Invariants**: I2, I9.
- **Drivers**: 1 durability (ADR 0062: the YAML a thin shell); 2 developer experience
  (principle 14: the same task on the PC and in CI); 3 essential only.

| Option | Sec | Dur | Repro | Speed | Ess | DX | Cost | Effort | Total |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A. Keep it | 3 | 2 | 4 | 3 | 5 | 3 | 5 | 5 | 3.60 |
| B. A task for the title (`task lint:title -- "<title>"`, which CI calls with the number too), a script for each other step of logic, and a rule in `tools/maps` that each `run:` of a workflow is one task or one script, at most piped to `tee` or redirected into a `GITHUB_*` file, the gates excepted | 3 | 5 | 4 | 3 | 4 | 4 | 5 | 2 | 3.70 |
| C. Only the title into a task | 3 | 3 | 4 | 3 | 5 | 4 | 5 | 4 | 3.75 |
| **D. B without the rule** | 3 | 4 | 4 | 3 | 5 | 4 | 5 | 3 | **3.80** |

  Evidence: the 24 steps, sure (each `run:` read with PyYAML); the rule is new to
  `tools/maps/templates/workflows.tmpl`, which reads the jobs and their keys
  (`workflows.tmpl:40-53`) but no step yet, likely a few lines.
- **Choice D.** With the effort counted right (critic, finding 5), the rule no longer
  pays: five scripts close I2 today, and the rule needs two exceptions and its own
  trials for what one audit found. D serves Declarative and DX, and loses to B on
  durability by one point: the next step of logic in YAML is seen at the next audit, not
  at `task check`. The setup action stays out: its lines are the seam to the files of
  GitHub, the part another CI replaces.
- **Rejected**: A loses on durability, the problem; it would win if no other CI were ever
  considered. B loses on effort: the rule costs as much as the five scripts; it would win
  at the next audit that finds a new step of logic in YAML. C loses on durability: four
  steps stay; it would win if the title were the only step a developer meets.
- **Case for the runner-up, C**: the title is the one step a developer meets, and the
  other four run only in CI, where only the owner reads them. D still wins: three of the
  four hold logic that fails silently (the merge wait warns, the entry test decides
  whether a result is proposed, the `sed` sets the version of mise), and a script can be
  linted by ShellCheck as the rest of `scripts/`.
- **Risks**: a script of CI drifts from the rules of `scripts/` (bounded, long options);
  proof: `task check` (ShellCheck and the lint of `tools/checks`) on each new script.
- **Confirmation**: none that fails by itself: D has no check, by choice; `task lint:title
  -- "Bad title."` fails on the PC. Revisit with B when an audit finds a new step.
- **Effort M**, risk low, undo: revert. **Touches**: `.github/workflows/ci.yml`,
  `monados.yml`, `monados-benchmarks.yml`, `renovate.yml`; `tools/commits/Taskfile.yml`
  and the root `Taskfile.yml`; new scripts under the root `scripts/ci/` and
  `monados/scripts/`; `CONTRIBUTING.md` (the row of Commits, and the regenerated map);
  `claude_docs/topics/ci.md` (I2 stays an open point, with no step left).

### 4. A row in "When a Check Fails" for every job that can go red, checked, and a link to it in each alert

- **Problem**: "Every CI job runs one task, so you can reproduce it locally"
  (`CONTRIBUTING.md:304`), but the table has no row for Propose, Choose, Publish and
  Renovate, which can all go red, and three of which open a `red` issue; none of the four
  runs on the PC (`release:publish` stops without `GH_TOKEN`, `publish:173-174`, as the
  user decided). `tools/maps` checks the rows of the benchmarks
  (`tools/maps/templates/benchmarks.tmpl:26-29`), not the others. The issue that
  `scripts/ci/alert:173-176` opens names the run and nothing to do.
- **Cost in practice**: a red Publish or Renovate, which only the owner can fix, sends
  them to the log with no hint; a new job never gets its row.
- **Invariant**: I9, and I8 (a loud failure that says what next).
- **Drivers**: 1 developer experience (principle 14); 2 durability (a check for every
  rule, ADR 0062); 3 essential only.

| Option | Sec | Dur | Repro | Speed | Ess | DX | Cost | Effort | Total |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A. Keep it | 3 | 2 | 3 | 3 | 5 | 2 | 5 | 5 | 3.40 |
| **B. The four rows, whose "Run" says "not on the PC: the log of the run" and whose fix names the usual cause; the sentence of `CONTRIBUTING.md:304` limited to the jobs that run a task; a rule in `tools/maps` that every job but `gate` and `alert` has its row; the body of each alert links to the table** | 3 | 5 | 3 | 3 | 4 | 5 | 5 | 4 | **4.00** |
| C. The rows, the sentence and the link, no rule | 3 | 3 | 3 | 3 | 5 | 5 | 5 | 5 | 3.90 |

  Evidence: the table and the template, sure; the rule copies the one of the
  benchmarks, which reads the same table, likely.
- **Choice B.** It serves Rigorous and Verifiable, and follows ADR 0076 (principle 13).
  It loses to C on essential only and effort by a few lines of template, accepted
  because the breach is present: four jobs already miss their row, which is what ADR
  0091 asks before it adds a check.
- **Rejected**: A loses on DX, the problem; it would win if only jobs that run a task
  could go red. C loses on durability: the next job misses its row again; it would win
  if jobs were never added.
- **Case for the runner-up, C**: jobs are added rarely, by the owner, who would add the
  row. B still wins: the four rows were missed in `e81ae00`, the very commit that gave two
  of those jobs their `alert`.
- **Risks**: the name of a called job (`Benchmark (audio) / Measure`) differs from the
  `name:` of its job; mitigation: the rule takes the names the rule of the benchmarks
  already builds; proof: remove one row in a scratch copy and see `task check` fail.
- **Confirmation**: `task check` fails when a job has no row.
- **Effort S**, risk low, undo: revert. **Touches**: `CONTRIBUTING.md`,
  `tools/maps/templates/workflows.tmpl`, `scripts/ci/alert`; the ADR of To decide 2.

## 8. Next

- Row F, the path from `monad-deps` to `stable` (user's decision, ADR 0027): a review
  that no bot can skip for a change to `.github/workflows/` would close it; whether a
  personal repository can express one was not verified.
- A failed Propose does not make monadOS red (`monados-benchmarks.yml:54`, by
  `claude_docs/code/benchmarks.md`), and the merge wait ends with a warning only
  (`:110`): a revoked `monad-bench` key leaves the pages stale with no issue.
- `tools/maps` does not check the `if:` of an `alert`: one without `failure()` would open
  an issue on every green run (`workflows.tmpl` has no rule on `if`).
- The permissions and installations of the four Apps are in no file and no check: `gh
  api apps/<slug>` gives 404 (private Apps) and `gh api user/installations` 403 to the
  owner's login; `claude_docs/topics/ci.md` is their only record.
- actionlint: mise marked it deprecated on 2026-12-03 for `jactionlint`
  (`jdx/mise`, `registry/actionlint.toml`), each CI install warns, and its last release
  is v1.7.12 of 2026-03-30; the label `ubuntu-26.04` is already declared as
  self-hosted to silence it (`actionlint.yaml:11-13`), beside the ignores of
  `cache-mode` and `queue`. The "Revisit when" of ADR 0091 has a new context.
- `.github/renovate.json:185` still says that CI never runs the pull requests of
  `renovate workflow`; CI lints them, and only Renovate does not run from them
  (`claude_docs/topics/ci.md` corrected in this run).
- `CONTRIBUTING.md:85` says the code owner must approve; the owner's own pull requests
  merged with no review (#59, #62, #63, #72, #73), so the line holds for others only.
- `scripts/release/choose` and the merge wait of Propose take the runner's `gh`; `choose`
  reads the last 50 green runs (`choose:37`), as in the baseline.
- Linux jobs may run on AWS since 2026-10-28 (GitHub changelog): whether KVM is offered
  there for the VM jobs was not verified.
- From the baseline, still open: the attestation bundle attached to each release; the
  online audits of zizmor in a daily workflow; the help text of `outdated` ("every day").

## 9. Already the best

- The rulesets of `stable` name the two gates, not each job, so a new job or benchmark
  changes nothing on GitHub; each required check is bound to GitHub Actions
  (`integration_id` 15368), so no other app can report `Gate`.
- The rules of every workflow are checked in `task check` by `tools/maps`, so the
  alignment of the workflows with each other is a gate, not a review: `task verify`
  passed at `e81ae00`.
- The drift check works: it found the one field that differs, by GET only.
- One environment per App key, `main` only, admin bypass off on all four (live).
- The strict policy with "Update branch": GitHub offers the update whenever the branch
  must be up to date, even with `allow_update_branch: false`
  (`managing-suggestions-to-update-pull-request-branches.md`), so the benchmark PR body
  is right.
- `require_extra_approval_for_unattributed_changes`: no effect at zero approvals; the
  default is kept and recorded.
- The events policy exempts the built-in processes of GitHub
  (`control-workflow-execution.md:72`), so the 13 runs of Dependency Graph (`dynamic`)
  will not be blocked when it turns "Active".

## 10. To decide

1. **P2, if GitHub refuses the probe**: keep `monad-release` without Workflows write, and
   open a design (`/progetta`, at the full level, since it is the release) that binds the
   gates of `stable` to a source no workflow on a side branch can produce, before any
   permission is added; meanwhile each release after a change to a workflow waits for
   the owner. Recommended: yes. Granting Workflows write alone, as the draft of this
   report proposed, opens the path of row C (critic, finding 1).
2. **The target architecture**: once P4 is approved, one ADR that supersedes ADR 0091,
   extending the check of I9 to the table of failures and writing the condition of I7
   (section 5). Recommended: yes, with P4.

The draft asked a third question, whether to amend `e81ae00` or add a commit for P1; it
is dropped: the only merge method is squash, so `main` gets one commit either way
(critic, finding 11).

## 11. Independent critique

- Level: normal, because an audit with a focus is at the normal level ("The level of a
  run" of `claude_docs/critique.md`); one critic on the proposals, as
  `claude_docs/skills.md` says for `/devops-analizza`.
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings, finding 3 split in two: 12 accepted, 1 rejected, 0 to decide; 1
  withdrawn after the rebuttal (3b); 0 settled later by the user. Cost: 128,660 tokens and
  10.1 minutes, then 130,491 tokens and 17 seconds for the rebuttal, as the completions
  of the subagent report them.

### Brief

The work: a DevOps audit report of monados, focused on whether the GitHub Actions workflows at commit e81ae00 (not yet pushed; branch lane/ci) are aligned with each other, with the tasks a developer runs, with `.github/settings.json` and the rulesets live on GitHub, with `CONTRIBUTING.md`, and with `monados/claude_docs/topics/ci.md` and `monados/claude_docs/topics/release.md`. Read it at `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/reports/devops/2026-12-16-workflow-alignment.md`. Attack above all its section 7 (Proposals 1 to 4), its section 4 (Threat model) and its section 10 (To decide); the "Current map" and "Next" are context, and claims there that a proposal rests on are in scope. The same run also edited two docs, `monados/claude_docs/topics/ci.md` and `monados/claude_docs/topics/release.md` (see `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/ci diff`): judge whether those edits are true to the code.

The repo is the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci` (the root of the monorepo; monados is in `monados/`). The files the report cites are under `.github/`, `scripts/`, `tools/maps/`, `monados/scripts/release/`, `CONTRIBUTING.md`, the root `Taskfile.yml`.

The bar, file by file:
- `monados/claude_docs/principles.md`, whole.
- The ADRs in force of the areas `ci` and `release`, in `monados/claude_docs/decisions/`: 0009, 0027, 0038, 0040, 0041, 0043, 0062, 0069, 0070, 0071, 0073, 0075, 0091, 0092, 0094, 0096, 0097. A choice marked "Decided by: user" or "(the user decided)" is a constraint, not a defect.
- "An argued choice" and "Reports" in `monados/claude_docs/README.md`.
- `monados/claude_docs/sources.md`: how sources are read (through `gh`, GET only).

Find what is wrong. Each finding with evidence anyone can rerun: a `file:line`, a command and its output, or a source with its path and version. In particular: is any fact a proposal rests on false or unproven as stated; is any option missing that would beat the chosen one; does any score in a matrix contradict its own evidence; does any proposal break a principle, an ADR or a choice of the user; does the threat model miss a path that the proposals open or leave open; is any "To decide" item one that evidence could settle.

Rules you keep by your words: no WebFetch; no long test (no `task test:*` but `task test:unit`, no `task bench`, no VM, no image build; `task check` is allowed); write nothing in the working tree or on GitHub (every `gh api` call is a GET, with no `--method` other than GET); trials, if any, in a `mktemp -d` scratch copy outside the working tree.

Reply with: the tools you have; a table of findings (#, gravity blocking/important/minor, finding, evidence); for the proposal you think weakest, the strongest option the report missed or rejected; and what you found right.

### Reply

- I was given the DevOps report `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/reports/devops/2026-12-16-workflow-alignment.md`, the uncommitted edits to `monados/claude_docs/topics/ci.md` and `monados/claude_docs/topics/release.md`, and the bar (principles, ADRs of `ci`/`release`, `claude_docs/README.md`, `sources.md`). I was not given the author's verdict or how sure the author is, and the brief did not tell me what to conclude.
- Tools: Read, Bash, WebSearch (not used), Yield, SubagentHandback. Every `gh api` call was a GET. I wrote nothing in the tree. I ran `task check` (exit 0, 35 s), `claude_docs/checks` (exit 0) and `scripts/settings --check` (exit 1, the same one-field drift).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **P2 B, and C once GitHub refuses, would let one stolen key put any code on `stable`. To decide 1 asks the user to approve this ahead, on a threat model that misses the path.** With Workflows write, a stolen `monad-release` key can make a signed commit X through the API. X sits on a side branch and descends from the head of `main`. It adds a workflow with `on: push` and two jobs named `Gate` and `monadOS Gate` that always pass. Those check runs come from GitHub Actions (15368), which is the only thing `stable-branch` binds. The key then calls `PATCH /git/refs/heads/stable` to X itself, without `publish`: it is a fast-forward, signed, linear and green, and `stable-branch-release` lets this App through. The machines then take X at the next `nh os switch`. Row C's controls do not apply: "reaches no secret" is irrelevant, and "publish refuses the attestation" assumes the attacker goes through `publish`. Today, without Workflows write, the key cannot make a check go green on its own commit. | blocking | `.github/settings.json`: the rules of `stable-branch` are `required_status_checks` `[{"context":"Gate","integration_id":15368},{"context":"monadOS Gate","integration_id":15368}]`. `github/docs` `available-rules-for-rulesets.md` @`1e6ab0ef577d`, line 185: the source of a required check is chosen by app, not by workflow. API commits are signed (`claude_docs/code/benchmarks.md:109-110`). `release.md:137-138` already says "any workflow can ask for it, on any branch". | inferred (only a write would prove it) | A GitHub source or trial showing that a check run from a workflow on a side branch does not satisfy a required check on a ref update of `stable` |
| 2 | **The threat model misses a path that is open today.** `monad-deps` writes contents and workflows, is "Exempt" from `main-branch-review`, and merges its own pull requests. On `pull_request`, GitHub runs the workflow files of the PR itself. So a stolen key, or a tricked Renovate, can open a PR that replaces `ci.yml` with a trivial `Gate`, and `monados.yml` too. It merges itself to `main`, monadOS goes green, and `publish` accepts the attestation, which names `monados.yml` on `refs/heads/main`. That is the replaced file. Row F's control ("zizmor and actionlint lint them in `task check`") runs inside the PR's own `ci.yml`. ADR 0096:55 rests on "a pull request and a green `Gate`". The exemption is the user's choice (ADR 0027), so it is a constraint and not a defect, but the report must name the risk it leaves. | important | `gh pr view 80`: mergedBy `app/monad-deps`, reviews `[]`. `renovate.json`: `automerge: true`, `platformAutomerge: true`. The bypass list of `main-branch-review` has 5867230 and 6191965 as "exempt". | inferred | A GitHub source showing that `pull_request` runs the workflows of the base branch, or that a merge by an exempt App still needs a review |
| 3 | **One of P2's "three observations" has no evidence.** "A release was refused when its workflows differed from main" appears in no run. GitHub has 7 runs of Release and monadOS Release. The only failures, 49215263183 and 49215311031, are `test:host` ("host: error: a host does not work"), and the cancelled run failed on the ISO. The sentence came in with #73 (`7e15659`), in the same commit that created `monados-release.yml`, so before any release had run. The other two observations are different operations. `update-branch` writes a new merge commit, and the fork sync pushes new objects. Neither is a fast-forward to commits already in the repo. So "likely" in §1, row B and the new `release.md` text is overstated. | important | `gh api repos/andreaaazo/monad/actions/runs?status=failure --paginate` (only these two non-CI failures). `gh run view 49215311031 --log-failed`. `git show 7e15659` (adds the sentence). | verified | A run or a log that shows the refusal |
| 4 | **To decide 1 can be settled by evidence before the merge and before any release.** The owner makes one probe write with a token without Workflows (a fine-grained token, Contents write only, this repo only, one day): create `probe` at `7e15659`, then `PATCH` it to `main`'s head `f417d66`. That head already holds #80's change to `renovate.yml`. Then delete the branch. A refusal or a success decides between B and C with no red release and no immutable release left behind. | important | `git diff --name-only 7e15659 f2617e8 -- .github/workflows` gives `renovate.yml`. `gh pr view 80`. | inferred that a fine-grained token is checked as an App token is | GitHub treats the two tokens differently for refs |
| 5 | **P3 gets the size of the work and its rule wrong.** It counts "five steps" and "eight `run:` lines that call a task or script". In fact 16 `run:` lines call a task or a script. The rule as written ("one task or one script, at most piped to `tee`") would also fail on: `run: exit 1` in both gates (`ci.yml:93`, `monados.yml:68`), `cat … >>"${GITHUB_STEP_SUMMARY}"` (`monados-benchmarks.yml:35-37`), and four multi-command steps of `.github/actions/setup/action.yml:18-52`. None of these is in scope or in Touches. "`workflows.tmpl` already reads every `run:`" is also false: the template reads jobs (`has $job "steps"`, `workflows.tmpl:42`) and never a step's `run`. Effort and essential-only are scored too well. | important | `grep -n -A3 'run:' .github/workflows/*.yml .github/actions/setup/action.yml` | verified | — |
| 6 | **P3's reasons for the title lint are overstated.** The lint is `printf … \| tools/commits/scripts/lint --stdin .` (`ci.yml:75-77`), a script anyone can run on the PC. Also, `task lint:title -- "<title>" <number>` cannot run before the PR exists, because the number is not known yet. Option C, or a task without the number, loses less than the matrix says. | minor | `ci.yml:69-77` | verified | — |
| 7 | **P4 does not say what goes in the "Run" column for Publish, Choose, Renovate and Propose.** None can run on the PC. `release:publish` refuses without `GH_TOKEN`, and "never from a PC" is the user's choice (`release.md:140-142`). P4 also leaves `CONTRIBUTING.md:304` ("Every CI job runs one task, so you can reproduce it locally") false. | minor | `publish:173-174`, `CONTRIBUTING.md:304` | verified | — |
| 8 | **Wrong source cited.** "Create a release" is in `src/rest/data/fpt-2026-03-10/releases.json`, not `git.json`. At `59e1cdd2c227`, `git.json` gives the two permission sets only to Create and Update a reference. The claim itself holds. The error is in P2 and in the new `release.md:169-171`. | minor | `gh api …/contents/src/rest/data/fpt-2026-03-10/{git,releases}.json?ref=59e1cdd2c227` | verified | — |
| 9 | **Row C reasons wrongly and misses some effects.** A workflow on a side branch can sit at the same path, `.github/workflows/monados.yml`. What refuses its attestation is `--source-ref refs/heads/main` (`publish:228`), not the name of the workflow. Row C also misses what a rogue workflow can raise in its own `GITHUB_TOKEN`: `actions: write` (disable monadOS Release or Settings, delete the ISO artifact) and `issues: write` (close the `red` issue), which are D and R. It also misses that Contents write alone already lets the key delete releases. | minor | `publish:226-230`; `releases.json` "Delete a release": Contents write | inferred (the token raise) | — |
| 10 | **P1 has an extra step and inflated scores.** The merge already runs Settings, because the squash commit adds `.github/settings.json` (`settings.yml:70-74`, which the report itself cites), so the run by hand adds nothing. B and C write the same bytes. C's lower security and reproducibility scores rest on "proves nothing else drifted", which `task settings:check` before the merge also proves. B gets the same Effort 5 as A despite three more steps. The choice of B is still right (principle 9). | minor | `settings.yml:70-74`; the matrix of P1 | verified | — |
| 11 | **Evidence settles To decide 2.** The only merge method is squash (`allowed_merge_methods: ["squash"]`), so `main` gets one commit either way. With one commit the header is the commit message, with two it is the PR title (`CONTRIBUTING.md:109-110`). | minor | `settings.json` `main-branch` | verified | — |
| 12 | **The doc edits are mostly true, with gaps.** `ci.md:72-74` names the gates and Choose as the jobs without the setup. Propose also has none and uses the runner's `gh` (`monados-benchmarks.yml:107-110`), and Renovate has none either. Scorecard row 4 likewise names only Choose. `release.md:57` says "They only read, but for two", yet monadOS's `alert` job holds `issues: write`. `ci.md:74` is a 130-character line that was not rewrapped (`task check` still passes). `.github/renovate.json` still says "CI never runs them", the claim `ci.md` corrected. | minor | the files and lines named | verified | — |

**Runner-up for the weakest proposal, P2.** The option the report missed: probe first (finding 4). If Workflows write turns out to be needed, grant it only together with a control that closes finding 1. One way: bind `monadOS Gate` on `stable-branch` to a separate App whose only permission is to write checks, with its key in a `main`-only environment. Rulesets allow choosing the app source (`available-rules-for-rulesets.md:185`), and one App per writing job fits ADR 0027. A side-branch workflow, which reports as GitHub Actions, could then no longer satisfy the check. Another way, since `nh os switch` runs by hand (ADR 0039): check before each switch that `stable` is the commit of an attested release. As written, B and C both end in B, and the release key would then also move `stable` on its own. That is a larger surface than the report weighs.

**Right as it is:**
- The drift is real and reproduced: `can_admins_bypass` is `true` in the file, `false` live, and ADR 0097:48 decides `false`.
- `stable` is at `7e15659`, and six workflow files changed between it and `e81ae00`.
- #24, #39 and #80 changed `renovate.yml`, merged by `monad-deps`.
- The repository has no secrets of its own (`total_count` 0); every key is in a `main`-only environment.
- `publish` leaves an existing tag as it is and then moves `stable` (`publish:243-259`).
- The gates run only `exit 1`.
- Every matrix total matches its weights.
- `task check` and `claude_docs/checks` pass with the doc edits.
- P1's choice of `task settings` over a hand edit follows principle 9.

Nothing long was run. A write trial for findings 1 and 4 needs the owner.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Rerun: `stable-branch` binds only the contexts and `integration_id` 15368 (`settings.json:369-377`), and the docs choose the source of a check by app (`available-rules-for-rulesets.md:185` at `1e6ab0ef577d`); no workflow runs on a push to a side branch today (every `push` trigger names `main`). Fix: P2 now chooses the probe and forbids Workflows write without a binding of the gates; row C rewritten; To decide 1 reversed; the doc `release.md` says so. Proof: section 7, P2, and section 4, row C |
| 2 | Accepted | Rerun: #80 by `app/monad-deps`, merged by `app/monad-deps`, 0 reviews (`gh pr view 80`); a `pull_request` run takes `GITHUB_SHA` "Last merge commit on the `GITHUB_REF` branch" (`events-that-trigger-workflows.md:520` at `872a25a87f9d`), so the workflows of the pull request. Fix: row F of the threat model, marked user's decision; the condition of I7 in section 5; a line in "Next" |
| 3a | Accepted | Rerun: the seven runs of Release and monadOS Release hold no "refusing", "without workflows" or "workflows permission" (`gh run view <id> --log \| grep -c`, 0 for each); the failures are `test:host`. Fix: "likely" replaced by "unproven" in sections 1, 2 and 4, P2 states it, and `release.md` says that no run shows the refusal |
| 3b | Rejected | Counter-evidence: `7e15659` is of 07:51 UTC on 14 December, after five runs of the old "Release" from 04:52 UTC (`gh run list`). Withdrawn after the rebuttal |
| 4 | Accepted | The probe is option D of P2, chosen; `git diff --name-only 7e15659 f2617e8 -- .github/workflows` gives `renovate.yml`; `git.json` gives fine-grained tokens the same two sets. Fix: P2 |
| 5 | Accepted | Rerun: 24 `run:` steps in the workflows, 16 of one call, classified with PyYAML; `workflows.tmpl:40-53` reads jobs, not steps. Fix: P3 counts them, keeps the gates and the setup action out, rescores effort, and now chooses D, the scripts without the rule |
| 6 | Accepted | `ci.yml:75-77` calls a script. Fix: P3 says so, its task takes the title alone on the PC, and A scores DX 3 |
| 7 | Accepted | `publish:173-174`. Fix: P4 option B fills "Run" with "not on the PC" and limits the sentence of `CONTRIBUTING.md:304` |
| 8 | Accepted | Rerun: at `59e1cdd2c227`, `git.json` holds Create and Update a reference with two sets each, `releases.json` Create a release with two. Fix: P2 and `release.md` cite both files |
| 9 | Accepted | Rerun: `publish:226-230` passes `--source-ref "${BUILT_ON}"`. Fix: row C names the source ref, the raised `GITHUB_TOKEN` (`actions: write`, `issues: write`) and the deletion of releases by Contents write |
| 10 | Accepted | `settings.yml:70-74`. Fix: P1 drops the run by hand; B rescored 4.75 with Effort 4, C 4.30 on principle 9 alone |
| 11 | Accepted | `settings.json:266-268`, squash only. Fix: the question dropped from To decide |
| 12 | Accepted | Rerun: Propose and Renovate run no setup (`monados-benchmarks.yml:48-111`, `renovate.yml:39-93`); monadOS `alert` holds `issues: write` (`monados.yml:21`). Fix: `ci.md` names four kinds of job without the setup, rewrapped, and its open point on the runner's `gh` names Propose; `release.md` names the `alert`; scorecard row 4 names Propose; `renovate.json:185` goes to "Next", since this run changes no code |

### Rebuttal

Sent:

> One part of your finding 3 is rejected, with counter-evidence; withdraw it or keep it with new evidence. All your other findings, and the rest of 3, are accepted.
>
> 3b, rejected: "The sentence came in with #73 (7e15659) ... so before any release had run." Counter-evidence: the commit 7e15659 is dated 2026-12-14 08:51:06 +0100, that is 07:51 UTC (`git log -1 --format=%ad --date=iso 7e15659`); the old workflow "Release" had already run five times that morning, the first at 04:52:05 UTC (`gh run list -L 300 --json workflowName,databaseId,createdAt` → runs 49215263183 04:52:05, 49215311031 04:52:30, 49219806383 05:29:43, 49220107482 05:31:57, 49220368859 05:34:01, 49224362278 06:05:55). None of their logs holds "refusing", "without workflows" or "workflows permission" (`gh run view <id> --log | grep -i -c -E 'refusing|without .?workflows|workflows permission'` → 0 for each), so the core of 3 stands: no run shows the refusal. Only the claim that no release had run before the sentence is wrong.

Answer of the critic:

I withdraw 3b; the rest of finding 3 stands.

**Why I withdraw it.** I reran your evidence. `7e15659` is dated 2026-12-14 07:51:06 UTC (`TZ=UTC git log -1 --format=%ad --date=iso-local 7e15659`). The old "Release" workflow had already run that morning: 49215263183 at 04:52:05 UTC, then 49215311031, 49219806383, 49220107482, 49220368859 and 49224362278 at 06:05:55 UTC. I had listed these same runs in my own work, so my clause "so before any release had run" was wrong. The sentence did arrive in the same commit as `monados-release.yml`, but it came after those runs. Correct wording: it came after five runs of the old Release, none of which reached a publish step (Publish was skipped in four and cancelled in one, in the job lists I read).

**What stands, as you accepted.** No run in the Actions history shows a refusal:
- The only non-CI failures are `test:host` (49215263183 and 49215311031).
- The cancelled run 49220368859 failed on the ISO.
- Your grep for "refusing", "without workflows" and "workflows permission" finds 0 in every run.

So the release refusal is still a claim in a doc with no run behind it. The other two observations, `update-branch` and the fork sync, are not fast-forwards to commits already in the repo. "Likely" stays overstated in §1, in row B, and in the new text of `release.md:166-175`.

Corrected finding 3, to use in the report:

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 3 | One of P2's "three observations" has no evidence: no run shows that "a release was refused when its workflows differed from main". The 7 runs of Release and monadOS Release fail only on `test:host` (49215263183, 49215311031) and on the ISO (49220368859, cancelled). No log holds "refusing" or "workflows permission". The other two observations are a new merge commit (`update-branch`) and new objects pushed to a fork, not a fast-forward to commits already in the repo. So "likely" in §1, row B and the new `release.md` text is overstated. | important | `gh api repos/andreaaazo/monad/actions/runs?status=failure --paginate`; `gh run view 49215311031 --log-failed`; your grep, 0 matches for each run | verified | A run or a log that shows the refusal |

Every other finding, the runner-up and "Right as it is" are unchanged from my first report. Every `gh` call was a GET, and I wrote nothing in the tree.

## 12. Sources

All read on 2026-12-16, through `gh` unless marked.

- The repository at `e81ae00`: `.github/` (every workflow, the setup action,
  `settings.json`, `renovate.json`, `release.yml`, `CODEOWNERS`, the template),
  `CONTRIBUTING.md`, the root `Taskfile.yml` and `mise.toml`, the root `scripts/settings`
  and `scripts/ci/alert`, `monados/Taskfile.yml`, `monados/scripts/release/choose` and
  `publish`, `tools/maps/templates/workflows.tmpl`, `benchmarks.tmpl` and
  `contributing.tmpl`, `tools/checks/config/github/actionlint.yaml`; the topics `ci.md`
  and `release.md`, `claude_docs/code/benchmarks.md`, ADRs 0027, 0040, 0091.
- The repository on GitHub, by `gh api` and `gh run`: `scripts/settings --check` (GET
  only); the secrets names of the four environments; the workflows and their runs;
  runs 49215263183, 49215311031, 49246677966 (logs), 49719137226 and 49719159964 (jobs);
  the check runs of `0727250`; PR 79; the merged PRs; the compare `1991644...main`; the
  branch `stable`; the caches; the issues with the label `red` (none).
- `github/docs`, branch `main`:
  `content/actions/how-tos/administer/control-workflow-execution.md` (`ac697f5b9ae9`,
  2026-12-15), lines 56-100;
  `src/rest/data/fpt-2026-03-10/git.json` (`59e1cdd2c227`, 2026-12-01), "Create a
  reference" and "Update a reference", and `releases.json` at the same commit, "Create a
  release" and "Delete a release";
  `content/actions/reference/workflows-and-actions/events-that-trigger-workflows.md`
  (`872a25a87f9d`, 2026-12-01), `pull_request`;
  `src/github-apps/data/fpt-2026-03-10/server-to-server-permissions.json`, `workflows`;
  `content/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets.md`
  (`1e6ab0ef577d`, 2026-11-03), code owners, the unattributed approval, required
  deployments (lines 70-80) and the source of a required check (line 185);
  `data/reusables/copilot/cloud-agent/unattributed-additional-approval-note.md`;
  `content/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/managing-suggestions-to-update-pull-request-branches.md`.
- `actions/create-github-app-token` at `f418cff` (v3.4.0): `action.yml`, outputs.
- `jdx/mise`, `main`: `registry/actionlint.toml` (`3c04fb6d05ff`, 2026-12-03),
  `registry/jactionlint.toml`.
- `rhysd/actionlint`: latest release v1.7.12 (2026-03-30). `zizmorcore/zizmor`: latest
  v1.33.1 (2026-11-22), the pinned one.
- `aormsby/Fork-Sync-With-Upstream-action`, issue 44 (the refusal of a fork sync without
  Workflows permission).
- `WebSearch`, GitHub changelog:
  [Actions label](https://github.blog/changelog/label/actions/feed/);
  [pull_request_target blocked by default December 2](https://github.blog/changelog/2026-11-02-pull_request_target-blocked-by-default-december-2/);
  [multi-cloud compute, 2026-10-28](https://github.blog/changelog/2026-10-28-github-actions-adds-multi-cloud-compute-to-improve-reliability/);
  [ARM32 retirement, 2026-11-12](https://github.blog/changelog/2026-11-12-actions-for-arm32-linux-windows-retirement/).

Not verified:

- That GitHub refuses `PATCH /git/refs/heads/stable` to an App without Workflows write
  when a workflow file changes (P2): the reference lists the permission set, two
  observations of the rule are of other operations, and no run shows it; only a write,
  the probe of P2, shows it.
- The path of row C (finding 1 of the critic): inferred from the rulesets and the docs;
  only a write proves it.
- Whether a rule "Require deployments to succeed" holds for a reference update, and
  whether a personal repository can require a review that no bot skips for
  `.github/workflows/`.
- Whether `monad-settings` reads every field of `.github/settings.json`.
- The ids of the Apps in the bypass lists (5867230, 6191965, 6205763): the Apps are
  private, and their events name no app.
- The changelog entries themselves: only the search results were read.
- Whether KVM is offered on the runners that GitHub places on AWS.
