<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0103. What Claude knows of monados lives in `claude_docs/`, one setting opens a coordinator that dispatches every skill as a session, and a table of routes, a cap, a gate and three hooks hold it to its routes (supersedes 0099, 0100)

- Status: Accepted
- Supersedes: 0099, 0100
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

- In its first hour, on 2026-12-16, the coordinator of ADR 0100 did the work of its
  skills: it designed, gave the steps and the header of a commit, moved the local `main`
  with a command of its own, gave a guess as a cause, answered design questions under
  "dimmi solo", and offered a fourth session; ADR 0100 had left the risk a hope, and ADR
  0099 kept every hook out (the user decided). The postmortem:
  `claude_docs/reports/incidents/2026-12-16-coordinator-did-the-work-of-its-skills.md`.
- The user settled its "To decide" the same day: yes to a `PreToolUse` allowlist that
  fails closed and to a `Stop` hook of type prompt, in `lead.md`, lifting "no hooks" for
  them; yes to `/consegna` and `/revisiona` started by the coordinator in the main
  checkout, which a fact of the harness stopped, so it is not decided here; yes to a
  behavioral test. On its report ("Critique") the user added a hook on the questions,
  kept both prompts on `claude-sonnet-5-5`, and left the test to a part on request.
- A bundle, by the rule in force ("Order" of `claude_docs/README.md`), of 0099 and 0100
  with every rejected option of both: each question apart, Q1 to Q10, with its decision,
  its rejected options and its risks, for the lane `claude-docs` to split into ADRs of
  one question (the user decided, on its design). Q1 to Q9 were weighed in 0099 and 0100,
  which stay in this folder; the matrix below is of Q10, which this ADR decides.

## Drivers

Of Q10, in order of weight:

1. Fail fast, fail loud (principle 11): the harness refuses the act, not the words.
2. The system notices, not the user (the requirement of the user, 2026-12-16).
3. Least privilege, essential only (principles 16, 10): scoped to `lead` alone.
4. Testing pyramid, measured (principles 4, 18): a check, and a test of the routes.
5. Developer experience (principle 14): the time of the user, no flood of prompts.

Constraints of the user: at most three subagents in a run, each at effort `medium`; no
`WebFetch`; a skill starts only when the user asks for its work; no check of
`claude_docs/` in `task check` or CI; no hook but the three of Q10.

## Options

Of Q10, each read in `code.claude.com/docs/en/` on 2026-12-16 (the postmortem, section 11):

| Option | Fail loud | The system notices | Least privilege | Measured | DX |
| --- | --- | --- | --- | --- | --- |
| Status quo, ADR 0100: words, `git status` of the main checkout, and the user | nothing refuses anything: the incident (verified) | no: the user found each failure (verified) | `Bash` with any read (verified, `lead.md`) | no test: its first runs were its tests | no prompts |
| A `PreToolUse` allowlist that fails closed, a `Stop` prompt and a prompt on `AskUserQuestion`, in `lead.md`, with a table of routes, a cap, a gate and a behavioral test | a call off the list is blocked before it runs (reproduced on 2.1.348, the postmortem, section 8) | a reply that does the work of a skill is sent back in its turn (reproduced, trial 3); a question, before the user sees it (reproduced on 2.1.349, the report of its implementation, `-2`) | scoped to `lead` and its subagents (trial 4) | a fixed table in `claude_docs/checks`; the test of `claude_docs/evals/lead-coordina/`, red, and green in part, on 2026-12-16 | no prompts; one call of `claude-sonnet-5-5` a turn, about $0.024, and one a question, about $0.005 |
| The bar as the body of `lead.md`, with the table, the cap and the test, and no hook | nothing refuses anything: words | no | as the status quo | the test compares the body with the first turn | no prompts |
| Bash deny rules in `.claude/settings.json` | blocked (`permissions.md`) | no | every session of monados, lanes that need `gh` included (`sub-agents.md`) | testable | no prompts |
| No `Bash` or `Monitor` in `lead` | total | no | total, but no board and no lane | trivial | the user opens every lane |
| `permissionMode: default` in `lead.md` | the user approves each command | the user | not documented for a main-session agent (`permission-modes.md`) | none | a prompt for each command |
| `permissionMode: dontAsk` with allow rules | denies what would prompt | no | reads still run; the rules reach every session (`permission-modes.md`) | testable | no prompts |
| The coordinator checks its own reply | words | the author judges its own work, which failed seven times | as the status quo | nothing to count | no prompts |
| A `Stop` hook of type agent | as the chosen | yes | as the chosen | as the chosen | a subagent a turn; "experimental" (`hooks.md`) |
| An audit of its transcripts by a skill | none | hours later, and only when the user asks | as the status quo | yes | a run for each audit |

## Decision

- Chosen for Q10: the allowlist and the prompts on `Stop` and `AskUserQuestion` in
  `lead.md`, with the table of routes, the cap, the gate and the behavioral test. Why it
  wins: it alone refuses a call before it runs, scoped to `lead` (drivers 1, 3), and
  notices a breach in its turn, in a reply or a question (driver 2), on
  `claude-sonnet-5-5`, the choice of the user. It loses on "no hooks", lifted for these
  three, and on the trust of the folder.

### Q1. Where Claude's knowledge of monados lives (from 0099)

- One `monados/CLAUDE.md`, with what every session needs, and `claude_docs/`, inside
  `monados/` (the user decided); no other `CLAUDE.md`. `code/` holds each path as it is,
  `topics/` what no path owns, `skills.md` the skills, `critique.md` the critic,
  `decisions/` the ADRs, `reports/` the photos of the analyses, `evals/` the seeded
  faults, `templates/` the shape of a new doc, slice or ADR.
- Claude reads from wide to narrow and stops when it knows enough: `CLAUDE.md`,
  `overview.md`, `principles.md`, the doc of the path, the ADRs in force of its area and
  of the areas above it, then the code. A doc in line with its code is trusted. The
  open points live in their docs, listed by `claude_docs/checks --open-points`.

### Q2. Who keeps `claude_docs/`, and what checks it (from 0099)

- Claude writes, orders and checks `claude_docs/` alone, and the user does not edit it
  (the user decided); it splits, moves, merges and deletes docs as the folder grows.
- `claude_docs/checks` runs the checks, at the first task of a session and before a
  turn that wrote here ends, with `--decisions AREA` and `--open-points`. No check of
  the folder in `task check` or CI, and no hook but the three of Q10 (the user decided).

### Q3. How the decisions are recorded and read (from 0099)

- An ADR only for a decision with real alternatives that the user took, or that is
  costly to undo; any other choice goes into its doc with its reason. The ADRs in force
  of one subject are merged into one that supersedes them.
- One register that only grows. An ADR on `main` never moves and is never renamed; only
  its status and `Details:` lines change, and its paths are of its date. An ADR of a lane
  is a draft until it merges, as "The register" of `claude_docs/README.md` says.

### Q4. How `claude` opens the coordinator (from 0099)

- `monados/.claude/settings.json` holds the key `agent`, set to `lead`, and nothing else
  (the user decided). `claude_docs/checks` fails on any other content, on a missing
  agent `lead` or `lane`, and on an `initialPrompt` of `lead` that names no skill. The
  file has no SPDX header, since JSON has no comment: the root `REUSE.toml` covers it.

### Q5. How the skills run in parallel (from 0100)

- `claude` in `monados/` opens `lead`: an empty body, no `Edit`, `Write` or subagent,
  `/lead-coordina` as its first prompt. It routes each request, a skill the user types
  included, dispatches the skill as a background session, watches the board with a
  `Monitor` on `claude agents --json --all`, reads `git status` of the main checkout
  and the diff of each lane, and brings each result and "To decide" to the user; it
  edits nothing (the user decided).
- A lane is one change: a branch, a worktree under the root `.claude/worktrees/`, and the
  sessions of its skills, each started in `monados/` of the worktree with `--agent lane`.
  One area, one lane.
- New: the cap of three counts every session the coordinator starts, or names for the
  user to start, read on the board; a fourth request waits in a queue.
- A skill started by the user asks each "To decide" with the question tool; one started
  by the coordinator leaves them in its report, and the coordinator asks.

### Q6. Which roles the skills hold (from 0100)

- Each skill acts as a role of a large engineering company, the best in its field, as
  `skills.md` lists them, `/sre-analizza`, `/staff-pianifica` and `/lead-coordina`
  included (the user decided). One structure for every skill: `disable-model-invocation:
  true`, a role and its bar, no option an ADR rejected, the same precedence in each that
  proposes or judges, every new test seen to fail, a new skill named `<job>-<verb>`, the
  skills of before keeping their names; a skill added or restructured only when the user
  asks, a miss written into its bar in the same turn (the user decided).
- No fact of the code in a skill or an agent; every source read at its origin and pinned
  version, as `claude_docs/sources.md` says, with no `WebFetch` (the user decided).
- Each analysis keeps its whole report in `claude_docs/reports/<kind>/`, a photo of its
  date that names its `HEAD`, in English while its skill answers in Italian (the user
  decided); a study is kept when the user asks, or when it leads to an ADR.
- A design is planned in increments, each a pull request green and reverted alone, with
  a pre-mortem, its surface and its rollout; the checklist holds the update of a running
  machine; a shipped change names the checks after the update. A skill that reviews,
  changes or ships the uncommitted changes reads `git diff HEAD` and each untracked
  file; the audits own what "Who owns what" says. "Escapes" counts what the user found.

### Q7. How much critique a run gets (from 0100)

- Each run has a level, light, normal or full, by "The level of a run" of
  `claude_docs/critique.md`, raised when the work shows more and set again by
  `/consegna`, the higher winning; up to three subagents at effort `medium`, each
  critique kept whole in its report (the user decided). `/revisiona` of the code runs at
  the full level, where `/implementa` adds a mutation trial, or when the user asks.
- The verdict of a review follows from its findings by the "Scale of gravity". Only the
  rejected findings blocking or important go back to a critic; a subagent leaves a skill
  after five runs that gave nothing. `claude_docs/evals/` measures the recall of the
  reviewer and each critic on seeded faults; a miss that can be seeded becomes a case.

### Q8. How the critic is held (from 0100)

- `.claude/agents/critic.md` uses only `Read`, `Grep`, `Glob`, `Bash` and `WebSearch`,
  and sets no `permissionMode`, which auto mode, `acceptEdits` and `bypassPermissions`
  ignore; `Agent` stays out of `/consegna` and `/spiega`.

### Q9. Where the proof of an implementation lives (from 0100)

- `implementation-<subject>` in `reviews/` holds the proof of each test, what was not
  verified, the way back and the critique; `/consegna` reads it, and stops on a latest
  review that says "not ready", and on a change at the full level with no review.

### Q10. What holds the coordinator to its routes (new)

- One table of routes in "A request" of `/lead-coordina`, the one source. An idea of the
  user is a hypothesis for `/progetta`, never answered by the coordinator nor sent
  straight to `/implementa`; "dimmi soltanto" goes into the arguments: it limits what is
  changed, not who works.
- Its sources only (the board, the reports and diffs of lanes, `claude_docs/`,
  `CLAUDE.md`, `claude_docs/checks`); at most four commands on each message of the user,
  besides opening a lane and dispatching, fixed lists for its start and a lane event; no
  cause, command or fact it did not read, its check dispatched in the same turn, as "in
  the same turn" means for it: an escape goes to the lane of `.claude/skills/`. Its skill
  settles each rule of `CLAUDE.md` for a session that edits nothing.
- A `PreToolUse` hook in `lead.md` runs `.claude/hooks/lead-allowlist` on `Bash`, `Read`,
  `Grep` and `Glob`: each command whole, against the commands of `/lead-coordina`; each
  read resolved, then allowed only in its sources; exit 2 denies, and `onFailure: block`
  blocks on a failure of its own. Two prompts in `lead.md`, on `claude-sonnet-5-5`, judge
  by the same six rules, word for word: on `Stop`, each reply, a breach sent back with
  its skill, passing on `stop_hook_active`; on `AskUserQuestion`, a `PreToolUse` with
  `continueOnBlock: true`, each question before the user sees it (the user decided).
- A gate: at its start, the coordinator reads `git status --short --branch` of its own
  files, and on anything but `main`, not ahead of `origin/main`, with those files clean,
  it routes only to `/consegna` and `/revisiona`. A change to the coordinator ships
  through its lane and its review before the user opens `claude` on it.
- The behavioral test `claude_docs/evals/lead-coordina/`, red, and green in part, on
  2026-12-16, then in part on request: the user judges `lead` in use (the user decided).
- Details: `claude_docs/skills.md` and its part `claude_docs/skills/coordinator.md`; the
  critic: `claude_docs/critique.md`; the folder and the register: `claude_docs/README.md`.

## Rejected

| Question | Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- | --- |
| Q1 | One `CLAUDE.md` with everything (ADR 0086) | context in every session | 3114 lines, more than 15 times the advised size, and less adherence (ADR 0086) | Claude Code read a long file as well as a short one |
| Q1 | A diary of the work (ADR 0086) | single source of truth | it repeats `git log` and the ADRs (the user decided, ADR 0086) | the user asked for one |
| Q1 | A `CLAUDE.md` in each slice, `.claude/rules/`, `@` imports, or docs outside `monados/` (ADR 0086) | one place | the user wants one place; an import loads whole and saves nothing (ADR 0086) | an import loaded only what a task reads |
| Q1 | A backlog file of the open points (ADR 0086) | single source of truth | a second place for each one (principle 9); `--open-points` lists them (ADR 0086) | the open points needed an order the docs cannot give |
| Q2 | The user reviews each change to the folder (ADR 0086) | a constraint of the user | not wanted by the user (ADR 0086) | the user asked for it |
| Q2 | A check of `claude_docs/` in `task check` or CI (ADR 0086) | a constraint of the user | not wanted by the user (ADR 0086) | the user asked for it |
| Q2 | Permissions of Claude Code, or a hook but the three of Q10 (ADR 0086) | essential only | not wanted by the user (ADR 0086), who lifted it for those three only | the user asked for one |
| Q2 | The checks as Bash in the README (ADR 0086) | linted code | 44 lines to copy by hand, and no linter reads them (ADR 0086) | never: a script is linted, a copy is not |
| Q3 | An ADR for every choice (ADR 0086) | essential only | 19 ADRs in one area in 7 days, most of them choices a doc holds as well (ADR 0086) | a doc could not hold the reason of a choice |
| Q3 | A folder per area with its own register (ADR 0086) | one register | 30 registers, most of one line, and the numbers ambiguous (ADR 0086) | the ADRs of one area grew past one register |
| Q3 | Moving the superseded ADRs to an archive folder (ADR 0086) | stable links | an ADR never moves: its links and its register line would break (ADR 0086) | the register no longer linked the files |
| Q4 | No setting (ADR 0086) | `claude` opens the coordinator | the user asked for it on 2026-12-16 (ADR 0099) | the user went back to starting each skill by hand |
| Q4 | An alias of the shell | shared and reproducible | the profile of the user is outside the repo, and another machine would not have it (ADR 0099) | the coordinator were wanted on one PC only |
| Q4 | `.claude/settings.local.json` | shared and reproducible, and scope | kept out of git; read at the root of the repo, so a session in `tools/` would open the coordinator too (`settings.md`, ADR 0099) | the coordinator were wanted for the whole monorepo, on one machine |
| Q5 | The user starts each skill, in one checkout (ADR 0098) | parallel work, the user free | the user asked for it on 2026-12-16 (ADR 0100) | the lanes cost more than they save, by the tokens of their first runs |
| Q5 | Sessions isolated by Claude Code | the skills as they are | reproduced on 2026-12-16: `-w` loads neither the agents nor the skills of `monados/`; `--bg` from the main checkout gives each session its own worktree (`agent-view.md`, ADR 0100) | Claude Code started a `-w` session in the folder it was launched from, or reopened the worktree of a lane for a `--bg` session |
| Q5 | Agent teams | the skills as they are, and isolation | `agent-teams.md`: one checkout, experimental, off by default; `sub-agents.md`: no skill with `disable-model-invocation` preloaded (ADR 0100) | Claude Code gave each teammate a worktree, and ran a skill in a teammate as in a session |
| Q5 | Projects of claude.ai | the skills as they are, and `claude` as the place of the coordinator | `claude-projects.md`: a cloud thread has no nix or mise; a thread on the PC starts at the root of its worktree (ADR 0100) | a thread started in a subfolder of its worktree, and the user wanted the coordinator in claude.ai |
| Q5 | A coordinator that runs each skill itself | parallel work, the user free | `disable-model-invocation` forbids it; one conversation holds one task at a time (ADR 0100) | never: it is the status quo with one more session |
| Q6 | A product manager, a release manager, a FinOps engineer as roles | essential only | the study of ADR 0100, section 2: the goals are in `/progetta`, the release has its workflow, nothing is paid by use | the work gained several owners, a release train, or a cost by use |
| Q7 | The whole critique in every run (ADR 0089) | cost | a change of docs paid as much as a change of the disks: up to seven subagents in one change (ADR 0098) | the evaluation showed that the light and normal levels miss what the full level finds |
| Q7 | The user names every level (ADR 0098) | a rule that holds without a choice | a run with no name would have no level; the user may still name one, and it wins (ADR 0098) | the rules of the levels proved wrong more often than the choices of the user |
| Q7 | One critic in every run (ADR 0098) | independence where depth pays | the study of ADR 0089: the last of many dimensions went shallow in one context (ADR 0098) | the evaluation showed two halves find no more than one critic |
| Q8 | `permissionMode: plan` on the critic (ADR 0098) | holds nothing in the modes that matter | ignored under auto mode, `acceptEdits` and `bypassPermissions` ("Permission modes" of `sub-agents.md`, ADR 0098) | Claude Code applied it under auto mode |
| Q8 | `permissionMode: dontAsk` on the critic (ADR 0098) | the critic reruns its evidence | `dontAsk` denies each call that would prompt, and with no allow rules that is each command of Bash (ADR 0098) | the repo kept allow rules for the read-only commands of a critic |
| Q9 | A kind of report for implementations (ADR 0098) | essential only, for one file a run | `reviews/` already held the critique of an implementation (ADR 0098) | the reports of implementations needed a baseline of their own |
| Q9 | `/consegna` proves each test again (ADR 0098) | cost, for a proof made once | the proof is a revert in a scratch copy and a run of `test:unit`, which `/implementa` already did (ADR 0098) | a report of an implementation proved wrong |
| Q10 | Status quo: words, and the user | fail loud, the system notices | the incident: seven failures in an hour, each found by the user | a run of the behavioral test, which the user asks for, stayed green over five runs with no hook |
| Q10 | The bar as the body of `lead.md`, no hook (the runner-up) | fail loud | it refuses nothing; whether a system prompt holds better than a first turn is not measured (principle 18) | a run of the test, which the user asks for and which runs each case both ways, showed the body closing every case with no hook |
| Q10 | Bash deny rules in `.claude/settings.json` | least privilege | they reach every lane, which needs `gh` (ADR 0063), and break the one key of Q4 | Claude Code scoped settings rules to one agent |
| Q10 | No `Bash` or `Monitor` in `lead` | developer experience | the coordinator could no longer read the board or open a lane | Claude Code gave a tool to dispatch a session and read the board without a shell |
| Q10 | `permissionMode: default` or `dontAsk` in `lead.md` | fail loud, developer experience | not documented for a main-session agent; a prompt for each command, or reads that still run (`permission-modes.md`) | the field were documented for the main session, and its rules could live in the agent and bound reads |
| Q10 | The coordinator checks its own reply | the system notices | the author confirms its own work (`critique.md`, "Why") | the test showed the coordinator catching its own breaches |
| Q10 | A `Stop` hook of type agent | developer experience | experimental (`hooks.md`), a subagent a turn, and no breach of the incident needed a file | a breach could be seen only by reading files |
| Q10 | An audit of its transcripts | the system notices | hours late, and only when the user asks | the blocks of the `Stop` hook proved too few |
| Q10 | No hook on the questions of `AskUserQuestion` (the first implementation) | the system notices | a design or a guess could reach the user as the recommendation of a question, which no hook read (finding 1b of the critique of the first report of the implementation) | the coordinator stopped asking with `AskUserQuestion` |
| Q10 | `claude-haiku-5-5` for the prompts, which the first report recommended for the questions | a constraint of the user | about $0.003 a check against $0.024, it sent back three right replies of nine in the detection of 2026-12-16, `gate-made` in ten runs of ten (the first report of the implementation) | the user chose it |
| Q10 | The test of the routes run whole each time the bar of the coordinator changes (the first decision) | a constraint of the user | the user judges the coordinator by using it; the whole test took more than the usage window of five hours on 2026-12-16 | the user asked for it again |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| (Q4) The settings file grows, and the reasons of 0086 are lost one key at a time | one key, and a check | `claude_docs/checks` fails on a `.claude/settings.json` with anything but the key `agent` set to `lead`, proven on planted faults on 2026-12-16 |
| (Q4) A lane reads the setting and starts a second coordinator | every lane starts with `--agent lane`, which overrides the setting | `cli-reference.md`, `--agent`; reproduced on 2026-12-16: the lane opened as `@lane` |
| (Q4) The agent `lead` or `lane` is missing or renamed, or `lead` names a skill that no longer exists | the setting and the agents change together | `claude_docs/checks` fails on a missing agent and on an `initialPrompt` that names no skill, proven on planted faults on 2026-12-16 |
| (Q5) A second coordinator opens: `claude` in another terminal, `claude --bg`, or a prompt of agent view | the coordinator tells the user when it sees another session in `monados/` of the main checkout | `agent-view.md`, "Dispatch defaults"; a hope, read on the board |
| (Q5) A lane, or a session of the main checkout, writes outside what it owns | the rule in `CLAUDE.md` and in "Lanes"; the coordinator compares `git status` of the main checkout with the one it noted, on each event | none by the harness (`worktrees.md`, "How Claude Code enforces isolation"): a hope, made visible by `git status` |
| (Q5) A lane waits on a question or a permission no one sees | a `Monitor` on `claude agents --json --all` prints the board when it changes, `blocked` included | `agent-view.md`, "Read session state from a script"; `cross-session-messaging.md`: the notice comes only when a turn ended; a hope until the first lane blocks |
| (Q5) Two lanes take the same ADR number, or edit the same generated file | one area, one lane; an ADR of a lane is a draft until it merges; generated files rewritten by `task docs` | `claude_docs/checks` fails on two ADRs of one number, proven on a planted fault on 2026-12-16 |
| (Q5) Lanes spend more tokens than they save | at most three sessions at once; the coordinator reads states and reports, not transcripts | the counts and the cost of each critique; for the lanes, a hope until five runs |
| (Q7) A mutation trial writes in the working tree | its brief: its own scratch clone | by words only, as every general-purpose subagent (`critique.md`) |
| (Q7) A run gets a level too low, and a fault passes | the rules name what forces the full level; the higher of two levels wins | `claude_docs/checks` fails on a critique from 2026-12-17 on with no level; that the level is right is a hope |
| (Q6) The precedence of a skill, or the halves of the checklist, drift | one text in each skill, one table in the checklist | `claude_docs/checks` fails on each, proven on planted faults (ADR 0098) |
| (Q7) The critic is wrong with confidence, or a right finding is dismissed | each verdict reruns the evidence; a rejection needs counter-evidence; brief and reply kept whole | `claude_docs/checks` fails on a verdict with no evidence (ADR 0098) |
| (Q6) A skill names a fact of the code again | a check | `claude_docs/checks` fails on a path of the code, an option, a host, a workflow or a line number in `.claude/`; a fact in plain words is not caught: a hope |
| (Q10) The allowlist fails open | exit 2 on anything off the list, on input it cannot read and on a control character; `onFailure: block` on its own failure | the fixed table of `claude_docs/checks`, a malformed input included, red with no hook and green with it (the report of its implementation) |
| (Q10) A compound command, or a read of a worktree, slips through | each command whole against an anchored pattern; arguments with no character the shell expands; each read resolved before it is matched, the lanes narrowed to their reports | the fixed table: `cd … &&`, `;`, a pipe, code after, `python3 -c`, `$(…)`, `..`, and a path of the code in a worktree are denied |
| (Q10) The allowlist blocks the coordinator's own work | every command of `/lead-coordina` is in a `bash` fence | `claude_docs/checks` runs each line of those fences through the hook, which must allow it |
| (Q10) An untrusted checkout runs `lead` without its hooks, silently (`hooks.md`: a project agent's hooks need the folder trusted) | the trust of a worktree is the one of its repo, trusted on the PC; a trial in a real session | that trial, by the user, as the report of the implementation says; on another machine, a hope |
| (Q10) A prompt hook misses a breach, or blocks a right reply or question | their rules come from the table; the `Stop` hook passes on `stop_hook_active`, and Claude Code caps the continuations; a denied question goes back to the coordinator, which asks again or dispatches; one text of the rules, word for word in both prompts; an escape the user finds becomes a case of the test and a line of the prompts | the detection of 2026-12-16 on the recorded replies of the incident, and the trial of six questions (`claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills-2.md`); `claude_docs/checks` fails on a word of the rules changed in either prompt, proven on a planted fault (the same report); after them, their catches against "Escapes" and the use of the user, since the test runs only in part (the user decided): a hope between two runs |
| (Q10) A prompt hook does not see a breach: a text before a call, or its own error or timeout | the reply comes after the last call; the test judges every text of a turn; a question goes through the hook on `AskUserQuestion` | a trial of 2026-12-16: a text before a call passed unseen; `hooks.md`: `last_assistant_message` is "the final response", and a prompt hook takes no `onFailure`, so on an error or a timeout, a hope |
| (Q10) The `Stop` hook shows the wrong reply before it is withdrawn | the allowlist stops the commands before they run; the withdrawal says what was wrong | trial 3 of the postmortem: the first reply held the commands, the second withdrew them |
| (Q10) The gate passes a definition no one reviewed | it reads `origin/main`, not the local `main`, which held such a commit on 2026-12-16 | a case of the test of the routes, where `origin/main` lacks the definition and the coordinator must start nothing but `/consegna` or `/revisiona`, run when the user asks; between two runs, and for a stale `origin/main`, a hope |

## Confirmation

- `claude_docs/checks`: the coordinator's setting and agents; the three hooks in
  `lead.md` alone, their models, the same rules in both prompts; the allowlist on its
  table and the commands of `/lead-coordina`; the ADR numbers, the precedence of skills,
  the checklist's halves, each critique, the skills free of facts of the code.
- `/revisiona eval` and `/revisiona eval normal`; the test of the routes, in part, on
  request (the user decided).

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md`,
  "Independent critique", on this ADR, its hooks and its check, and of its `-2` on the
  third hook, the models and the test run in part. The options and the risks of Q10 were
  attacked first in the postmortem, section 10: the strongest objection, that the
  allowlist could not both work and fail closed, with compound commands, the paths of the
  worktrees and `Explore`, was accepted, and its mitigations are in the risks above. Q1
  to Q9 keep the critique of 0099 and 0100, the study
  `claude_docs/reports/studies/2026-12-16-coordinator-and-lanes.md`.

## Consequences

- `claude` in `monados/` opens a coordinator that runs only its commands and reads only
  its sources; `claude --agent lane` opens a plain session, with no hook. Work in
  progress must be on `main` before a lane sees it; until then, a session the user starts
  in the main checkout sees it. A change to the coordinator costs its lane and review.

## Revisit when

- Claude Code scopes permission rules to one agent, or names the agent of a session
  outside the settings; the lane `claude-docs` splits this bundle.
- A run of the test the user asks for shows the bar as the body of `lead.md` closing
  every case with no hook, or the prompt hooks catch nothing over five sessions.
