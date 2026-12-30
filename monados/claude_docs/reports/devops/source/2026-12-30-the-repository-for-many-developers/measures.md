<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The measures of the audit of the repository for many developers, 2026-12-30

Read with `gh`, read only, at `d772c9ad`, up to 2026-12-30 20:40 UTC. Nothing was changed on GitHub.

## What the repository is today

| Fact | Value | Command |
| --- | --- | --- |
| Owner, forks, stars, people with access | a user, 0, 0, 1 | `gh api repos/andreaaazo/monad`, `.../collaborators` |
| Pull requests | 443: 415 merged, 27 closed, 1 open; 264 of the merged of the owner, 151 of two bots, none from a fork | `gh pr list --state all` |
| Issues | 51, all of bots; 5 open | `gh issue list --state all` |
| Issue types | Bug, Feature and Task, all on; no issue field | GraphQL, `issueTypes`, `issueFields` |
| Scopes of the merged | monados 250, deps 71, armorer 55, repo 28, the six others 11 | the titles |
| Merged with no label of type | 115 of 415, all before Labels; since then 0 of 286 | the labels |
| Labels no issue or pull request carries | the 10 defaults of GitHub; `build`, `revert`, `style` | `search/issues`, `label:"<name>"` |
| Notes of `monados-20261229.f828230857b8` | 190 lines, 52 of armorer, 110 of monados | `gh release view` |

## CI of a pull request

The last 103 finished first attempts since 26 December, 86 green; 3,490 jobs.

| Runs | Wall, median and p90 | Machine minutes, median and mean | Jobs |
| --- | --- | --- | --- |
| All green | 10.5 min, 16.5 | 24, 52 | 33 |
| No test of a machine changed, 50 | 8.9, 11.4 | 18, 19 | 34 |
| One changed, 36 | 14.9, 18.1 | 94, 98 | 33 |

By job, median: Test 8.4 min, since today in two halves of 6.8; Checks 4.5; the list 2.2; Lockfiles 0.8; Commits 0.6.
Runs for each pull request of a person merged on 25 and 26 December: 2.0, p90 4, over 126. From its first green to its merge:
p90 101 minutes, 127 hours in all, the later pushes of its author included.

## The rule "up to date with `main`", with 2, 5 and 20 people

A model, not a measure of the future. A day of 10 hours, 200 times; the pull requests arrive at random; each takes, at every run, the
time and the machine minutes of one of the 86 green runs above; no run is red. The people, and 2 or 4 pull requests a day for each,
are assumptions: what counts is the pull requests a day.

- By hand: after each merge every green one is updated at once; the first green again merges.
- One by one: a program updates only the next in line.
- Merge queue: each is tested again on the sum of those before it, five at once.
- Machines busy: the mean over the day, with those of `main`. Measured on 2026-12-30, 06:37 to 16:10 UTC, after the last cut of that
  load: 24 runs of CI, 4,826 minutes, 201 each; monadOS, one run at a time, 4,142 minutes, 7 machines without a pause. The model
  charges both to each merge as they were that day.

| Pull requests a day | Way | Wait after green, median and p90 | Hours a day, all together | Runs each | Machines busy, of 40 |
| --- | --- | --- | --- | --- | --- |
| 8 (2 people, 4 each) | by hand | 0 min, 11 | 0.3 | 1.2 | 11 |
| | one by one | 0, 12 | 0.3 | 1.2 | 11 |
| | merge queue | 11, 17 | 1.7 | 2.0 | 11 |
| | by hand, CI half as long | 0, 0 | 0.1 | 1.1 | 10 |
| 20 (5 people, 4 each) | by hand | 0, 18 | 2.4 | 1.6 | 17 |
| | one by one | 0, 22 | 2.6 | 1.4 | 16 |
| | merge queue | 11, 16 | 4.2 | 2.0 | 17 |
| | by hand, CI half as long | 0, 6 | 0.5 | 1.2 | 15 |
| 30 | by hand | 0, 29 | 6.8 | 2.1 | 25 |
| | one by one | 11, 34 | 7.0 | 1.6 | 22 |
| | merge queue | 11, 17 | 6.4 | 2.0 | 22 |
| | by hand, CI half as long | 0, 8 | 1.3 | 1.4 | 19 |
| 40 (20 people, 2 each) | by hand | 10, 54 | 16.5 | 3.1 | 39 |
| | one by one | 20, 64 | 18.2 | 1.8 | 27 |
| | merge queue | 12, 18 | 9.0 | 2.0 | 28 |
| | by hand, CI half as long | 0, 10 | 2.9 | 1.6 | 24 |
| 80 (20 people, 4 each) | by hand | 21, 531 | 192 | 13.6 | does not fit |
| | one by one | 189, 358 | 259 | 2.0 | 48 |
| | merge queue | 13, 22 | 19.7 | 2.0 | 48 |
| | by hand, CI half as long | 5, 29 | 21.2 | 3.6 | 59 |

- Against the facts: on 25 and 26 December 72 pull requests merged a day, and waited 63 hours a day; the model gives 71 at 60, 192 at
  80. It is hard on the rule: people choose what to merge first, and the bots' changes are short.
- A first version drew a new time at each update, which favours the short runs: it gave 7.4 hours at 40 a day, not 16.5. The critic
  found it.
- At 80 a day no way fits: `main` alone takes 34 machines of 40.

## A label on an open pull request: how long it would wait

Replayed on the 346 pull requests opened since 2026-12-16 20:22 UTC.

| The sweep runs | Wait, median | p90 | Longest |
| --- | --- | --- | --- |
| after each push to `main` | 6 min | 16 | 108 |
| only by an hourly cron, as GitHub ran that of Renovate (60 runs, 13 to 30 December) | 6 h between two runs | 10.6 h | 29.7 h |

Of the 71 pull requests open 30 minutes or more, 69 would have had their label while open. A run of Labels takes 49 seconds.

## The path of a stranger, step by step

Read in the files at `d772c9ad`, and tried in a scratch clone where a line says so.

| Step | What happens | Verdict |
| --- | --- | --- |
| Clone and tools | `scripts/bootstrap` works in a new clone (tried, tools already on the PC) | holds |
| "Branch off `main`", push | the guide pushes to this repository; `side-branches` refuses all but an admin and two Apps. "Fork" is nowhere in `../CONTRIBUTING.md` | stops here |
| Rebase | `git fetch origin && git rebase origin/main`: in a fork `origin` is the fork, so nothing moves | misleads |
| Signature | "GitHub refuses unsigned commits": a fork takes them. `task lint:commits` is green on one (tried); GitHub blocks it at the merge (`required-signed-commits.md`) | told last; proposal 2 |
| Message, from the browser | `Update CONTRIBUTING.md`: Commits red, "type may not be empty" and a link to the site of commitlint (tried); a browser cannot amend | stops here |
| Title | GitHub takes the message for it; red, and mended by editing it | holds, the message names no page of ours |
| CI starts | after a click of the owner on each run: `all_external_contributors`; twice for each pull request | waits for one person |
| Secrets | no job of CI on a pull request asks one; the token of a fork reads | holds |
| GitGuardian, required | it reports on the upstream repository, by its docs; no fork ever tried it here | not verified |
| Generated files | `task check` is red and `../CONTRIBUTING.md` names `task docs` and `task generate`; Nix is needed | holds |
| Up to date | the owner or the author presses "Update branch"; under the setting above, CI waits for a click again | waits for one person |
| Label | none while open; its type after the merge | proposal 3 |
| Review | the owner alone | user's decision |
| The guide says 4 and 15 minutes of CI | 8.9 and 14.9 | out of date |

- `git log --format=%G?` says `N` of a signed commit too, when `gpg.ssh.allowedSignersFile` is not set (tried: 338 of 753). The header
  `gpgsig` of the commit tells the truth: 749 of 753.

## The metrics

| Metric | Value | Window | Command | Latest |
| --- | --- | --- | --- | --- |
| CI on a pull request | median 10.5 min, p90 16.5 | 86 green since 26 December | `actions/runs/{id}/jobs` | 11.6, 19.0 |
| Runs for each pull request of a person | 2.0 | 126, 25 and 26 December | `ci.yml/runs` | 2.6 |
| Merged with its type | 286 of 286 | since Labels | `gh pr list` | none |
| Machine minutes of `main` a push | 374 | 24 pushes, 30 December | `actions/runs/{id}/jobs` | none |
| Hourly cron, between two runs | median 6 h, longest 29.7 | 60 runs | `renovate.yml/runs` | 5.4 on average |
| Reds on `main` | CI 13 of 49, monadOS 2 of 45, Labels 10 of 50 | last 200 runs | `actions/runs` | CI red 73 h of 74 |
| Releases (DORA) | 7 | 90 days | `gh release list` | 5 |

Lead time, recovery and rework: outside the focus. Reviews of the owner: every pull request that is not theirs. Clicks: those, by the
runs each, if all come from strangers: 5 a day with 2 people, 26 with 5, over 1,000 with 20.

## The labels

| Label | Who sets it | Who uses it |
| --- | --- | --- |
| the 11 types | Labels, from the title; the form of an issue, `fix` or `feat` | the notes; both lists |
| `monados`, `armorer` | Labels, from the scope; the form | the list of each product; the notes of monadOS, which leave armorer out |
| `needs-triage` | the form | the owner, who takes it off once decided |
| `dependencies`, `red` | Renovate; Alert | the notes; Alert |

The ten defaults are on nothing, issues and pull requests, open and closed: `gh api -X GET search/issues -f
q='repo:andreaaazo/monad label:"bug"' --jq .total_count` gives 0 for each; `red`, the control, gives 49. Of all 494, 51 issues and
443 pull requests, 389 carry a label, and none of the ten.

For the owner, once the forms and `../.github/settings.json` are in `main`:

```bash
for label in accessibility bug documentation duplicate enhancement 'good first issue' 'help wanted' invalid question wontfix; do
  gh label delete "$label" --repo andreaaazo/monad --yes
done
gh label create monados --repo andreaaazo/monad --color 5319e7 --description 'Product: monadOS'
gh label create armorer --repo andreaaazo/monad --color 5319e7 --description 'Product: Armorer'
gh label create needs-triage --repo andreaaazo/monad --color fbca04 --description 'New issue, not yet read by the owner'
task settings:check
```

For the owner, after 4 January, with proposal 4:

```bash
gh api -X PATCH repos/andreaaazo/monad -f squash_merge_commit_title=PR_TITLE -f squash_merge_commit_message=BLANK
task settings:check
```

## The matrices

Scores 1 to 5; weights: security, durability, speed 3; reproducibility, essential, developer experience 2; cost, effort 1; at
most 85.

The choices serve: 1, Declarative and Essential; 2, Transparent; 3, Secure and Minimal, and costs Fast; 4, Essential; 5, Verifiable and
Protected.

| Option | Sec | Dur | Speed | Repr | Ess | DX | Cost | Effort | Sum | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1. Status quo, a blank issue | 3 | 3 | 2 | 4 | 5 | 1 | 5 | 5 | 54 | nothing sends a vulnerability to the private report |
| 1. Forms that set labels, three of them new | 5 | 5 | 4 | 5 | 4 | 5 | 5 | 4 | 79 | `syntax-for-issue-forms.md`; the labels are in a file |
| 1. Forms, and a job that labels | 4 | 3 | 5 | 4 | 2 | 5 | 4 | 3 | 65 | the event `issues`, a token that writes |
| 1. Native types, fields and statuses | 5 | 2 | 4 | 2 | 4 | 4 | 5 | 4 | 62 | Bug and Feature say `fix` and `feat` again; statuses in preview; in no file |
| 2. Status quo | 5 | 3 | 1 | 4 | 5 | 1 | 5 | 5 | 57 | the table above |
| 2. The guide starts from a fork, for all | 5 | 5 | 4 | 4 | 5 | 5 | 5 | 4 | 79 | one path; the owner, who cannot fork here, clones and adds `upstream` too |
| 2. A second guide, for forks | 5 | 3 | 4 | 4 | 2 | 3 | 5 | 4 | 63 | two copies of one path |
| 2. A script that opens the pull request | 4 | 3 | 4 | 4 | 2 | 4 | 5 | 2 | 60 | it needs the login of `gh`; the browser is left out |
| 3. Status quo, after the merge | 5 | 4 | 1 | 4 | 5 | 1 | 5 | 5 | 60 | the request of the user stays unmet |
| 3. A sweep from `main` | 5 | 5 | 4 | 5 | 4 | 4 | 5 | 4 | 77 | 69 of 71, in two busy weeks; NixOS/nixpkgs, `bot.yml`, each 10 minutes |
| 3. `pull_request_target`, for one file | 3 | 4 | 5 | 5 | 4 | 5 | 5 | 3 | 72 | blocked by default since 2 December; home-manager uses it |
| 3. A job on `pull_request` | 3 | 4 | 3 | 4 | 4 | 2 | 5 | 4 | 59 | a fork gets a token that reads: no label |
| 3. `workflow_run`, after CI | 3 | 3 | 4 | 4 | 2 | 4 | 4 | 2 | 56 | waits for the approval of CI; a new event too |
| 4. Status quo, each commit linted | 5 | 3 | 2 | 4 | 4 | 1 | 5 | 5 | 58 | the browser cannot amend |
| 4. The title alone | 5 | 5 | 4 | 5 | 4 | 5 | 5 | 4 | 79 | the squash keeps nothing of the commits |
| 4. Each commit linted, as a warning | 5 | 3 | 4 | 3 | 3 | 3 | 5 | 4 | 63 | the squash may still take the message of the one commit |
| 5. Status quo | 3 | 4 | 3 | 3 | 5 | 2 | 5 | 5 | 60 | an access added is seen by nobody |
| 5. The people in `../.github/settings.json` | 5 | 5 | 3 | 5 | 4 | 4 | 5 | 4 | 74 | Metadata and Administration read, which `monad-settings` has; the page of the endpoint also asks write (not tried) |
| 5. Teams of an organization | 5 | 4 | 3 | 3 | 2 | 4 | 3 | 1 | 58 | still in no file; the decision of the user |

## The name `andreaaazo/monad`, for a move to an organization

- 7 lines in 6 workflows, `if` or `RENOVATE_REPOSITORIES`; 6 in `../tools/maps/templates/workflows.tmpl`; the tests of six
  scripts; one host, `vader`; the guides; the Go path `github.com/andreaaazo/monad` of 6 modules, in 179 files.
- With another name the `if` of Labels, Renovate, Settings, monadOS Release and its Token is false: the jobs are skipped, and their
  `alert`, which leaves out a skipped run, says nothing.
- Clones in the last two weeks: 16,128, `traffic/clones`, CI included. From 100 in a week GitHub "may permanently retire" the old
  name (`transferring-a-repository.md`): no new repository takes it.
- Only an organization has graded roles, teams and the merge queue.
- Moves by itself: issues, pull requests, releases, secrets, forks; old links and `git` are sent on.
- To install again: our four private Apps, on the new owner, and GitGuardian. Until then no merge.
- Runners at once: 40 on Pro, 20 on Free, 60 on Team. `vader`, if Nix does not follow the new address: not tried.

## Sources

- github/docs `4810584f`, 2026-12-23: `syntax-for-issue-forms.md`, `managing-issue-types.md`, `securely-using-pull_request_target.md`,
  `events-that-trigger-workflows.md`, `permission-levels-for-a-personal-account-repository.md`, `transferring-a-repository.md`,
  `required-signed-commits.md`, `limits.md`, `about-actions-policies.md`, `about-code-owners.md`, `about-issue-statuses.md`,
  `making-a-github-app-public-or-private.md`, the reusables `merge-queue.md` and `workflow-run-approve-public-fork.md`, and the
  data of REST, `collaborators.json` and `server-to-server-permissions.json`.
- GitHub changelog, read with `curl`, 2026-12-30: `2026-11-11-issue-types-and-fields-are-available-for-personal-accounts`,
  `2026-11-02-pull_request_target-blocked-by-default-december-2`, `2026-06-17-limit-open-pull-requests-for-users-without-write-access`.
- NixOS/nixpkgs `c8d1dda7`, `bot.yml`; nix-community/home-manager `92be9b82`, `labeler.yml`; cli/cli `fea3a83c`, `docs/triage.md`;
  kubernetes/kubernetes `9480e993` and rust-lang/rust `31c7a11a`, whose forms set a label of kind.
- conventional-changelog/commitlint v21.3.0, `configuration.md`; docs.gitguardian.com, "Working with forked repositories", 2026-12-30.
