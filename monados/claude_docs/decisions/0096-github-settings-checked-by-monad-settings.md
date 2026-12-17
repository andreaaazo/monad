<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0096. The settings of GitHub are recorded in `.github/settings.json`, and `monad-settings` checks them every day and after each change

- Status: Superseded by 0108
- Supersedes: 0095
- Date: 2026-12-16
- Area: `ci`
- Decided by: user

## Context

ADR 0095 gave the daily check a GitHub App that only reads. Before it was created, the
docs of GitHub showed that a token sees the merge settings only with `contents: write`,
and `security_and_analysis` only with admin permissions (`github/docs`,
`src/rest/data/fpt-2026-03-10/repos.json`, "Get a repository", read on 2026-12-16): a
token without them gets no such fields, as a request without a token showed on the same
day. A read-only App would turn Settings red every morning. ADR 0095 also left out the
run after a merge that changes the file, which proposal 5 of
`claude_docs/reports/devops/2026-12-16-all.md` asked for.

## Drivers

1. Verifiable, from principle 11: every setting in the file is compared, and a change
   without its commit is seen within a day.
2. Secure, from principle 16: the key in CI can do no more than the check needs.
3. Essential, from principle 10: nothing beyond the pinned `gh` and `jq`, and one App.

## Options

| Option | Verifiable | Secure | Essential |
| --- | --- | --- | --- |
| Status quo: ADR 0095, an App that only reads | red every morning on the merge settings, from the docs; not tried with an App | no key that writes | yes |
| The App also writes contents | every field compared, from the docs | a key that can write contents of this repository, in an environment only `main` may use | yes |
| An App that only reads, and the merge settings out of the file | the merge settings unchecked; squash only stays in the ruleset `main-branch` | no key that writes | yes |
| No App: the check by hand with the login of the owner | a drift waits for the next run | no key in CI | yes |
| The token of the owner in CI | every field | the owner's rights on every repository, and a token that expires | yes |

## Decision

- Chosen: `.github/settings.json`, written whole by `task settings` from GitHub with GET
  requests (the root `scripts/settings`, the pinned `gh` and `jq`), compared by
  `task settings:check`. The workflow Settings runs it every morning, after a merge that
  changes the file, and by hand, with the token of `monad-settings`. That App reads
  Administration, Metadata, Actions, Issues, Variables and, where GitHub offers it,
  Rulesets, and writes Contents, the one permission that GitHub asks to show the merge
  settings (the user decided). It is installed on this repository only; its key is in
  the environment `monad-settings`, which only `main` may use.
- Why it wins: the user chose to compare every setting. It loses on security to the
  options that hold no key that writes; that is accepted because `monad-deps` already
  holds contents and workflows write, and the rulesets keep any key from `main` without a
  pull request and a green `Gate`, and from `stable` unless it is `monad-release`.
- The owner still changes a setting on GitHub by hand, then records it with
  `task settings` in a pull request: no code writes the settings (ADR 0095).
- Details: `claude_docs/topics/ci/github.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | verifiable | a false red every morning: the merge settings need `contents: write` | GitHub showed them to a read-only token |
| Merge settings out of the file | verifiable | auto-merge, deleting branches and the squash message would go unchecked | the user preferred no key that writes |
| By hand only | verifiable | a drift waits for the next run | the owner ran it at every change |
| The token of the owner | secure | admin rights on every repository, and an end date; ADR 0027 (the user decided) | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A tool of the job uses the token to write | the token lives one hour, for one repository; `cache-mode: none`; the rulesets require a pull request and `Gate` on `main` and allow only `monad-release` on `stable` | the rulesets, compared every day by this very check |
| `security_and_analysis` needs more than Administration read for an App | the script fails and names the field | a planted answer without it failed with its name on 2026-12-16; the first run of Settings tells |
| GitHub changes the shape of an answer | the API version is pinned (`X-GitHub-Api-Version: 2026-03-10`) | a hope, until GitHub retires that version |

## Confirmation

- Settings: `task settings:check` exits 1 with the diff when GitHub and the file
  disagree, and its `alert` opens an issue `red`.

## Critique

- `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`, the review of
  `e81ae00` at the full level, with two critics. The strongest objection, finding 5,
  important: the token of `monad-settings` gets every permission of its App, contents
  write among them, and no ruleset covers tags, so it could create the tag of a release
  first, which `release:publish` trusted. It ended in part: `release:publish` checks the
  exact tag and the asset of a release already published, and the owner makes a ruleset
  on the tags `monados-*` (ADR 0104, the user decided on 2026-12-16); whether
  `monad-settings` keeps writing contents goes to `/security-analizza`. Finding 6: the
  help of the root `scripts/settings` said that the App can only read; fixed.

## Consequences

- The user creates `monad-settings`, its environment, its secret and its variable before
  the workflow reaches `main`.
- A setting changed on GitHub needs its pull request, or Settings is red the next
  morning.

## Revisit when

- GitHub shows the merge settings to a token that only reads.
- `create-github-app-token` gets inputs for Rulesets and Variables: the token then asks
  each permission by name.
