<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0109. `monad-settings` writes no contents: the owner alone compares the merge settings

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: user

## Context

ADR 0096 (the user decided) gave `monad-settings` Contents write, the one permission
GitHub asks to show eight merge settings ("To view merge-related settings, you must have
the `contents:read` and `contents:write` permissions", "Get a repository" of `repos.json`
in `github/docs`): `allow_auto_merge`, `allow_merge_commit`, `allow_rebase_merge`,
`allow_squash_merge`, `allow_update_branch`, `delete_branch_on_merge`,
`squash_merge_commit_message`, `squash_merge_commit_title`. It accepted the key because
`monad-deps` already wrote contents and the rulesets kept any key from `main` without a
pull request and a green `Gate`. ADR 0104 sent the question to `/security-analizza`. The
audit `claude_docs/reports/security/2026-12-16-contents-write-keys.md` (T5, proposal 5)
found that the context changed three times: a contents key reached `main` without review
through a bot's branch (T1, closed by ADR 0105); it could make tags and releases (T3,
closed by ADR 0106); and no key that only reads sees every setting anyway (T4, ADR
0108). After those, the key still reaches the notes and the deletion of every release, a
merge of a pull request the owner approved, `repository_dispatch`, and whatever GitHub
adds to Contents write later (`server-to-server-permissions.json`, `contents`). The user
decided on 2026-12-16 against the Contents write of ADR 0096.

## Drivers

1. Secure, from principle 16: the key in CI holds no permission the check does not need.
2. Essential only, from principle 10: no surface without a need; none of the eight
   settings is a control, since squash only is enforced by the ruleset `main-branch`
   (`allowed_merge_methods: ["squash"]`).
3. Verifiable, from principle 11: every setting in the file is still compared by
   someone.

Constraints: the settings are recorded and compared as ADR 0108 says (the user decided);
one App per job that holds a key (ADR 0027, the user decided).

## Options

The options of proposal 5 of the audit, with its scores out of 5:

| Option | Secure | Essential | Verifiable |
| --- | --- | --- | --- |
| Status quo, with ADRs 0105 and 0106 (3.15) | the key edits and deletes releases, merges an approved pull request, sends `repository_dispatch` | a write for eight settings that guard nothing | the eight every day |
| The App reads only; the eight settings join what the owner compares (ADR 0108) (4.55) | no key that writes | yes | the eight when the owner runs `task settings:check` |
| The App reads only; the eight settings out of the file, from ADR 0096 (4.45) | no key that writes | yes | the eight compared by nobody |
| No App: the check by hand only, from ADR 0096 (4.15) | no key in CI | yes | every setting only when the owner runs it |

## Decision

- Chosen: the App reads only, and the eight settings join what the owner compares.
  `scripts/settings --read-only` leaves them out of the comparison and fails with exit 65
  when GitHub shows them to the token, which it does only to a token that writes
  contents: each green run of Settings proves that `monad-settings` writes no contents.
  The owner sets Contents to "No access" on the page of the App, after checking that
  Administration is "Read-only" (ADR 0108); a permission removed from an App takes effect
  at once, with no approval on the installation ("If you remove permissions ... the
  changes will take effect immediately", `modifying-a-github-app-registration.md:82` of
  `github/docs` at `dc428f9a2c66`). No endpoint that `scripts/settings` reads needs
  Contents (`server-to-server-permissions.json` at the same commit). The steps are in
  `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`.
- Why it wins: it removes every reach of the key for eight settings that guard nothing,
  and keeps them recorded and compared by the owner, over taking them out of the file. It
  loses on verifiable to the status quo, and that is accepted because only the owner can
  change those settings, none guards anything, and the owner runs `task settings` after
  a change made on purpose.
- Details: `claude_docs/topics/ci/github.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | secure | Contents write: releases, `PUT /pulls/{n}/merge`, `POST /dispatches` (`server-to-server-permissions.json`, `contents`) | one of the eight settings guarded something the rulesets do not |
| The eight out of the file | verifiable | auto-merge, the deletion of head branches and the squash message would be compared by nobody | the owner never changed them |
| By hand only | verifiable | every setting would wait for the owner's run, the ones a key can read too | the owner ran it at every change |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The owner merges the change before dropping Contents write | Settings fails with exit 65 and names the merge settings | with a stub `gh` that showed them, `--read-only` failed with "the token sees the merge settings, which GitHub shows only to a token with Contents write" on 2026-12-16 |
| A merge setting changes on GitHub without its commit | the owner's `task settings:check` | with the same stub, a drift of `allow_auto_merge` passed `--read-only` and failed `--check` with the owner's login: a hope that the owner runs it |
| The App holds Administration write already | the owner checks the page of the App first | no GET shows the permissions of a private App to the owner's login (`user/installations` answered 403 in the audit); then each green run of Settings, which fails when the token sees the policies or the bypass lists |

## Confirmation

- Settings, with `--read-only`, fails when the token of `monad-settings` sees the merge
  settings. The page of the App is in no file.

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, section
  "Independent critique", at the full level: 13 findings in two rounds, all accepted.
  It found no fault in this ADR. Its strongest objection, minor, on the steps of the
  owner: setting a permission of the App that it lacks today adds one, which waits for
  the approval of the installation ("Updated permissions won't take effect on an
  installation … until the new permissions are approved",
  `modifying-a-github-app-registration.md:80` of `github/docs` at `dc428f9a2c66`), so
  the first run of Settings would fail on that endpoint. It ended accepted: the steps
  ask the owner to approve, if GitHub asks.

## Consequences

- The token of Settings, which asks every permission of its App since
  `create-github-app-token` v3.4.0 has no input for Rulesets or Variables, only reads.
- The owner drops Contents write before the change reaches `main`: the merge runs
  Settings, which is red while the App writes contents.

## Revisit when

- One of the eight settings turns out to guard something the rulesets do not.
- GitHub shows the merge settings to a token that only reads: then nothing is traded.
