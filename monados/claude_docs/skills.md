<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The skills

- Budget: 1600 words (the user decided, 2026-12-22)

What holds for every skill (ADR 0001); each `SKILL.md` says its role, its steps and its
subagents. Part: `claude_docs/skills/learning.md`, the measure and the lessons.

## The roles

- Each acts as a role of a large engineering company, the best in its field; a new one is
  named `<job>-<verb>`, as `/sre-indaga`.
- Claude never starts one: the user does, in a session of its own, from the root of the
  project (ADR 0001).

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

## The flow

- A change: `/implementa`, then `/consegna`, two steps for each pull request (ADR 0051).
  `/progetta` comes first only for a one-way door, or in a critical part with more than one
  real solution. Each runs the critics of its level and makes their fixes in the same run;
  `/revisiona` reads a work again only when the user asks.
- While the long tests are red on the default branch, the work that repairs them comes
  first, and the skills merge nothing else.
- A product idea: `/pm-definisci`, then `/progetta` or `/staff-pianifica`. The direction:
  `/staff-pianifica`, then the skill of its first increment. The CI/CD:
  `/devops-analizza`, then `/devops-implementa`, then `/consegna`: a change of the
  pipeline gets its full critique in `/devops-implementa`, by its bar (ADR 0001).
  Security, reliability, performance and quality: `/security-analizza`, `/sre-analizza`,
  `/perf-analizza` or `/qa-analizza`, then `/implementa`. Before a launch:
  `/sre-analizza prr`.
  A failure: `/sre-indaga`, then the skill that fixes.

## The next step

Every reply of a skill ends with one line, `Next step:`, then the skill to start, in the
worktree of the work, with the path of the report it acts on and the numbers, exact and
ready to copy, or "none", with its reason in a few words. A path, never a subject alone:
subjects collide between kinds of report. The skill names it and never starts it (ADR
0001). When the run stops on "not ready", the next step is what unblocks it.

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

## To decide

- A run asks each of its "To decide", and each of its proposals ("The proposal" of
  `claude_docs/skills/learning.md`), with `AskUserQuestion`, at most four at once, each
  with its recommendation, before it writes its report.
- The report, or the handover, writes each answer beside its question: in its section "To
  decide", or, when it has none, beside the finding it settles. Only an unanswered "To
  decide" holds the work back.

## What every skill holds

- The same "Precedence" where it judges a choice, `disallowed-tools: WebFetch` (it holds
  for the turn that starts the skill; later turns keep it by words), and no fact of the
  code: it reads them from the docs, so a skill never drifts from the code.
- No tool of the project in its text: it names what to find, and finds the tool from
  "Commands" of `CLAUDE.md`, the files of the project, or what the machine has.

## How a skill changes

- A skill is added, or its structure changed, only when the user asks (ADR 0001).
- A fault it let pass, found by the user, CI or a deployment, is recorded in "Escapes"; a
  fault its critic caught gets a lesson. When no line of its bar covers the fault, Claude
  proposes the line that would have caught it, in its bar or in `CLAUDE.md` (for
  `/revisiona`, with a case of `claude_docs/evals/` when one can be seeded), and the user
  chooses: `claude_docs/skills/learning.md`.
- When the bar of `/revisiona` changes, name `/revisiona eval` to the user.

## Escapes

| Skill | The user | CI | A deployment | The last one, with its date and the bar it changed |
| --- | --- | --- | --- | --- |
| `/consegna` | 5 | 1 | 0 | 2026-12-19: its verify ran in the checkout, where the untracked `armorer/` failed `reuse lint`; it now runs in a clean worktree of the commit |
| all the skills, by the length of what they write | 1 | 0 | 0 | 2026-12-19: reports averaged 4200 words; docs and reports now hold the budgets of "Limits" of `claude_docs/README.md` |
| `/revisiona` | 0 | 3 | 0 | 2026-12-22: `device_del` refused by QEMU on Q35, its answer dropped (#175); a line of "Tests" of its checklist, a case to seed |
| every other skill | 0 | 0 | 0 | none |

## Open points

- Renovate and the benchmarks merge by themselves on a red default branch: a required
  check would stop them, for `/devops-analizza`.
- `/revisiona eval` has no case yet: `claude_docs/evals/README.md` says how to seed one.
  Its cases, by the user's yes (2026-12-19 to 2026-12-22), seed:
  - a mark "(the user decided)" the user never gave;
  - a check that compares only a part of what it guards, as `.github/release.yml` read by
    its labels alone;
  - a new field of every host with no rule for later VM fixtures;
  - a revision that silently drops a check of the one before;
  - a line of a README that the change makes false, left as it is;
  - a step that reads what udev's database holds, run where that database is missing, as
    the chroot of `nixos-install`, and tested only where it is there;
  - a step that makes a folder with `os.Mkdir` where an earlier step already writes,
    tested through a stand-in of that step that writes nothing;
  - a fix whose report says that no test before the merge can show it, where the program
    takes a stand-in that does;
  - a gate of two branches whose tests try a fact in one branch only, so a gate that asks
    it in the other passes;
  - a test that drops the answer of the command that makes its fault.
- On 2026-12-18 a session sent to fix the red CI of #79 named `/sre-indaga` but ended at
  `/implementa`, without `/revisiona` and `/consegna`. A sharper line of "The skills" of
  `CLAUDE.md` was proposed, and the user kept the current one: propose it again only when
  the same miss comes back, naming this one.
