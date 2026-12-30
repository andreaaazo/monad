<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0181. An open pull request carries the labels of its type and of its product, set by a sweep that runs only the code of `main`

- Status: Accepted
- Supersedes: 0021
- Date: 2026-12-30
- Area: `ci`
- Decided by: user, who asked for it; the way, the session `manager-sessioni-claude`, which the user delegated

## Context

- The user, 2026-12-30: "the labeler works but does not show me the labels of the open pull requests". ADR 0021 rejected this unless a
  label "had to be" there: now it has to.
- It wins on row 10 of ADR 0023, "each merged pull request". Measures, and `workflow_run`:
  `claude_docs/reports/devops/2026-12-30-the-repository-for-many-developers.md`.

## Drivers

1. Least privilege (principle 16): no code of a pull request beside a token that writes; only `pull-requests: write` (ADR 0021).
2. A fork gets its labels as any other.
3. Essential (principle 10): no new event or permission without a need.

## Options

| Option | 1. Privilege | 2. Forks | 3. Essential | How soon |
| --- | --- | --- | --- | --- |
| Status quo: after the merge | holds | late | nothing new | never while open |
| A. A sweep, after each push to `main` and each hour | only `main` runs | yes | a schedule | 6 minutes at the median (replayed on two busy weeks); a quiet day, 6 hours |
| B. `pull_request_target`, for this workflow alone | only `main` runs | yes | an event GitHub blocks by default: an exception | about a minute |
| C. A job on `pull_request` | the workflow of the pull request | no: their token reads | nothing | about a minute |

## Decision

- Chosen: A. From the titles of the open and the just merged, Labels adds the type and the product, `monados` or `armorer`, and takes
  away one the title lost.
- Types and products are closed lists, which `tools/maps` compares with commitlint: a title is read before its lint, and
  `red(monados)` or `fix(red)` must get no `red`.
- An open title out of the lists gets none, with no error: CI tells its author.
- Why: on driver 1 over C, on 3 over B. It loses to B on time: accepted.
- Built after 2027-01-04; until then the code follows ADR 0021.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| B | driver 3 | `securely-using-pull_request_target.md` | a label came after a day, twice in a month |
| C | drivers 1, 2 | the same | no fork came |

`github/docs` at `4810584f`. NixOS/nixpkgs does A and B (`bot.yml`, `c8d1dda7`).

## Risks

| Risk | Mitigation | Proof, due with the change |
| --- | --- | --- |
| A hostile title | data from the API, never in a `${{ }}`; the closed lists | tests with quotes, `$(…)`, a line break, `fix(red)` |
| A label set by a person is lost | only types and products are touched | a test |

## Confirmation

- `tools/maps` compares `labels.yml` whole; `../scripts/ci/test_label.py` holds the script.

## Critique

- Finding 7 of the audit, accepted: the closed lists. The case for B, a quiet day: the cost, accepted.

## Consequences

- A new product is one name in the list and one label.

## Revisit when

- The case of B happens, or GitHub labels by the title.
