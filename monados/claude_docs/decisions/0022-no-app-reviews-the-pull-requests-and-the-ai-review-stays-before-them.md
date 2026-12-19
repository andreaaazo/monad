<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0022. No App reviews the pull requests: the AI review stays before them, in `/revisiona`

- Status: Accepted
- Date: 2026-12-19
- Area: `ci`
- Decided by: user

## Context

The user asked for an AI review of each pull request, "CodeRabbit or another", and whether
CodeRabbit is free and usable. The review already exists before the pull request:
`/revisiona` reads the design and the code with a critic at the full level
(`claude_docs/skills.md`, "The flow"). The options were weighed in
`claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md`,
proposal 2; the user chose "Resta in /revisiona (Recommended)" on 2026-12-19. The pages
of the vendors were read with curl on 2026-12-19.

## Drivers

1. Least privilege, from principle 16: no new party holds a write permission on the
   repository that the rulesets do not contain.
2. Essential, from principle 10: no service for what the flow already does.
3. Durability, from the design characteristic Resilient and from "Built to last" in
   `claude_docs/topics/ci.md`, whose reason is that "the platforms under it do not stay":
   a service whose terms change stops what rests on it.
4. Minimal, a design characteristic of `../README.md`: nothing paid for a review the flow
   already runs.

## Options

| Option | 1. Least privilege | 2. Essential | 3. Durability | 4. Minimal |
| --- | --- | --- | --- | --- |
| Status quo: the review in `/revisiona` | nothing new (verified) | the review runs at the full level; at the others when the user asks (`claude_docs/skills.md`, verified) | nothing external (verified) | nothing paid (verified) |
| CodeRabbit, open-source plan | Checks, code, commit statuses, issues, pull requests and Workflows, read and write (`docs.coderabbit.ai/platforms/github-com.md:94-106`, verified); in January 2025 one pull request ran code on its servers and read the private key of its App (Kudelski Security, verified) | overlaps `/revisiona` (inferred: both review the code of a change) | its plans renamed ("the former Team plan's features", `management/plans.md:36`); below 10 stars a review "can require a manual trigger" (`:234`), and the repository has 0 | free (`:36`); the code of open-source projects trains its systems (privacy policy of 2026-10-16) |
| GitHub Copilot code review, on request | no new party: GitHub already holds the code (verified) | overlaps `/revisiona` (inferred) | a product of the forge (verified) | "Available for all paid Copilot plans" (`data/reusables/copilot/plans/permission-paid-plans-cfi.md` of `github/docs` at `92b5c4d58ad6`); AI credits and Actions minutes for each review (`code-review.md:130`, same commit) |
| `anthropics/claude-code-action` with workload federation | a write token and `id-token: write` on the event of a pull request; a key kept in an environment only `main` may use is out of its reach, and a fork gets no `id-token` (inferred from `claude_docs/topics/ci/github.md` and `securely-using-pull_request_target.md:22`) | overlaps `/revisiona` (inferred) | a pinned action (inferred) | a Claude Console organization billed for each token (`code.claude.com/docs/en/github-actions.md:132-139`) |
| Claude Code Review | the Claude App asks Actions, Contents, Workflows and Repository hooks write, and Repository creation (`github-actions.md:157-175`, verified) | overlaps `/revisiona` (inferred) | a managed service (verified, `code-review.md:98`) | Team and Enterprise plans only (`code-review.md:33`) |
| Gemini Code Assist on GitHub | a third party, through a project of Google Cloud (verified); the permissions of its App not read | overlaps `/revisiona` (inferred) | the consumer version shut down on 2026-07-17; the enterprise version is a preview (developers.google.com, verified) | a billing account on Google Cloud (verified) |

## Decision

- Chosen: the status quo. No App and no workflow reviews the pull requests; the AI review
  stays in `/revisiona`, before them.
- Why it wins: on driver 1 over CodeRabbit and Claude Code Review, whose Apps write code
  and issues, so could edit the notes of a release or delete it
  (`immutable-releases.md:22,25` of `github/docs` at `92b5c4d58ad6`, inferred from the
  permission), close a `red` issue, or delete the branch of a pull request, none of which
  a ruleset holds; over Gemini on driver 3, a preview after the shutdown of its free
  version; on driver 2 over all, since each overlaps a review the flow runs; on driver 4
  over Copilot, the action and Gemini. It loses on one point: nothing comments on the pull
  request, and nothing reviews where `/revisiona` did not run. Accepted: the user starts
  `/revisiona` when a change needs it.
- Details: `claude_docs/topics/ci/github.md`, "The GitHub Apps and their keys".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| CodeRabbit | drivers 1 and 3 | the permissions and the incident above | its App asked only to read the code and to write comments |
| Copilot code review | drivers 2 and 4 | the paid plans above | the owner held a paid plan and faults reached `main` past `/revisiona` |
| `claude-code-action` | drivers 1 and 4 | `github-actions.md:132-139` | a review of each pull request had to run in CI |
| Claude Code Review | drivers 1 and 4 | `github-actions.md:157-175`; `code-review.md:33` | the Claude App asked less, on the owner's plan |
| Gemini Code Assist | drivers 1 and 3 | the sunset of 2026-07-17 | a version outside preview, with narrow permissions |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault reaches `main` where `/revisiona` did not run | the user starts it on any change, and CI runs every check | the "Escapes" of `claude_docs/skills.md`; otherwise a hope |

## Confirmation

- None: no file of the repository installs an App, and the installations cannot be read
  with the login of the owner (`claude_docs/topics/ci/github.md`, "The GitHub Apps and
  their keys"), so no check sees one added.

## Critique

- `claude_docs/reports/devops/2026-12-19-the-labels-of-the-pull-requests-and-an-ai-review.md`,
  "Independent critique". The strongest objection: CodeRabbit was scored with automatic
  reviews off, which is not what the user asked, and Gemini was not read (findings 8
  and 9, accepted); scored again on what was asked, and with Gemini read, the status quo
  still wins. On this ADR: it gave Gemini's App permissions that no source names (finding
  R6, accepted), fixed here.

## Consequences

- The pull requests carry no comment of a model; the review of the flow stays the one
  review, with its own critic.

## Revisit when

- "Escapes" shows a fault past `/revisiona` that a review of the pull request would have
  caught; or a reviewer whose App asks only to read the code and to write comments.
