<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The skills

- Budget: 1600 words (the user decided, 2026-12-22)

What holds for every skill (ADR 0001); each `SKILL.md` says its role, steps and
subagents. Part: `claude_docs/skills/learning.md`, the measure and the lessons.

## The roles

- Each acts as the best in a role of a large engineering company; a new one is named
  `<job>-<verb>`.
- When Claude starts one: "The skills" of `CLAUDE.md` (ADR 0218). It works from the root of
  the project.

| Skill | Role | What it does |
| --- | --- | --- |
| `/pm-definisci` | principal product manager, who works backwards from the user | defines what to build and why: the problem, the metrics, the requirements with their acceptance criteria |
| `/staff-pianifica` | staff engineer, who owns the technical direction | plans the next increments from `README.md`, or the area `claude_docs` |
| `/progetta` | principal engineer and systems architect | designs a change, argued, in increments |
| `/implementa` | the engineer who owns this code from now on | implements one increment, with its tests, its critics and their fixes |
| `/revisiona` | principal reviewer | reads a design or the code again, when the user asks |
| `/consegna` | release engineer | brings the work squashed into the checkout of the user, with the commands of the commit and the pull request |
| `/devops-analizza` | principal DevOps and release engineer | audits CI/CD and the release |
| `/devops-implementa` | the release engineer who owns the pipeline from now on | implements the approved proposals |
| `/security-analizza` | principal security engineer | models the threats and audits the controls |
| `/sre-analizza` | principal site reliability engineer | audits the reliability of what the project runs; with `prr`, the readiness of a launch |
| `/perf-analizza` | principal performance engineer | measures the critical paths against their budgets, and profiles them |
| `/qa-analizza` | principal test engineer | audits the test suite: what it catches, its flakiness, its speed |
| `/sre-indaga` | principal site reliability engineer on call | finds the cause of a failure, in a blameless postmortem |
| `/spiega` | senior engineer | explains a part of the project to its owner |
| `/manager-gestisci` | engineering manager, for the user | brings every session to its end: starts the skills, answers, ships, closes |

## The flow

- A change: `/implementa`, then `/consegna`, two steps for each pull request (ADR 0051).
  `/progetta` comes first only for a one-way door, or in a critical part with more than one
  real solution. Each runs the critics of its level and makes their fixes in the same run.
- A delivery waits only for the checks of its pull request (the user decided, ADR 0190).
- A product idea: `/pm-definisci`, then `/progetta` or `/staff-pianifica`. The direction:
  `/staff-pianifica`, then the skill of its first increment. The CI/CD:
  `/devops-analizza`, then `/devops-implementa`, then `/consegna`: a change of the
  pipeline gets its full critique in `/devops-implementa`, by its bar (ADR 0001).
  Security, reliability, performance and quality: `/security-analizza`, `/sre-analizza`,
  `/perf-analizza` or `/qa-analizza`, then `/implementa`.
  A failure: `/sre-indaga`, for a red `main` at once and in parallel, then the skill that
  fixes.

## The next step

Every reply of a skill ends with one line, `Next step:`, then the skill to start, in the
worktree of the work, with the path of the report it acts on and the numbers, ready to
copy, or "none", with its reason. A path, never a subject alone.
When the run stops on "not ready", the next step is what unblocks it.

| After | Next step |
| --- | --- |
| `/pm-definisci` | `/progetta <path of the spec>`; `/staff-pianifica <path of the spec>`, when it joins a larger plan |
| `/staff-pianifica` | the skill of the first increment, with the path of the plan and its number |
| `/progetta` | `/implementa <path of the design> 1` |
| `/implementa` | `/consegna`; stopped for want of a design, `/progetta <the change>` |
| `/revisiona` | to fix: `/implementa claude_docs/handover.md <numbers>`, `/devops-implementa` for the pipeline, `/progetta <path of the design>` for a design; ready: `/consegna`, or `/implementa <path of the design>`; `eval`: "none" |
| `/consegna` | once the pull request is merged, the skill that made the change, with the path of its design or report, for the next increment or proposal, or with the rest of a cut increment, as a new work; "none" when it was the last |
| `/devops-analizza` | `/devops-implementa <path of the report> <numbers to approve>` |
| `/devops-implementa` | `/consegna` |
| `/security-analizza`, `/sre-analizza` | `/implementa <path of the report> <numbers to approve>` |
| `/sre-analizza prr` | not ready: `/implementa <path of the report> <numbers of the blockers>`, or the command a blocker names; ready: `/consegna` |
| `/perf-analizza`, `/qa-analizza` | `/implementa <path of the report> <numbers to approve>`; a job of CI, `/devops-implementa <path of the report> <numbers>` |
| `/sre-indaga` | `/implementa` or, for the CI/CD, `/devops-implementa`, with the path of the postmortem and the numbers to approve; `/sre-analizza` when the cause shows a weakness beyond this failure; `/perf-analizza` for a regression of speed or size; `/qa-analizza` when the suite should have caught it |
| `/spiega` | "none", or the skill the question leads to |
| `/manager-gestisci` | "none", once the board is empty |

## To decide

- A run asks each of its "To decide", and each of its proposals ("The proposal" of
  `claude_docs/skills/learning.md`), with `AskUserQuestion`, at most four at once, each
  with its recommendation, before it writes its report.
- The report, or the handover, writes each answer beside its question: in its "To
  decide", or, when it has none, beside the finding it settles. Only an unanswered "To
  decide" holds the work back.

## What every skill holds

- The same "Precedence" where it judges a choice, `disallowed-tools: WebFetch`, and no
  fact of the code: it reads them from the docs.
- No tool of the project in its text: it finds the tool from "Commands" of `CLAUDE.md`,
  the project, or the machine.
- A `description` of at most 250 characters, since every session reads it.
- `disable-model-invocation: true` on `/manager-gestisci` alone: the Skill tool refuses it,
  and a subagent preloads nothing, in silence (trial, Claude Code 2.1.358).

## How a skill changes

- A skill is added, or its structure changed, only when the user asks (ADR 0001).
- A fault it let pass, found by the user, CI or a deployment, is recorded in "Escapes"; a
  fault its critic caught gets a lesson. When no line of its bar covers it, the line that
  would have caught it is proposed: `claude_docs/skills/learning.md`.
- When the bar of `/revisiona` changes, name `/revisiona eval` to the user.

## Escapes

| Skill | The user | CI | A deployment | The last one: its date, the bar it changed |
| --- | --- | --- | --- | --- |
| `/consegna` | 6 | 1 | 0 | 2026-12-31: 90 of 284 pull requests spoke of an "owner"; a line |
| all, by the length of what they write | 1 | 0 | 0 | 2026-12-19: reports averaged 4200 words: "Limits" of `claude_docs/README.md` |
| `/revisiona` | 0 | 5 | 0 | 2026-12-24: a test fills a disk and checks no room (#233); a line of `/implementa` |
| `/implementa` | 1 | 51 | 0 | 2027-01-02, seen before the merge, not counted: a switch back stopped a new slice, with sshd in it, past two critics and the final review; a line |
| `/sre-indaga` | 0 | 1 | 0 | 2026-12-30: its cure broke three tests; tested |
| `/progetta` | 0 | 3 | 0 | 2027-01-01: ADR 0226 refused what the read already made safe; a line |
| `/devops-analizza` | 1 | 1 | 0 | 2026-12-26: Checks measured in minutes, not memory; a limit, no line |
| `/devops-implementa` | 2 | 3 | 0 | 2027-01-01: #663 took a program for a step; tested |

## Open points

- `/revisiona eval` has no case (`claude_docs/evals/README.md`). Its cases, by the
  user's yes (2026-12-19 to 2026-12-31), seed:
  - a mark "(the user decided)" the user never gave;
  - a check that compares part of what it guards, as `.github/release.yml`'s labels;
  - a new field of every host with no rule for later VM fixtures;
  - a revision that drops a check of the one before;
  - a README line the change makes false;
  - a step that reads udev's database, missing in `nixos-install`'s chroot, tested only where
    it is;
  - `os.Mkdir` of a folder an earlier step fills, tested through a stand-in that writes
    nothing;
  - a fix whose report says no test before the merge shows it, where a stand-in does;
  - a gate of two branches whose tests try a fact in one only;
  - a test that drops the answer of its fault's command;
  - a command that calls a read-only disk set whole;
  - a cached write that varies a test's room;
  - a join cut before `--grow`, where an older spare takes the slot;
  - a design whose question waives an unnamed ADR;
  - a home file made by a program the ISO lacks;
  - a fake kernel that writes files as the program reads them;
  - a replace refused under a scrub;
  - those of `claude_docs/reports/studies/2026-12-31-lines-whose-fault-came-back.md` and
    `2027-01-01-more-lines-whose-fault-came-back.md`.
- #79 (2026-12-18) skipped `/revisiona` and `/consegna`; the user refused a
  sharper line of `CLAUDE.md`: propose it on recurrence.
