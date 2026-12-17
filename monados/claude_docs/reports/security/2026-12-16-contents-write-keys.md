<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Security audit of contents-write-keys, 2026-12-16

The commit of `HEAD` read: `e81ae006236b85866d7be0521a4bfe57c9af0b15`, the branch
`lane/ci`, with the uncommitted work of the lane as the state judged (its `git status` at
the start of the run: 35 files changed, 13 new). GitHub, read with `gh` GET requests
only: `main` at `1c7a6c6aa816` during the audit and at `0db806c11855` when the critic
ran; `stable` at `7e15659d58b2`. The focus, given by `/lead-coordina`: the keys of the
GitHub Apps and the tokens of the monorepo that can write contents, what each reaches,
and whether `monad-settings` keeps writing contents. Finding 5 of
`claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md` raised it.

Terms used below. A *GitHub App* is an identity of its own with a private key; a job
turns the key into an *installation token* that lives one hour. *Contents write* is the
App permission that writes the Git data of a repository. A *ruleset* is a set of rules
GitHub enforces on branches or tags, with a *bypass list* of actors who skip it;
*Exempt* is the bypass mode in which the rules do not run for that actor at all, and
*Always* the mode in which the actor may skip them and GitHub records it. An *immutable
release* is a release whose tag and files GitHub locks once published. *Auto-merge* is
the GitHub feature that merges a pull request by itself once its required checks pass. A
*composite action* is a reusable list of steps in a file `action.yml`, here
`.github/actions/setup`.

Boundaries. This skill owns the machines; the pipeline belongs to `/devops-analizza`.
The focus of this run is what a key reaches, and every path below ends on the hosts
through `stable`, which every host installs at its next `nh os switch`. Every proposal
changes only GitHub settings and pipeline files, so `/devops-implementa` carries them
out, and weighs their cost on the pipeline against ADRs 0094 and 0101.

## Summary

- Any key that writes contents can reach `main` without the owner's review. It adds a
  commit, signed by GitHub, to the branch of an open bot pull request whose auto-merge an
  Exempt bot enabled, and GitHub merges it as that bot. #79 is such a pull request now;
  #93 was one until `monad-bench[bot]` merged it during this audit. From `main` the
  commit reaches `stable` at the next release, then every host. That is far more than
  the tags of finding 5, and it holds for `monad-settings`, `monad-release`,
  `monad-bench` and `monad-deps` alike.
- `monad-settings` cannot do its job with the permissions ADR 0096 gives it. GitHub shows
  the Actions policies and the bypass lists of the rulesets only to an App with
  Administration write, so the first run turns Settings red. The obvious fix would give a
  CI key the power to delete every ruleset.
- The three changes worth the most: a ruleset that lets no App but the two bots push a
  branch other than `main` and `stable` (proposal 1); the ruleset of ADR 0104 on every
  tag (2); the jobs that hold a contents key install only the tools they run (3). Then
  `monad-settings` checks only what a key that reads can see (4), and stops writing
  contents (5).

## Surface

The surface of the host, from `surface.nix` (`nix eval` of
`nixosConfigurations.vader.config`, 2026-12-16), limited to what this focus touches:

| Host | What listens | Privilege | What it trusts at run time | Data at rest |
| --- | --- | --- | --- | --- |
| `vader` | nothing: firewall on, no TCP or UDP port open, `lo` trusted; `openssh` off | `vader` in `wheel`; `sudo-rs`, `wheelNeedsPassword`; Nix `trusted-users = root`, `allowed-users = @wheel` | `programs.nh.flake = github:andreaaazo/monad/stable?dir=monados` (`modules/nix/updates.nix:7`); `system.autoUpgrade` off, so the owner runs `nh os switch`; substituter `https://cache.nixos.org/` with its one key; Nix 2.35.6 | LUKS `system`; not assessed here |

How the host takes `stable`: Nix 2.35.6 resolves the ref `stable` of a `github:` input
with `GET https://api.github.com/repos/andreaaazo/monad/commits/stable`, then downloads
that commit (`src/libfetchers/github.cc:412-430` of `NixOS/nix` at `2.35.6`). So the
host installs whatever commit `stable` names. The controls that matter are those on
`stable`, on `main` (the only source of `stable`), and on the keys that can write either.

The keys of the monorepo that can write contents, as the lane leaves them:

| Key | Where it lives | Token asks | Exempt in | What runs beside it in its job |
| --- | --- | --- | --- | --- |
| `monad-deps` | `RENOVATE_APP_PRIVATE_KEY`, environment `monad-deps` (only `main`) | contents, workflows, pull requests, checks, statuses, issues write; administration, metadata, vulnerability alerts read (`renovate.yml:58-70`) | `main-branch-review` | the Renovate image, pinned by digest, which installs tools while it runs (`RENOVATE_BINARY_SOURCE: install`) and runs `mise install` and `mise lock` (`renovate.yml:71-84`) |
| `monad-bench` | `BENCHMARK_APP_PRIVATE_KEY`, environment `monad-bench` | contents, pull requests write (`monados-benchmarks.yml:77-82`) | `main-branch-review` | `peter-evans/create-pull-request`, and `scripts/ci/auto-merge` |
| `monad-release` | `RELEASE_APP_PRIVATE_KEY`, environment `monad-release` | contents write, attestations read (`monados-release.yml:85-90`) | `stable-branch-release` | the setup with every tool of every module, `cachix/install-nix-action`, Nix |
| `monad-settings` | `SETTINGS_APP_PRIVATE_KEY`, environment `monad-settings` | nothing named, so every permission of its App (`settings.yml:59-62`): administration, metadata, actions, issues, variables, rulesets read, contents write (ADR 0096; the App page itself is not readable through the API) | none | the setup with every tool of every module |
| the owner's `gh` login on the PC | the keyring of the PC | OAuth scopes `repo`, `admin:public_key`, `gist`, `read:org` (`gh auth status`) | admin of the repository | every program of the user |

Read on GitHub on 2026-12-16: no deploy key, one collaborator (the owner, admin), no
secret of the repository, one secret per environment (the four keys above, updated on
13, 13, 14 and 16 December), five rulesets, all with `"target": "branch"`, and one tag,
`monados-20261214.7e15659d58b2`. The workflow Settings is not on GitHub yet
(`gh api repos/andreaaazo/monad/actions/workflows`), so `monad-settings` has never run.

What Contents write gives an App, from the table of GitHub
(`src/github-apps/data/fpt-2026-03-10/server-to-server-permissions.json` of
`github/docs` at `c5b9dcb2f554`, its file of 2026-12-15): create, move and delete any
ref (`/git/refs`), so branches and tags; commits through `/contents` and `/git/commits`;
create, edit and delete releases and their assets; merge a pull request
(`PUT /pulls/{n}/merge`); rename a branch; `POST /merges`; `POST /dispatches`
(`repository_dispatch`); submit a dependency snapshot; create a bypass of secret
scanning push protection; commit comments. Only files under `.github/workflows/` also
need the Workflows permission ("Create or update file contents", `repos.json`). So
`.github/actions/setup/action.yml`, which every job that holds a key runs, needs only
Contents write.

## Threat model

Assets, for this focus:

- A1, what reaches `stable`, so what every host installs: the integrity of the system.
- A2, the ISO of a release and the steps to check it: what a new host installs.
- A3, the private keys of the four Apps, and the owner's login.
- A4, the settings of GitHub that guard A1 and A2: the rulesets, the environments, the
  immutable releases.

Adversaries:

- X1, a compromised tool or action inside a job that holds a key. The runners "run using
  passwordless `sudo`" (`content/actions/reference/runners/github-hosted-runners.md:80`
  of `github/docs` at `c5b9dcb2f554`), and GitHub says that jobs can query "the
  environment variables used by a later job" and that a compromised action "would have
  access to all secrets" (`secure-use.md:131-133`, same commit). So any code anywhere in
  the job, before or after the step that makes the token, can take the private key.
  That the secrets stay in the memory of the runner's worker is inferred, not in the
  docs. With the private key, X1 gets X2's power until the owner rotates the key, not
  for one hour.
- X2, the holder of one stolen App key: any REST call the App's permissions allow.
- X3, a program running as the owner on the PC: it can use the `gh` login.
- X4, an outside contributor through a pull request from a fork: its workflows wait for
  the owner's approval (`fork_pr_contributor_approval: all_external_contributors`); out
  of this focus.

Entry points: the four jobs that hold a key (Renovate, Propose of the benchmarks,
Publish of the release, Compare of Settings), and the PC. Trust boundaries: the
environments, which give a key only to a job on `main`; the rulesets of `main` (pull
request, `Gate`, GitGuardian, squash, the code owner's review except for the two bots)
and of `stable` (only `monad-release`, both gates, forward only); the immutable releases;
the owner's `nh os switch` on each host.

The paths, ranked by likelihood and impact (STRIDE letter in brackets):

| # | Path | Controls today | Missing | Likelihood, impact |
| --- | --- | --- | --- | --- |
| T1 | X2 with any contents key pushes a commit to the branch of an open bot pull request whose auto-merge an Exempt bot enabled; GitHub merges it as that bot, without review; `main` → monadOS → release → `stable` → hosts (T, E) | `all-branches` requires signatures: passed, since GitHub signs a commit an App makes through the API (`about-commit-signature-verification.md:146-150`; the commit `30858d8c5f39` of #93, by `monad-bench[bot]`, is `verified: true, reason: valid`); `Gate`: passed by any change that builds and tests; the code owner's review: skipped, the bots are Exempt (`.github/settings.json`, `main-branch-review`; #92 was `merged_by: monad-deps[bot]`); auto-merge stays on, since GitHub turns it off only when "someone without write permissions pushes" (`automatically-merging-a-pull-request.md:25`); Renovate enqueues it at creation (`configuration-options.md:310-311` of `renovatebot/renovate` at `44.257.9`); `scripts/ci/auto-merge` leaves it on after its wait (`:146-160`) | nothing stops a third key from writing a bot's branch: `main-branch` and `main-branch-review` cover `main` only. At the end of the run #79 (`renovate/dependencies`, auto-merge by `monad-deps[bot]`) was open; #93 (`benchmarks/boot`) was open until `monad-bench[bot]` merged it at 2026-12-16T19:50:24Z | likely once a key is stolen; critical: every host, and through a changed `.github/actions/setup` every key and the identity that signs the ISO |
| T2 | X1 in a job that holds a contents key takes the private key, then T1, T3 or T5 (I) | `cache-mode: none` (ADR 0094); actions pinned by SHA; tools pinned by `mise.lock` | what runs beside each key is wider than its need in two jobs: Compare and Publish use the setup with `modules` at its default `true` (`settings.yml:53-56`, `monados-release.yml:74-75`), so they install every tool of every module, cold at each run (Rust and two crates built by `cargo`, Node and two npm packages with their dependencies, Python and five PyPI packages, Go, and more; `tools/checks/mise.toml`, `tools/commits/mise.toml`), while `task settings:check` needs only `gh`, `jq` and `task` of the root (`scripts/settings`, `Taskfile.yml:115-117`). Renovate and Propose run third-party code beside their keys too, but it is the job itself (the Renovate image, `create-pull-request`) | possible: a large surface, resolved again at each run; high: a key for months |
| T3 | X2 with any contents key makes a release under a tag that is not `monados-*`, with another ISO, marked latest; or edits the notes of the real release; or makes a tag `stable` (S, T) | ADR 0104: a ruleset on `refs/tags/monados-*` (not made yet), and `release:publish` checks the exact tag and the asset (`scripts/release/publish:242-265`, in the lane) | a rogue release gets its own release attestation, signed by GitHub, so `gh release verify-asset`, the first check of the notes, passes on it. Only `gh attestation verify --signer-workflow` refuses it, and the notes that say so are editable on an immutable release ("You can still edit the title and release notes", `immutable-releases.md:25`). A tag `stable`: GitHub uses the branch when a branch and a tag share a name in a compare (`comparing-commits.md:47`), not documented for `commits/{ref}`, so inferred unlikely | unlikely: the owner, the only one who installs, knows the tag scheme; high for a new install |
| T4 | Settings red at its first run; the owner grants `monad-settings` Administration write to clear it; that key can then delete every ruleset and change every environment (E) | none | GitHub gives an App the Actions policies only with Administration write ("List repository Actions policies", `actions.json` of `github/docs` at `c5b9dcb2f554`). It gives the bypass list of a ruleset only "if the user making the API request has write access to the ruleset" ("Get a repository ruleset", `repos.json`), which for an App is Administration write: the Rulesets permission is read only (`server-to-server-permissions.json`, `rulesets`). `scripts/settings` reads both (`:236`), and stops on a refusal (`:190-197`) | certain for the red, verified in the docs and not run; possible for the wrong fix; critical |
| T5 | X2 with the key of `monad-settings`, once T1 and T3 are closed: edit or delete releases, merge a pull request the owner approved, submit dependency snapshots, and whatever GitHub adds to Contents write later (T, D) | the immutable releases keep the ISO and the tag | the key writes contents for eight merge settings, none of them a control: squash only is enforced by the ruleset `main-branch` (`allowed_merge_methods: ["squash"]`) | unlikely; low to medium |
| T6 | X3 uses the owner's `gh` login: admin of the repository, so it can turn off any ruleset (E) | the PC, which is not a host of monados (its kernel is `7.0.0-48-generic`) | out of the machines of this audit; see "Next" | possible; critical |
| T7 | X2 with `monad-deps` or `monad-bench` opens its own pull request and merges it without review (T, E) | `Gate`, GitGuardian | the user decided the Exempt bypass (ADR 0027, `topics/ci/github.md`): user's decision, not counted | as T1 for those two keys |

## Scorecard

This is the first report in `security/`, so no level of a latest report stands beside
these. With this focus only the dimensions that hold the keys are assessed; the others
keep no level here, and the review of `e81ae00` found that the lane changes no host
(its "Verdict").

| # | Dimension | Level | Latest | Evidence | Verdict |
| --- | --- | --- | --- | --- | --- |
| 1 | Data at rest | not assessed | none | out of the focus | |
| 2 | Boot chain | not assessed | none | out of the focus | |
| 3 | Network exposure | not assessed | none | out of the focus; the surface above shows no port open | |
| 4 | Privilege | not assessed | none | out of the focus | |
| 5 | Services | not assessed | none | out of the focus | |
| 6 | Kernel | not assessed | none | out of the focus | |
| 7 | Trust at run time | 2, defined | none | one substituter and its key (surface); `stable` guarded by two rulesets, which Settings will compare every day except their bypass lists, which a key that only reads cannot see (T4); `main`, the only source of `stable`, is reachable without review by any contents key (T1); the condition of I7 of ADR 0101 has no check | defined, not enforced end to end: T1 bypasses the review that `stable` trusts |
| 8 | Secrets | 2, defined | none | each App key a secret of an environment only `main` may use (`.github/settings.json`, environments), none in the repository; tokens of one hour; but two jobs run every tool of the repo beside a key (T2), and `monad-settings` holds more than it needs (T5) | defined; the jobs that hold keys are wider than their need |
| 9 | Privacy | not assessed | none | out of the focus | |
| 10 | Detect and recover | 1, by hand | none | a stolen key is seen only as commits or refs by its `[bot]` user; the Exempt mode leaves no audit entry ("When `bypass_mode` is `exempt`, rules will not be run for that actor and a bypass audit entry will not be created", `repos.json`); no doc says how to rotate an App key after a theft | by hand: rotation is possible on the App page, unwritten |

The exposure window: `stable` pins nixpkgs `a349d4b3ce42`, `lastModified`
2026-12-09T18:26:48Z (`monados/flake.lock` on `stable`), seven days old on 2026-12-16. A
fix of nixpkgs reaches a host after Renovate, the next Sunday release and the owner's
switch, so up to about two weeks. No latest report gives an age to compare.

## Proposals

The criteria, the same for every proposal, scored 1 to 5 (5 is best), with their
weights: risk removed 35%, cost on the design characteristics (Fast, Lightweight) 15%,
reproducible and verifiable 10%, essential only 15%, convenience 10%, effort to adopt
15%. An option the user rejected in an ADR is scored and not chosen, unless its context
changed (precedence 1). A choice of the user that this audit recommends revisiting is
marked "user's decision", with the facts that changed.

### 1. No App but the two bots can create or push a branch other than `main` and `stable`

- Threat: T1, for `monad-settings` and `monad-release`; and for the owner's own pull
  requests, which every App key can write today.
- Evidence: the rulesets of `.github/settings.json` cover `~DEFAULT_BRANCH`,
  `refs/heads/stable` and, for signatures only, `~ALL`; #79 open with
  `auto_merge.enabled_by: monad-deps[bot]`, and #93 merged as `monad-bench[bot]`
  (`gh api repos/andreaaazo/monad/pulls`, 2026-12-16).
- Drivers: secure (principle 16), verifiable (principle 11), essential (principle 10).
- Options:

  | Option | Risk removed | Design cost | Verifiable | Essential | Convenience | Effort | Score |
  | --- | --- | --- | --- | --- | --- | --- | --- |
  | A. Status quo | 1: any of four keys reaches `main` | 5 | 3 | 5 | 5 | 5 | 3.40 |
  | B. One branch ruleset: include `~ALL`, exclude `refs/heads/main` and `refs/heads/stable`; rules "Restrict creations" and "Restrict updates"; bypass `monad-deps`, `monad-bench` and the role Repository admin | 4: only the two bots, who each reach `main` alone on their own pull request (T7), can write a branch | 5 | 4: `task settings` records it, Settings compares its rules | 4: one setting | 4: the owner keeps pushing and pressing "Update branch" | 4 | 4.15 |
  | C. Two rulesets, `refs/heads/renovate/**` for `monad-deps` and `refs/heads/benchmarks/**` for `monad-bench`, each with the owner | 3: the owner's branches stay open to every App key | 5 | 4 | 3: two settings | 4 | 4 | 3.65 |
  | D. The bots lose Exempt, every pull request waits for the owner (user's decision, ADR 0027) | 5: closes T7 too | 2: every update waits | 4 | 5 | 1 | 5 | 4.05 |
  | E. Three rulesets: one on every branch but `main`, `stable` and the two prefixes, for the owner only; one per bot prefix, for its bot and the owner | 4: as B, and each bot tied to its prefix; the gain over B is small, since each bot already reaches `main` alone (T7) | 5 | 4 | 2: three settings | 4 | 3 | 3.70 |
  | F. At the bots: the auto-merge bound to the head commit the bot made (`gh pr merge --match-head-commit`, sent as `expectedHeadOid`, `pkg/cmd/pr/merge/http.go:77-80` of `cli/cli` at `v2.107.0`), and Renovate on its own automerge (`platformAutomerge: false`) | 2: what GitHub does with `expectedHeadOid` on an auto-merge when the head moves is not documented, and `scripts/ci/auto-merge` moves the head itself with `pr update-branch` | 3: Renovate then merges only at its next run | 2 | 4 | 3 | 3 | 2.70 |

- Choice: B. It wins on essential over E, with one setting instead of three, for a gain
  that T7 makes small. It wins on risk over C: B shuts the owner's branches to the two
  keys that are not bots, `monad-settings` and `monad-release`; C shuts them to none. F
  rests on behaviour nobody documents. B loses on risk to D, which the user decided
  against. The rules are "Restrict creations" and "Restrict updates": "only users with
  bypass permissions can create" and "can push to branches ... whose name matches"
  (`available-rules-for-rulesets.md:25-31` of `github/docs` at `c5b9dcb2f554`).
  Deletions stay free, so the deletion of a head branch after a merge
  (`delete_branch_on_merge: true`) is untouched.
- The bypass mode: Always rather than Exempt for the two bots on this ruleset, if their
  pushes pass with it, so that each bypass leaves an entry in the rule insights, which
  Exempt does not (`repos.json`, `bypass_mode`; dimension 10). The reason
  `main-branch-review` needs Exempt, the auto-merge (`topics/ci/github.md`), does not
  apply to a push. Inferred: that Always lets an App push through the API without a
  prompt; the first Renovate run shows it, and Exempt is the fallback.
- The case for the runner-up, E: each bot bound to its own prefix, and every lane branch
  of the owner closed to all four keys. B holds because each bot already reaches `main`
  alone through its own pull request, so a bot writing the other bot's branch or a lane
  branch adds no reach, and two more settings to keep and compare are not free.
- What would prove B wrong: a run where a bot cannot push its own branch, or where the
  owner's "Update branch" on a benchmark is refused. Neither is in the docs; the first
  Renovate run and the first benchmark after the ruleset show it, and each failure is
  loud (its `alert`).
- Door: two-way; the owner sets the ruleset to Disabled or deletes it.
- Cost: none on Fast or Lightweight; serves Secure and Protected.
- Test: `.github/settings.json` records the ruleset, and Settings fails every morning
  when GitHub leaves its rules (ADR 0096). Its bypass list is not visible to a key that
  only reads (T4), so the owner's `task settings:check` compares it (proposal 4).
- Effort S: the owner makes it on GitHub, runs `task settings`, commits the file. Risk:
  a bot that pushes in a way the ruleset sees as another actor; loud, as above. Undo:
  delete the ruleset and run `task settings`.
- Touches: GitHub, `.github/settings.json`, `claude_docs/topics/ci/github.md`; a new ADR
  in area `ci`; I7 of ADR 0101, whose condition "every change that reaches `main` passes
  a review or comes from a bot the user trusts" it restores.

### 2. The ruleset of ADR 0104 covers every tag, not only `monados-*` (user's decision)

- Threat: T3, for every contents key.
- Evidence: one tag on GitHub, `monados-20261214.7e15659d58b2`
  (`gh api repos/andreaaazo/monad/git/matching-refs/tags/`); no ruleset of target `tag`;
  the release notes are the only place that tells how to check the ISO
  (`scripts/release/publish:94-106`), and they stay editable.
- Drivers: secure (principle 16), essential (principle 10), consistency (principle 13).
- Options:

  | Option | Risk removed | Design cost | Verifiable | Essential | Convenience | Effort | Score |
  | --- | --- | --- | --- | --- | --- | --- | --- |
  | A. Status quo: no tag ruleset | 1 | 5 | 3 | 5 | 5 | 5 | 3.40 |
  | B. ADR 0104: `refs/tags/monados-*`, creations, updates, deletions, Exempt `monad-release` (user's decision, not made yet) | 3: a rogue release under any other tag, marked latest, is still possible | 5 | 4 | 5 | 4 | 4 | 3.95 |
  | C. The same ruleset on `~ALL` tags | 4: no key but `monad-release` makes any tag, so any release | 5 | 4 | 5 | 4 | 4 | 4.30 |
  | D. C, and `release:publish` checks the author and the tag commit (rejected for now by the user, ADR 0104) | 4: as C while the ruleset holds, more while it is off | 5 | 4 | 3 | 4 | 3 | 3.85 |

- Choice: C, as a revisit of the pattern the user chose on 2026-12-16. The facts ADR
  0104 did not weigh, read in this audit: GitHub attests a release made by any key, so
  `verify-asset` passes on a rogue release under another name, which can be marked
  latest; and Nix resolves `stable` by asking GitHub for a bare name (`github.cc:412-430`).
  ADR 0104 did not reject `~ALL`: its options name only `monados-*`. A release needs its
  tag, and "Restrict creations" refuses it, so the ruleset on every tag closes both for
  one word in a setting the owner has yet to make.
- The case for the runner-up, B: it is what the user decided the same day. The only
  person who installs the ISO is the owner, who knows the tag scheme and runs
  `gh attestation verify --signer-workflow`, so a rogue release under another tag
  reaches no host. Every contents key can still edit the notes of the real release, which
  C does not stop. And C makes every tag need the ruleset turned off. C still holds, by a
  small margin: no other tag exists or is planned, the ruleset is not made yet so the
  change costs nothing, and the reader of a release page who is not the owner gets a
  rogue ISO that passes the first check of its notes. If the user prefers B, nothing on a
  host changes.
- What would prove C wrong: a tool or a workflow that needs to create a tag other than
  `monados-*`. None does today: `grep` of `.github/`, the `scripts/` folders and
  `tools/*/scripts/` for `git tag`, `refs/tags` and `/git/refs` finds only
  `release:publish`, which reads the tag of its release, and its `move_channel` and
  `choose`, which read or write `stable`.
- Door: two-way.
- Cost: the owner, like every key, needs to disable the ruleset to make or delete a tag,
  as ADR 0104 already says for `monados-*`.
- Test: as proposal 1, the record and Settings.
- Effort S, the same as ADR 0104. Undo: set its pattern back.
- Touches: GitHub, `.github/settings.json`, ADR 0104 (a new ADR that supersedes its
  pattern), `claude_docs/topics/release.md`, the row of Publish in `CONTRIBUTING.md`,
  which names "the ruleset of those tags".

### 3. The jobs that hold a contents key install only the tools they run

- Threat: T2.
- Evidence: `settings.yml:53-56` and `monados-release.yml:74-75` use the setup without
  `modules`, whose default is `"true"` (`.github/actions/setup/action.yml:12-16, 57-62`),
  so they run `task bootstrap`, the tools of every module. `scripts/settings` calls only
  the `gh` and `jq` of the root (`mise which gh`, `mise which jq`), and
  `scripts/release/publish` uses the `gh` it builds with Nix (`:218`), with no `mise`. The
  alerts already pass `modules: false` and still have `gh`, `jq` and `task`
  (`claude_docs/reports/reviews/2026-12-16-changes-2.md:426`).
- Drivers: secure (principle 16), essential (principle 10), fast (a cold `task bootstrap`
  at each run, since these jobs read no cache).
- Options:

  | Option | Risk removed | Design cost | Verifiable | Essential | Convenience | Effort | Score |
  | --- | --- | --- | --- | --- | --- | --- | --- |
  | A. Status quo | 1 | 3: every tool cold at each run | 4 | 2 | 5 | 5 | 2.75 |
  | B. `modules: false` on the setup of Compare and Publish, and a rule in `tools/maps`: a job with an `environment` that uses the setup passes `modules: false` | 4: every tool of every module, and each dependency they resolve at install, leaves the two jobs; what stays is mise, `gh`, `jq`, `task` and, for Publish, `cachix/install-nix-action` (a composite action) and Nix | 5 | 5 | 5 | 5 | 4 | 4.50 |
  | C. B without the rule | 4 | 5 | 3: the next job with a key forgets it | 5 | 5 | 5 | 4.45 |

- Choice: B. Since any code in the job can take its key (X1), what matters is what runs
  in the job at all, not before which step; B takes most of it out of both jobs. It wins
  on every driver over A, and on verifiable over C at the cost of a rule beside the one
  I8 already keeps for the alerts (`tools/maps/templates/workflows.tmpl:95-102`).
- The case for the runner-up, C: no rule, so no new check to keep; the jobs with keys
  are four and rarely change. B holds because a fifth job with a key, or a setup step
  added later, would bring the whole toolchain back in silence, and principle 11 wants
  that loud.
- What would prove B wrong: `task release:publish` needing a tool of a module. Read in
  this run: the script builds its `gh` with Nix and calls no `mise`; the critic ran the
  root `task` shim in a folder whose module tool is missing, and it ran (with the mise
  of the PC, not the one pinned in CI). The first run of monadOS Release confirms it,
  and its `alert` is loud.
- Door: two-way.
- Cost: none; serves Fast too (no cold bootstrap of every module in two jobs).
- Test: the rule in `tools/maps` makes `task check` fail when Compare or Publish loses
  `modules: false`; a mutation of each proves it.
- Effort S, by `/devops-implementa`. Risk: Publish needs a module tool; loud. Undo:
  remove the input.
- Touches: `.github/workflows/settings.yml`, `.github/workflows/monados-release.yml`,
  `tools/maps/templates/workflows.tmpl`, `claude_docs/topics/ci.md`; I5 of ADR 0101.

### 4. The check of Settings compares what a key that only reads can see, and the owner compares the rest; never Administration write (user's decision)

- Threat: T4.
- Evidence: Actions policies, Administration write ("List repository Actions policies"
  and "Get a repository Actions policy", `actions.json`); bypass lists, "write access to
  the ruleset" ("Get a repository ruleset", `repos.json`), which only Administration
  write gives an App (`server-to-server-permissions.json`, `rulesets` read only, `PUT
  /rulesets/{id}` under `administration`); `scripts/settings` reads both and compares
  them; `security_and_analysis` needs "admin permissions" ("Get a repository"), not
  known for an App (an open point of `topics/ci/github.md`).
- What changed since ADR 0096, which the user decided so that Settings compares every
  setting every day: it assumed that an App with Administration read sees everything but
  the merge settings. The docs read in this audit say it does not see the Actions
  policies or the bypass lists, so no key short of one that can rewrite the rulesets
  compares every setting.
- Drivers: secure (principle 16), loud and truthful (principle 11), essential.
- Options:

  | Option | Risk removed | Design cost | Verifiable | Essential | Convenience | Effort | Score |
  | --- | --- | --- | --- | --- | --- | --- | --- |
  | A. Status quo: every section, as `monad-settings` | 1: red every morning, inviting T4 | 5 | 1: a check always red is not read | 5 | 1 | 5 | 2.80 |
  | B. Grant `monad-settings` Administration write | 1, the lowest of the scale: it adds the largest risk of the table, a CI key that deletes rulesets | 5 | 5 | 1 | 5 | 5 | 3.00 |
  | C. An option of `scripts/settings` for a key that only reads: it compares every section but the Actions policies and the bypass lists of the rulesets (and `security_and_analysis` if the first run shows that it needs more), says so in one line, and fails when the token can see one of them; Settings uses it, and the owner's `task settings:check` compares everything | 4 | 5 | 4 | 4 | 4 | 4 | 4.15 |
  | D. The Actions policies and the bypass lists out of the file | 3 | 5 | 2: nobody compares who may move `stable` | 5 | 4 | 5 | 3.90 |

- Choice: C. It loses on verifiable to B, which would compare everything every day, and
  that is accepted because B gives a key in CI the power to undo every control it checks:
  B breaks principle 16 whatever its score. C wins over D because the bypass lists, who
  may move `stable` and skip the review, stay recorded and compared by the owner. The
  line "fails when the token can see one of them" turns the check into a daily proof
  that the key cannot write administration: GitHub shows those fields to no one else.
- The case for the runner-up, D: one file that every run compares whole, with no mode.
  C holds because D loses the record of the bypass lists, the most important lines of
  the file.
- What would prove C wrong: a run where a key that only reads sees the policies or the
  bypass lists, against the docs; the check then fails, by its own rule, and the docs
  are read again.
- Door: two-way.
- Cost: none on the machines; the bypass lists are compared when the owner runs the
  task, not every morning.
- Test: none in `task check`: `scripts/settings` is a Bash script, and a test with a stub
  `gh` would be a new level of test, a decision of its own (principle 13; ADR 0104 says
  the same). Confirmation: the first run of Settings green, with its line naming what it
  left out.
- Effort M, by `/devops-implementa`: the option, its task (CI runs a task, principle 14),
  the workflow, the help, `topics/ci/github.md`, and an ADR that records "never
  Administration write". Risk: the owner forgets to compare; then a drift of a bypass
  list waits for the next `task settings`. Undo: drop the option.
- Touches: the root `scripts/settings`, `Taskfile.yml`, `.github/workflows/settings.yml`,
  `claude_docs/topics/ci/github.md`, ADR 0096 (a new ADR in area `ci`).

### 5. `monad-settings` stops writing contents (user's decision)

- Threat: T5, the question of the focus.
- Evidence: the eight fields GitHub hides from a reader without push:
  `allow_auto_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_squash_merge`,
  `allow_update_branch`, `delete_branch_on_merge`, `squash_merge_commit_message`,
  `squash_merge_commit_title` (reproduced: `curl` without a token on this repository,
  and the owner's login on `NixOS/nixpkgs`, `permissions.push: false`, both miss exactly
  these and `security_and_analysis`); "To view merge-related settings, you must have the
  `contents:read` and `contents:write` permissions" ("Get a repository", `repos.json`).
- Drivers: secure (principle 16), essential (principle 10), verifiable (principle 11).
- Options:

  | Option | Risk removed | Design cost | Verifiable | Essential | Convenience | Effort | Score |
  | --- | --- | --- | --- | --- | --- | --- | --- |
  | A. Status quo, with proposals 1 and 2 (ADR 0096, user's decision) | 1: the release notes, deletions, approved merges, future endpoints | 5 | 5: the eight fields every day | 2 | 5 | 5 | 3.15 |
  | B. The App reads only; the eight fields join what the owner compares (proposal 4) | 5 | 5 | 3 | 5 | 4 | 4 | 4.55 |
  | C. The App reads only; the eight fields out of the file (rejected by ADR 0096) | 5 | 5 | 2 | 5 | 4 | 4 | 4.45 |
  | D. No App: the check by hand only (rejected by ADR 0096) | 5 | 5 | 1 | 5 | 2 | 4 | 4.15 |

- Choice: B, against ADR 0096, whose "Revisit when" and ADR 0104 send this question here.
  ADR 0096 accepted the key because "`monad-deps` already holds contents and workflows
  write, and the rulesets keep any key from `main` without a pull request and a green
  `Gate`". Its context changed three times: a contents key reaches `main` without review
  through a bot's branch (T1); it can make tags and releases (T3); and no key that only
  reads sees every setting anyway (T4). After proposals 1 and 2 the key still reaches
  the notes and the deletion of every release, and whatever GitHub adds to Contents
  write; in exchange it shows eight settings, none of which is a control, since squash
  only is in the ruleset `main-branch`. A surface without a need breaks principle 16.
- The case for the runner-up, A: the user chose to compare every setting every day;
  with proposals 1 and 2 the write reaches little; and an owner who changes a merge
  setting without `task settings` is seen only at the next run by hand. B holds because
  only the owner can change those settings, none guards anything, and the owner already
  runs `task settings` after a change on purpose.
- What would prove B wrong: one of the eight fields turning out to guard something the
  rulesets do not, or GitHub showing them to a key that reads (then ADR 0096 "Revisit
  when" holds, and nothing is traded).
- Door: two-way; the owner can grant Contents write again.
- Cost: none on the machines; serves Secure.
- Test: with proposal 4, the check fails when the token of `monad-settings` sees the
  merge settings, which GitHub shows only to a key that writes contents, so every green
  run proves the App writes no contents. The App page itself is in no file.
- Effort S once proposal 4 exists, by `/devops-implementa` and the owner: the owner drops
  Contents write on the App page and accepts it on the installation; the comment of
  zizmor on `settings.yml:59`, the help of `scripts/settings`, `topics/ci/github.md` and
  the ADR change. Undo: grant it again.
- Touches: GitHub (the App), `.github/workflows/settings.yml`, the root
  `scripts/settings`, `claude_docs/topics/ci/github.md`; a new ADR that supersedes the
  Contents write of ADR 0096.

## Next

- `claude_docs/topics/ci/github.md` ("Settings of GitHub" and "The GitHub Apps") and the
  help of the root `scripts/settings` say that the check needs "the login of the owner,
  or `monad-settings`" and that the App reads the settings with Administration read; the
  docs of GitHub say it cannot see the Actions policies or the bypass lists (T4). This
  run was told to write its report only, so the lane `ci` fixes both.
- `scripts/ci/auto-merge` leaves the auto-merge of a benchmark armed after its 480 s
  wait (`:146-160`), so such a pull request stays a target of T1 until it merges;
  turning the auto-merge off at the timeout shrinks the window. For `/devops-analizza`.
- The pinned docs of GitHub now say a lockfile of the workflow dependencies "supersedes
  SHA pinning" and covers the actions inside a composite action such as
  `cachix/install-nix-action` (`secure-use.md`, after `:133`;
  `data/features/actions-workflow-lockfiles.yml`, `fpt: '*'`, at `c5b9dcb2f554`). For
  `/devops-analizza`.
- The owner's `gh` login on the PC holds the scope `repo` with no end date, admin of the
  repository (`gh auth status`): any program of the user can turn off a ruleset (T6).
  Outside the hosts of this audit; a login with an end date and fewer scopes is the
  owner's choice.
- No doc says how to rotate an App key after a theft: the order (new key, update the
  environment secret, delete the old key on the App page) and how to check that the old
  one is gone. Dimension 10.
- Detection: the rule insights of the rulesets (`GET /rulesets/rule-suites`, Rulesets
  read, `server-to-server-permissions.json`) show refused pushes, so a key that probes
  after proposals 1 and 2 leaves a trace; nothing reads them. Not proposed until one
  refusal is seen.
- The steps to check the ISO live only in the release notes
  (`scripts/release/publish:94-106`), which every contents key can edit on an immutable
  release (`immutable-releases.md:25`). The same steps in a file on `main`, linked from
  the notes, would keep them under review.
- Any contents key can delete a release: its ISO is gone, and the tag name of an
  immutable release can never be used again (`immutable-releases.md:22`). After proposal
  2 the tag stays; accepted until it happens.
- `github:andreaaazo/monad/stable` asks GitHub to resolve a bare name
  (`github.cc:412-430`); `heads/stable` resolves to the same commit
  (`gh api repos/andreaaazo/monad/commits/heads/stable`, `7e15659d58b2`, 2026-12-16), and
  Nix takes a ref with a slash (`github.cc:50-59`). One string in
  `modules/nix/updates.nix` would remove the doubt of T3 on a tag `stable` even while
  the ruleset of proposal 2 is turned off.
- `create-github-app-token` v3.4.0, the latest (2026-11-18), has no input for Rulesets
  or Variables, so the token of Settings asks every permission of its App; after
  proposal 5 every one of them only reads.
- The environments' `can_admins_bypass` and branch policies: not known whether an App
  with Actions read sees them whole; the first run of Settings tells (already an open
  point of `topics/ci/github.md`).

## Already the best

- One App per job that writes, its key a secret of an environment that only `main` may
  use, with `deployment: false` (ADR 0027, `.github/settings.json`); a tag named `main`
  cannot deploy to an environment whose policy is a branch (`deployments-and-environments.md:58`).
- `stable`: `stable-branch-release` exempts only `monad-release`, `stable-branch` has an
  empty bypass list and binds both gates to GitHub Actions (`integration_id` 15368), so a
  key with checks write cannot report them; `monad-release` has no Workflows write (ADR
  0102).
- `release:publish` checks the exact tag and `verify-asset` on a release made before
  (`scripts/release/publish:242-265`), and the immutable releases are on.
- No deploy key, no secret of the repository, one collaborator (all read on GitHub on
  2026-12-16).
- Tokens of one hour, and `cache-mode: none` in every job that holds a key (ADR 0094).
- The host takes a branch that only monadOS Release moves, not a local folder, and only
  when the owner runs `nh os switch`; one substituter with its key.

## To decide

1. Proposal 1, the ruleset on every branch but `main` and `stable`, made by the owner on
   GitHub: does it enter the first batch? Recommended: yes, with the batch or before it:
   it closes T1 while #79 is open, and needs no code.
2. Proposal 2: the ruleset of ADR 0104 on every tag instead of `monados-*`, a change to
   your decision of today. Recommended: yes, by a small margin: it costs nothing more,
   since the ruleset is not made yet; if you keep `monados-*`, no host changes.
3. Proposals 4 and 5: Settings compares what a key that only reads can see, you compare
   the rest with `task settings:check`, and `monad-settings` drops Contents write, both
   against ADR 0096. Recommended: yes, both in the first batch: without proposal 4 the
   first run of Settings is red at the Actions policies, and the only fix that clears it
   from CI is Administration write. Before that, look at the page of `monad-settings` on
   GitHub: if it already has Administration write, take it away first.
4. Proposal 3 in the first batch. Recommended: yes, one input on two jobs, and its rule.

No finding of the critic is left to decide.

## Independent critique

- Level: full, because the focus is the keys of the jobs of CI that write or hold a key
  ("The level of a run" of `claude_docs/critique.md`: "a job of CI that writes or holds
  a key", "keys and secrets"; between two levels the higher wins). As an audit with a
  focus, phase 4 assessed alone and one critic attacked the proposals (`skills.md`,
  "Subagents").
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings, finding 2 split into 2a and 2b: 9 accepted, 1 rejected, 0 to decide;
  1 withdrawn after the rebuttal (2b). Cost: 143,816 tokens and 9 minutes 18 seconds for
  the critique, 144,957 tokens and 7 seconds for the rebuttal, as the completions of the
  subagent report them.

### Brief

```text
You are the critic of a security audit of monados, run by the skill `/security-analizza` with a focus. Work in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados` (the repo root is its parent, `/home/andreaaazo/Dev/monad/.claude/worktrees/ci`).

## The work

The draft report `claude_docs/reports/security/2026-12-16-contents-write-keys.md` (its section "Independent critique" is still PENDING: that is where your reply goes). It holds the surface, the threat model, the scorecard and five proposals. The focus it was given: the keys of the GitHub Apps and the tokens of the monad monorepo that can write contents, with the uncommitted work of the branch `lane/ci` (HEAD e81ae00) as the state to judge; the question, from finding 5 of `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`: no ruleset protects the tags, every token with contents write can create a tag or a release (`monad-deps`, `monad-bench`, and `monad-settings`, whose token asks no `permission-*` and so gets every permission of its App, `.github/workflows/settings.yml`); should `monad-settings` keep writing contents, and what else such a key reaches. Facts and decisions the report must keep: ADR 0096 (decided by the user) gave `monad-settings` contents write and rejected a read-only App; ADR 0104 (decided by the user on 2026-12-16): only `monad-release` creates the tags `monados-*`, by a ruleset the owner makes on GitHub (not made yet), and `release:publish` checks a release made before; no check of the author or of the tag commit for now.

## The bar

Read each whole before you judge:
- `CLAUDE.md` (of `monados/`), `claude_docs/principles.md`, `claude_docs/README.md` (sections "Reports" and "An argued choice"), `claude_docs/critique.md`, `claude_docs/sources.md`.
- `.claude/skills/security-analizza/SKILL.md` (the bar of this audit: threats before controls, evidence before opinion, every cost named, each control with its test, precedence of the user's choices, boundaries with `/devops-analizza`).
- `.claude/skills/revisiona/checklist.md`, sections on doors, "Security", "Services".
- The ADRs in force of the area: `claude_docs/decisions/0027-*.md`, `0040-*.md`, `0073-*.md`, `0094-*.md`, `0096-*.md`, `0097-*.md`, `0101-*.md`, `0102-*.md`, `0104-*.md`; `claude_docs/topics/ci.md`, `claude_docs/topics/ci/github.md`, `claude_docs/topics/release.md`.
- The code the report cites: `.github/workflows/*.yml`, `.github/actions/setup/action.yml`, `.github/settings.json`, the root `scripts/settings`, `monados/scripts/release/publish`, `monados/modules/nix/updates.nix`, `tools/maps/templates/workflows.tmpl`.

## Rules you keep by words

- No WebFetch. Read sources as `claude_docs/sources.md` says: GitHub through `gh api`, GET only (no `--method` other than GET; `-f`/`-F` only with `--method GET`); `github/docs` at commit `c5b9dcb2f554dc5c34011f3f26935f7babeae2a2`; `NixOS/nix` at tag `2.35.6`; `renovatebot/renovate` at `44.257.9`; `actions/create-github-app-token` at `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc`. No GraphQL (it is a POST).
- No long test: no `task test*`, no image, no VM, no sudo. Write nothing in the working tree; a scratch trial goes in a `mktemp -d`.
- Change nothing on GitHub.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Attack first: the facts the threat model rests on (each path T1 to T7, in particular T1 and T4), whether each of the five proposals would work and what it would break (bots, the owner, the release, Renovate, the benchmarks, the Settings workflow), options the report missed, a rejected option dismissed without the driver it loses on, a risk without the test that proves its mitigation, the scores of the matrices, the respect of the user's decisions and of the boundaries of the skill, and what the report claims as verified that is only inferred.
```

### Reply

- What I was given: the draft `monados/claude_docs/reports/security/2026-12-16-contents-write-keys.md`, its focus, the bar (CLAUDE.md, principles, README "Reports" and "An argued choice", critique.md, sources.md, the SKILL.md of `/security-analizza`, the checklist, ADRs 0027, 0040, 0073, 0094, 0096, 0097, 0101, 0102, 0104, the topics on CI and the release), and the code the report cites. I was not given the author's verdict. The brief lists facts and user decisions the report has to keep. I treated those as constraints, not as conclusions.
- Tools: Read, Bash, WebSearch (not used), Yield, SubagentHandback. All GitHub reads were `gh api` GET calls. I used one anonymous `curl` GET. I wrote only to `mktemp -d` folders (`/tmp/tmp.7g3mXNyPkw` for the pinned `github/docs` data, and one scratch folder for a mise trial). I changed nothing in the worktree or on GitHub.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **T2 gets wrong how a job leaks its key, and leaves out the two jobs most exposed.** T2 says the danger is the tools installed "before the key enters". GitHub-hosted runners give every step passwordless `sudo`, and GitHub says a compromised action "would have access to all secrets". So any code that runs anywhere in the job, before or after the token step, can read the private key. One way is the memory of the runner's worker process, read with `sudo`; the step order does not protect it. That has two effects. (a) T2 names only Compare and Publish. It leaves out the Renovate job, which holds the `monad-deps` key (contents and workflows write, Exempt on `main`). That job runs the Renovate image under Docker, with `RENOVATE_BINARY_SOURCE: install` (it downloads tools while it runs) and `mise install` / `mise lock` (`.github/workflows/renovate.yml:71-84`). It also leaves out Propose, which runs the third-party JavaScript action `peter-evans/create-pull-request` next to the `monad-bench` token (`monados-benchmarks.yml:165-182`). (b) Proposal 3 says that after `modules: false`, "what runs next to the key is mise, `gh`, `jq`, `task` and, for Publish, Nix". That understates it: Publish still runs `cachix/install-nix-action`, a composite action, and Nix downloads. Proposal 3 is still worth doing, but its "risk removed 4" and the T2 row are reasoned from a false premise. | important | `content/actions/reference/runners/github-hosted-runners.md:80` of `github/docs` at `c5b9dcb2f554` ("run using passwordless `sudo`"); `content/actions/reference/security/secure-use.md:131-133` at the same commit; `renovate.yml:71-84`; `cachix/install-nix-action@382a9ed9` `action.yml:29` `using: 'composite'` | the premise is verified in the docs; that secrets sit in the worker's memory is inferred (that is how known compromises of actions read them), not shown in the pinned docs | a GitHub doc stating that the secrets of a job are out of reach of a step with `sudo` once the step that used them has ended |
| 2 | **Proposals 3 and 4, and part of 1, are pipeline design, which the skill tells the audit to hand to `/devops-analizza` and not weigh here.** SKILL.md "Boundaries": "The pipeline, its supply chain and the release belong to `/devops-analizza` ... name that skill and do not weigh it here." Proposal 3 changes the setup of two CI jobs and adds a `tools/maps` rule under I5 of ADR 0101, a devops ADR. Proposal 4 adds a mode to `scripts/settings`. Its threat, T4 (Settings red, then a wrong fix), comes from no adversary and changes nothing on a machine. The report's reason, that "the key question ends on the machines", covers proposals 1, 2 and 5, which concern who can reach `stable`. It does not cover 3 and 4. In practice `/implementa` would take two pipeline changes that the devops skill never weighed against its own ADRs (0094, 0101). | important | `.claude/skills/security-analizza/SKILL.md`, "Boundaries"; the report, "Touches" of proposals 3 and 4 | verified | an instruction from the user, not only from the coordinator, that extends this audit to the CI design |
| 3 | **Proposal 2 picks an option against a user decision taken the same day. Its stated reason misreads that ADR, and the report breaks its own rule.** The report states that an option against a choice of the user is "scored but not chosen (precedence 1)", yet it chooses option C against ADR 0104 (`monados-*`, decided by the user on 2026-12-16). Its reason is that "ADR 0104 ... did not weigh a release under another name". ADR 0104's Context does say "any token that writes contents can create a tag or a release". What it never weighed is the `~ALL` pattern, and that is not a change of context: no new fact has appeared since the decision. Proposal 4 also replaces ADR 0096's "compare every setting every day" (user's decision) and does not mark that as a user's decision. Proposal 5 is legitimate, because ADR 0104's "Revisit when" sends that question to this skill. Proposals 2 and 4 should be presented as "user's decision; recommend revisiting", with what is new. | important | the report, "Proposals" intro, and "Choice" of proposal 2; `decisions/0104-*.md`, Context and Rejected; `decisions/0096-*.md`, "Why it wins" ("the user chose to compare every setting") | verified | a fact found after ADR 0104 that changes its context |
| 4 | **Proposal 1 claims too much for option B, and leaves out two options.** "It wins on risk over C, since it also closes the owner's branches": under B, `monad-deps` and `monad-bench` are Exempt on every branch except `main` and `stable`, so both can still push to the owner's lane branches. B closes them to only two of the four keys. Missed option: one catch-all ruleset that exempts only the admin role, plus one ruleset per bot prefix (`renovate/**`, `benchmarks/**`). That closes the owner's branches to every key and ties each bot to its own prefix. Its reach gain is small (T7), but the matrix should show it. Missed setting: bypass mode `always` instead of `exempt` for the bots on this new ruleset. With `exempt` GitHub writes no audit entry, which the report itself cites under dimension 10. The topic doc explains why `main-branch-review` needs Exempt (auto-merge), but that reason does not apply to pushes. | minor | the report, proposal 1, Choice; `repos.json` of `github/docs` at `c5b9dcb2f554`: "When `bypass_mode` is `exempt`, rules will not be run for that actor and a bypass audit entry will not be created"; `claude_docs/topics/ci/github.md`, "The GitHub Apps" | verified (the claim); inferred (that `always` works for pushes made through the API) | a GitHub doc saying `always` does not apply to API pushes by an Integration |
| 5 | **T1 is missing the option that closes it at the bots themselves: tie the auto-merge to the commit the bot made.** `gh` v2.107.0 sends `--match-head-commit` as `expectedHeadOid` on `enablePullRequestAutoMerge`. The REST merge endpoint has a `sha` parameter, and Renovate has `platformAutomerge: false`. In addition, `scripts/ci/auto-merge` leaves auto-merge armed after its 480 s wait (`:149-160`), so a pull request like #93 stays a target for any contents key until it merges. Turning auto-merge off at the timeout shrinks that window. Limits: the GraphQL doc does not say what `expectedHeadOid` does on auto-merge when the head moves, and the script's `update-branch` loop changes the head itself. | minor | `cli/cli` at `v2.107.0`, `pkg/cmd/pr/merge/http.go:77-80`, `merge.go:184`; `schema.docs.graphql` of `github/docs` at `c5b9dcb2f554`, `EnablePullRequestAutoMergeInput.expectedHeadOid` ("The expected head OID of the pull request."); `scripts/ci/auto-merge:146-160` | inferred (what GitHub does with it) | a test, or a GitHub doc, showing that auto-merge with `expectedHeadOid` still merges after a foreign push |
| 6 | **Some facts were already out of date when the critique ran.** #93 is no longer open: it merged at 2026-12-16T19:50:24Z, `merged_by: monad-bench[bot]`, so only #79 is still open. `main` is at `0db806c11855`, not `1c7a6c6aa816`. The Summary, T1, proposal 1 and To decide 1 still say "#79 and #93 are open". The merge of #93 does show T1's mechanism (a bot merging without review). | minor | `gh api repos/andreaaazo/monad/pulls/93 --jq '{state,merged_at,merged_by:.merged_by.login}'`; `gh api repos/andreaaazo/monad/commits/main --jq .sha` | reproduced | none: say when each fact was read |
| 7 | **Arithmetic and scale errors in the matrices.** Proposal 2, option D: 4·.35 + 5·.15 + 4·.10 + 3·.15 + 4·.10 + 3·.15 = 3.85, not 4.03. The choice does not change. Proposal 4, option B: "risk removed 0" is outside the 1-5 scale. It also gets design cost 5 for giving a CI key the power to delete rulesets, which contradicts the report's own text. Proposal 2, option D's "risk removed 4" is the same as C's even though D is C plus a check that helps while the ruleset is off; it should be at least C's. | minor | the report, the matrices of proposals 2 and 4, with its stated weights | verified | none |
| 8 | **Scorecard dimension 7 contradicts T4 and proposal 4.** Its evidence says "`stable` guarded by two rulesets, compared every day once Settings runs". T4 and proposal 4 say a CI key can never see the bypass lists, which say who may move `stable`, so the daily run never compares them. | minor | the report, Scorecard row 7, against T4 and proposal 4 | verified | none |
| 9 | **"Already the best" calls SHA pinning the best, but the pinned GitHub docs say otherwise.** They say workflow dependency lockfiles "supersede SHA pinning" and cover transitive actions, such as those inside the composite `cachix/install-nix-action`. The feature is available on github.com. This belongs to `/devops-analizza`: name it there and drop the line here. | minor | `content/actions/reference/security/secure-use.md` (the paragraph after `:133`) and `data/features/actions-workflow-lockfiles.yml` (`fpt: '*'`) of `github/docs` at `c5b9dcb2f554` | verified (in the docs) | none |

- **Runner-up.** The strongest case is for proposal 2 B, the user's own pattern `monados-*`. The only person who installs the ISO is the owner, and the owner knows the tag scheme and runs `gh attestation verify --signer-workflow`. So a fake release under some other tag, even one marked latest, reaches no host. Meanwhile every contents key can already edit the notes of the real release (`immutable-releases.md:25`), and C does not stop that. C adds friction, since every tag would need the ruleset turned off, to block a threat with almost no reach in a personal fleet, and it overrides a decision the user made the same day. For proposal 1, the runner-up that removes the most risk is D (the bots lose Exempt, 4.05 against 4.15). It is excluded only because it is the user's decision, which is correct.
- **Right as it is** (each point I tried to break and could not):
  - T1 mechanism. App commits are signed (`30858d8c5f39`: `verified: true, valid`, committer `web-flow`). #92 merged as `monad-deps[bot]`. Auto-merge is disabled only by a push from someone "without write permissions" (`automatically-merging-a-pull-request.md:25`). Renovate enqueues auto-merge at creation (`configuration-options.md:310-311` at `44.257.9`). `main-branch` and `main-branch-review` cover only `~DEFAULT_BRANCH`. T1 rests on the documents and holds; the report correctly says it was not tested end to end.
  - T4 in the docs. "List/Get a repository Actions policy" needs Administration **write**. `bypass_actors` is returned only with "write access to the ruleset". Rulesets is read-only for Apps, and the ruleset history endpoints need Administration write too, so they are no way around it. `scripts/settings:236` reads the policies, and `read_api` stops on a refusal (`:190-197`). This fact is already at `HEAD`.
  - Proposal 5's evidence. An anonymous GET misses exactly the eight merge fields plus `security_and_analysis`, which I reproduced. "To view merge-related settings, you must have the contents:read and contents:write permissions" is in "Get a repository".
  - The Contents-write list in the permission table: refs, releases, `/merges`, `/dispatches`, `PUT /pulls/{n}/merge`, branch rename. Matches the file at `c5b9dcb2f554`.
  - `create-github-app-token@f418cff` has no input for Rulesets or Variables, which I confirmed from its `action.yml`.
  - Nix 2.35.6 resolves the ref with `api.github.com/repos/{o}/{r}/commits/{ref}` (`github.cc:412-430` at tag `2.35.6`). A ref with a slash becomes `ref` (`:50-59`). `programs.nh.flake` is `github:andreaaazo/monad/stable?dir=monados` (`modules/nix/updates.nix:7`).
  - Exposure window. `stable` pins nixpkgs `a349d4b3ce42`, `lastModified` 2026-12-09T18:26:48Z.
  - GitHub state the report claims. Settings is not on GitHub; there is one tag, `monados-20261214.7e15659d58b2`; there are five branch rulesets. `stable-branch` binds both gates to `integration_id` 15368. A key with checks write therefore cannot fake a gate, and `monadOS Gate` runs only on `push` to `main` (`monados.yml` "on").
  - Proposal 3 does not break `task release:publish`. Scratch trial: in a subfolder whose own module tool is missing, the root `task` shim still runs (`task --version` → `3.55.0`, `go 1.0.1 (missing)`). That was with mise 2026.12.6 on the PC, not the mise pinned in CI. `publish` uses the `gh` it builds with Nix (`:213-226`) and never calls mise.
  - The scores of proposals 1, 3 and 5, and of 2 A-C and 4 A, C, D, match the stated weights.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | rerun: `github-hosted-runners.md:78-80` at `c5b9dcb2f554` says the runners "run using passwordless `sudo`". Fixed: X1 now says any code anywhere in the job can take the key; T2 names what runs beside each of the four keys, with Renovate and Propose; proposal 3 names `cachix/install-nix-action` and Nix among what stays in Publish, and argues its risk from the code that leaves the job, not from the order of the steps |
| 2a | Accepted | proposals 3 and 4 change only pipeline files; the report now says every proposal is carried out by `/devops-implementa`, which weighs its cost on the pipeline against ADRs 0094 and 0101 (Boundaries, and the Effort of 3, 4, 5) |
| 2b | Rejected | the arguments of the run set its focus: "the keys of the GitHub Apps and tokens of the monad monorepo that can write contents ... and what else such a key reaches"; proposal 3 weighs who can take the keys of `monad-release` and `monad-settings`, proposal 4 the permission a key would get, and both reach `stable`. Withdrawn by the critic after the rebuttal |
| 3 | Accepted | the intro now says that an option the user rejected is not chosen unless its context changed, and that a choice of the user recommended for a revisit is marked "user's decision"; proposals 2, 4 and 5 carry that mark in their titles or options, with the facts read today that the ADRs did not weigh (GitHub attests a release made by any key; Nix resolves a bare name; an App with Administration read sees neither the policies nor the bypass lists); ADR 0104 did not reject `~ALL` (its options name only `monados-*`), so proposing it re-asks no rejected option; the critic's runner-up case is now in proposal 2, which holds by a small margin |
| 4 | Accepted | the Choice of proposal 1 now says B shuts the owner's branches to the two keys that are not bots only; options E (three rulesets) and F (auto-merge bound to the bot's head) are in the matrix and lose on essential and on risk; the bypass mode Always is proposed for the bots on the new ruleset, with Exempt as the fallback, marked inferred |
| 5 | Accepted | rerun: `pkg/cmd/pr/merge/http.go:77-80` of `cli/cli` at `v2.107.0` sends `expectedHeadOid`; `scripts/ci/auto-merge:146-160` leaves the auto-merge on after its wait. Option F in proposal 1, and a line in "Next" for `/devops-analizza` |
| 6 | Accepted | rerun: #93 `closed`, `merged_at` 2026-12-16T19:50:24Z, `merged_by` `monad-bench[bot]`; `main` at `0db806c11855`. The header, the Summary, T1, proposal 1 and To decide 1 now say when each fact was read |
| 7 | Accepted | recomputed with the stated weights: proposal 2 D is 3.85; proposal 4 B now scores risk 1, the lowest of the scale, and essential 1, so 3.00, and the Choice says B breaks principle 16 whatever its score; no choice changes |
| 8 | Accepted | row 7 now says Settings compares the rulesets every day except their bypass lists, which a key that only reads cannot see |
| 9 | Accepted | rerun: `secure-use.md` after `:133` says a lockfile "supersedes SHA pinning", and `data/features/actions-workflow-lockfiles.yml` has `fpt: '*'`. SHA pinning left "Already the best", and a line in "Next" names `/devops-analizza` |

### Rebuttal

Sent to the critic:

```text
Rebuttal, one round, of the one important finding I reject in part. Your finding 2 is split:

- 2a, Accepted: proposals 3 and 4 change only pipeline files (`settings.yml`, `monados-release.yml`, `tools/maps`, the root `scripts/settings`), so the report now says they are implemented by `/devops-implementa`, which weighs their cost on the pipeline against ADRs 0094 and 0101, and not by `/implementa`.
- 2b, Rejected: that they should not be weighed in this audit at all. Counter-evidence: the arguments of the run, which set its focus, are "the keys of the GitHub Apps and tokens of the monad monorepo that can write contents ... should monad-settings keep writing contents, and what else such a key reaches" (the brief you got quotes them). The SKILL.md "Focus, if any" takes that text as the scope, and `skills.md` ("To decide", "Subagents") has the coordinator start skills with such arguments. Proposal 3 weighs who can obtain the private keys of `monad-release` (which moves `stable`) and `monad-settings`; proposal 4 weighs the permission a key would get (Administration write lets a CI key delete every ruleset, including `stable-branch-release`, so it reaches `stable` and every host). Both are "what else such a key reaches", the stated focus, and both end on the machines through `stable`. Your accepted finding 1 is itself about proposal 3's premise, which shows the key exposure is inside the threat model.

Withdraw 2b, or keep it with new evidence. Reply in one short block.
```

The answer of the critic:

> I withdraw finding 2b. Your counter-evidence holds and I have no new evidence against
> it. The run's focus quotes "what else such a key reaches", and the SKILL.md takes that
> text as the audit's scope. SKILL.md "Boundaries" also gives this audit "what reaches
> them through `stable`". Proposal 3 weighs who can get the private key of
> `monad-release`, the key that moves `stable`. Proposal 4 weighs whether a CI key would
> get Administration write, which could delete `stable-branch-release`. Both paths end on
> the hosts through `stable`, so weighing them here is in scope. Finding 2a, as you
> accepted it, keeps the part that still matters: proposals 3 and 4 are carried out by
> `/devops-implementa`, measured against ADRs 0094 and 0101. My other findings are
> unchanged.

## Sources

All read on 2026-12-16.

- The repo at `e81ae00` with the uncommitted work of `lane/ci`: `.github/workflows/`
  (`settings.yml`, `renovate.yml`, `monados-release.yml`, `monados-benchmarks.yml`, the
  triggers of all six), `.github/actions/setup/action.yml`, `.github/settings.json`,
  `.github/CODEOWNERS`, the root `scripts/settings`, `scripts/ci/auto-merge`,
  `Taskfile.yml`, `mise.toml`, the `mise.toml` of each module,
  `monados/scripts/release/publish`, `monados/modules/nix/updates.nix`,
  `tools/maps/templates/workflows.tmpl`; ADRs 0027, 0096, 0101, 0102, 0104;
  `claude_docs/topics/ci.md`, `topics/ci/github.md`, `topics/release.md`,
  `code/modules/nix.md`, `code/installer.md`; the review
  `reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`.
- The host `vader`, from `monados/`: `surface.nix`, `programs.nh.flake`,
  `system.autoUpgrade.enable`, `nix.package.version`.
- GitHub through `gh` 2.107.0, GET only: the environments and their secret names, the
  rulesets, the collaborators, the deploy keys, the hooks, the secrets of the
  repository, the workflows, `git/matching-refs` of heads and tags, `commits/stable`,
  `commits/heads/stable`, `commits/refs/heads/stable`, `commits/tags/stable` (422), the
  open and recent pull requests, their commits and `auto_merge`, `monados/flake.lock` on
  `stable` and `main`. `user/installations` answered 403 (a token of an OAuth App), so the
  permissions of the Apps were not read.
- `curl` without a token, GET `https://api.github.com/repos/andreaaazo/monad`; `gh` GET
  `repos/NixOS/nixpkgs`: the fields missing to a reader without push.
- `github/docs` at `c5b9dcb2f554` (2026-12-16):
  `src/github-apps/data/fpt-2026-03-10/server-to-server-permissions.json` (file of
  2026-12-15), `src/rest/data/fpt-2026-03-10/repos.json` ("Get a repository", "Get a
  repository ruleset", "Create or update file contents", the bypass modes and ref
  patterns), `src/rest/data/fpt-2026-03-10/actions.json` (the Actions policies),
  `content/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets.md:25-35`,
  `content/code-security/concepts/supply-chain-security/immutable-releases.md:22-25`,
  `content/pull-requests/how-tos/merge-and-close-pull-requests/automatically-merging-a-pull-request.md:25`,
  `content/authentication/managing-commit-signature-verification/about-commit-signature-verification.md:146-150`,
  `content/actions/reference/security/secure-use.md:131-140`,
  `content/actions/reference/runners/github-hosted-runners.md:78-80`,
  `data/features/actions-workflow-lockfiles.yml`,
  `content/pull-requests/how-tos/commit-changes/comparing-commits.md:47`,
  `content/actions/reference/workflows-and-actions/deployments-and-environments.md:58`.
- `NixOS/nix` at `2.35.6`, the Nix of the pinned nixpkgs: `src/libfetchers/github.cc:25-75`
  and `:405-430` (its last change, `303fc45c71cb`, 2026-04-10).
- `cli/cli` at `v2.107.0`: `pkg/cmd/pr/merge/http.go:74-82`.
- `actions/create-github-app-token` at `f418cff` (v3.4.0) and its latest release, v3.4.0
  of 2026-11-18: `action.yml`.
- `renovatebot/renovate` at `44.257.9`: `docs/usage/configuration-options.md:305-312`
  and `:4277-4295`.

Not verified: the permissions of the four Apps (no GET reads them for a private App);
that the first run of Settings fails as T4 says (the docs say so; it never ran); how
GitHub resolves `commits/stable` when a tag of that name exists; that an App with
Administration read sees `security_and_analysis`; that "Restrict updates" leaves an
Exempt bot and the owner's "Update branch" free, and that the bypass mode Always lets an
App push through the API; what GitHub does with `expectedHeadOid` on an auto-merge; that
the secrets of a job stay in the memory of the runner's worker; the end-to-end path T1,
which only a write would prove.
