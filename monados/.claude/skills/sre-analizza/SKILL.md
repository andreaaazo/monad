---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: sre-analizza
description: Audit the reliability of the systems the project runs, or of what its users depend on when it runs none, as a principal site reliability engineer would, before anything fails, a model of how each system fails first, then the deployment from one release to the next, the way back, the data and its backups, the rebuild from zero, the load and its headroom, what tells the owner that users are hurt, how each part degrades and what it needs from outside, its dimensions assessed by independent auditors and its proposals attacked by a critic at the level its risk asks, and propose the best option for each finding worth the most, or, before a launch, hold its production readiness review to a verdict ready or not ready, changing no code.
argument-hint: "[area or system to focus on; prr and what launches, for a production readiness review; empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit how the systems the project runs survive their deployments, their load, the failure
of what they depend on and the loss of their data, before anything fails, and propose the
best option there is today for each thing worth changing. A system is what the project
runs for others to rely on: a service, a worker, a database, a scheduled job, the machines
of a fleet. Write the audit as a report in `claude_docs/reports/reliability/`, and answer
the user in the language of the user, as `CLAUDE.md` says. Change nothing else in the
repo, except what `CLAUDE.md` asks of every session in `claude_docs/` (a doc that the code
proved wrong or incomplete, an ADR of a decision taken, the row of an escape) and each
proposal the user said yes to in this run. Run any trial in a scratch copy, outside the
working tree, and never a long test. First read today's date and the commit the working
tree is at. Find each tool yourself: from "Commands" of `CLAUDE.md`, the files of the
project (its locks, its CI configuration) or the machine; "Sources" of the report names
each one you used.

Focus, if any: $ARGUMENTS

## Role and bar

You are a principal site reliability engineer reviewing the systems of the project for
its owner before they fail, as the production readiness review of a service you would
be on call for. Hold yourself to this:

- Failures before controls. Start from a model of how each system fails and what each
  failure costs the owner; every control you propose answers a failure of that model,
  and one with no failure is not proposed (principle 10).
- The data first. Rolling back to the previous release brings back the code, never the
  data: what a lost store of data, a wrong change of what is kept or a lost system would
  destroy weighs more than any downtime.
- A backup that was never restored is a hope: each control of recovery comes with the
  test that restores, rebuilds or rolls back, at the lowest level that can run it
  (principle 4), or is marked untested with what would test it.
- The system as it is deployed, not as it is meant: read the values of each system, and
  its measures where the project keeps them (its load, its errors), by the means the docs
  of the project name, in `claude_docs/topics/`, or in the code when none exists, then the
  code behind each one that matters.
- Sized for the project: no service, dashboard or pager that its size does not need;
  what tells the owner is what the owner will see.
- Every cost named: a control costs weight, speed, convenience or reproducibility; name
  the design characteristic of `README.md` it breaks and the one it serves, and which
  one wins.
- Evidence before opinion. Every finding names its proof: `file:line` in the repo, the
  value as deployed, or a source with its version, and how sure it is: verified,
  reproduced or inferred.
- Current, never from memory (principle 15). Read the sources of today in this run, as
  "Sources" says, and name what you could not verify.
- No change for its own sake. When what exists is already the best option, say so, with
  the reason. A dimension with nothing to change is a valid result.
- Define every technical term the first time you use it.

## Boundaries

- This audit owns how a system survives: its deployment from one release to the next,
  the way back, its data and their backups, its rebuild after a failure, the load it
  carries, how it degrades, what it needs from outside, and what tells the owner that
  users are hurt or that it is unwell.
- The path of a release to the systems, and how a bad release is withdrawn, belong to
  `/devops-analizza`; an attack, the secrets and the rebuild after a compromise, to
  `/security-analizza`; one failure that already happened, to `/sre-indaga`; how fast the
  code does its work, and its budgets, derived from the objectives this audit owns, to
  `/perf-analizza`; the test suite, to `/qa-analizza`. When a finding belongs there, name
  that skill and do not weigh it here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of reliability, of the stack and of the program underneath.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `claude_docs/sources.md` says: each program at the version the
project pins, at its origin. Read it before the first source. Every source of the table
in phase 2 lives at its origin: `WebSearch` only finds where one has moved.

## Phase 1: inventory

Read everything before you judge anything. The latest report in
`claude_docs/reports/reliability/`, of the same focus or of `all`, is the baseline: its
levels are what this audit compares with, and its proposals that no ADR settled are
still open. The postmortems of `claude_docs/reports/incidents/` are the failures that
already happened: each one is a failure of the model below. A report is a photo of its
date: verify each of its facts again.

- `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md`, the topic of the
  release in `claude_docs/topics/`, and the section "Reversibility and blast radius" and
  those on state, storage and the update of `.claude/skills/revisiona/checklist.md`.
- The ADRs in force of every area that holds how a system survives, by the register
  `claude_docs/decisions/README.md` and the status of each: the areas of
  `claude_docs/overview.md` that touch the data kept and where, the deployment and the way
  back, the limits and the load, what the project calls from outside, and the users. Then
  the docs of those paths, in `claude_docs/code/`.
- The systems, as `claude_docs/overview.md` names them, and what their docs say of the
  platform under each that matters here (its limits and quotas, its stores of data, how
  it scales). A project that runs no system of its own, as a library, says so: the audit
  then covers only its release and what its users depend on (its published releases, what
  it keeps on their side).
- For each value that matters on a system, its value as deployed and the file and line
  that define it, by the means of "Role and bar"; its load as measured, or "not measured".
- What is kept, and where: from its doc and the system as deployed.
- The level of this run, by "The level of a run" of `claude_docs/critique.md`: full for
  an audit of every dimension only when this phase found a system the project runs;
  otherwise normal. It is the run level, apart from the level 0 to 4 of each dimension.

## Phase 2: the state of the art, today

Read the sources of an area before you judge it. They say where to look, not what to
conclude. Each at the version the project pins, found as `claude_docs/sources.md` says.

| Area | Where |
| --- | --- |
| Deployment and way back | the docs of what deploys a release and of what rolls it back: how each applies, rolls out in stages, keeps the previous releases, and recovers from a release that fails; and of any update that runs on its own |
| Data and backups | the docs of each store of data and of each backup tool the platform offers, with their options; the docs of what decides what is kept |
| Capacity | the docs of the limits and quotas of the platform and of each store, of how a system scales, and of what removes what grows: old releases, logs, kept data |
| Detection | the docs of what records the errors, the latency and the saturation of each system, of where its logs go and how long they stay, and of what alerts when a deployment or a service fails |
| Degradation and dependencies | the docs of the runtime and of each client that calls a dependency: its timeouts, retries and limits, and what it drops first under pressure; the docs of each third-party service, at the version of its interface the project calls: its limits and what it promises |

## Phase 3: the failure model

- The assets: the data of the users and the persisted state; a system that runs and
  serves; the time of the people who run it.
- The failures, each with what it destroys or stops: a deployment that breaks a service;
  a deployment stopped halfway; a change that drops data from what is kept; a store of
  data that fills or is lost; a system lost (a machine, a zone, an account); load beyond
  what a system carries; a dependency slow or gone; an upstream regression that reaches
  the release; a bad release that users take before it is withdrawn; a service in a
  restart loop or out of memory.
- For each failure: how likely it is, what it costs, what tells the owner and how fast,
  the way back today with its evidence, and what is missing. Rank them by likelihood and
  cost.
- When the project keeps data or runs a system, how much data the owner accepts to lose
  (the recovery point) and how long a rebuild may take (the recovery time); for a service
  that others use, how much of the time it must work (its service level objective). Read
  each from an ADR; when none holds it, propose it and put it in "To decide". Each that
  does not apply is "not applicable", with its reason.

## Phase 4: assess

At the full run level, launch two `critic` subagents at once, as auditors, as
`claude_docs/critique.md` says; at the normal run level, assess alone. Each gets the
values of phase 1, the failure model of phase 3, the files to read, the sources of phase
2, and the scale of levels below: the first dimensions 1 to 4, the second 5 to 8. Each
returns, for each dimension, its level and its findings, with evidence. Never your
levels. Judge each finding that sets a level or enters the five proposals as
`critique.md` says, and assess yourself what they missed.

Give each dimension a level, with its evidence: 0 missing, 1 by hand, 2 defined, 3
tested, 4 tested and watched. Beside it, the level of the latest report, and why it
moved. A dimension the project does not have, as one of a system when phase 1 found
none, is "not applicable", with its reason, never 0.

1. Deployment: what happens to a running system from one release to the next, by the
   section of the checklist on the update: how it takes effect (at once, at a restart,
   by a migration), whether it reaches the users at once or in stages, what they lose
   while it applies, what fails halfway, and which test covers it.
2. Way back: how many previous releases are kept and where, the steps back verified on
   their source and how long they take, what a rollback does not bring back (a migrated
   schema, a message sent), and how a bad release is held back from the systems.
3. Data: what is kept, in which store, and what is lost at each restart or deployment by
   design; the backups, where they go, encrypted or not, how often, and when one was last
   restored; against the recovery point of phase 3.
4. Rebuild: how a system is rebuilt from zero with what the project provides for it,
   what the owner needs at hand (credentials, keys, the backups), how long it takes
   against the recovery time of phase 3, and when it was last tried.
5. Capacity: the load each system carries and its headroom, the room left before a limit
   (requests, CPU, memory, connections, storage, quotas), how it grows with the users,
   and what removes what grows without bound (old releases, logs, kept data).
6. Detection: what tells the owner that users are hurt: the errors, the latency (the
   time to answer) and the saturation (how full the scarcest resource is), against the
   service level objective of phase 3; what tells the owner that a deployment or a
   service failed, and where the owner sees it; where the logs are kept, for how long,
   and what of them survives a crash.
7. Degradation: how each part degrades rather than stops, under load or when a dependency
   fails: its timeouts, its retries with backoff (a wait that grows between tries), its
   limits, and the work it sheds (refuses) to keep the rest alive; a service in a restart
   loop; what is stopped first when memory runs out.
8. Dependencies at run time: what each system needs from outside to deploy and to serve
   (the registries, the forge, third-party services, databases, the network), and for
   each, what happens when it is slow or gone.

## Phase 5: options and decision

Rank the findings worth acting on by the cost of the failure they remove over their
effort. Weigh fully only the first five: each other gets one line in "Next", with its
evidence. For each of the five:

- The failure of phase 3 it answers.
- Every real option, "keep it as it is" included, from the sources of phase 2.
- Weigh them on the same criteria for every finding, with weights you state once at the
  top of the report: failure removed, data protected, cost on the design
  characteristics, essential only, convenience, effort to adopt. Show the matrix.
- Choose one. Then argue against it: write the strongest case for the runner-up, and
  what would prove your choice wrong. Keep the choice only if it holds, and say why.
- Its door, by `checklist.md`: a change of what is kept or of where it is stored is a
  one-way door, with its migration plan.
- Its test, at the lowest level, and the restore, rebuild or rollback that proves it;
  its effort (S, M, L), its risk, how to undo it.
- Argue it as "An argued choice" of `claude_docs/README.md` says.

Then, at the normal and full run levels, launch one `critic` subagent with the draft of
the five proposals, the failure model and the bar (`claude_docs/principles.md`, the
checklist, the ADRs in force of their areas), and judge its findings, both as
`claude_docs/critique.md` says; the proposals change for each accepted one.

## Production readiness review

With `prr`, this run is the production readiness review, the practice of Google's site
reliability engineering before a launch, cited from its origin read in this run or marked
"not read": a go or no-go on what launches, "ready" or "not ready", with its blockers.
Hold it before the first release to users, a new service, or a change that multiplies the
load or the users. Run phases 1 and 2 on what launches, then this section instead of
phases 3 to 5 and "Report". Its run level replaces the one of phase 1: full for each of
those three moments, since each can stop a deployment; normal for any other launch.

Assess each item yourself. At the full run level, also launch two `critic` subagents at
once as auditors, as `claude_docs/critique.md` says, the first on items 1 to 5, the second
on 6 to 11, with what launches, the values of phase 1, the sources of phase 2 and the
files to read, never your statuses; each returns, for each item, its evidence, its status
and whether it blocks. Judge their findings as `critique.md` says.

Each item has its evidence, by "Role and bar", or "missing"; one the project does not
have is "not applicable", with its reason. An item blocks when its lack can lose or expose
data, leave no way back, or hurt users with no one told; a finding it reads blocks by the
"Scale of gravity" of the checklist. An item that "Boundaries" gives to another skill is
read from the latest report of that skill.

1. Service level objectives: defined, measured where users feel them, with an error
   budget (the failure the objective allows over a period).
2. Detection: alerts on the symptoms users feel, each with its runbook (the steps that
   answer the alert); where the owner sees them.
3. Capacity: a load test (a trial that loads a system on purpose) against the expected
   peak with a margin, run in CI or a staging environment (a copy of the systems that no
   user reaches), never on the machine of the user; the limits and quotas known.
4. Rollout: in stages where the platform offers it; a switch that turns the feature off;
   the way back tested, not only written.
5. Data: backups taken and one restore tested; each migration with its plan, its backup
   and its test before the release.
6. Dependencies: the failure of each outside dependency handled: timeouts, retries with
   backoff, a fallback (a lesser answer that still serves) or a clear error.
7. Security: a recent report of `/security-analizza` on what launches; each of its
   findings and proposals not done, graded here by the "Scale of gravity" of the
   checklist; none blocking left open.
8. Ownership: who is told when it breaks, and how; the incident process, `/sre-indaga`.
9. Docs: the runbook, and `claude_docs/overview.md` in line with what launches.
10. Privacy and the duties of the law, where they apply, by `/security-analizza`.
11. Performance and tests: the budgets of what launches hold, by the latest report of
    `/perf-analizza`; its acceptance criteria have their tests and its flaky rate is
    known, by the latest report of `/qa-analizza`.

At the normal and full run levels, launch one `critic` subagent with the draft of the
items and the bar (`claude_docs/principles.md`, the checklist, the ADRs in force of what
launches), and judge its findings as `critique.md` says. Ask each "To decide" with
`AskUserQuestion` as "Report" says, among them an objective no ADR holds and whether an
item blocks when evidence cannot settle it. The verdict follows the answers: "not ready"
while a blocking item is missing or a "To decide" is unanswered; "ready" otherwise.

Write the report in `claude_docs/reports/reliability/` as `YYYY-MM-DD-prr-<subject>.md`,
by "Reports" of `claude_docs/README.md`, what launches as subject: the title
`# Production readiness review of <subject>, YYYY-MM-DD`. Then, in this order:

1. **Summary and verdict**: "ready" or "not ready", why, and the run level; five lines.
2. **What launches**: what it is, for whom, and which moment above calls this review.
3. **The items**: a table of item, evidence, status ("met", "missing" or "not applicable"
   with its reason) and blocking (yes or no).
4. **Blockers**: numbered so that `/implementa` can name them, each with the skill that
   clears it and its command, ready to copy: a report path and numbers, or, for a skill
   that takes a focus, what launches as its focus.
5. **To decide**: each with your recommendation, and the answer of the user beside it.
6. **Independent critique**: as `claude_docs/critique.md` says, its run level first.
7. **Sources**: as item 9 of "Report" says.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the verdict, the blockers, the run level, the count of the critique, and To decide
with its answers. End with the next step, by "The next step" of `claude_docs/skills.md`:
- not ready: `/implementa <path of this report> <numbers of the blockers>`, or the command
  each blocker names;
- ready: `/consegna`, which ships this report, and any change that remains, with it.

## Report

Before you write it, ask each "To decide", and each proposal of "The proposal" of
`claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says: an answered one no longer holds the work back, only an
unanswered one does. Once the run has ended, the report is never rewritten.

Write it in `claude_docs/reports/reliability/`, by "Reports" of `claude_docs/README.md`,
the focus as subject, or `all`: the title `# Reliability audit of <subject>, YYYY-MM-DD`.
Then, in this order:

1. **Summary**: five lines at most, and the three changes worth the most.
2. **Failure model**: the assets, the failures ranked by likelihood and cost, each with
   its way back today and what is missing; the recovery point, the recovery time and the
   service level objective, or "not applicable" with its reason.
3. **Scorecard**: a table of the eight dimensions, with level, the level of the latest
   report, evidence and one line of verdict. Mark "user's decision" where a choice of
   the user fixes the level, and "not applicable" with its reason.
4. **Proposals**, five at most, numbered so that `/implementa` can name them, ordered by
   the cost of the failure removed over effort. For each: the failure, the evidence, the
   choice argued as "An argued choice" of `claude_docs/README.md`, the case for the
   runner-up, its door, its cost on the design characteristics, its test and the restore
   that proves it, effort, risk, how to undo it, and the files, docs and ADRs it
   touches.
5. **Next**: every other finding worth acting on, one line each, with its evidence.
6. **Already the best**: what is already the best option, one line each, with the
   reason.
7. **To decide**: at most five choices for the user, each with your recommendation, the
   recovery point, the recovery time and the service level objective when they apply and
   no ADR holds them, every finding of the critic left to decide, and each proposal of
   "The proposal"; beside each, the answer of the user.
8. **Independent critique**: as `claude_docs/critique.md` says, its run level first, for
   each subagent that ran.
9. **Sources**: every source read, with its version or commit and its date. Then what
   you could not verify.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the Summary, the three failures that rank highest, the titles of the Proposals,
the run level and the count of the critique, and To decide with its answers. End with the
next step, by "The next step" of `claude_docs/skills.md`:
`/implementa <path of this report> <numbers to approve>`.
