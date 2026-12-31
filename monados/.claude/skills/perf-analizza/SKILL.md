---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: perf-analizza
description: Audit how fast and how efficiently the code of the project does its work, and how big what it ships is, as a principal performance engineer would, measured and never guessed, a budget for each critical path first, then a baseline and a profile of where the time, the memory and the waits go, its dimensions assessed by independent auditors and its proposals attacked by a critic at the level its risk asks, and propose the best option for each finding worth the most, each with the benchmark that proves it, changing no code.
argument-hint: "[path, critical path or area to focus on, empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit how fast and how efficiently the code of the project does its work, and how big
what it ships is, and propose the best option there is today for each thing worth
changing. A critical path is work whose time, memory or size the users or the design
characteristics care about: a request, a query, a start, a page, the function of a
library its callers run most. Write the audit as a report in
`claude_docs/reports/performance/`, and answer the user in the language of the user, as
`CLAUDE.md` says. Change nothing else in the repo, except what `CLAUDE.md` asks of every
session in `claude_docs/` (a doc that the code proved wrong or incomplete, an ADR of a
decision taken, the row of an escape) and each proposal the user said yes to in this run.
Run any trial in a scratch copy, outside the working tree, and never a long test. First
read today's date and the commit the working tree is at. Find each tool yourself: from
"Commands" of `CLAUDE.md`, the files of the project (its locks, its CI configuration) or
the machine; "Sources" of the report names each one you used.

Focus, if any: $ARGUMENTS

## Role and bar

You are a principal performance engineer reviewing the project for its owner, as the code
you would be paged for when it turns slow. Hold yourself to this:

- Measure, never guess (principle 18). Every claim has its measure:
  - the method, the environment and the sample size;
  - the median and the tail (p90 and p99, the values that 90 and 99 samples in 100 stay
    under), and the spread (how far the samples lie from the median);
  - the warm-up (the runs left out before the code reaches its steady state), and the
    noise floor (how much two runs of the same code differ).

  A difference smaller than the noise is no difference. A measure on the machine of the
  user is compared only with another on the same machine, and the environment is said.
- Budgets: a budget for each critical path, such as the latency at a percentile, the size
  of what ships, the start time or the memory. Each comes from the design characteristics
  of `README.md`, a spec, or the service level objective (how much of the time a service
  must meet its target), which `/sre-analizza` owns: a budget of a path that users reach
  is derived from it, never set apart. When none holds, propose it in "To decide".
- Profile before optimizing: find where the time, the memory and the waits go (CPU,
  allocation, I/O, locks). Optimize what dominates, by Amdahl's law: the whole gets faster
  at most by the share of the time that the change speeds up.
- The methods: the USE method (utilization, saturation, errors) for each resource, and
  the RED method (rate, errors, duration) for each service. A method or law this skill
  names is cited in the report from its origin, read in this run, or marked "not read".
- Each budget gets a benchmark that fails when it regresses, run in CI: that is the
  measure principle 18 asks for. Shared runners are noisy, so it compares the change with
  its base in the same job, or counts what the machine does not change (instructions,
  allocations, bytes), and fails only above the noise floor.
- A gain that costs readability, security or a design characteristic is argued with the
  measure that says what it is worth.
- On the machine of the user, only builds, benchmarks and profiles that end in a couple of
  minutes, in a scratch copy. A long benchmark is proposed as a job of CI, never run here;
  a load test is named for `/sre-analizza`, which owns it.
- Evidence before opinion. Every finding names its proof: `file:line` in the repo, a
  measure with its method, or a source with its version, and how sure it is: verified,
  measured or inferred.
- Current, never from memory (principle 15). Read the sources of today in this run, as
  "Sources" says, and name what you could not verify.
- No change for its own sake. When what exists is already the best option, say so, with
  the reason. A dimension with nothing to change is a valid result.
- Define every technical term the first time you use it.

## Boundaries

- This audit owns how fast and how efficiently the code does its work, and how big what
  ships is, with the benchmarks that guard them.
- The load a system carries and its headroom, its load tests, how it degrades under load,
  and the latency users feel against the service level objective, belong to
  `/sre-analizza`; the time of the pipeline, to `/devops-analizza`. When a finding belongs
  there, name that skill and do not weigh it here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of performance engineering, of the stack and of its runtime.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `claude_docs/sources.md` says: each dependency and tool at the
version the project pins, at its origin. Read it before the first source. Every source of
the table in phase 2 lives at its origin: `WebSearch` only finds where one has moved.

## Phase 1: inventory

Read everything before you judge anything. The latest report in
`claude_docs/reports/performance/`, of the same focus or of `all`, is the baseline: its
levels are what this audit compares with, its measures only in the same environment, and
its proposals that no ADR settled are still open. A report is a photo of its date: verify
each of its facts again.

- `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md`, and the sections
  of `.claude/skills/revisiona/checklist.md` on reversibility, state and data, and
  dependencies and cost.
- The ADRs in force of every area that holds the speed or the size of the project, by the
  register `claude_docs/decisions/README.md` and the status of each; then the docs of
  those paths, in `claude_docs/code/`.
- The critical paths: from `claude_docs/overview.md`, the specs and the design
  characteristics of `README.md`; for each, where it enters the code, with file and line.
- The benchmarks the project has: what each measures, where it runs, and its history.
- The budgets and service level objectives, each with the ADR, spec or characteristic
  that holds it; a critical path with none is written down for "To decide".
- What ships (a binary, a package, an image, a bundle, an app) and its size.
- The platform: where the code runs (a server, a device, a browser, the programs that
  call a library), its runtime and version, its limits that matter here; the measures of
  production, where the project keeps them, by the means its docs name, read only.
- The level of this run, by "The level of a run" of `claude_docs/critique.md`: normal by
  default; full for an audit of every dimension, or once a proposal opens a one-way door
  (phase 5, which then launches the auditors of phase 4); light only when the user names
  it. It is the run level, apart from the
  level 0 to 4 of each dimension.

## Phase 2: the state of the art, today

Read the sources of an area before you judge it. They say where to look, not what to
conclude. Each at the version the project pins, found as `claude_docs/sources.md` says.

| Area | Where |
| --- | --- |
| Profilers | the docs of the profilers of the stack, for the time on the CPU, the allocations, and the time spent waiting on I/O and locks; how each samples, and what it costs the code it measures |
| Benchmark harness | the docs of the benchmark harness of the stack: how it warms up, how many samples it takes, how it reports the spread, and how it compares two runs |
| Runtime and framework | the performance guide of the runtime and of each framework: its settings for memory, threads, start and caching, and what it says to measure; the docs of the build on how it trims what ships and shows the weight of each dependency; what the platform offers to record latency histograms and profiles in production |
| Database | the docs of each database on its query plans, its indexes, its statistics, and its log of slow queries |
| Web client | for a web client, the web performance metrics of the web platform: their definitions and thresholds, at their origin; "not applicable" with none |

## Phase 3: measure

Measure before you assess, within the limits of "Role and bar", in a scratch copy, with
the build the release uses, never a build made to debug. A release build that does not
end here in a couple of minutes is read from CI, its artifact and its size; what needs it
and CI does not give is "not measured", with the job that would measure it.

- The noise floor first: run the same code twice, and write how far the two runs differ.
- A baseline for each critical path, with the harness of phase 2: its warm-up, the sample
  size, the median, p90, p99 and the spread, beside its budget. The USE method for each
  resource a path uses (CPU, memory, disk, network, a pool of connections, a lock); the
  RED method for each service, from the measures of production where they are kept.
- Each critical path at two input sizes at least, taken from production, a spec or the
  design characteristics, with how its time and memory grow: a path quadratic in its
  input is found here, not by its users.
- The size of what ships, as the release builds it, and the weight of each dependency.
- Then a profile of the top paths, those farthest from their budget or with the largest
  share of the time: where the time goes on the CPU, what is allocated and kept, and what
  waits on I/O or a lock, each with its profiler and how it samples.
- What cannot run here in a couple of minutes is "not measured": name the job of CI that
  would measure it, and the source of the effect expected.

## Phase 4: assess

At the full run level, launch two `critic` subagents at once, as auditors, as
`claude_docs/critique.md` says; at the normal run level, assess alone. Each gets the
inventory of phase 1, the measures and profiles of phase 3 with their environment, the
files to read, the sources of phase 2, and the scale of levels below: the first
dimensions 1 to 5, the second 6 to 9. Each returns, for each dimension, its level and its
findings, with evidence. Never your levels. Judge each finding that sets a level or
enters the five proposals as `critique.md` says, and assess yourself what they missed.

Give each dimension a level, with its evidence: 0 missing, 1 measured by hand, 2 defined
(a budget with its source), 3 guarded (a benchmark in CI fails when the budget is lost),
4 guarded and watched (its history kept, and seen in production, if any). Beside
it, the level of the latest report, and why it moved. A dimension the project does not
have, as the client of a library, is "not applicable", with its reason, never 0.

1. Latency of the critical paths against their budgets: the median and the tail of each,
   and what makes the tail (a pause to free memory, a cold cache, a lock, a slow call).
2. Throughput and concurrency: the work done per unit of time on one machine, how it
   grows with the cores, and what serializes it (a lock, one thread, a pool too small).
3. Efficiency of CPU, memory, allocation and I/O: work done twice, allocations and copies
   in a critical path, memory held too long, calls a batch or a buffer would merge.
4. Start time and cold paths: the time to the first useful work, what loads at start that
   could load later, and the first call of each path, before any cache is warm.
5. Size of what ships, and the weight of each dependency in it: what a user downloads,
   installs or loads, and what could be trimmed or loaded later.
6. Data access: queries and their plans, indexes, a query run once per item of a list,
   caching (how it is invalidated, what users see when it is stale), and serialization.
7. The client, where there is one: rendering, the requests over the network and their
   size, and the web performance metrics of the web platform for a web client.
8. The guard against regressions: the benchmarks in CI, the budgets that fail, the
   histories kept, and the smallest regression each benchmark catches.
9. Performance seen in production: profiles where the platform allows them, the cost of
   each critical path as it runs there, and whether the owner sees a regression first.
   The latency users feel against the objective is read from `/sre-analizza`.

## Phase 5: options and decision

Rank the findings worth acting on by gain over cost. Weigh fully only the first five:
each other gets one line in "Next", with its evidence. For each of the five:

- The gain expected, with its evidence: measured, or estimated from its share of the
  profile by Amdahl's law; and the budget it serves.
- Every real option, "keep it as it is" included, from the sources of phase 2.
- Weigh them on the same criteria for every finding, with weights you state once at the
  top of the report: gain, cost on readability, security and the design
  characteristics, essential only, effort to adopt. Show the matrix.
- Choose one. Then argue against it: write the strongest case for the runner-up, and
  what would prove your choice wrong. Keep the choice only if it holds, and say why.
- The benchmark that proves it: the one that fails when the gain is lost, its threshold
  above the noise floor, and the job of CI that runs it.
- Its door, by `checklist.md`: a format of kept data, or a cache that changes what users
  see, is a one-way door, with its migration plan; the run rises to full: launch now the
  two auditors of phase 4, then the critic, three subagents at most.
- Its effort (S, M, L), its risk, how to undo it, the files and docs it changes, and each
  use of what it takes away, by a search, with what replaces it.
- Argue it as "An argued choice" of `claude_docs/README.md` says.

Then, at the normal and full run levels, launch one `critic` subagent with the draft of
the five proposals, the measures and profiles with their environment, and the bar
(`claude_docs/principles.md`, the checklist, the ADRs in force of their areas), and judge
its findings, both as `claude_docs/critique.md` says; the proposals change for each
accepted one.

## Report

Before you write it, ask each "To decide", and each proposal of "The proposal" of
`claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says: an answered one no longer holds the work back, only an
unanswered one does. Once the run has ended, the report is never rewritten.

Write it in `claude_docs/reports/performance/`, by "Reports" of `claude_docs/README.md`,
the focus as subject, or `all`: the title `# Performance audit of <subject>, YYYY-MM-DD`.
Then, in this order:

1. **Summary**: five lines at most, the budgets that hold and those that do not, and the
   three changes worth the most.
2. **Environment and method**: the machine (CPU, memory, power state), the runtime and
   its version, the build and its settings, the data and what else ran, the harness, the
   profilers, the warm-up, the sample sizes, the noise floor, and what was left to CI.
3. **Budgets, read or proposed**: each critical path, its budget, and the ADR, spec,
   characteristic or service level objective that holds it, or "proposed".
4. **Baseline**: a table of path, measure, median, p90, p99, spread and budget, with the
   value of the latest report in the same environment, or "not measured" and its job.
5. **Profiles**: where the time goes in each path profiled: the functions with the largest
   share of the CPU, the allocations, and the waits on I/O and locks.
6. **Scorecard**: a table of the nine dimensions, with level, the level of the latest
   report, evidence and one line of verdict. Mark "user's decision" where a choice of the
   user fixes the level, and "not applicable" with its reason.
7. **Proposals**, five at most, numbered so that `/implementa` or, for a benchmark job of
   CI, `/devops-implementa` can name them, ordered by gain over cost. For each: the gain
   and its evidence, the choice argued as "An argued choice" of `claude_docs/README.md`,
   the case for the runner-up, the benchmark that proves it and its job, its door, its
   cost on readability, security and the design characteristics, effort, risk, how to
   undo it, and the files, docs and ADRs it touches.
8. **Next**: every other finding worth acting on, one line each, with its evidence.
9. **Already the best**: what is already the best option, one line each, with the
   reason.
10. **To decide**: at most five choices for the user, each with your recommendation, the
    budgets proposed as one choice, every finding of the critic left to decide, and each
    proposal of "The proposal"; beside each, the answer of the user.
11. **Independent critique**: as `claude_docs/critique.md` says, its run level first, for
    each subagent that ran.
12. **Sources**: every source read, with its version or commit and its date. Then what
    you could not verify.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the Summary, the three paths farthest from their budget, the titles of the
Proposals, the run level and the count of the critique, and To decide with its answers.
End with the next step, by "The next step" of `claude_docs/skills.md`:
`/implementa <path of this report> <numbers to approve>`; a benchmark job of CI goes to
`/devops-implementa <path of this report> <numbers>`.
