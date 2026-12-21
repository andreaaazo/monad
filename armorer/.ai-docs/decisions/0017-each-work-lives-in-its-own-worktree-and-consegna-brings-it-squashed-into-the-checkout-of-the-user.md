<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0017. Each work lives in its own worktree, and `/consegna` brings it squashed into the checkout of the user

- Status: Accepted
- Date: 2026-12-20
- Area: `.claude/skills`
- Decided by: user

## Context

- The skills wrote in the folder of the project, or in a worktree whose work came back as
  a patch to copy by hand; the same happened to the operating system of the monorepo, and
  the user asked for one rule in both (2026-12-20).
- The user asked for a worktree for each work, its conflicts resolved locally before the
  pull request, and each work read in the checkout before its commit. The user commits
  and signs what ships: a constraint.

## Drivers

1. One work, one commit, one pull request, with nothing of another work in it
   (`.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius").
2. A conflict between works found and resolved before the pull request (principle 11).

## Options

| Option | Driver 1 | Driver 2 |
| --- | --- | --- |
| Status quo: the checkout, or a worktree and a patch | works mixed, verified | by hand, verified |
| A worktree; Claude pushes and opens the pull request | yes, inferred | yes, inferred |
| A worktree; the user commits in it | yes, inferred | yes, inferred |
| A worktree, squashed into the checkout of the user | yes, reproduced | yes, inferred |

## Decision

- Chosen: a worktree for each work, `.claude/worktrees/<work>`, made from the default
  branch by its first skill; each skill that changed files commits there as the user,
  signed as git is set. `/consegna` merges the default branch into it, resolves the
  conflicts and the ADR numbers there, runs the verify, and brings the work into the
  checkout of the user by a squash merge, not committed.
- Why it wins: both drivers, inside the constraint.
- Not the lanes dropped before: no coordinator, no queue, no batch of works.
- Details: `CLAUDE.md`, "How to work here"; `.claude/skills/consegna/SKILL.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | the rule, with no worktree | one session ran at a time |
| Claude publishes | the constraint | `CLAUDE.md` | the user let Claude push |
| The user commits in the worktree | reading in the checkout | the user's request | the user worked there |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A commit signed with the user's key that the user did not run | only the commit of the squash ships, made by the user | the history of the default branch |
| The checkout holds another change when a work comes | `/consegna` stops on it | its gate |
| `.claude/worktrees/` enters version control | excluded by `.git/info/exclude` of the clone | `git check-ignore` |

## Confirmation

- None by a check: `/consegna` stops on a checkout not clean on the default branch.

## Critique

- PENDING: no critic of this project has read it yet.

## Consequences

- The next step of a skill names the worktree of its work.
- Until the project is tracked by git, no worktree can hold it: the skills work in its
  folder and commit nothing, as `CLAUDE.md` says.

## Revisit when

- The user lets Claude push and open pull requests.
