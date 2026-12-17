<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0095. The settings of GitHub are recorded in `.github/settings.json`, and checked every day

- Status: Superseded by 0096
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

Rulesets, environments, the permissions of Actions, the approval of forks, the merge
and security settings, the labels and the variables lived only on GitHub. Four of them
had drifted from their ADRs by 2026-12-16, and nothing showed a later change. ADR 0062
asks for the settings of GitHub as files. The analysis:
`claude_docs/reports/devops/2026-12-16-all.md`, proposal 5.

## Drivers

1. Verifiable, from principle 11: a setting that changes without a commit turns a check
   red within a day.
2. Secure, from principle 16: no key in CI that can change the settings.
3. Essential, from principle 10: no service, state file or tool beyond what the repo
   pins.
4. Consistency, from principle 13: the pattern of `docs` and `docs:check`.

## Options

| Option | Verifiable | Secure | Essential |
| --- | --- | --- | --- |
| Status quo: the settings in docs | four drifts unseen, sure | no key | yes |
| A file written from GitHub by `task settings`, compared by `task settings:check`, by hand | a drift is seen at the next run by hand | the login of the owner, only to read | `gh` and `jq`, pinned |
| The same, and a daily workflow with a read-only GitHub App, `monad-settings` | a drift is seen within a day; a planted change failed `--check` on 2026-12-16 | a key that only reads, in an environment only `main` may use | one App and one workflow |
| A file of the wanted settings, applied by a task with the admin login | a drift is seen when it is applied | the owner's login writes | code that writes the settings, which no test can try without changing them |
| OpenTofu with `integrations/terraform-provider-github` | yes | a key that writes, and a state file | a provider and a state for one repository |
| `repository-settings/app` or `github/safe-settings` | yes | a hosted third party with admin write, or a service to run | a service |

## Decision

- Chosen: `.github/settings.json`, written whole by `task settings` from GitHub through
  the root `scripts/settings` (GET only, the pinned `gh` and `jq`), compared by
  `task settings:check`, which the workflow Settings runs every morning and by hand with
  the token of `monad-settings`, a GitHub App that only reads. The owner changes a
  setting on GitHub, then records it with `task settings` in a pull request.
- Why it wins: it is the only option that sees a drift within a day with no key that
  writes. It costs one App and one workflow more than running the check by hand.
- The analysis proposed a task that applies the file; it was turned into one that writes
  the file from GitHub, because code that writes the settings could not be tried without
  changing them, and the diff of the pull request already shows each change.
- Details: `claude_docs/topics/ci.md`, "Settings of GitHub" and "The GitHub Apps".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | verifiable | the four drifts of 2026-12-16 | never |
| By hand only | verifiable | a drift waits for the next run | the owner ran it at every change |
| Applied from a file | secure, verifiable | the code that writes cannot be tested read-only | GitHub had a dry run for each setting |
| OpenTofu | essential | a state backend and a writing key | many repositories shared the settings |
| A hosted app or service | secure, essential | admin write for a third party, or a server | the repository moved to an organization with one |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The token of the App sees fewer fields than the owner | the script fails and names the field or the endpoint | a null `security_and_analysis` failed with its name, and a bad token with the endpoint, on 2026-12-16 |
| GitHub changes the shape of an answer | the API version is pinned (`X-GitHub-Api-Version: 2026-03-10`) | a hope, until GitHub retires that version |
| `create-github-app-token` v3.4.0 cannot ask Rulesets or Variables | the token takes the App's permissions, which only read; zizmor's `github-app` is ignored on that line with the reason | the App's permissions, set by the user, and `task settings` |
| The file and GitHub disagree before the first run | the user runs `task settings` after applying ADR 0093 | `task settings:check` passed right after `task settings` on 2026-12-16 |

## Confirmation

- Settings, every day: `task settings:check` exits 1 with the diff when GitHub and the
  file disagree, and its `alert` opens an issue.

## Critique

- PENDING: no critic ran on this change. The session that made it did not launch one,
  and the user chose on 2026-12-16 to leave it for later.

## Consequences

- A setting changed on GitHub needs its pull request, or Settings is red the next
  morning.
- The user creates `monad-settings`, its environment and its variable before the
  workflow reaches `main`.

## Revisit when

- GitHub retires the API version 2026-03-10.
- `create-github-app-token` gets inputs for Rulesets and Variables: the token then asks
  each one.
