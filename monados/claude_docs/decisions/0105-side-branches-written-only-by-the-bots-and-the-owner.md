<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0105. No GitHub App but `monad-deps` and `monad-bench` creates or updates a branch other than `main` and `stable`

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

The security audit `claude_docs/reports/security/2026-12-16-contents-write-keys.md`
(T1, proposal 1) found that any key that writes contents reaches `main` without the
owner's review: it adds a commit, which GitHub signs, to the branch of an open bot pull
request whose auto-merge an Exempt bot enabled, and GitHub merges it as that bot. Then
monadOS Release takes it to `stable`, and every host to its next `nh os switch`. The
rulesets covered `~DEFAULT_BRANCH`, `refs/heads/stable`, and `~ALL` for signatures only,
which a commit made through the API passes. On 2026-12-16 the pull request #79 of
`monad-deps`, its auto-merge enabled by `monad-deps[bot]`, was open
(`gh api "repos/andreaaazo/monad/pulls?state=open"`). The user approved proposal 1,
option B, on 2026-12-16, to be made by the owner on GitHub before the batch.

## Drivers

1. Secure, from principle 16: a change reaches `main` after the owner's review, or from
   a bot the user trusts, and from no other key.
2. Essential only, from principle 10: the fewest settings that close the path.
3. Verifiable, from principle 11: the setting is recorded and compared.

Constraints: `monad-deps` and `monad-bench` are Exempt in `main-branch-review`, so each
merges its own pull request without review (ADR 0027, the user decided); the settings of
GitHub are made by hand and recorded by `task settings` (ADR 0108).

## Options

The options of proposal 1 of the audit, with its scores out of 5:

| Option | Secure | Essential | Verifiable |
| --- | --- | --- | --- |
| Status quo (3.40) | no: any of four keys reaches `main` through a bot's branch, verified in the docs ("Restrict updates" exists only where a ruleset sets it; auto-merge stays on unless "someone without write permissions pushes", `automatically-merging-a-pull-request.md:25` of `github/docs`), not tried end to end | yes | nothing to compare |
| B. One branch ruleset `side-branches` on `~ALL` but `refs/heads/main` and `refs/heads/stable`, "Restrict creations" and "Restrict updates", bypass `monad-deps`, `monad-bench` and the role Repository admin (4.15) | yes for `monad-settings` and `monad-release`: "only users with bypass permissions can create" and "can push to branches ... whose name matches" (`available-rules-for-rulesets.md:25-31` of `github/docs` at `dc428f9a2c66`); each bot still reaches `main` alone on its own pull request (ADR 0027) | one setting | its conditions and rules by Settings, its bypass list by the owner's `task settings:check` |
| C. Two rulesets, `refs/heads/renovate/**` and `refs/heads/benchmarks/**`, each for its bot and the owner (3.65) | the owner's branches stay open to every key | two settings | as B |
| D. The bots lose Exempt, every pull request waits for the owner (4.05) | closes T7 too | yes | as B |
| E. Three rulesets: every branch but `main`, `stable` and the two prefixes for the owner, one per prefix for its bot and the owner (3.70) | as B, and each bot tied to its prefix, a small gain since each bot already reaches `main` alone | three settings | as B |
| F. The auto-merge bound to the head the bot made (`--match-head-commit`), and Renovate on its own automerge (2.70) | what GitHub does with `expectedHeadOid` on an auto-merge when the head moves is not documented, and `scripts/ci/auto-merge` moves the head itself | changes in two tools | none |

## Decision

- Chosen: B. The owner makes on GitHub the branch ruleset `side-branches`: target
  `branch`, include `~ALL`, exclude `refs/heads/main` and `refs/heads/stable`, the rules
  `creation` and `update` and no other (deletions stay free, so GitHub still deletes
  the head branch after a merge, `delete_branch_on_merge: true`), and in its bypass list
  `monad-deps`, `monad-bench` and the role Repository admin, each "Always allow"
  (`always`). Always leaves an entry in the rule insights at each bypass, which Exempt
  does not ("a bypass audit entry will not be created", `bypass_mode` in
  `src/rest/data/fpt-2026-03-10/repos.json` at `dc428f9a2c66`); the reason
  `main-branch-review` needs Exempt, the auto-merge, does not apply to a push. If a bot's
  push is refused under Always, that bot becomes Exempt. `task settings` records it.
  The steps are in `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`.
- Why it wins: it closes the path for the two keys that are not bots with one setting.
  It wins on essential over E, which adds two settings for a gain that ADR 0027 makes
  small, and on secure over C, which leaves the owner's branches open to every key. It
  loses on secure to D, which the user decided against (ADR 0027).
- Details: `claude_docs/topics/ci/github.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | secure | T1 of the audit; #79 open with its auto-merge on, 2026-12-16 | no key but the two bots wrote contents |
| C | secure | the owner's lane branches stay open to `monad-settings` and `monad-release` | the owner never pushed a branch |
| D | the user's decision | ADR 0027: the bots merge without review (the user decided) | the user drops the Exempt bypass of the bots |
| E | essential | three settings to make and compare, against one, for a reach each bot already has through its own pull request | a bot lost its Exempt on `main-branch-review` |
| F | secure | `expectedHeadOid` on an auto-merge is not documented (`EnablePullRequestAutoMergeInput` in `schema.docs.graphql` of `github/docs`), and `scripts/ci/auto-merge` runs `gh pr update-branch` | GitHub documented that a foreign push cancels such an auto-merge |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A bot's push is refused under Always | Exempt for that bot | the first run of Renovate after the ruleset turns red with its `alert`; a refused push of `monad-bench` shows only in the log of Propose, which is `continue-on-error`, and in the rule insights: `gh api "repos/andreaaazo/monad/rulesets/rule-suites?ref=refs/heads/benchmarks/NAME&time_period=month"` gives `fail` or `bypass` for each push, and nothing before the first push (`rule_suite_result` and `time_period`, whose default is a day, in `repos.json`), which the owner reads after the first benchmark, by the steps of the report: a hope until then |
| The owner's push, or "Update branch" on a pull request, is refused | the role Repository admin in the bypass list | the owner's next `git push` of a lane branch; a hope until then |
| The ruleset is made wrong, or changed later | `task settings` records it | Settings fails when its conditions or rules leave the file; the owner's `task settings:check` when its bypass list does (ADR 0108) |
| A tool needs to create a branch as another actor | none needed today: only Renovate, `create-pull-request` and `scripts/ci/auto-merge` write branches, each as one of the bots | `grep` of `.github/` and the `scripts/` folders on 2026-12-16; a new writer fails loud at its first push |

## Confirmation

- Once `task settings` records it, Settings fails when GitHub leaves its conditions or
  rules, and `task settings:check` when it leaves its bypass list. Until the owner makes
  it: none, as for every setting.

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, section
  "Independent critique", at the full level: 13 findings in two rounds, all accepted.
  Its strongest objection, important: the GET of the rule insights in the owner's steps
  had no `time_period`, so it read only the last day, and an empty answer, when Renovate
  had not pushed yet, could read as a pass. It ended accepted: the steps and the risk
  above ask a month, and read an empty answer as no push yet. Next, a refused push of
  `monad-bench` shows only in a `continue-on-error` job (principle 11): the steps make
  the owner read the rule insights after the first benchmark, and "Exempt" stays the
  fallback.

## Consequences

- A branch other than `main` and `stable` is written only by the owner and the two
  bots; any other key, the GitHub token of a workflow included, is refused.
- Each push of the bots and of the owner leaves an entry in the rule insights.

## Revisit when

- The user drops the Exempt bypass of the bots on `main-branch-review`: then D.
- A new job pushes a branch with another App.
