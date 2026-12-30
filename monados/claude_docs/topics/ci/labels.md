<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The labels of a pull request

How each open and each merged pull request gets the labels of its type and product (ADR
0181). A part of `claude_docs/topics/ci.md`.

## The sweep

- Labels (`../.github/workflows/labels.yml`) runs `../scripts/ci/label` after each push to
  `main` and each hour: it reads every open pull request and the last 100 merged that
  changed, and writes only what differs. So a run lost, or a push of many commits, is made
  good by the next.
- An open one is read from its title; out of the types, it keeps none of these labels, and
  CI tells its author.
- A merged one is read from the header of its commit on `main`, which is its title at the
  merge (ADR 0184). Rejected: its title of now, which its author can still edit, and so
  hide a change of monadOS from the notes under `armorer`. A header with no type changes
  nothing: Commits is red on it.
- The type is the word before the scope; the product is the scope, `monados` or `armorer`,
  when it names that alone. `feat(armorer,monados)`, which commitlint takes, has no
  product, since `armorer` would take it out of the notes.
- Both are closed lists in the script, which `tools/maps` compares with commitlint, the
  labels of `../.github/settings.json` and the notes: `red(monados)` gets nothing. Only
  these labels are touched, so a person changes the title, not the label.
- It first reads the labels of the repository, and with one missing it writes nothing:
  GitHub would create it, with no colour and no description.

## The code of others

- Only `push` to `main` and `schedule` start it, and both run the workflow and the script of
  `main`, for a fork too. It checks out no pull request, and its one permission to write is
  `pull-requests: write`, with a token that ends with the job.
- A title is data of the API: it goes from `gh` to `jq` by a pipe, never into a `${{ }}` or
  a command. What a command gets is a number and names of the closed lists. The test gives
  it quotes, `$(…)`, line breaks and labels of others.
- `tools/maps` compares whole its top, triggers, concurrency, jobs and the steps of Label,
  its `if` with the one of monadOS Release Token, and fails on any secret.

## With many open

- The list of GitHub takes the labels as filters: `is:pr is:open label:monados label:fix`.
  `is:pr is:open no:label` shows those just opened, or with a wrong title.
- A thousand open cost 12 requests a run (`test_label.py`): one for 100 of them, one for the
  merged, one for the labels. The `GITHUB_TOKEN` has 1,000 an hour for the whole
  repository, shared with CI (`rate-limits-for-the-rest-api.md`, github/docs `4810584f`).
- A run makes at most 100 changes, a second apart, as GitHub asks
  (`best-practices-for-using-the-rest-api.md`), so five runs an hour stay within its 500
  writes. A thousand with no label take ten runs; the last changed go first.
- Past a limit GitHub refuses with `rate limit` in its answer: the run stops at once, since
  a client that goes on may be banned, is red with its issue, and the next one goes on
  from what is left. A change refused for another reason is red too, and stops no other.
- How soon: 6 minutes at the median after an opening, on two busy weeks replayed; on a
  quiet day 6 hours, since GitHub runs an hourly schedule that rarely (ADR 0181).

## Rejected

- `actions/labeler` v7.0.0: it reads the files and the branches, never the title.
- `github/issue-labeler` v3.5: it reads the title by a regex, but of the one pull request
  the run names: a sweep needs a job for each, or `pull_request_target`, which ADR 0181
  rejects. It would run the code of others beside the token.
- `gh pr edit`: it also asks for the projects, which a token can refuse.
- A group for each commit, or `queue: single`: a dropped run is a run cancelled, which
  `claude_docs/topics/ci/alerts.md` wants of no push.

## Open points

- A change of monadOS under the scope `armorer` is left out of the notes, and only who
  merges sees it: no check compares a scope with the files. Accepted: of 121 commits of
  armorer, one touched `monados/` beyond its docs, a generated page (2026-12-30). A first
  one that changes a machine wants that check.
- 86 pull requests merged before Labels carry no label: they are in notes already out.
