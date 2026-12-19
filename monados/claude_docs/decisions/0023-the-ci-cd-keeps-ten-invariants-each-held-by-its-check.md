<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0023. The CI/CD keeps ten invariants, each held by its check

- Status: Accepted
- Date: 2026-12-19
- Area: `ci`
- Decided by: user

## Context

The CI/CD is built to last (`claude_docs/topics/ci.md`, "Built to last", the user decided):
nine invariants, kept by checks, lived only in that doc. The audit of 2026-12-19
(`claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md`,
"Target architecture") added a tenth, labels by type, with proposal 1. Asked where the
target architecture goes, the user chose "ADR con la proposta 1 (Recommended)" on
2026-12-19: an ADR, written with proposal 1, that a later change supersedes.

## Drivers

1. Fail loud, from principle 11: each invariant names the check that turns red when a
   change breaks it, or says that none does.
2. Single source of truth, from principle 9: the invariants are listed in one place, which
   `/devops-analizza` audits against and the docs point to.
3. Essential, from principle 10: no new tool to hold them.

Constraint, a choice of the user: the CI/CD is built to last ("Built to last" of
`claude_docs/topics/ci.md`).

## Options

| Option | 1. Loud | 2. One source | 3. Essential |
| --- | --- | --- | --- |
| Status quo: the nine in `claude_docs/topics/ci.md` | each with what keeps it (verified, the doc) | a doc, which any change may rewrite (verified, `claude_docs/README.md`, "When to write what") | nothing new (verified) |
| A. An ADR holds the ten, each with its check | as the status quo, the tenth too | changed only by a new ADR that supersedes it (verified, `claude_docs/README.md`, "Order") | nothing new (verified) |
| B. A policy engine, such as Conftest, holds them as rules | a rule for each, where it can read the files (inferred) | the rules | a new tool and its pin, beside `tools/maps`, which checks the workflows already (verified, `claude_docs/topics/ci.md`) |

## Decision

- Chosen: A, as the user chose. The CI/CD keeps these ten invariants. The invariants are
  the user's: the nine of "Built to last", and the tenth, approved with proposal 1 of the
  audit; each check is how the code keeps its invariant today, a design of Claude, which
  changes with the code and its docs, without a new ADR:

| # | Invariant | Its check | Holds on 2026-12-19 |
| --- | --- | --- | --- |
| 1 | Small: a new slice, host, tool or module of `../tools/` changes no workflow, and a benchmark or a job changes one list | `tools/maps`: the lists of the benchmarks, the `needs` of each gate and `alert`; the pattern `tools/[a-z][a-z0-9-]*` of `renovate.yml` | yes |
| 2 | Thin YAML: each `run:` calls one task or one script, at most piped to `tee` or redirected into a `GITHUB_*` file; the scripts that only CI runs are in `../scripts/ci/`; the `exit 1` of each gate, the page of a benchmark in the summary and the steps of the setup stay in YAML | none, by choice: each audit reads it | yes, read on 2026-12-19 |
| 3 | Automatic: every pin moves by Renovate, under one release age | none in `task check`: a red Renovate opens its issue | yes |
| 4 | Pinned: actions by full commit, which GitHub enforces; the runner by its version; an explicit shell and timeout; tools locked with their checksums | zizmor, actionlint, `tools/maps`, `task lock:check` | yes |
| 5 | Least privilege: each workflow reads at its top, each job asks what it writes, with the credential of the table "Which job holds which key" of `claude_docs/topics/ci.md` | zizmor, `tools/maps`, the environments of `../.github/settings.json` that Settings compares | yes |
| 6 | The settings of GitHub in a file | Settings, each morning (`claude_docs/topics/ci/github.md`) | yes |
| 7 | A verifiable release | `tools/maps` on the attestation of ISO; `release:publish` on the immutable releases (`claude_docs/topics/release.md`) | yes |
| 8 | Loud: each workflow that runs on `main` or on a schedule opens an issue when it fails | `tools/maps`: an `alert` in each of them, which needs every other job, or the gate, and runs `scripts/ci/alert`; its `if` is not compared (`claude_docs/topics/ci.md`, "Open points") | yes |
| 9 | Local parity: each job runs a task a developer runs, and each job but the gates and the alerts has its row in "When a Check Fails" of `../CONTRIBUTING.md` | `tools/maps`: a row for each job | yes |
| 10 | Labels by type: each merged pull request carries the label of its type, read from its title by the parse that `task lint:title` runs before the merge, and the release notes have one category for each type of commitlint | `tools/maps`: the types that `commitlint --print-config json` prints against the categories of `../.github/release.yml` and the labels of `../.github/settings.json`, and `labels.yml` whole; `task lint:title`; at run time, Labels red with its issue | yes: the owner created the eleven labels on 2026-12-19, and `../.github/settings.json` holds them |

- Why it wins: on driver 2 over the status quo, since the list changes only by a new ADR,
  and on driver 3 over B, which adds a tool to check what `tools/maps` checks. It wins
  nothing on driver 1 over the status quo: the checks are the same.
- Details: how each check works is in `claude_docs/topics/ci.md`, its parts, and
  `claude_docs/topics/release.md`; the tenth in ADR 0021 and in the same docs.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | `claude_docs/README.md`, "When to write what" | the invariants never changed |
| B | driver 3 | `claude_docs/topics/ci.md`, "What tools/maps checks of every workflow" | an invariant needed a parser that gomplate lacks, such as one of the shell (`claude_docs/topics/ci.md`, "Open points") |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A rule of `tools/maps` is relaxed or dropped, and its invariant breaks in silence | each rule was seen red on its breach in a scratch copy | none that lasts: the rules have no test of their own (`claude_docs/topics/ci.md`, "Open points"), a hope |
| Thin YAML breaks with no check | each audit reads it | none: a hope, by choice |

## Confirmation

- The checks of rows 1, 4, 5, 8, 9 and 10 run on every pull request, in CI: `task check`,
  and `task lock:check` for row 4. Those of row 6, and the environments of row 5, run each
  morning, in Settings; that of row 7 at each release, in `release:publish`, beside the
  rule of `tools/maps` on the attestation; row 10 also at run time, in Labels; rows 2 and 3
  have none. A change
  to the list is a new ADR that supersedes this one.

## Critique

- `claude_docs/reports/reviews/2026-12-19-implementation-the-labels-of-the-pull-requests-and-an-ai-review.md`,
  "Independent critique". The strongest objection on this ADR: it first wrote design of
  Claude under the choice of the user, and said every check ran in `task check` (finding
  7, accepted); both fixed here.

## Consequences

- `claude_docs/topics/ci.md` names the ten and points here; `/devops-analizza` audits
  against this table.

## Revisit when

- An invariant is added, changed or dropped: a new ADR supersedes this one.
