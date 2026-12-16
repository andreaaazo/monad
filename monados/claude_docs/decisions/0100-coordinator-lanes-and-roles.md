<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0100. A coordinator dispatches every skill as a session in its own lane, and the skills act as roles, hold their bar, get the critique their risk asks for, and are measured (supersedes 0098)

- Status: Superseded by 0103
- Supersedes: 0098
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

Under ADR 0098 the user started each skill by hand, in one shared checkout, one at a
time, and waited for it. On 2026-12-16 the user asked to keep working while others
work, through one session that delegates to the skills, stays free, and sees the
errors and wrong directions of the others; and asked which roles of a large company
were missing. The analysis, its options, its trials and the roles asked about:
`claude_docs/reports/studies/2026-12-16-coordinator-and-lanes.md`. This ADR restates
what 0098 decided, its rejected options included, and adds what the user accepted.

## Drivers

1. Parallel work, with the user free, from the request of the user and principle 14:
   no task holds the session the user talks to.
2. The skills used as they are, from principle 13: each keeps its bar, its level and its
   report, whoever starts it, and a lane of several skills keeps its work between them.
3. Isolation of each change, from principle 1 and "Reversible" of `README.md`: two
   changes never edit the same tree, and each one is reverted alone.
4. Cost in proportion, from principles 10 and 18: a session per step of a lane, and a
   coordinator that reads little.

Constraints of the user: at most three subagents in a run, each at effort `medium`; no
`WebFetch`; no hooks (ADR 0099); a skill starts only when the user asks for its work.

## Options

| Option | Parallel, user free | The skills as they are | Isolation | Cost |
| --- | --- | --- | --- | --- |
| Status quo, ADR 0098: the user starts each skill, in one checkout | no: one session at a time for the user (verified, `CLAUDE.md` of 2026-12-16) | yes | none: two sessions share one tree, and the rule holds by words | one session per task |
| A coordinator, `lead`, the main session of `claude`, that dispatches each skill as a background session in a lane, a worktree made with `git worktree add` and shared by the skills of one change | yes: a skill runs as the first prompt of a background session (`agent-view.md`, "Dispatch new agents"; `/lead-coordina` so reproduced on 2026-12-16) | yes: started in `monados/` of the worktree, its agents, skills and `CLAUDE.md` load, and the next skill sees the work of the last | a branch and a worktree per change; not enforced, since a session is isolated only when started with `--worktree` or moved by `EnterWorktree` (`worktrees.md`, "How Claude Code enforces isolation"): by words, and seen in `git status` of the main checkout | one session per step; the coordinator polls states and reads diffs and reports |
| The same, each session isolated by Claude Code: `claude -w LANE`, or `claude --bg` from the main checkout | yes | no: `-w` starts at the root of the worktree, where neither the agents nor the skills of `monados/` load (reproduced on 2026-12-16: "--agent 'lane' not found", a skill "does not exist"); `--bg` from the main checkout moves each session into a worktree of its own (`agent-view.md`, "How file edits are isolated"), so the next skill does not see the last | enforced for the session and its subagents, against edits, the working directory and git redirects; not against a write by `cp` or a redirect (`worktrees.md`) | as the chosen one |
| Agent teams | yes | no: a teammate is a subagent, and a skill with `disable-model-invocation` cannot be preloaded in one (`sub-agents.md`) | none: teammates share one checkout (`agent-teams.md`) | experimental, off by default, "significantly more tokens" (`agent-teams.md`) |
| Projects of claude.ai | yes, but the coordinator lives in claude.ai, not in `claude` | no: a cloud thread has no nix or mise; one on the PC, by `claude remote-control --spawn worktree`, starts at the root of its worktree, as `-w` (`claude-projects.md`, "Run a thread on your own computer"; inferred from the trial of `-w`) | a worktree per thread | a session per thread |
| A coordinator that runs each skill in its own conversation | no: one task at a time, its context filled by the work | no: `disable-model-invocation` forbids it | as the status quo | the coordinator busy, the user waiting |

## Decision

- Chosen: a coordinator and lanes made with `git worktree add`.
- Why it wins: it is the only option that is parallel and runs the skills as they are,
  each step of a lane seeing the work of the last, at the cost of one session per step.
  It loses on isolation to the sessions Claude Code isolates, which is accepted because
  those would load neither the agents nor the skills of `monados/`, and because the
  coordinator reads `git status` of the main checkout and the diff of each lane.
- What ADR 0098 decided, and stays:
  - Each analysis keeps its whole report in
    `claude_docs/reports/<kind>/YYYY-MM-DD-<subject>.md`, of a kind for each analysing
    skill and `studies`; a study is kept when the user asks for it, or when it leads to
    an ADR, whose Context links it in one line. A report is a photo of its date (the
    user decided): it names the commit of `HEAD` it read, is never rewritten, moved or
    renamed, and is in English, while its skill answers in Italian. The latest of a
    subject is the baseline of the next analysis; the checks leave reports out of the
    limits and of the paths named, and still ask for the SPDX header.
  - The critic in `.claude/agents/critic.md`, which may use only `Read`, `Grep`, `Glob`,
    `Bash` and `WebSearch`, and sets no `permissionMode`, since auto mode, `acceptEdits`
    and `bypassPermissions` ignore it ("Permission modes" of `sub-agents.md`); up to
    three subagents in a run, each at effort `medium` (the user decided).
  - Every source read at its origin and pinned version, as `claude_docs/sources.md`
    says, and no `WebFetch` in any skill or in the critic (the user decided); `Agent`
    out of `/consegna` and `/spiega`.
  - One structure for every skill (`disable-model-invocation: true`, a role and its
    bar, no option an ADR rejected), the same precedence in each skill that proposes or
    judges a choice, the roles of `claude_docs/skills.md`, the bar of a role in a file
    of its skill, every new test seen to fail, a new skill named `<job>-<verb>`, the
    skills of before keeping their names (the user decided); a skill added or
    restructured only when the user asks, and a miss written into its bar in the same
    turn (the user decided).
  - No fact of the code in a skill or an agent (the user decided); each critique kept
    whole in the report of its work (the user decided).
  - Each run has a level, light, normal or full, set at its start by "The level of a
    run" of `claude_docs/critique.md`, raised when the work shows more, and set again by
    `/consegna` from the change, the higher winning; the severity of an incident sets it
    for `/sre-indaga`. `/revisiona` of the code runs at the full level, or when the user
    asks.
  - The report of an implementation, `implementation-<subject>` in `reviews/`, holds the
    proof of each test, what was not verified, the way back and the critique;
    `/consegna` reads it, and stops on a latest review that says "not ready", and on a
    change of monados at the full level with no review, whoever made it.
  - The verdict of a review follows from its findings, by a rule in the "Scale of
    gravity" of the checklist; an open point the review writes itself does not lift it.
  - A design is planned in increments, each a pull request that is green and reverted
    alone; `/progetta` starts from the problem and its measurable goals, asks the user
    what no doc settles, and sets the level again once the doors are known.
  - Only the rejected findings of gravity blocking or important go back to a critic.
    Every subagent has a count, and leaves a skill after five runs in which it ran and
    gave nothing.
  - `claude_docs/evals/` seeds faults on a fixed commit; `/revisiona eval` and
    `/revisiona eval normal` measure the recall of the reviewer and of each critic; a
    miss that can be seeded becomes a case.
- What changes:
  - `claude` in `monados/` opens the agent `lead` (ADR 0099), with an empty body, no
    `Edit` or `Write`, and `/lead-coordina` as its first prompt. It takes each request,
    a skill the user types included, opens a lane, dispatches the skill there, watches
    the lanes with a `Monitor` on `claude agents --json --all`, reads `git status` of
    the main checkout and the diff of each lane, and brings each result and each "To
    decide" to the user; it edits nothing (the user decided).
  - A lane is one change: a branch, a worktree under the root `.claude/worktrees/`, and
    the sessions of its skills, each started in `monados/` of the worktree with
    `--agent lane`. One area, one lane. An ADR of a lane is a draft until it merges.
  - A skill started by the user asks each "To decide" with the question tool; one
    started by the coordinator leaves them in its report, and the coordinator asks.
  - New roles: `/sre-analizza`, the reliability of the machines before they fail,
    report kind `reliability`; `/staff-pianifica`, the plan of the `README.md` against
    the code, report kind `plans`; `/lead-coordina`, the coordinator (the user decided).
  - A mutation trial, one general-purpose subagent, in `/implementa` at the full level;
    the critic of a diff checks the fidelity of its docs, and the critic of a design
    asks whether it does what was asked, no less and no more.
  - The checklist holds the update of a running machine; a design holds a pre-mortem,
    its surface and its rollout; a shipped change names the checks after the update.
  - Every skill that reviews, changes or ships the uncommitted changes reads
    `git diff HEAD` and each untracked file; the audits own what "Who owns what" of
    `skills.md` says, and name each other.
  - "Escapes" in `skills.md` counts the faults the user found after a skill.
- Details: `claude_docs/skills.md`; the critic and the subagents:
  `claude_docs/critique.md`; the kinds of report and the register:
  `claude_docs/README.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | parallel work, the user free | the user asked for it on 2026-12-16 | the lanes cost more than they save, by the tokens of their first runs |
| Sessions isolated by Claude Code | the skills as they are | reproduced on 2026-12-16: `-w` loads neither the agents nor the skills of `monados/`; `--bg` from the main checkout gives each session its own worktree (`agent-view.md`) | Claude Code started a `-w` session in the folder it was launched from, inside the worktree, or reopened the worktree of a lane for a `--bg` session |
| Agent teams | the skills as they are, and isolation | `agent-teams.md`: one checkout, experimental, off by default; `sub-agents.md`: no skill with `disable-model-invocation` preloaded | Claude Code gave each teammate a worktree, and ran a skill in a teammate as in a session |
| Projects of claude.ai | the skills as they are, and `claude` as the place of the coordinator | `claude-projects.md`: a cloud thread has no nix or mise; a thread on the PC starts at the root of its worktree | a thread started in a subfolder of its worktree, and the user wanted the coordinator in claude.ai |
| A coordinator that runs each skill itself | parallel work, the user free | `disable-model-invocation` forbids it; one conversation holds one task at a time | never: it is the status quo with one more session |
| A product manager, a release manager, a FinOps engineer as roles | essential only | the study, section 2: the goals are in `/progetta`, the release has its workflow, nothing is paid by use | the work gained several owners, a release train, or a cost by use |
| The whole critique in every run (ADR 0089) | cost | a change of docs paid as much as a change of the disks: up to seven subagents in one change (ADR 0098) | the evaluation showed that the light and normal levels miss what the full level finds |
| The user names every level (ADR 0098) | a rule that holds without a choice | a run with no name would have no level; the user may still name one, and it wins (ADR 0098) | the rules of the levels proved wrong more often than the choices of the user |
| One critic in every run (ADR 0098) | independence where depth pays | the study of ADR 0089: the last of many dimensions went shallow in one context (ADR 0098) | the evaluation showed two halves find no more than one critic |
| `permissionMode: plan` on the critic (ADR 0098) | holds nothing in the modes that matter | ignored under auto mode, `acceptEdits` and `bypassPermissions` ("Permission modes" of `sub-agents.md`, ADR 0098) | Claude Code applied it under auto mode |
| `permissionMode: dontAsk` on the critic (ADR 0098) | the critic reruns its evidence | `dontAsk` denies each call that would prompt, and with no allow rules that is each command of Bash (ADR 0098) | the repo kept allow rules for the read-only commands of a critic |
| A kind of report for implementations (ADR 0098) | essential only, for one file a run | `reviews/` already held the critique of an implementation (ADR 0098) | the reports of implementations needed a baseline of their own |
| `/consegna` proves each test again (ADR 0098) | cost, for a proof made once | the proof is a revert in a scratch copy and a run of `test:unit`, which `/implementa` already did (ADR 0098) | a report of an implementation proved wrong |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A lane writes outside its worktree, or in the main checkout | the rule in `CLAUDE.md` and in "Lanes"; each lane started in `monados/` of its worktree; the coordinator compares `git status` of the main checkout with the one it noted, on each change of the board | none by the harness (`worktrees.md`, "How Claude Code enforces isolation"): a hope, made visible by `git status` |
| The coordinator does the work itself | no `Edit`, `Write` or `NotebookEdit` in its `tools`, which hold for the whole session; the skills cannot be invoked by Claude; a skill the user types is taken as a request | the trial of the study, section 7: no tool that edits; its Bash could still write, so the rest is a hope, made visible by `git status` of the main checkout |
| A lane waits on a question or a permission no one sees | a `Monitor` polls `claude agents --json --all` and prints a line when a lane changes its `state`, `blocked` included, which no notice of an idle session shows | `agent-view.md`, "Read session state from a script"; `cross-session-messaging.md`: the notice comes only when a turn ended; a hope until the first lane |
| A lane starts a second coordinator, or the user opens one | `--agent lane` on every dispatch; the coordinator tells the user when another session runs in `monados/` of the main checkout | reproduced on 2026-12-16: the lane opened as `@lane`; the second case is a hope, read on the board |
| Two lanes take the same ADR number, or edit the same generated file | one area, one lane; an ADR of a lane is a draft until it merges; generated files rewritten by `task docs` | `claude_docs/checks` fails on two ADRs of one number, proven on a planted fault on 2026-12-16 |
| Lanes spend more tokens than they save | at most three lanes at once; the coordinator reads states and reports, not transcripts | the counts and the cost of each critique; none yet for the lanes: a hope until their first runs |
| A mutation trial writes in the working tree | its brief: its own scratch clone, nothing written in the tree | by words only, as every general-purpose subagent (`critique.md`) |
| A run gets a level too low, and a fault passes (ADR 0098) | the rules name what forces the full level; the higher of two levels; `/consegna` sets it again | `claude_docs/checks` fails on a critique from 2026-12-17 on with no level of its own (ADR 0098); that the level is right is a hope |
| The precedence of a skill, or the halves of the checklist, drift (ADR 0098) | one text in each skill, one table in the checklist | `claude_docs/checks` fails on each, proven on planted faults (ADR 0098) |
| The critic is wrong with confidence, or a right finding is dismissed (ADR 0098) | each verdict reruns the evidence; a rejection needs counter-evidence; brief and reply kept whole | `claude_docs/checks` fails on a verdict with no evidence (ADR 0098) |
| A skill names a fact of the code again (ADR 0098) | a check | `claude_docs/checks` fails on a path of the code, an option, a host, a workflow or a line number in `.claude/`; a fact in plain words, such as a list of slices, is not caught: a hope |

## Confirmation

- `claude_docs/checks`: the setting and the agents of the coordinator, the numbers of
  the ADRs, the precedence of the skills, the two halves of the checklist, the critique
  of each report of `reliability/` and `plans/` too, and the skills and agents free of
  the facts of the code.
- `/revisiona eval` and `/revisiona eval normal`, as under ADR 0098.
- The first runs of the coordinator, of each lane, and of each new skill are their
  tests, as "Open points" of `skills.md` says.

## Critique

- `claude_docs/reports/studies/2026-12-16-coordinator-and-lanes.md`, "Independent
  critique": 19 findings and a runner-up. The strongest: the lanes claimed an isolation
  that nothing enforced, and the coordinator watched them only through the notice of an
  idle session, so a blocked lane, or one writing in the main checkout, went unseen;
  accepted, with a `Monitor` on the board and `git status` of the main checkout. Its
  runner-up, sessions isolated by Claude Code, was tried and rejected on the evidence
  above, and added to the options.

## Consequences

- The user talks to the coordinator; a skill can still be started by hand with
  `claude --agent lane`, in a lane or in the main checkout.
- The work in progress must be on `main` before a lane sees it.
- Each lane is a whole session per step: three lanes cost about three times one.

## Revisit when

- Claude Code starts an isolated session in a subfolder of its worktree, or lets a
  skill with `disable-model-invocation` run in a teammate or a subagent.
- The first five lanes show the coordinator caught nothing, or cost more than the user
  saved.
