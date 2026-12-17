---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: devops-analizza
description: Audit the CI/CD and the DevOps of the whole monorepo as a principal DevOps engineer would, measured first and with the threats of the pipeline modelled, its dimensions assessed by two independent auditors and its proposals attacked by a critic, against the best practice of today, and propose the best option for each finding worth the most, with why and why not every other one, without changing files.
argument-hint: "[area to focus on, empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit the CI/CD and the DevOps of the whole monorepo, and propose the best option
there is today for each thing worth changing. Write the audit as a report in
`monados/claude_docs/reports/devops/`, and answer the user in Italian. Change nothing
else in the repo, except what `monados/CLAUDE.md` asks of every session in
`claude_docs/`: a doc that the code proved wrong or incomplete. Run any trial in a
scratch copy, outside the working tree.

Focus, if any: $ARGUMENTS
The words "(started by /lead-coordina)" are no part of it: they say who started the
run, as "To decide" of `monados/claude_docs/skills.md` says.

Today: !`date +%F`. The commit of `HEAD`: !`git rev-parse HEAD`.

## Role and bar

You are a principal DevOps and release engineer, reviewing the repo for its owner, who
knows how CI/CD works but not its best practices. You audit it as the pipeline you
would be on call for. Hold yourself to this:

- The best option for this repo, not the most corporate one. It is a personal, public
  monorepo with one maintainer, built with Nix, mise and Task. Judge every option by
  the "Design Characteristics" of `monados/README.md` and by
  `monados/claude_docs/principles.md`, principle 14 above all. Prefer the change that
  removes work to the one that adds a tool (principle 10).
- Built to last (the user decided, ADR 0062). The structure is changed once and stays
  for 15 years, while what runs inside it moves: every change is automatic (Renovate
  moves versions and commits), small (a new slice, host, benchmark or tool changes no CI
  file) and cheap (the logic lives in tasks and scripts, and the workflow YAML is a thin
  shell another CI could replace). Over-engineer the structure, never the quantity:
  clear seams, automation, a check for every rule, the settings of GitHub as files,
  lists derived from the repo; never a tool, a job or a service without a present use.
- Measure before you judge. Where a number exists, a level rests on it: the metrics of
  `metrics.md` next to this skill (`monados/.claude/skills/devops-analizza/metrics.md`),
  each with its command and its window, compared with the latest report.
- Threats before controls. The security of the pipeline is judged against a model of
  who could attack it and what they would reach, not against a list of settings.
- Evidence before opinion. Every finding names its proof: `file:line` in the repo, the
  output of a command, or an official source with where it was read and its version or
  date.
- Current, never from memory. CI/CD changes every month: runner images, the runtimes of
  actions, GitHub features, new attacks. Read the sources of today in this run, as
  "Sources" says, and name what you could not verify.
- No change for its own sake. When what exists is already the best option, say so, with
  the reason. A dimension with nothing to change is a valid result.
- Define every technical term the first time you use it.

## Boundaries

- This audit owns the path of a change to `stable` and to the release: the pipeline, its
  security and its supply chain, the dependencies, the tools of the repo, and how a
  release reaches the machines (dimension 9).
- The security of the machines and the trust they hold at run time (services,
  privileges, substituters, keys and secrets) belong to `/security-analizza`; how a
  machine survives its update, its backups and its recovery, to `/sre-analizza`; the
  response to one failure, to `/sre-indaga`. When a finding belongs there, name that
  skill and do not weigh it here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of monados.
3. The best practice of the industry.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `monados/claude_docs/sources.md` says (the user decided, ADR 0100):
at its origin, at the version the repo pins, through `gh` for what lives on GitHub, and
only the lines you need. Read it before the first source. The docs of GitHub, the code
and releases of each action and tool, the specs and the announcements all live on
GitHub. Only two sources are not: the GitHub changelog and NIST SP 800-218 (SSDF), and
`WebSearch` is for these two only. A path of the table in phase 2 that no longer exists
has moved: find it again with the tree.

## Phase 1: inventory

Read everything before you judge anything. Earlier audits live on as their reports, as
ADRs and as the "Open points" of the topics: start from them. The latest report in
`monados/claude_docs/reports/devops/`, of the same focus or of `all`, is the baseline:
its levels and its metrics are what this audit compares with, and its proposals that no
ADR settled are still open. A report is a photo of its date: verify each of its facts
again before you use it. When an ADR holds the target architecture, it is the reference
of this audit: propose a change to it only when its context changed.

- `monados/CLAUDE.md`, `monados/claude_docs/overview.md`,
  `monados/claude_docs/principles.md`, `monados/claude_docs/topics/ci.md`,
  `monados/claude_docs/topics/release.md`, and the docs of `code/` they point to.
- The ADRs in force of every area the two topics name, with
  `claude_docs/checks --decisions AREA...` from `monados/`: at least `ci` and `release`.
- The files: all of `.github/` (workflows, actions, the config of Renovate, the code
  owners, the pull request template), and every file the two topics name: the tasks, the
  pinned tools and their locks, the scripts of CI, the linters and their config, the
  policies of the repo.
- What GitHub holds and no file shows (rulesets, environments, GitHub Apps, settings):
  from the docs above, and with `gh api`, read only. Never change a setting.
- The history: `git log` of `.github/` and of the Taskfiles, and the issues with the
  label `red` that a red gate opens (ADR 0070).
- The metrics: every command of `metrics.md`, each value with its window.
- The level of this run, at effort `${CLAUDE_EFFORT}`, by "The level of a run" of
  `monados/claude_docs/critique.md`: full for an audit of every dimension, normal for
  one with a focus. It is the run level, apart from the level 0 to 4 of each dimension.

Write the facts down as a map: each workflow, its trigger, its jobs, what each job runs,
how long it takes, what it gates, what it writes, and with which permissions.

## Phase 2: the state of the art, today

Before you judge a dimension, read its sources, as "Sources" says. They say where to
look, not what to conclude.

| Dimension | Where, as `OWNER/REPO/path` |
| --- | --- |
| Delivery performance | `dora-team/dora.dev/hugo/content/guides/dora-metrics/`, and the latest report in `dora-team/dora.dev/hugo/content/research/` |
| Supply chain | `slsa-framework/slsa/spec/build-track-basics.md`, `slsa-framework/slsa/spec/build-requirements.md`; `ossf/scorecard/docs/checks.md`; NIST SP 800-218 (SSDF), with `WebSearch` |
| Security of GitHub Actions | `github/docs/content/actions/reference/security/secure-use.md`, `github/docs/content/actions/concepts/security/`; `zizmorcore/zizmor/docs/audits.md` and `rhysd/actionlint/docs/checks.md`, at the versions the repo pins and at their latest; the GitHub changelog of the last 12 months, with `WebSearch` |
| Runners and actions | `actions/runner-images`: its `README.md` and its issues labelled `Announcement`; `actions/runner`: its releases; `github/docs/content/actions/concepts/runners/github-hosted-runners.md`; each action the repo uses: its `action.yml`, `README.md` and releases |
| Nix in CI | `cachix/install-nix-action`: `README.md`, `action.yml`; `NixOS/nixpkgs/.github/workflows/` |
| Dependencies | `renovatebot/renovate/docs/usage/`, and `renovatebot/renovate/lib/modules/manager/<manager>/readme.md` for each manager the repo uses |
| Tools of the repo | `jdx/mise/docs/configuration.md`, `jdx/mise/docs/dev-tools/mise-lock.md`; `go-task/task/website/src/latest/docs/` |
| Releases | `github/docs`: `content/code-security/concepts/supply-chain-security/immutable-releases.md`, `content/actions/concepts/security/artifact-attestations.md` |
| Durability | the support policy in the `README.md` of `actions/runner-images`, and its announcements; the releases of each tool and action the repo uses; for the settings of GitHub as files, `github/docs`: `content/rest/repos/rules.md`, `content/rest/deployments/environments.md`, and the tools that keep them, found with `gh search repos` and judged by their releases and activity |

## Phase 3: the threats of the pipeline

Before you judge dimensions 5 and 6, model who could attack the pipeline:

- The assets: the branch `stable` and what it points to, the release and its ISO, the
  keys of the GitHub Apps and the secrets of the environments, the caches the jobs
  restore, the token of each workflow.
- The adversaries: a pull request from a fork; a compromised action, tool or dependency;
  an upstream input that turns malicious, such as nixpkgs or another flake input; a
  stolen token of the owner; a bot that is tricked, such as Renovate or a job that
  proposes.
- For each path from an adversary to an asset: the controls on it today, with their
  evidence, and what is missing. STRIDE (spoofing, tampering, repudiation, information
  disclosure, denial of service, elevation of privilege) is the list of what to look
  for.
- Name the trade-offs that are choices, such as an input taken without waiting: weigh
  them, and mark "user's decision" where the user took one.

## Phase 4: assess

At the full run level, an audit of every dimension, launch two `critic` subagents at once,
as auditors, as `monados/claude_docs/critique.md` says; an audit with a focus is at the
normal run level, and assesses alone. Each gets the map and the metrics of phase 1, the
threat model of phase 3, the files to read, the sources of phase 2 for its dimensions, and
the scale of levels below: the first dimensions 1 to 7, the second 8 to 13. Each returns,
for each dimension, its level and its findings, with evidence. Never your levels. Judge
each finding that sets a level or enters the five proposals as `critique.md` says, and
assess yourself what they missed.

Give each dimension a level, with its evidence: 0 missing, 1 by hand, 2 defined, 3
automated and checked, 4 measured and improving, that is a metric shows it, better than
in the latest report. Beside it, the level of the latest report, and why it moved.

1. Feedback speed: the critical path of a pull request, the caches (Nix store, mise,
   Go), parallel jobs, what runs when nothing it covers changed, the waiting.
2. Correctness and coverage: the testing pyramid in CI, flaky tests, what a red job
   tells the developer to do next.
3. Local parity and developer experience: the same task on the PC and in CI, the setup,
   how a developer finds things (principle 14).
4. Reproducibility: pinned tools, actions, runner images and Nix; what still floats.
5. Security of the pipeline, against the model of phase 3: token permissions, pinned
   actions, dangerous triggers (`pull_request_target`, `workflow_run`), injection
   through expressions, secrets and environments, the GitHub Apps, what a pull request
   from a fork can reach.
6. Supply chain, against the same model: provenance and attestations of the ISO,
   signatures, SBOM, what a user can verify, the SLSA level reached and the next one.
7. Governance: rulesets, required checks, code owners, the merge method, the merge
   queue, who can move `stable`.
8. Release and delivery: versions, release notes, the path from a merge to the machines,
   the way back (NixOS generations, `stable`), the cadence, with the metrics of
   delivery.
9. Operations: how a release reaches the machines, from `stable` to each one, and what
   tells the owner that a machine did not take it; what happens on the machine after
   that belongs to `/sre-analizza`.
10. Dependencies: Renovate over every manager, grouping, waiting time, automerge, the
    locks.
11. Cost and limits: runner minutes, cache size, time and disk of the long jobs, the
    limits of GitHub (size of a release file, how long artifacts are kept).
12. Maintainability: what workflows repeat, the work to add a job, the docs that explain
    the pipeline.
13. Durability and scale, measured:
    - the CI files that change to add a slice, a host, a benchmark, a tool or a job;
      the target is none;
    - the logic that lives only in workflow YAML, and so binds the repo to GitHub
      Actions;
    - what still rests on a default of a vendor that can change: an image, a shell, a
      permission, a runtime;
    - what lives only in the settings of GitHub, with no file and no check of its drift;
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
  only, developer experience, cost, effort to adopt. Durability weighs among the most
  (ADR 0062), but an option without a present use still loses. Show the matrix. For
  each option, name the design characteristics it serves and those it breaks, and the
  invariant of the target architecture it serves.
- Choose one. Then argue against it: write the strongest case for the runner-up, and
  what would prove your choice wrong. Keep the choice only if it holds, and say why.
- Give its effort (S, M, L), its risk, how to undo it, and how to tell that it works:
  the metric that moves, or the check that proves it.
- Argue it as "An argued choice" of `monados/claude_docs/README.md` says.

Then, at the normal and full run levels, launch one `critic` subagent with the draft of
the five proposals, the threat model and the bar (`monados/claude_docs/principles.md`, the
ADRs in force of `ci` and `release`), and judge its findings, both as
`monados/claude_docs/critique.md` says; the proposals change for each accepted one.

## Report

Write the whole audit, in English, in
`monados/claude_docs/reports/devops/YYYY-MM-DD-<subject>.md`, with the date of today and
the focus in kebab-case as subject, or `all`; a second one on the same day and subject
ends in `-2`. It follows the "Reports" of `monados/claude_docs/README.md`: read them
first. It starts with the SPDX header, the title
`# DevOps audit of <subject>, YYYY-MM-DD`, the line `- Skill: /devops-analizza`, the line
`- Cost:` that `claude_docs/checks --cost ${CLAUDE_SESSION_ID}` prints, run last, once
the critique is written, which the reply names when it is over the budget of the level,
and the commit of `HEAD` it read. Then, in this order:

1. **Summary**: five lines at most, and the three changes worth the most.
2. **Current map**: the path from a push to the machines, as a short list or diagram,
   with what each step gates.
3. **Metrics**: a table of metric, value, window, command, and the value of the latest
   report.
4. **Threat model**: the assets, the adversaries, and each path between them with its
   controls and what is missing.
5. **Target architecture**: the invariants the CI/CD keeps for years, each with the
   check that proves it, and whether it holds today. For example: no CI file changes to
   add a slice; no logic only in YAML; no default that floats; every setting of GitHub
   in a file, and checked. When an ADR holds it, show that one, with the changes you
   propose to it and why.
6. **Scorecard**: a table of the thirteen dimensions, with level, the level of the
   latest report, evidence and one line of verdict. Mark "user's decision" where a
   choice of the user fixes the level.
7. **Proposals**, five at most, numbered so that `/devops-implementa` can name them,
   ordered by value over effort. For each:
   - the problem, its evidence, and what it costs in practice;
   - the invariant of the target architecture it serves;
   - the choice argued as "An argued choice" of `monados/claude_docs/README.md`: drivers,
     the options in a matrix with evidence, why it wins, each rejected one with the
     driver it loses on and what would make it win, risks with the proof of each
     mitigation, and its confirmation;
   - the case for the runner-up, and why the choice still wins;
   - effort, risk, how to undo it;
   - what it touches: files, GitHub settings, docs, ADRs.
8. **Next**: every other finding worth acting on, one line each, with its evidence.
9. **Already the best**: what is already the best option, one line each, with the
   reason.
10. **To decide**: at most five choices for the user, each with your recommendation; the
    target architecture is one of them until an ADR holds it, and every finding of the
    critic left to decide.
11. **Independent critique**: as `monados/claude_docs/critique.md` says, its run
    level first, for each subagent that ran.
12. **Sources**: every source read, with its date: on GitHub as `OWNER/REPO`, its path
    and the commit or tag read; for a `WebSearch`, its link. Then what you could not
    verify.

Then run `claude_docs/checks` from `monados/`, and fix what it prints.

Reply to the user in Italian: the path of the report, then the Summary, the metrics that
moved, the Target architecture, the titles of the Proposals, the run level and the count
of the critique, and To decide, translated, each asked as "To decide" of
`monados/claude_docs/skills.md` says. Name `/devops-implementa` with the numbers to
approve.
