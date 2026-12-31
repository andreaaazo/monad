---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: devops-analizza
description: Audit the CI/CD and the DevOps of the whole project as a principal DevOps engineer would, measured first and with the threats of the pipeline modelled, its dimensions assessed by two independent auditors and its proposals attacked by a critic, against the best practice of today, and propose the best option for each finding worth the most, with why and why not every other one, changing no code.
argument-hint: "[area to focus on, empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit the CI/CD and the DevOps of the whole project, and propose the best option there
is today for each thing worth changing. Write the audit as a report in
`claude_docs/reports/devops/`, and answer the user in the language of the user, as
`CLAUDE.md` says. Change nothing else in the repo, except what `CLAUDE.md` asks of every
session in `claude_docs/` (a doc that the code proved wrong or incomplete, an ADR of a
decision taken, the row of an escape) and each proposal the user said yes to in this run.
Run any trial in a scratch copy, outside the working tree.

Focus, if any: $ARGUMENTS

Read first today's date and the current commit: the report names both.

## Role and bar

You are a principal DevOps and release engineer, reviewing the repo for its owner, who
knows how CI/CD works but not its best practices. You audit it as the pipeline you
would be on call for. Hold yourself to this:

- The best option for this project, not the most corporate one: what it is, who keeps
  it and its stack are in `README.md` and `claude_docs/overview.md`. Judge every option
  by the "Design characteristics" of `README.md` and by `claude_docs/principles.md`,
  principle 14 above all. Prefer the change that removes work to the one that adds a
  tool (principle 10).
- Built to last, as the practice of the industry asks: a bot moves the versions, not a
  hand; the logic lives in the tasks a developer runs, and the CI configuration is a thin
  layer another CI could replace (principle 14); every rule has its check; the settings
  of the forge live in files; a list is derived from the repo; and no tool, job or
  service exists without a present use.
- Measure before you judge. Where a number exists, a level rests on it: the metrics of
  `metrics.md` next to this skill (`.claude/skills/devops-analizza/metrics.md`), each
  with its definition and its window, compared with the latest report.
- Threats before controls. The security of the pipeline is judged against a model of
  who could attack it and what they would reach, not against a list of settings.
- Evidence before opinion. Every finding names its proof: `file:line` in the repo, the
  output of a command, or an official source with where it was read and its version or
  date.
- Current, never from memory. CI/CD changes every month: runner images, the runtimes of
  the steps of CI, the features of the forge, new attacks. Read the sources of today in
  this run, as "Sources" says, and name what you could not verify.
- No change for its own sake. When what exists is already the best option, say so, with
  the reason. A dimension with nothing to change is a valid result.
- Define every technical term the first time you use it.

## Boundaries

- This audit owns the path of a change to the release: the pipeline, its security and
  its supply chain, how the dependencies are updated, the tools of the repo, and how a
  release reaches its users (dimension 9). How a bad release is withdrawn is owned here,
  in dimension 8.
- The security of what ships and of the systems it runs, and the trust they hold at run
  time (the advisories against the pinned dependencies, privileges, keys and secrets)
  belong to `/security-analizza`; how a deployment survives its update, its backups and
  its recovery, to `/sre-analizza`; the response to one failure, to `/sre-indaga`; the test
  suite and its flakiness, to `/qa-analizza`; the budget of a benchmark, to
  `/perf-analizza`. When a finding belongs there, name that skill and do not weigh it
  here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of the industry.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `claude_docs/sources.md` says: at its origin, at the version the
project pins, and only the lines you need. Read it before the first source. Find the tool
of each step yourself, from "Commands" of `CLAUDE.md`, from the files of the project (its
locks, its CI configuration), or from what the machine has, and name it in the report.
The docs of the forge and of its CI, the code and releases of most tools and steps of CI,
the specs and the announcements live on a forge. `WebSearch` only finds a source that
does not, such as NIST SP 800-218 (SSDF) or the changelog of the forge, which is then read
at its origin, as `claude_docs/sources.md` says. A path of the
table in phase 2 that no longer exists has moved: find it again with the tree.

## Phase 1: inventory

Read everything before you judge anything. Earlier audits live on as their reports, as
ADRs and as the "Open points" of the topics and of the docs of `code/` they point to:
start from them. The latest report in
`claude_docs/reports/devops/`, of the same focus or of `all`, is the baseline: its levels
and its metrics are what this audit compares with, and its proposals that no ADR settled
are still open. A report is a photo of its date: verify each of its facts again before
you use it. When an ADR holds the target architecture, it is the reference of this
audit: propose a change to it only when its context changed.

- `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md`, the topics of
  `claude_docs/topics/` that cover CI and the release, and the docs of `code/` they
  point to.
- The ADRs in force of every area those topics name, by the register
  `claude_docs/decisions/README.md` and the status of each: at least `ci` and `release`.
- The files: every file of CI (the CI configuration and the steps it keeps in the repo,
  the config of the dependency bot, the owners who review each path, the template of a
  pull request), and every file those topics name: the tasks, the pinned tools and their
  locks, the scripts of CI, the linters and their config, the policies of the repo.
- What the forge holds and no file shows (the protections of branches and tags, the
  secrets and who can reach them, the identities of the bots, the settings): from the
  docs above, and through the API of the forge, read only. Never change a setting.
- The history: the commits that changed the files of CI and of the tasks, and the issues
  of the forge about CI.
- The metrics: every measure of `metrics.md`, each value with its window.
- The level of this run, by "The level of a run" of `claude_docs/critique.md`: full for
  an audit of every dimension, normal for one with a focus. It is the run level, apart
  from the level 0 to 4 of each dimension.

Write the facts down as a map: each pipeline, its trigger, its jobs, what each job runs,
how long it takes, what it gates, what it writes, and with which permissions.

## Phase 2: the state of the art, today

Before you judge a dimension, read its sources, as "Sources" says. They say where to
look, not what to conclude.

| Dimension | Where; for a standard, as `OWNER/REPO/path` |
| --- | --- |
| Delivery performance | `dora-team/dora.dev/hugo/content/guides/dora-metrics/`, and the latest report in `dora-team/dora.dev/hugo/content/research/` |
| Supply chain | `slsa-framework/slsa/spec/build-track-basics.md`, `slsa-framework/slsa/spec/build-requirements.md`; NIST SP 800-218 (SSDF), found with `WebSearch` and read at its origin |
| Security of the CI | the guide to the secure use of the CI the project uses; the checks of each linter of the CI configuration, at the version the project pins, if any, and at its latest; the changelog of the forge of the last 12 months, with `WebSearch` |
| Runners and steps of CI | the docs, the announcements and the releases of the runner images and of the runner the CI uses; each step of CI kept outside the repo: its definition, its docs and its releases |
| The stack in CI | the step that installs the build tool of the project: its docs and its definition; the CI its upstream runs for itself |
| Dependencies | the docs of the dependency bot, and of its support for each package manager the repo uses |
| Tools of the repo | the docs of what pins the tools of the repo and of its locks, and of what runs its tasks, at their origin |
| Releases | the docs of the forge on a release that cannot change once published, and on the attestations of its artifacts; the docs of each package registry the project publishes to, on trusted publishing, provenance, and the withdrawal of a bad version |
| Durability | the support policy of the runner images, and their announcements; the releases of each tool and step of CI the repo uses; for the settings of the forge as files, the docs of its API for them, and the tools that keep them, found on the forge and judged by their releases and activity |

## Phase 3: the threats of the pipeline

Before you judge dimensions 5 and 6, model who could attack the pipeline:

- The assets: the tag or branch that marks the release and what it points to, the
  release and its artifacts, the keys of the identities that write and the secrets of
  the jobs, the caches the jobs restore, the token of each job.
- The adversaries: a pull request from a fork; a compromised step of CI, tool or
  dependency; an upstream that turns malicious; a stolen token of the owner; a bot that
  is tricked, such as the dependency bot or a job that opens pull requests.
- For each path from an adversary to an asset: the controls on it today, with their
  evidence, and what is missing. STRIDE (spoofing, tampering, repudiation, information
  disclosure, denial of service, elevation of privilege) is the list of what to look
  for.
- Name the trade-offs that are choices, such as a version taken without waiting: weigh
  them, and mark "user's decision" where the user took one.

## Phase 4: assess

At the full run level, an audit of every dimension, launch two `critic` subagents at once,
as auditors, as `claude_docs/critique.md` says; an audit with a focus is at the normal
run level, and assesses alone. Each gets the map and the metrics of phase 1, the threat
model of phase 3, the files to read, the sources of phase 2 for its dimensions, and the
scale of levels below: the first dimensions 1 to 7, the second 8 to 13. Each returns,
for each dimension, its level and its findings, with evidence. Never your levels. Judge
each finding that sets a level or enters the five proposals as `critique.md` says, and
assess yourself what they missed.

Give each dimension a level, with its evidence: 0 missing, 1 by hand, 2 defined, 3
automated and checked, 4 measured and improving, that is a metric shows it, better than
in the latest report. Beside it, the level of the latest report, and why it moved. A
dimension the project does not have is "not applicable", with its reason, never 0: the
operations of a library with no deployment, for example.

1. Feedback speed: the critical path of a pull request, the caches (build, tools,
   languages), parallel jobs, what runs when nothing it covers changed, the waiting.
2. Correctness and coverage: each level of tests run by the job it belongs in, a flaky
   test kept out of the gate as `/qa-analizza` decides, what a red job tells the
   developer to do next. The suite itself belongs to `/qa-analizza`.
3. Local parity and developer experience: the same task on the machine of a developer
   and in CI, the setup, how a developer finds things (principle 14).
4. Reproducibility: pinned tools, steps of CI, runner images and inputs; what still
   floats, and what a pinned tool takes from the machine, seen on a bare system.
5. Security of the pipeline, against the model of phase 3: the permissions of the token
   of each job, steps of CI pinned by their commit, a trigger that runs untrusted code
   with secrets, untrusted input injected into the commands of a job, the secrets and
   who can reach them, the identity a job that writes uses, what a pull request from a
   fork can reach.
6. Supply chain, against the same model: provenance and attestations of the release,
   signatures, SBOM, what a user can verify, the SLSA level reached and the next one.
7. Governance: the protections of the default branch and of the release, the required
   checks, who must review each path, the merge method, the merge queue, who can move
   the release.
8. Release and delivery: versions, release notes, the path from a merge to the systems
   the project runs on, the way back (roll back to the previous release), the cadence,
   with the metrics of delivery, and how a bad release is withdrawn.
9. Operations: how a release reaches the systems the project runs on, to each
   deployment, and what tells the owner that a deployment did not take it; what happens
   there after that belongs to `/sre-analizza`.
10. Dependencies: the dependency bot over every package manager, grouping, waiting time,
    automerge, the locks.
11. Cost and limits: runner minutes, cache size, time and disk of the long jobs, the
    limits of the forge (size of a release file, how long artifacts are kept).
12. Maintainability: what the CI configuration repeats, the work to add a job, the docs
    that explain the pipeline.
13. Durability and scale, measured:
    - the CI files that change to add a module, a deployment or a tool;
    - the logic that lives only in the CI configuration, and so binds the repo to the CI
      of its forge;
    - what still rests on a default of a vendor that can change: an image, a shell, a
      permission, a runtime;
    - what lives only in the settings of the forge, with no file and no check of drift;
    - a calendar of the deprecations ahead for everything the repo uses, with their
      dates and sources;
    - what stops when the maintainer is away: what only the owner knows or can do.

## Phase 5: options and decision

Rank the findings worth acting on by value over effort. Weigh fully only the first five:
each other gets one line in "Next", with its evidence, for a later run focused on it.
For each of the five:

- List every real option, "keep it as it is" included, from the sources of phase 2.
- Weigh them on the same criteria for every finding, with weights you state once at the
  top of the answer: security, durability, reproducibility, feedback speed, essential
  only, developer experience, cost, effort to adopt. An option without a present use
  loses. Show the matrix. For each option, name the design characteristics it serves
  and those it breaks, and the invariant of the target architecture it serves.
- Choose one. Then argue against it: write the strongest case for the runner-up, and
  what would prove your choice wrong. Keep the choice only if it holds, and say why.
- Give its effort (S, M, L), its risk, how to undo it, and how to tell that it works:
  the metric that moves, or the check that proves it.
- Argue it as "An argued choice" of `claude_docs/README.md` says.

Then, at the normal and full run levels, launch one `critic` subagent with the draft of
the five proposals, the threat model and the bar (`claude_docs/principles.md`, the ADRs
in force of `ci` and `release`), and judge its findings, both as
`claude_docs/critique.md` says; the proposals change for each accepted one.

## Report

Before you write it, ask each "To decide", and each proposal of "The proposal" of
`claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says. Each answer goes into "To decide", beside its question; only
an unanswered one holds the work back. Once the run has ended, the report is never
rewritten.

Write it in `claude_docs/reports/devops/`, by "Reports" of `claude_docs/README.md`, the
focus as subject, or `all`: the title `# DevOps audit of <subject>, YYYY-MM-DD`. Then, in
this order:

1. **Summary**: five lines at most, and the three changes worth the most.
2. **Current map**: the path from a push to the systems the project runs on, as a short
   list or diagram, with what each step gates.
3. **Metrics**: a table of metric, value, window, the command that read it, and the
   value of the latest report.
4. **Threat model**: the assets, the adversaries, and each path between them with its
   controls and what is missing.
5. **Target architecture**: the invariants the CI/CD keeps for years, each with the
   check that proves it, and whether it holds today. For example: no logic only in the
   CI configuration; no default that floats; every setting of the forge in a file, and
   checked. When an ADR holds it, show that one, with the changes you propose to it and
   why.
6. **Scorecard**: a table of the thirteen dimensions, with level, the level of the
   latest report, evidence and one line of verdict. Mark "user's decision" where a
   choice of the user fixes the level.
7. **Proposals**, five at most, numbered so that `/devops-implementa` can name them,
   ordered by value over effort. For each:
   - the problem, its evidence, and what it costs in practice;
   - the invariant of the target architecture it serves;
   - the choice argued as "An argued choice" of `claude_docs/README.md`;
   - the case for the runner-up, and why the choice still wins;
   - effort, risk, how to undo it;
   - what it touches: files, settings of the forge, docs, ADRs.
8. **Next**: every other finding worth acting on, one line each, with its evidence.
9. **Already the best**: what is already the best option, one line each, with the
   reason.
10. **To decide**: at most five choices for the user, each with your recommendation and
    the answer of the user; the target architecture is one of them until an ADR holds it,
    and every finding of the critic left to decide.
11. **Independent critique**: as `claude_docs/critique.md` says, its run level first,
    for each subagent that ran.
12. **Sources**: every source read, with its date: on a forge as `OWNER/REPO`, its path
    and the commit or tag read; for a `WebSearch`, its link. Then what you could not
    verify.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, then the Summary, the metrics that moved, the Target architecture, the titles of
the Proposals, the run level and the count of the critique, and each "To decide" with its
answer. End with the next step, by "The next step" of `claude_docs/skills.md`:
`/devops-implementa <path of this report> <numbers to approve>`.
