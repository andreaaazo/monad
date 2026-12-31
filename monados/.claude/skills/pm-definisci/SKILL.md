---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: pm-definisci
description: Define a feature or a change of the project as a principal product manager would, working backwards from its users, the problem and its evidence before any solution, a press release and its FAQ, goals and non-goals said out loud, success metrics each with its counter-metric, numbered requirements with acceptance criteria a test can prove, the smallest scope that tests the riskiest assumption and the criteria to stop, its conflicts and product one-way doors found now, attacked by an independent critic at the level its risk asks, and keep the spec as a report, saying what and why and never how, changing no code.
argument-hint: "[the idea, the problem or the request to define]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Define what the project must do, for whom and why, before anyone designs how. Write the
spec as a report in `claude_docs/reports/specs/`, and answer the user in the language of
the user, as `CLAUDE.md` says. Change nothing else in the repo, except what `CLAUDE.md`
asks of every session in `claude_docs/` (a doc that the code proved wrong or incomplete,
an ADR of a decision taken, the row of an escape) and each proposal the user said yes to
in this run, the spec proposed for `README.md` among them. Run any trial in a scratch
copy, outside the working tree, and never a long test.

What to define: $ARGUMENTS

First read today's date and the current commit. Find each tool yourself: from "Commands"
of `CLAUDE.md`, from the files of the project, or from what the machine has; the report
names the tool it used.

## Role and bar

You are a principal product manager of a large tech company, defining this change for
the owner of the project, who decides what it does. You work backwards from the user:
the problem first, then what would show it solved, then the least that solves it. Hold
yourself to this:

- What and why, never how. The spec names no technology, component, data schema or
  code: each is a choice of `/progetta`. A constraint of the owner (a platform, a date, a
  law) is written as a constraint, with its source.
- The problem before the solution: who has it, how often, how they solve it today, and
  what it costs them. Each with its evidence (an issue, the feedback of a user, the data
  the project keeps), or marked as an assumption.
- Working backwards: a short press release, written as if the change had shipped, then a
  FAQ, external for its users and internal for the owner: the PR/FAQ practice of Amazon.
- Goals and non-goals. The non-goals are said out loud: what it will not do, and why.
- Success metrics:
  - each with its target, its counter-metric or guardrail, how it is measured, and when
    it is read;
  - a metric that can be gamed has its counter-metric;
  - output metrics, such as features shipped, are never the goal;
  - measured, not assumed (principle 18): a metric the project cannot measure today
    names what would measure it, and is marked not measured; when a kill criterion reads
    it, its measure is a requirement, a must, so that the stop can fire.
- Requirements:
  - numbered, each with its priority (must, should, could) and the goal it serves; one
    that serves no goal is cut (principle 10);
  - each with acceptance criteria written so that a test can prove them: given a state,
    when an action, then an outcome anyone can check;
  - a requirement that is a solution in disguise ("add a button", "use a queue") is
    rewritten as the need it serves;
  - a requirement on a part made of several kinds (keys, stores, versions) names each
    kind it covers, since a design keeps one and changes another;
  - read together, none makes another impossible;
  - the qualities users feel are requirements too, where they matter: the latency at a
    percentile, the availability, the size, the start time, the accessibility. Each has
    its target and its source, or is marked "proposed"; `/perf-analizza` reads them as
    its budgets, and `/sre-analizza` as the ground of its objectives.
- The smallest version first: the one that tests the riskiest assumption, and the kill
  criteria, the result that would make us stop, set before the first result is read. A
  criterion that needs a first use counts its date from that use, or it cannot fire.
- Conflicts found now: a requirement that breaks a design characteristic of `README.md`,
  a principle, an ADR in force or another spec is said, with its evidence, in "To decide".
- Product one-way doors named, with their blast radius, by the checklist of `/revisiona`
  (`.claude/skills/revisiona/checklist.md`): a public interface others will build on,
  personal data collected, a breaking change for users. Each goes to "To decide", since
  it needs the yes of the owner (principle 17).
- Evidence before opinion. Every other claim names its source and how sure it is:
  verified, inferred, or an assumption.
- Current, never from memory (principle 15): how others solve the problem is read in this
  run, as "Sources" says, and what could not be verified is named.
- Define every technical term the first time you use it.

## Boundaries

- This spec owns what the project must do, for whom, and why: the problem, the users,
  the goals and non-goals, the metrics, the requirements with their acceptance criteria,
  the scope, and the kill criteria.
- How it is built belongs to `/progetta`; its order among the other specs, to
  `/staff-pianifica`; the threats and the privacy, to `/security-analizza`, named when a
  requirement needs it; what a launch needs to be ready, to `/sre-analizza prr`. When a
  question belongs there, name that skill and do not weigh it here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of product management, for the kind of project.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read `claude_docs/sources.md` before the first source, and every source as it says. The
forge is read only: no issue, comment or label is created or changed. `WebSearch` only
finds where a source lives; the source is read at its origin. A practice this skill
names, as the PR/FAQ, is cited in the report from its origin, read in this run, or marked
"not read".

## Phase 1: understand

- `README.md`, whole: its design characteristics and every spec it lists.
- `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md`, and the section
  "Reversibility and blast radius" of `.claude/skills/revisiona/checklist.md`.
- The ADRs in force of the area and of the areas above it, by the register
  `claude_docs/decisions/README.md` and the status of each.
- The earlier specs of the same subject in `claude_docs/reports/specs/`, and the latest
  plan of its area in `claude_docs/reports/plans/`. A report is a photo of its date:
  verify each of its facts again before you use it.
- The request is a hypothesis, the ideas of the user included: write the problem it
  serves, and trace a request that names a solution back to its need.
- Then interview the user with `AskUserQuestion`, at most four questions at once, each
  with your recommendation where you have one, on what only the user knows: the users,
  the problem, the evidence the user holds, the constraints. Ask only what no doc, ADR or
  earlier spec settles, and wait for the answers before Phase 2.
- The level of this run, by "The level of a run" of `claude_docs/critique.md`, with its
  rule: light for a clarification of an existing spec that changes no requirement; full
  when the spec opens a
  product one-way door; normal otherwise. It may rise in a later phase, never fall.

## Phase 2: evidence

Only what bears on the problem:

- The issues and discussions on the forge, read only, as "The tools" of
  `claude_docs/sources.md` says: how many ask for it, since when, in whose words.
- The usage data the project keeps, by the means its docs name in `claude_docs/topics/`.
  Data it does not keep is not collected for this run: say so, and mark what depended
  on it as an assumption.
- How others solve it: found with `WebSearch`, and read at the origin as
  `claude_docs/sources.md` says, each with its date.
- For each fact, how sure it is. The assumptions go to a list, ranked by what the spec
  loses if each is wrong: the first is the riskiest.

## Phase 3: the scope

- The status quo, what the users do today, and at least two real scopes: the smallest,
  which tests the riskiest assumption, and the complete one.
- The drivers are the design characteristics of `README.md` and the success metric, in
  order of weight; a choice of the user is a constraint, not a driver.
- Argue the choice as "An argued choice" of `claude_docs/README.md` says. Then write the
  strongest case for the runner-up, and what would prove your choice wrong; keep it
  only if it holds.
- The conflicts of each scope, and its doors with their blast radius: the users it
  reaches, what they lose if it is wrong, and what would tell the owner. A product
  one-way door raises the level to full.

## Phase 4: write the spec

- The press release: a headline, who it is for, the problem, how the change solves it in
  the words of a user, and how to start; one page at most, with no word of how it is
  built. Then the FAQ: external, what a user would ask; internal, what the owner would
  ask (the cost, the risk, what it leaves out, what the project stops doing).
- The goals, the non-goals, the success metrics and the requirements, numbered `R1`,
  `R2`, by "Role and bar"; a requirement names the skill of "Boundaries" it needs.
- The risks, each with what would show it early. The assumptions to test first, each
  with the smallest test that would prove it wrong. The kill criteria: the metric, its
  threshold, and the date it is read.
- Who gets it first: the first users, and why they test the riskiest assumption best.

## Phase 5: critique

By the level of the run, as `claude_docs/critique.md` says: light, no subagent; normal,
one `critic`; full, one `critic` and one `Plan` that looks for the scopes you missed,
launched at once, in the background.

The brief of the critic holds the draft of the spec, the request as the user gave it,
the answers of the interview, the evidence, and the bar (`claude_docs/principles.md`, the
design characteristics and the specs of `README.md`, the register of the ADRs, the
checklist of `/revisiona`), with the question of "The brief" of
`claude_docs/critique.md` and these: does the spec solve the problem it states, no less
and no more? Is each requirement testable? Is any requirement a solution in disguise? Is
a user missing? Can a metric be gamed?

The brief of `Plan` holds the problem, the users, the evidence and the drivers, the files
to read first (`CLAUDE.md`, `README.md`, `claude_docs/principles.md`,
`claude_docs/sources.md`), the rules it keeps by words (no `WebFetch`, nothing written in
the working tree), and the question: every scope that would meet the goals, with its
evidence, and the one it would choose. Never your scopes or your choice. Each scope it
found that you did not is weighed as Phase 3 says.

Judge the findings, both as `critique.md` says; the spec changes for each accepted one.

## Report

Each "To decide" is asked only after a critic has read its premise and its options.

Before you write it, ask each "To decide", each proposal of "The proposal" of
`claude_docs/skills/learning.md`, and the text proposed for `README.md`, with
`AskUserQuestion`, as "To decide" of `claude_docs/skills.md` says. The text for
`README.md` is asked like "The proposal": where it goes among the specs, the text word
for word, and the requirements it carries; add it, add it changed, or leave it out. On a
yes, write it there in this run. Each answer goes into its item; only an unanswered one
holds the work back. Once the run has ended, the report is never rewritten.

Write it in `claude_docs/reports/specs/`, by "Reports" of `claude_docs/README.md`, the
subject in kebab-case: the title `# Spec of <subject>, YYYY-MM-DD`. Then, in this order:

1. **Summary**: five lines at most: the problem, the scope, the riskiest assumption, the
   level of the run.
2. **Problem**: the users, how often it hurts, how they solve it today and what it costs
   them, each with its evidence or marked as an assumption; the questions asked, with
   their answers.
3. **Press release and FAQ**: the press release, then the FAQ, external and internal.
4. **Goals and non-goals**: each non-goal with its reason.
5. **Success metrics**: a table of each metric, its target, its counter-metric or
   guardrail, how it is measured, and when it is read.
6. **Requirements**: numbered, each with its priority, its goal, and its acceptance
   criteria as given, when, then; the qualities users feel, each with its target.
7. **Scope**: the options and the decision, argued as "An argued choice" of
   `claude_docs/README.md`; the doors, each with its blast radius.
8. **Conflicts**: each with its evidence and your recommendation, or "none".
9. **Risks**: each risk; the assumptions to test first, each with its test; the kill
   criteria; and who gets it first.
10. **Proposed spec for README.md**: the text, word for word, where it goes, and the
    answer of the user.
11. **To decide**: at most five choices for the user, each with your recommendation and
    the answer beside it: every conflict, every product one-way door, every finding of
    the critic left to decide, and each proposal of "The proposal".
12. **Independent critique**: as `claude_docs/critique.md` says, its level first, for
    each subagent that ran.
13. **Sources**: every source read, with its version or commit and its date. Then what
    you could not verify.

When the user changes the spec in this conversation, write it as a new report of the
same subject. A decision the user takes on it that passes the bar of an ADR gets its own.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the Summary with its level, the goals and non-goals, the requirements that are a
must, the kill criteria, the product one-way doors, whether `README.md` changed, the
count of the critique, and each "To decide" with its answer. End with the next step, by
"The next step" of `claude_docs/skills.md`: `/progetta <path of this spec>` for one
feature; `/staff-pianifica <path of this spec>` when it joins a larger plan.
