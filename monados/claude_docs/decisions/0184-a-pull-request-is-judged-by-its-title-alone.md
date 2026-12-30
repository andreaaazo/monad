<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0184. A pull request is judged by its title alone, which the squash takes as its whole message

- Status: Accepted
- Date: 2026-12-30
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the details, Claude

## Context

- The squash took the message of a single commit, or the title and every message (`COMMIT_OR_PR_TITLE`, `COMMIT_MESSAGES`). So CI linted
  every commit of a pull request.
- A stranger who edits in the browser gets `Update README.md`, red, and a browser cannot amend it. The analysis: proposal 4 of
  `claude_docs/reports/devops/2026-12-30-the-repository-for-many-developers.md`.

## Drivers

1. What enters `main` was judged before (principle 11): a wrong message there is red for good.
2. A stranger can mend every red with what they have: a browser.
3. One source (principle 9): the notes, the labels and `main` read the same text.

## Options

| Option | 1. Judged | 2. Mended | 3. One source |
| --- | --- | --- | --- |
| Status quo: every message and the title | yes | not in the browser (tried, the audit) | two texts: the commit, or the title |
| A. The title alone; the squash takes it, with no message | yes, by the setting that a rule of `tools/maps` holds | a title is edited in the browser, and CI runs again | one |
| B. Every message, as a warning | no: the squash can take the message of the one commit | yes | two |
| C. Every message, red but on a pull request | yes | in CI; `task verify` of a contributor is red on what CI takes, against row 9 of ADR 0023 | one |

## Decision

- Chosen: A. On a pull request `task lint:title` judges the title; `task lint:commits` judges what `main` holds, and only names the
  others without a signature.
- Why: on driver 2 over the status quo and C, on 1 and 3 over B. It loses to C on a push to `main` with no pull request, which
  must ask for its judgement, `task lint:commits -- --all`: accepted, since the ruleset of `main` refuses such a push when it is not loosened.
- Details: `claude_docs/topics/ci/contributors.md`, "The title and the messages".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | `Update CONTRIBUTING.md` turned Commits red (the audit's measures) | a browser could amend |
| B | driver 1 | `configuring-commit-squashing-for-pull-requests.md`, `github/docs` at `4810584f` | the squash never took a message |
| C | driver 2 | the critic of this change, its runner-up | commits kept entering `main` with no pull request |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The setting goes back, and a message nobody judged reaches `main` | `tools/maps` wants both values in `../.github/settings.json`; Settings compares them with GitHub each morning, by GraphQL | two breaches of `test_docs.py`; `test_settings.py` |
| A line GitHub adds, `Co-authored-by`, passes a limit: `main` is red for good | no rule reads the length of a body | a test of `test_lint.py` |
| A commit pushed to `main` with no pull request is judged only there | `lint:commits` says how many it did not judge, and names `--all` | a test of `test_lint.py`; that who pushes runs it, a hope |

## Confirmation

- `../tools/maps/templates/types.tmpl` and `../tools/commits/scripts/test_lint.py`, in CI.

## Critique

- The strongest objection, blocking, accepted: Settings left the two values out, since REST hides them from a token that reads, so this ADR
  rested on a file alone. GraphQL shows them: `../scripts/settings` reads them there.

## Consequences

- `main` keeps no message of the commits: the why is in the pull request.
- The setting changes on GitHub before the commit enters `main`.

## Revisit when

- GitHub lets a browser amend a commit.
