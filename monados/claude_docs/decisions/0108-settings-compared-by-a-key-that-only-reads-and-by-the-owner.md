<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0108. The settings of GitHub are recorded in `.github/settings.json`; Settings compares every day what a key that only reads can see, the owner compares every setting, and `monad-settings` never gets Administration write (supersedes 0096)

- Status: Accepted
- Supersedes: 0096
- Date: 2026-12-16
- Area: `ci`
- Decided by: user

## Context

ADR 0096 (the user decided) recorded the settings of GitHub in `.github/settings.json`,
written by `task settings` and compared every day by the workflow Settings with the token
of `monad-settings`, so that every setting would be compared every day. It assumed that
an App with Administration read sees every setting but the merge settings. The security
audit `claude_docs/reports/security/2026-12-16-contents-write-keys.md` (T4, proposal 4)
read the opposite in the docs of GitHub: an App sees the Actions policies only with
Administration write ("List repository Actions policies", `actions.json`), and the
bypass list of a ruleset only with "write access to the ruleset" ("Get a repository
ruleset", `repos.json`), which only Administration write gives an App, as the Rulesets
permission only reads (`server-to-server-permissions.json`); all three read again at
`github/docs` `dc428f9a2c66` on 2026-12-16. `scripts/settings` read both and stopped on
a refusal, so the first run of Settings would be red, and the one fix from CI would give
a key in CI the power to delete every ruleset. The user decided on 2026-12-16 against
ADR 0096 on this point.

## Drivers

1. Secure, from principle 16: the key in CI can do no more than read, so it can undo
   none of the controls it compares.
2. Fail loud and truthful, from principle 11: a run is red only on a real drift, and
   says what it left out.
3. Verifiable, from principle 11: every setting in the file is compared, and a change
   without its commit is seen.

Constraints: one App per job that holds a key, its key in an environment only `main` may
use (ADR 0027, the user decided); the owner changes a setting on GitHub by hand, and no
code writes the settings (ADR 0095).

## Options

The options of proposal 4 of the audit, with its scores out of 5, beside the rest of
ADR 0096:

| Option | Secure | Loud and truthful | Verifiable |
| --- | --- | --- | --- |
| Status quo: every section, as `monad-settings` (2.80) | no key that writes administration | no: red every morning at the Actions policies, from the docs, not run | nothing, while red |
| `monad-settings` with Administration write (3.00) | a key in CI that deletes every ruleset and changes every environment, `PUT /rulesets/{id}` under `administration` | yes | every setting every day |
| An option of `scripts/settings` for a key that only reads: it compares every section but the Actions policies, the bypass lists of the rulesets and the merge settings, says so in one line, and fails when GitHub shows the token one of them; Settings runs it, the owner's `task settings:check` compares everything (4.15) | a key that only reads | yes: and a green run proves the key writes neither administration nor contents | every setting, the hidden ones when the owner runs the task |
| The Actions policies and the bypass lists out of the file (3.90) | a key that only reads | yes | nobody compares who may move `stable` or skip the review |
| No App: the check by hand only, from ADR 0096 | no key in CI | yes | a drift waits for the next run by hand |
| The token of the owner in CI, from ADR 0096 | the owner's rights on every repository, and a token that expires | yes | every setting |

## Decision

- Chosen: the option for a key that only reads. `.github/settings.json` is written whole
  by `task settings` from GitHub with GET requests (the root `scripts/settings`, the
  pinned `gh` and `jq`), with the login of the owner, which sees every setting;
  `task settings:check` compares every setting, with the same login. The workflow
  Settings runs `task settings:check:read-only` (`scripts/settings --check --read-only`)
  every morning, after a merge that changes the file, and by hand, with the token of
  `monad-settings`: it compares the file and GitHub without the Actions policies, the
  bypass lists of the rulesets and the merge settings, prints one line that says so, and
  fails with exit 65 when GitHub shows the token one of them. `monad-settings` reads
  Administration, Metadata, Actions, Issues, Variables and Rulesets, and never gets
  Administration write (the user decided); it writes no contents (ADR 0109). It is
  installed on this repository only; its key is in the environment `monad-settings`,
  which only `main` may use.
- Why it wins: it loses on verifiable to Administration write, which would compare
  everything every day, and that is accepted because Administration write gives a key
  in CI the power to undo every control it checks: it breaks principle 16 whatever its
  score. It wins over taking the policies and the bypass lists out of the file because
  the bypass lists, who may move `stable` and skip the review, stay recorded and
  compared by the owner. The line "fails when GitHub shows the token one of them" makes
  each green run a proof that the key cannot write administration.
- The owner still changes a setting on GitHub by hand, then records it with
  `task settings` in a pull request.
- Details: `claude_docs/topics/ci/github.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | loud and truthful | the policies need Administration write (`actions.json`), and `scripts/settings` stopped on a refusal | GitHub showed the policies and the bypass lists to a key that reads |
| Administration write | secure | a key in CI that can delete `stable-branch-release` (`server-to-server-permissions.json`, `PUT /rulesets/{id}` under `administration`) | never (the user decided) |
| The policies and the bypass lists out of the file | verifiable | the bypass lists say who may move `stable` and skip the review, and would no longer be compared by anyone | the bypass lists were in another file the owner compares |
| By hand only | verifiable | a drift of a setting that a key can read waits for the next run by hand | the owner ran it at every change |
| The token of the owner in CI | secure | admin rights on every repository, and an end date; ADR 0027 (the user decided) | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A key that only reads sees a hidden setting after all, against the docs | the run fails with exit 65 and names it; the docs are read again | with a stub `gh` over the answers of GitHub on 2026-12-16, each of the three hidden parts shown to the token failed with its message, and the owner's login with `--read-only` failed on the Actions policies (`claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`) |
| A drift of a bypass list, a policy or a merge setting waits for the owner's next `task settings:check` | the owner runs `task settings` after each change made on purpose | with the same stub, a drift of a merge setting, a bypass list and the policies passed `--read-only` and failed `--check` with the owner's login: a hope that the owner runs it |
| `security_and_analysis` needs more than Administration read for an App, as "admin permissions" in "Get a repository" may mean | the run fails with exit 65 and names the field; then it joins what `--read-only` leaves out, within this decision. Before the merge, the owner can try it with a fine-grained token that holds only the permissions of the App (the steps in `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`) | a planted answer without it failed with its name on 2026-12-16 (ADR 0096); a GET without a token and one of the owner's login on `cli/cli`, where it cannot write, had no such block; the first run of Settings, or the owner's trial, tells |
| GitHub changes the shape of an answer | the API version is pinned (`X-GitHub-Api-Version: 2026-03-10`) | a hope, until GitHub retires that version |

## Confirmation

- Settings: `task settings:check:read-only` exits 1 with the diff when GitHub and the
  file disagree on what a key that only reads sees, and 65 when GitHub shows the token
  more ("the token sees …") or leaves out a setting it should read ("GitHub did not
  return …"); its `alert` opens an issue `red`. `task settings:check`, with the login of the
  owner, exits 1 on any drift. None in `task check`: `scripts/settings` is a Bash script,
  and a test of one with a stub `gh` would be a new level of test (principle 13).

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, section
  "Independent critique", at the full level: 13 findings in two rounds, all accepted.
  Its strongest objection, important: GitHub shows `security_and_analysis` only with
  "admin permissions", which for an App may mean more than Administration read, so every
  run of Settings could be red from the first morning; and exit 65 meant both "the token
  sees too much" and "GitHub did not return a setting", while the docs gave only the
  first reading. It ended accepted: the risk above names it, with a trial the owner can
  run before the merge, and the confirmation, `claude_docs/topics/ci/github.md` and the
  row of Compare in `CONTRIBUTING.md` tell the two messages apart. The code stays: to
  leave the field out before GitHub shows the need would drop a setting from the check
  on a guess. Next, a green run proves what the App holds only while the token asks no
  `permission-*`; "Revisit when" says so.

## Consequences

- The bypass lists, the Actions policies and the merge settings are compared when the
  owner runs `task settings:check`, not every morning.
- `task settings:check:read-only` fails with the login of the owner, who sees every
  setting: on the PC the owner runs `task settings:check`.

## Revisit when

- GitHub shows the Actions policies or the bypass lists to a key that only reads.
- `create-github-app-token` gets inputs for Rulesets and Variables: the token then asks
  each permission by name (v3.4.0 of 2026-11-18, the latest on 2026-12-16, has none),
  and a green run no longer proves what the App holds, only what the token asked.
