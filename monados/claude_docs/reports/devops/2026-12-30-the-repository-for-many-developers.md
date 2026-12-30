<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the repository for many developers, 2026-12-30

- Skill: /devops-analizza
- Commit read: `d772c9ad`; 20:40 UTC.
- Measures, matrices (of 85), commands: `source/2026-12-30-the-repository-for-many-developers/measures.md`.

## Summary

A stranger with a fork cannot finish: the guide sends them to push here, a commit from the browser is red, an unsigned one is refused
only at the merge. An issue arrives blank. "Up to date with `main`" costs little up to 20 pull requests a day and breaks between 30
and 40. First: 1, 2, 3.

## Current map

CI, after the owner's click for a stranger; `Gate`; the owner's review; squash; Labels.

## Metrics

CI on a pull request: median 10.5 minutes, p90 16.5 (11.6, 19.0). At 4 pull requests a day each, by a model:

| | 2 people | 5 | 20 |
| --- | --- | --- | --- |
| Owner's reviews a day | 4 | 16 | 76 |
| Hours a day waiting for "up to date" | 0.3 | 2.4 | 192 |
| The same, merge queue | 1.7 | 4.2 | 20 |
| The same, CI halved | 0.1 | 0.5 | 21 |
| Machines busy, of 40 | 11 | 17 | `main` alone 34 |
| First to break | access: they cannot push | the owner's reviews | the machines |

The rule stays (the user decided). A shorter CI comes before a queue.

## Threat model

That of 23 December, and: a fork's title reaches a token that writes before its lint (3); access added with the owner's stolen token
is seen by nobody (5).

## Target architecture

ADR 0023 holds; row 10 changes by ADR 0181. Loud fails today.

## Scorecard

Level (latest): feedback speed 3 (3), developer experience 2 (3), security 3 (3), governance 2 (2, user's decision), durability 3 (3).

## Proposals

What serves today. 1, 2, 5 touch no workflow; 3, 4 wait for 4 January. Effort S, M for 1 and 3; undone by a revert.

### 1. An issue arrives sorted

- Choice (79): four forms: a fault of monadOS, of Armorer, of the repository, an idea. Each sets `fix` or `feat`, its product,
  `needs-triage`; a link to the private report. The ten default labels, unused, go.
- Runner-up (65): a job that labels, for a new event and a token.
- Risk: a missing label is silent: a rule of `tools/maps`.

### 2. A stranger goes from the fork to the merge

- Choice (79): one path, from a fork; the message to write in the browser; signing before the first commit; errors that link our guide.
  Commits names each unsigned commit, by its `gpgsig`: `%G?` lies.
- Runner-up (63): a second page; copies drift.
- Proof: an account with no access merges a typo.

### 3. An open pull request shows its type and product

- Choice (77): ADR 0181, a sweep from `main`. The notes then leave armorer out, by a change of `types.tmpl`.
- Runner-up (72): `pull_request_target`, faster, blocked by default.

### 4. A pull request is judged by its title

- Choice (79): the squash takes the title, no body; CI lints that, and the history on `main`.
- Runner-up (63): a warning. Risk: the settings change first.

### 5. Who has access is in the file

- Choice (74): people, invitations and deploy keys in `../.github/settings.json`, compared each morning.
- Runner-up (60): as it is. Risk: the docs disagree on the permission: first a trial.

## Next

- A shorter CI: Test is 6.8 of 8.9 minutes.

Built only at its signal, when people come:

- CI with no click for contributors, the user's: a stranger's first merge.
- An area in `../.github/CODEOWNERS`: the first reviewer; today no gain.
- Only the owner starts workflows by hand: the day before the first Write.
- Merge queue: 30 merges a day for a week.
- `pull_request_target`: a day without label, twice a month.
- Priority: 25 open issues past triage. A limit of open pull requests: 5 from one stranger.

## Already the best

- No secret in a pull request.

## To decide

Answered by `manager-sessioni-claude`, for the user:

1. ADR 0181, the 16 labels, the squash of 4? Yes, with `fix` and `feat` on issues.
2. An organization? Open, the user's. **It may have no way back**: GitHub can retire the name `andreaaazo/monad`. Recommended: decide
   before Armorer 1.0.0 or the first person with access.
3. In `.claude/skills/devops-analizza/SKILL.md`: "A model names what it leaves out, and is held against one measured day before a
   threshold rests on it."? Open, the user's. Recommended: yes.

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 12 findings: 11 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 133677 and 135509 tokens, 4 minutes.

Word for word, but the paths of the machine: `<repo>` is the worktree. The draft it read had 1,949 words; the details are now in the
measures.

### Brief

You are given a draft audit of the CI/CD and of the GitHub repository, with its measures and one draft decision (ADR). Find what is wrong. Each finding with evidence anyone can rerun.

The repository root is <repo> ; the project is its folder `monados/` (paths in the docs start from there). Work there, read only; do not write in the working tree.

The work, whole (all three files, not committed):
- monados/claude_docs/reports/devops/2026-12-30-the-repository-for-many-developers.md (the report: five proposals, the second list "Next", "Organization", the threat model). "BUDGET", "ANSWERS" and "CRITIQUE" are placeholders still to be filled: not a finding.
- monados/claude_docs/reports/devops/source/2026-12-30-the-repository-for-many-developers/measures.md
- monados/claude_docs/decisions/0181-an-open-pull-request-carries-its-labels-set-by-a-sweep-from-main.md

The request, in short, as the user gave it (translated): "The labeler works but does not show me the labels of the open pull requests. With many pull requests and many issues I need a way to manage them perfectly. Now it supports one developer; if there are many and the repository becomes important it does not work. We also have no issue templates and nothing about compatibility with many developers." Later: "for the review, for now only me is fine; when more developers come I see whom to add. But the structure is not scalable and not ready for a thousand developers." Bounds given with it: two separate lists, what serves today and what is built only when a second person arrives, each with its exact signal (nothing speculative, principle 10); few labels, each with who sets it and who uses it; the type is read from the title, never written twice; prefer what GitHub offers natively to a script; the rule "branch up to date with main" stays and must not be loosened, only weigh ways to keep it with less waiting; moving to an organization, giving access and widening permissions are the user's decisions, so only pros and cons; no change under .github/workflows before Monday 4 January 2027; the rulesets main-branch and main-branch-review are relaxed on purpose for now: do not propose to change them; what only the AI needs (skills, ADRs, reports, claude_docs) must never appear in issue forms, pull request template, labels, CONTRIBUTING, scripts' messages or commits.

The bar, read first:
- CLAUDE.md of monados, monados/claude_docs/principles.md, monados/claude_docs/README.md (an argued choice, limits in words), monados/claude_docs/sources.md
- monados/claude_docs/topics/ci.md and its parts ci/github.md, ci/checks.md, ci/alerts.md
- the ADRs in force 0021, 0022, 0023, 0051, 0053 in monados/claude_docs/decisions/
- the code it speaks of: .github/workflows/labels.yml and ci.yml, .github/settings.json, .github/CODEOWNERS, .github/release.yml, .github/PULL_REQUEST_TEMPLATE.md, scripts/ci/label, scripts/settings, tools/commits/, tools/maps/templates/types.tmpl and workflows.tmpl, CONTRIBUTING.md

GitHub is read only: `gh api` with GET requests on andreaaazo/monad and on github/docs at commit 4810584fb4e8 (raw: gh api -H 'Accept: application/vnd.github.raw' 'repos/github/docs/contents/<path>?ref=4810584fb4e8'). The network is a phone: small requests only. No command over two minutes, no virtual machine, no `task check`.

Attack above all: a claim that is false or has no source; an option missing; a proposal that is speculative or breaks a principle or a choice of the user; a way a stranger from a fork still gets stuck; a security hole that a proposal opens; whether the model of the queue is sound for what the report concludes from it; whether what the report says of a transfer to an organization is right and complete.

### Reply

- Given: the report, its measures, draft ADR 0181 and the bar. Not given: the code of the queue model or of the replay, so neither can be rerun. This reply runs past 400 words because no blocking or important finding was dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash (`gh api` GET, `gh pr list`, `git`, `curl`, and a throwaway simulation in `/tmp`, now deleted) and the hand-back.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | "Organization" gives advice with a date ("transfer the repository... after 4 January, before the first person"). The user asked only for pros and cons, and the date has no signal from a second person (principle 10). | blocking | Report, "Organization", last bullet, against the bounds of the request | verified | The user asking for a recommendation |
| 2 | The transfer is itself a one-way door, and the report does not say so. GitHub "may permanently retire" `OWNER/NAME` after 100 clones in the week before. "Until someone takes the old name" is therefore probably wrong, and moving back to that name may be impossible. | blocking | `transferring-a-repository.md` at `4810584f`; `gh api repos/andreaaazo/monad/traffic/clones`: 821 clones on 28 December alone | verified (rule, count); inferred (the way back) | GitHub saying this name is not retired |
| 3 | The queue model counts only pull request runs, so "machines busy" (3 at 20 a day) leaves out most of the load. CI and monadOS on `main` use the same 40 machines. "Costs little until about 40" is unsupported. | important | `source/2026-12-30-the-runs-of-main-that-pile-up/measures.md`: 21 pushes gave 10,141 minutes on `main` against 682 on pull requests, and 36 or more machines were busy for 223 of 546 minutes. Part of that load has been cut since (`5c2873bd`). | verified (omission); inferred (new threshold) | The model rerun with today's `main` load and a cap of 40 |
| 4 | Each run in the model takes the time of any green run. If that is redrawn at every update, "first green merges" keeps picking short runs, while a real slice change stays slow. This also explains 80 merges by hand beside "strict lets in about 50". | important | My rough simulation, 40 a day by hand: redrawn gives p90 25 min and 5.3 h; a fixed time for each pull request gives 38 min and 9.2 h, worse than the report's queue (18 min, 8.9 h) | inferred | The model's code showing a fixed time for each pull request |
| 5 | "A CI half as long gives most below 40" is compared only as "one by one", never by hand or with the queue. The lever the report calls best has no proposal and no line in "Next". | important | Measures, the table of 2, 5 and 20 people; report, "Proposals" and "Next" | verified | A row for it, and a proposal or a signal |
| 6 | For strangers, each "up to date" rerun also waits for the owner's click. At 80 a day and 6.2 runs each, that is about 470 clicks. The scaling table leaves this out, though it hits a fork before the machines do. | important | `fork_pr_contributor_approval: all_external_contributors` in `.github/settings.json`; the measures' own row "Up to date" | verified (setting); inferred (count, if all come from forks) | A fork rerun that starts with no approval |
| 7 | ADR 0181 lets a stranger pick labels. It adds the scope's label "when a label has its name", before the title is linted, so `fix(red): x` or `fix(dependencies): x` takes `red` or `dependencies`. With no list of products, the script also cannot tell which labels it may remove. | important | ADR, "Decision" and "Consequences"; `TYPE_PATTERN='^([a-z]+)\('` in `tools/commits/scripts/type:36` checks no list | verified (text); inferred (behaviour) | A closed list of products, and a test with `fix(red)` |
| 8 | Proposal 5 says Metadata read "is enough" to list people. GitHub's text for that endpoint asks for write, maintain or admin, while its permission table says Metadata read. It was never tried with `monad-settings`. Pending invitations and deploy keys, the other ways a stolen token adds access, are not covered. | important | `collaborators.json` and `server-to-server-permissions.json` (invitations and keys: Administration read) at `4810584f` | verified (sources conflict) | One green run with the App's token |
| 9 | "One path for all, from a fork", scored as "the owner's too", cannot hold: a personal account cannot fork its own repository into itself. The guide needs the owner's branch path too, which weakens the win over the runner-up. | important | Measures, matrix row 2; `side-branches` lets the admin role push | inferred, no source found in the docs | The owner's account making that fork |
| 10 | Leaving `armorer` out of the notes breaks a rule the report never mentions. `tools/maps` fails on any `exclude` but `authors`, "a label there drops a whole type". The label also comes from proposal 3, so this part of proposal 1 cannot ship before 4 January. | important | `tools/maps/templates/types.tmpl`, assert on `$changelog.exclude`; report, first line of "Proposals" | verified | The change to that rule written into the proposal |
| 11 | ADR 0181 says "Accepted" and "Decided by: user" while "To decide" is empty. It is 796 words against a limit of 600, has no line in the register, and 0021 still reads "Accepted". | important | `wc -w`; `grep 0181 decisions/README.md` finds nothing; `0021`, line 9 | verified | The user's recorded answer |
| 12 | "80 a day is what one person merged on 25 December" is false: 11 of the 80 were bots. | minor | `gh pr list --state merged --json mergedAt,author`, UTC day: 69, 4 and 7 | verified | none |

Two minor findings were left out.

- Runner-up: for labels, `pull_request_target` limited to this one workflow. It labels in about a minute on a quiet day too, which is when a stranger's pull request would wait about 6 hours for GitHub's cron. The changelog says a policy can allow it for specific workflows, and it can run only `main`'s code. The "69 of 71" comes from two weeks of up to 80 merges a day.
- Right as it is:
  - An unsigned commit on a fork does block a squash merge (`required-signed-commits.md`).
  - `pull_request_target` has been blocked by default since 2 December (changelog).
  - Issue types exist on personal accounts (changelog); the report rightly marks the form's `type` as not verified.
  - The merge queue needs a repository owned by an organization.
  - Actor rules for `workflow_dispatch` exist (`about-actions-policies.md`).
  - The seven workflow lines that name the repository are counted right.
  - `review:required status:success` lists no bot pull request today.
  - No workflow change is proposed before 4 January.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Rejected: a recommendation was asked, by the manager session for the user; the brief left that line out | its message of 2026-12-30: "se conviene farlo adesso che è vuoto o dopo, e che cosa consigli" | |
| 2 | Accepted: said first, in "To decide" | `transferring-a-repository.md:49-54`; 16,128 clones in two weeks | `work:` a page read for what moves, not for the way back |
| 3 | Accepted: the load of `main` is in the model; it breaks between 30 and 40, not at 40 | 24 pushes of 30 December: 374 machine minutes each | `bar:` the line of "To decide" 3 |
| 4 | Accepted: a fixed time for each pull request | the model run again: 16.5 hours at 40 a day, not 7.4 | `bar:` the same line |
| 5 | Accepted: a CI half as long, by hand, has its rows, and is first in "Next" | the measures: 2.9 hours at 40 a day, 9.0 with the queue | `held:` `claude_docs/README.md`, "An argued choice" |
| 6 | Accepted: the clicks are counted; the change of the setting is the user's, with its signal | `workflow-run-approve-public-fork.md`; the measures: 5, 26, over 1,000 a day | `work:` a setting not read with the runs |
| 7 | Accepted, and wider: a type is read with no list too, so `red(monados)` would take `red` | `../tools/commits/scripts/type:36`; the closed lists of ADR 0181 | `work:` a title now read before its lint |
| 8 | Accepted: first a trial with the token; invitations and deploy keys are in | the two files of REST at `4810584f` disagree | `held:` `claude_docs/sources.md` |
| 9 | Accepted: the owner clones, and adds `upstream` too | the same commands serve both | `work:` the owner's own path not tried |
| 10 | Accepted: moved to proposal 3, with `types.tmpl` | its assert on `exclude` | `held:` `../tools/maps/templates/types.tmpl` |
| 11 | Accepted: answered, under 600 words, in the register; 0021 is superseded | `wc -w` | `held:` `claude_docs/README.md`, the budgets |
| 12 | Accepted: 69 of the owner, 11 of bots | `gh pr list`, by author | |

### Rebuttal

Sent:

One rebuttal round, on your two blocking findings only. Reply in at most 150 words: for each, withdrawn (why) or kept (with new evidence).

Finding 1, rejected. Your brief left out a line of the request, my fault: for the organization it asks "a short part for the user on the organization: what moves, what breaks, now or later, with your recommendation; transfer the repository, do not convert the account". So a recommendation with a time was asked for. The text now says "The owner decides", ties the advice to two events instead of a date ("before Armorer 1.0.0 or the first person with access, whichever comes first") and says the user asked for it.

Finding 2, accepted and fixed. Reread `transferring-a-repository.md` lines 49 to 54 at 4810584f, and `traffic/clones`: 16,128 in two weeks. In "Organization" of the report:
- removed: "the old links and `git` are sent on, until someone takes the old name"
- added: "**A one-way door**: with over 100 clones a week GitHub may retire `andreaaazo/monad` for good, so coming back may be impossible."
- "Moves by itself" now reads "old links and `git` are sent on."
The measures hold the count and the quote. The file is monados/claude_docs/reports/devops/2026-12-30-the-repository-for-many-developers.md in the same worktree, if you want to read the section again. Read only, as before.

Answer:

I reread "Organization" in the report, and line 145 of the measures.

- **Finding 1: withdrawn.** The line of the request you now quote asks for a recommendation, "now or later". My finding rested on the brief's "only pros and cons", which left that line out. I have not seen the user's original words, so this relies on your quote. The section now opens with "The owner decides" and ties the advice to two events, not a date. That also answers my point on the missing signal.
- **Finding 2: withdrawn as fixed.** The false clause on the old name is gone. The one-way door is stated, and its wording ("may") matches the source. The measures hold the count and the quote.

No blocking finding remains from me. This round covered only these two: I did not recheck the other findings.

## Sources

- In the measures. Not verified: a pull request from a fork here.
