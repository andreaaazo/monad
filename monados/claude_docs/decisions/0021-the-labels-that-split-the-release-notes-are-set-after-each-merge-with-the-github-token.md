<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0021. The labels that split the release notes are set after each merge, by a workflow of its own, with the `GITHUB_TOKEN`

- Status: Superseded by 0181
- Date: 2026-12-19
- Area: `ci`
- Decided by: user

## Context

The user wants the release notes split by the type of each pull request. GitHub groups
the notes it generates only by labels: "Labels that qualify a pull request for this
category" (`automatically-generated-release-notes.md:48` of `github/docs` at
`92b5c4d58ad6`), and no label carries the type today, so "Changes" of
`monados-20261218.d3c1e8191dc4` holds five types. The type is in the title of each pull
request, which `task lint:title` lints. The options were weighed in
`claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md`,
proposal 1: with a fifth App the labels score 385, below the status quo at 410; with the
`GITHUB_TOKEN`, 440. The rule it relaxes is one GitHub App for each job that writes
(`claude_docs/topics/ci.md:126-133` and `claude_docs/topics/ci/github.md:125`, the user
decided), whose two exceptions, each `alert` and ISO, have reasons that do not hold for a
job on `main`. Asked "with which credential does the job that labels after each merge on
`main` write", the user chose "GITHUB_TOKEN (Recommended)" on 2026-12-19.

## Drivers

1. Least privilege, from principle 16: the smallest credential that can add a label, for
   the shortest time, with only the code of `main` beside it.
2. Essential, from principle 10: one job and no key to keep, for a present use, the notes.
3. Single source of truth, from principle 9: the type is read from the title, never typed
   again.
4. Loud, from principle 11 and the invariant of the same name in
   `claude_docs/topics/ci.md`: a pull request left without its label turns a workflow red.

Constraint, a choice of the user: one GitHub App for each job that writes, its key in an
environment that only `main` may use; this ADR relaxes it for this job alone, by the
user's choice.

## Options

| Option | 1. Least privilege | 2. Essential | 3. One source | 4. Loud |
| --- | --- | --- | --- | --- |
| Status quo: two categories, no label | nothing new (verified) | the use stays unmet (verified, the notes of 2026-12-18) | — | — |
| A. A workflow on `push` to `main`, the `GITHUB_TOKEN` with `pull-requests: write` | a token that ends with its job (inferred from the name `GITHUB_TOKEN` of each run); `main` changes only by a pull request merged by squash, never by a push (`main-branch` in `../.github/settings.json`, verified), so the job runs only code that was merged | one workflow with its `alert` (inferred from the `alert` rule of `tools/maps`) | the title of the pull request (verified: `gh pr view --json title`) | a type with no label fails: the job reads the label before it adds it, and "Get a label" answers 404 for none (`src/rest/data/fpt-2022-11-28/issues.json` of `github/docs` at `92b5c4d58ad6`, verified; tried with a stub `gh` on 2026-12-19) |
| B. As A, with a fifth App, `monad-labels` | a private key that lasts until revoked; workload federation of Apps is a preview for Apps owned by an organization (GitHub changelog, 2026-12-18), and the owner is a user (`gh api repos/andreaaazo/monad`, verified) | an App, an environment and a secret, made by hand by the owner, as the four others (verified, `claude_docs/topics/ci/github.md`) | as A | as A |
| C. A job on `pull_request`, with a script of ours | a write token on the event that runs the workflow file of the pull request (`securely-using-pull_request_target.md:22`, verified); a fork gets a read-only token (same line, verified) | runs at each edit of the title, and removes the old label (inferred) | as A | as A, but a fork is skipped or red (inferred) |
| D. The Autolabeler of `release-drafter/release-drafter`, on `pull_request` | as C, with code of others beside the write token (verified: its README, "Autolabeler", asks `pull-requests: write`) | configuration only (verified, same section) | its regexes copy the types (inferred) | v8.0.0 of 2026-12-16 waits for the 7 days of `minimumReleaseAge` (`../.github/renovate.json:61`, verified) |
| E. Notes written by `release:publish` | our code beside the key that moves `stable` (verified, `claude_docs/topics/release.md`) | rejected in `claude_docs/topics/release.md:176` (verified) | — | — |
| F. `actions/labeler` v7.0.0 | as C (verified, its README asks `pull-requests: write`) | matches "the paths of files being changed or the branch name" only (`README.md:5` at `bf12e9b`, verified) | no title | — |

## Decision

- Chosen: A, as the user chose: the labels are set after each merge, by a workflow of its
  own on `push` to `main`, whose job writes with the `GITHUB_TOKEN` and asks
  `pull-requests: write` alone.
- Why it wins: on driver 1 over B, a token that ends with its job against a key that lasts;
  on driver 2 over B, no App, environment or secret; on driver 1 over C and D, no write
  token on the event of a pull request. It loses on one point: the label exists only
  after the merge, so an open pull request carries none. Accepted, since the only use is
  the notes, made after it. Driver 3 is partly lost: the labels on GitHub are a second list
  of the types, which GitHub needs, held by the failure of `gh` on a missing one.
- Details: the design of the job, how it reads the type, where the parse is tested, and how
  the categories of `../.github/release.yml` follow the types, is proposal 1 of the report
  above, a proposal of Claude and no choice of the user; ADR 0023, the target
  architecture, holds it as its tenth invariant, and `claude_docs/topics/ci.md`, "Labels",
  how it works.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2: the use stays unmet | the notes of `monados-20261218.d3c1e8191dc4` | the notes had no reader |
| B | drivers 1 and 2 | the changelog of 2026-12-18; the owner is a user | GitHub federated Apps owned by a user, so an App would need no key |
| C | driver 1 | `securely-using-pull_request_target.md:22` | a label had to be on an open pull request |
| D | drivers 1 and 3 | its README, "Autolabeler"; its release of 2026-12-16 | as C, and its release older than `minimumReleaseAge` |
| E | driver 1 | `claude_docs/topics/release.md:176` | the notes needed more than labels can group |
| F | driver 3 | `README.md:5` at `bf12e9b` | the type lived in the paths |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `pull-requests: write` is not enough to add the label | the job calls three endpoints of REST, each of which takes `pull_requests` (`server-to-server-permissions.json` of `github/docs` at `92b5c4d58ad6`), and "`pull-requests: write` permits an action to add a label to a pull request" (`github-token-scope-descriptions.md:30`, same commit) | seen on 2026-12-19: the first run of Labels (50469528772), on the merge of #131, added `ci` to it |
| A title the parse cannot read reaches `main` | `task lint:title` runs the parse, `../tools/commits/scripts/type`, on every title commitlint accepts | a broken parse made `lint --title` exit 65 in a scratch copy on 2026-12-19 |
| A type with no label on GitHub | the job reads the label before it adds it, and exits 69, so the workflow turns red and its `alert` opens an issue | "Get a label" answers 404 for none (`src/rest/data/fpt-2022-11-28/issues.json` of `github/docs` at `92b5c4d58ad6`); tried with a stub `gh` on 2026-12-19 |
| A run dropped or cancelled leaves a pull request without its label | one group for the workflow with `queue: max`, which keeps up to 100 runs waiting and cancels only those past 100 (`actions-group-concurrency.md:18` of `github/docs` at `92b5c4d58ad6`); `tools/maps` holds it | none for a run cancelled by hand: the pull request lands in "Other changes", a hope |
| The workflow moves to another trigger, asks more, or takes a key | a rule of `tools/maps` that compares whole the keys of its top, its permissions and defaults, its trigger, its concurrency, its jobs, the keys, permissions and steps of its job, and fails on any secret, as for monadOS Release Token (ADR 0018) | twenty-two breaches seen red in a scratch copy on 2026-12-19 |

## Confirmation

- `tools/maps/templates/workflows.tmpl`, in `task check`: it fails when `labels.yml` leaves
  `push` to `main` alone, asks more or less than `contents: read` and
  `pull-requests: write`, names a secret, takes an environment, sets more at its top, or
  runs more than its checkout, its setup and `../scripts/ci/label`.

## Critique

- `claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md`,
  "Independent critique". The strongest objection: the `GITHUB_TOKEN` breaks the rule of
  one App for each job that writes (finding 2, accepted), settled by the user, who chose
  the token. On this ADR: it first recorded details of design as choices of the user
  (finding R1, accepted), and its confirmation held nothing of the decision (finding R2,
  accepted); both fixed here. The script ships with no test of its own, as no script of
  `../scripts/ci/`: tried with a stub `gh` in eight cases, it stays an open point of
  `claude_docs/topics/ci.md` for a later `/qa-analizza` (the user decided, 2026-12-19).
- `claude_docs/reports/reviews/2026-12-19-implementation-the-labels-of-the-pull-requests-and-an-ai-review.md`,
  "Independent critique". The strongest objection on this ADR: it said the script would
  get its test in the implementation (finding 4, accepted), that `queue: max` cancels no
  run (finding 6, accepted), and it cited lines that had moved (finding 8, accepted); all
  fixed here.

## Consequences

- A third job writes with the `GITHUB_TOKEN`, beside each `alert` and ISO. A label for each
  type joins `../.github/settings.json`, and Settings compares them each morning.

## Revisit when

- GitHub federates Apps owned by a user, so an App would need no private key; or the
  notes of GitHub group by something other than labels.
