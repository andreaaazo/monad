<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Study: a coordinator, parallel lanes, and the roles a large company would add

- Date: 2026-12-16
- Commit of `HEAD`: `19916448e16f5be2d4a5f736c0fc0001f534c942`, with the uncommitted
  changes of that day.
- Asked by the user: do the skills act as the best senior engineers of a large company
  would, and which roles are missing; why no product manager, QA engineer, technical
  writer, release manager or FinOps engineer, and could they be subagents; how the work
  can run in parallel, so that the user keeps working while others do; and a
  coordinator, the session `claude` opens, which delegates to the skills, stays free,
  and sees the errors and wrong directions of the others. The user accepted every
  proposal below, and asked for all of them.
- Led to: ADRs 0099 and 0100.

## 1. What a large company would add

| # | Found | Change |
| --- | --- | --- |
| 1 | No skill looks at the machines before they fail: `/sre-indaga` starts after a failure, `/security-analizza` looks at attacks, and no doc held the update from one generation to the next, the depth of the way back, or the backups (verified: no backup in the code, `configurationLimit = 3` in the slice of boot) | `/sre-analizza`, a reliability audit, report kind `reliability` |
| 2 | No one reads the `README.md` against the code: what is missing, in which order, and which specs conflict, such as the native optimizations of "Tailored Build" against "Reproducible" (verified in `README.md`) | `/staff-pianifica`, a staff engineer, report kind `plans` |
| 3 | No test covers the update of a running machine: the checklist had no bar for `switch`, the restart of units, `system.stateVersion`, the generations kept, or home-manager refusing a file it would clobber (verified in the checklist of 2026-12-16) | the section "Switch and update" of the checklist, each fact with its pinned source |
| 4 | A design named no failure it expected, no surface it added, and no rollout | `/progetta` adds a pre-mortem, the surface, and the rollout of each increment |
| 5 | `git diff` hides the staged changes and the new files: on 2026-12-16 it missed a rename of `CLAUDE.md` that `git diff --cached` showed, and 150 untracked files (reproduced) | every skill that reviews, changes or ships the uncommitted changes reads `git diff HEAD` and each untracked file |
| 6 | A shipped change named no check for the owner after the update | `/consegna`, `/implementa` and `/progetta` name the checks after the update and the signal to go back |
| 7 | Two audits owned the same thing: `/devops-analizza` weighed the secrets and the backups of the machines, which `/security-analizza` and a reliability audit own | the boundaries of each audit, in `skills.md`, "Who owns what" |
| 8 | Nothing counted the faults that reached the user after a skill passed over them | "Escapes" in `skills.md`, one row per miss |

## 2. The roles asked about

- QA engineer: yes, as a subagent. A test of `/implementa` is proven red by the revert
  of its change, which says nothing of the faults the change is likely to have. A
  mutation trial at the full level, one general-purpose subagent in its own scratch
  clone, makes four to six mutants and runs `task test:unit` on each; a survivor is a
  test to add. Google runs mutation testing on the diff, with few mutants chosen for
  interest, in the code review of 6,000 engineers (Petrović and Ivanković, "State of
  Mutation Testing at Google", ICSE-SEIP 2018, abstract read on 2026-12-16).
- Technical writer: yes, as a question of the critic. A doc in line with its code is
  trusted and its code not read again (`CLAUDE.md`, "Where to look"), so a doc that
  misleads costs every later session. The critic of a diff reads the doc of each path
  first, says what it claims, then finds where the code does otherwise.
- Product manager: no. Its useful part, a problem and its measurable goals before a
  design, is already in `/progetta` (ADR 0098); the user is the owner of the product.
  What was left is one question in the brief of the critic of a design: does it do what
  was asked, no less and no more?
- Release manager: no. One person merges, `/consegna` prepares each pull request, and
  the release has its own workflow (`claude_docs/topics/release.md`); the coordinator
  holds the order of the lanes.
- FinOps engineer: no. Nothing is paid by use: the machines are the user's own, and CI
  runs on the free runners of GitHub (`claude_docs/topics/ci.md`). The cost of the
  tokens is already measured by the counts of each critique.

## 3. Parallel work: the options

The user works on one thing while the skills work on others, and talks to one session.

| Option | Parallel and isolated | Uses the skills as they are | Tells the user what goes wrong | Cost |
| --- | --- | --- | --- | --- |
| Status quo: one session per task, in one shared checkout | no: two sessions edit the same tree, and the rule "never overwrite what is not yours" holds by words (verified, `CLAUDE.md` of 2026-12-16) | yes, started by the user | no one watches | one session per task |
| A coordinator session and lanes: a worktree per change, each skill a background session there | yes: a branch and a worktree per lane, which the root `.gitignore` already leaves out (verified) | yes: each skill is the first prompt of a background session, which runs it as when the user starts it (`agent-view.md`, "Dispatch new agents", read on 2026-12-16) | yes: it reads `claude agents --json`, the diffs and the reports, and gets a notice when a lane goes idle (`agent-view.md`; `cross-session-messaging.md`, read on 2026-12-16) | one session per lane, and a coordinator that reads little |
| The same, each session isolated by Claude Code: `claude -w LANE`, or `claude --bg` from the main checkout | yes, and enforced: a session started with `--worktree` or moved by `EnterWorktree` cannot edit the main checkout or run a command there (`worktrees.md`, "How Claude Code enforces isolation") | no: `-w` starts at the root of the worktree, where neither the agents nor the skills of `monados/` load (section 7); `--bg` from the main checkout gives each session its own worktree (`agent-view.md`, "How file edits are isolated"), so the next skill of a lane does not see the last | yes | as the chosen one |
| Agent teams | no worktree per teammate: they share one checkout (`agent-teams.md`, read on 2026-12-16) | no: a teammate is a subagent, and a skill with `disable-model-invocation` cannot be preloaded in one (`sub-agents.md`, "Preload skills into subagents") | yes, through the lead | experimental, off by default, "significantly more tokens" (`agent-teams.md`) |
| Projects of claude.ai | yes: a thread in the cloud, or on the PC in its own worktree by `claude remote-control --spawn worktree` (`claude-projects.md`, "Run a thread on your own computer") | no: the cloud has no nix or mise; a thread on the PC starts at the root of its worktree, as `-w` (inferred from section 7) | yes, but from claude.ai, not from `claude` | a session per thread |
| A coordinator that runs each skill in its own conversation | no: one conversation, one task at a time | no: `disable-model-invocation` forbids it, and its context fills with the work | yes | the coordinator is busy, and the user waits |

Chosen: a coordinator and lanes made with `git worktree add`. It is the only option that
runs in parallel, runs the skills as they are, each step of a lane seeing the last, and
keeps the coordinator free. It loses on isolation to the sessions Claude Code isolates:
a session is isolated only when started with `--worktree` or moved by `EnterWorktree`
(`worktrees.md`), so a lane keeps to its worktree by words, and the coordinator reads
`git status` of the main checkout and the diff of each lane.

## 4. How it is built

- The coordinator is an agent, `lead`, made the main session of `claude` in `monados/`
  by the one key `agent` of `.claude/settings.json` ("Use an agent as the main
  session", `sub-agents.md`). Its body is empty, so the system prompt of Claude Code
  stays (Claude Code 2.1.281 or later; 2.1.348 on the PC, verified). Its `tools` leave
  out `Edit`, `Write` and `NotebookEdit`, and hold for the whole session; its
  `initialPrompt`, `/lead-coordina`, gives it its role.
- A lane runs as the agent `lane`, also with an empty body and no `tools`, by
  `claude --agent lane`, which overrides the setting (`cli-reference.md`, `--agent`):
  without it a lane would read the same `.claude/settings.json` in its worktree and
  start a second coordinator.
- A lane is `git worktree add .claude/worktrees/LANE -b lane/LANE main`, and its skill
  `claude --agent lane --bg -n NAME "/SKILL ARGUMENTS (started by /lead-coordina)"`,
  run from `monados/` of the worktree, so the skills and `CLAUDE.md` of the worktree
  load.
- The work in progress of 2026-12-16 must be on `main` first: a lane sees only what
  `main` holds.
- The coordinator watches the lanes with a `Monitor` on `claude agents --json --all`,
  which prints a line when a lane changes its `state`: a lane `blocked` on a question in
  the middle of a turn sends no notice of an idle session (`cross-session-messaging.md`).
  On each line it compares `git status` of the main checkout with the one it noted.
- The question tool: a skill started by the user asks each "To decide" with
  `AskUserQuestion`; one started by the coordinator leaves them in its report, and the
  coordinator asks them, since a background session would block on each.
- The setting breaks the rule of ADR 0086, "no settings or hooks of Claude Code" (the
  user decided): the user asked that `claude` open the coordinator, so ADR 0099
  supersedes it with exactly one setting, and `claude_docs/checks` fails on any other
  key.

## 5. Trials

- In a scratch clone on 2026-12-16, a worktree under `.claude/worktrees/`: `nix` read it
  through `git+file://WORKTREE?dir=monados&shallow=1`, as `flake:check` and `test:unit`
  do; it took about 14 MB.
- mise 2026.12.6 trusts in each linked worktree the configs trusted in the main checkout
  (`mise trust --help`), and `mise trust --show` gives the root and `monados/` trusted
  on the PC.
- The trials of the agents themselves are in section 6.

## 6. Not verified

- A skill as the first prompt of `claude --bg`, run whole in a lane: documented
  (`agent-view.md`, "Dispatch new agents"), and tried in section 7 only with
  `/lead-coordina` as the `initialPrompt` of a background session.
- That a lane never writes outside its worktree: a hope, read in its diff.
- The `Monitor` of the coordinator on a real lane.

## 7. Trials of the agents

Run on 2026-12-16 from `monados/` of the main checkout, Claude Code 2.1.348, each
session removed after with `claude rm`.

- `claude --agent lane --bg -n trial-lane "Rispondi solo con la parola: ok. …"`: the
  header of `claude logs` read `@lane`, so the flag overrode the setting `agent`; it
  answered `ok`, and `claude agents --json --all` gave `state` `done`, `status` `idle`,
  `waitingFor` null. It started in auto mode, the default of the user.
- `claude --bg -n trial-lead "Questa è una prova: elenca soltanto i nomi degli
  strumenti che hai, poi fermati. …"`, with no `--agent`: the header read `@lead`, and
  the first turn was `/lead-coordina` followed by the text of the user, so the setting
  chose the agent and the `initialPrompt` was prepended, as `sub-agents.md` says. Its
  tools: `Read`, `Bash`, `Agent` limited to `Explore`, `AskUserQuestion`, `ListAgents`,
  `Yield`, `ToolSearch`, `Skill`, and `Monitor`, `SendMessage`, `TaskStop` deferred; no
  `Edit`, `Write` or `EnterWorktree`, and no MCP tool. `Grep` and `Glob`, in its list,
  are not tools of this build: the same holds for the critic, and costs nothing.
- In a scratch clone with the agents and a trial skill `/prova` committed,
  `claude -p --agent lane -w lane-x --settings '{"worktree":{"baseRef":"head"}}' "/prova uno"`
  from `monados/`: "--agent 'lane' not found". Without `--agent`, the session started in
  `.claude/worktrees/lane-x` at the root of the clone, listed no `prova` among its
  commands, and answered that `/prova` "non esiste in questa sessione". So `-w` loads
  neither the agents nor the skills of `monados/`, which settles the runner-up of the
  critic below.

## Independent critique

- Level: normal, because a change of the skills, of the critic and of
  `claude_docs/checks`, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 19 findings: 18 accepted, 0 rejected, 1 to decide; and a runner-up, rejected
  on a trial; 0 withdrawn after the rebuttal; 0 settled later by the user for the
  critic. Cost: 176,928 tokens, 9 minutes, as the completion of the subagent reports
  them.

### Brief

The prompt: "Your brief is in the file
/tmp/claude-1000/s/533406464598/scratchpad/critic/brief.md: read it whole first, and
follow it. The work it names is in
/tmp/claude-1000/s/533406464598/scratchpad/critic/change.diff." The file, in a code
block, so that its headings stay as they were sent:

```text
## The work

A change of the skills, the agents, the one setting of Claude Code, `claude_docs/` and
`claude_docs/checks` of monados, in the repo `/home/andreaaazo/Dev/monad` (monados is
`monados/`). The whole diff, docs, ADRs and the study included, written before you run,
is in `/tmp/claude-1000/s/533406464598/scratchpad/critic/change.diff`: the unstaged diff
(`git diff`) of this change, then each new file whole. The index holds earlier work of
the same day that is not under judgment: judge only what that file shows, reading the
files around it as you need.

## What was asked (the requirement)

The user asked, and accepted each point below:

1. Skills that act as the best senior engineers of a large engineering company, with the
   roles that are missing: a reliability audit of the machines before they fail
   (`/sre-analizza`, report kind `reliability`), and a staff engineer that plans the
   `README.md` against the code (`/staff-pianifica`, report kind `plans`).
2. A QA engineer as a subagent: a mutation trial in `/implementa` at the full level. A
   technical writer as a question of the critic: the fidelity of the docs of a diff. A
   product manager only as one question in the brief of the critic of a design: does it
   do what was asked, no less and no more. No release manager and no FinOps role.
3. The checklist of `/revisiona` gains the update of a running machine; `/progetta`
   gains a pre-mortem, the surface it adds and a rollout; `/consegna` names the checks
   after the update and the signal to go back; every skill that reads or changes the repo
   reads `git diff HEAD` and each untracked file; the audits get clear boundaries
   (`/devops-analizza`, `/security-analizza`, `/sre-analizza`); "Escapes" counts the
   faults the user found after a skill.
4. Parallel work in lanes: one change, one branch, one git worktree under the root
   `.claude/worktrees/`, one session per skill.
5. A coordinator, the main session that `claude` opens in `monados/`: the user talks to
   it; it stays free, delegates each request to the skill that owns it as a background
   session in a lane, knows which skill and subagent to use, watches the lanes for
   errors and wrong directions, opens the worktrees, and must use the skills rather than
   do their work. It is the agent `lead`, made the default by the key `agent` of
   `monados/.claude/settings.json`; a lane runs as the agent `lane`.

## The bar

- `monados/CLAUDE.md` and `monados/claude_docs/principles.md`, whole.
- `monados/claude_docs/README.md`: "An argued choice", "Reports", "The register", the
  limits, and "When to write what".
- `monados/.claude/skills/revisiona/checklist.md`, with its "Scale of gravity".
- The ADRs in force of the area: `claude_docs/checks --decisions claude_docs monados`,
  run from `monados/`; ADRs 0086 and 0098 are the ones this change supersedes.
- `monados/claude_docs/critique.md` and `monados/claude_docs/skills.md` as they were
  before (`git show :monados/claude_docs/skills.md`, the index) and after.
- The documentation of Claude Code, as copies read on 2026-12-16 in
  `/tmp/claude-1000/s/533406464598/scratchpad/ccdocs/` (`sub-agents.md`,
  `agent-view.md`, `cross-session-messaging.md`, `cli-reference.md`, `settings.md`,
  `agent-teams.md`, `claude-projects.md`, `worktrees.md`, `skills.md`). Each claim on
  Claude Code in the change must hold against them.
- The pinned nixpkgs, for the facts of the checklist: from `monados/`,
  `nix --extra-experimental-features 'nix-command flakes' eval --raw --inputs-from path:. nixpkgs#path`.

## What to look for, at least

- Each claim on Claude Code, on nixpkgs or home-manager, and on mise, against its source.
- The fidelity of the docs: for each skill and agent the change touched, read its doc
  (`claude_docs/skills.md`, `claude_docs/critique.md`) first, write what the doc says the
  change does, then find where the skill or agent does otherwise.
- Does the change do what was asked, no less and no more?
- Can a lane become a second coordinator, write outside its worktree unseen, or block
  with no one told; can the coordinator do the work of a skill, approve for the user, or
  start something long?
- A rule that now holds in two places, or contradicts another (principle 9); a skill
  that names a fact of the code; a gap that `claude_docs/checks` should catch and does
  not.
- The ADRs 0099 and 0100 against "An argued choice": a restated decision of 0086 or 0098
  that was lost, an option made weak on purpose, a risk with no proof called proven.
- The checks: plant faults in a scratch copy, never in the repo. A copy with the change
  already exists at `/tmp/claude-1000/s/533406464598/scratchpad/plant` (its `monados/`
  holds planted reports in `claude_docs/reports/reliability/` and `plans/`, and a
  settings file set to `lane`: restore them, or make your own copy).

## Rules

No `WebFetch`. No long test: no `task test`, `task test:slice`, `task test:host`,
`task test:iso`, `task iso:build`, no benchmark, nothing that builds an image or starts
a VM. Nothing written in `/home/andreaaazo/Dev/monad`: trials only in a scratch copy
under `/tmp/claude-1000/s/533406464598/scratchpad/`. Start no Claude session (`claude`).

## Your reply

Find what is wrong. Each finding with its gravity by the "Scale of gravity" of the
checklist, and with evidence anyone can rerun: a command and its output, or a file and
the text to find in it. Return them in a table: number, gravity, finding, evidence, fix.
```

### Reply

- **What I had:** the brief, the diff (`/tmp/claude-1000/s/533406464598/scratchpad/critic/change.diff`), the bar it names, and the copies of the Claude Code docs. I did not have the author's verdict, and the brief does not suggest one. I left the planted copy at `scratchpad/plant` alone. I ran my trials in my own copy, `/tmp/claude-1000/s/533406464598/scratchpad/crit2/repo`. I started no `claude` session and ran no long test, so nothing here comes from a live coordinator or lane run.
- **Tools in this run:** Read, Bash, WebSearch, Yield, SubagentHandback. I had no Grep or Glob tool, so I searched with grep through Bash. I did not use WebSearch.

| # | Finding | Gravity | Evidence | Sure | Refuted by | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | **A blocked lane can wait with no one told, and a wrong direction is only seen at the end.** The coordinator looks at the lanes only when a notice arrives or the user asks. The notice comes from `notify_when_idle`, which fires only when the lane goes idle or exits. A lane waiting on a permission prompt or a question is `blocked` in the middle of a turn, not idle, so no notice comes. `/progetta` asks the user mid-run, so its lane would block silently. ADR 0100 says the coordinator reads `blocked`, but nothing makes it read. | important | `lead-coordina/SKILL.md:90` "On each notice, and whenever the user asks"; `ccdocs/cross-session-messaging.md:90` "Idle here means the session finished a turn with nothing queued"; `agent-view.md` "Read session state from a script": "Poll `claude agents --json --all`… `blocked` always means the session needs something from you"; `progetta/SKILL.md:83` asks with `AskUserQuestion` mid-run | verified (docs) | a doc line saying a `blocked` session sends the idle notice | While any lane is open, poll with `Monitor` (lead already has it): an until-loop on `claude agents --json --all` that stops on `blocked` or `failed`. Write that into the skill, `skills.md` "The coordinator" and the ADR 0100 risk row. |
| 2 | **Writes outside the worktree go unseen.** The coordinator reads only `git -C WORKTREE status` and `git -C WORKTREE diff HEAD`. A lane that writes into the main checkout, which is the risk ADR 0100 names, changes nothing in those commands. The lane's new files are untracked, and the skill never says to read them. So the stated mitigation, "the coordinator reads each diff", cannot detect the risk it is there for. | important | `lead-coordina/SKILL.md:97-98`; ADR 0100 Risks, first row; `worktrees.md` "How Claude Code enforces isolation": a lane started inside an existing worktree is not isolated ("Claude skips the worktree when… the session is already inside a linked git worktree", `agent-view.md`) | verified (reading) | a step in the skill that reads `git status` of the main checkout | On every watch, also read `git status --porcelain` of the main checkout, which must stay clean while lanes run, and each untracked file of the lane. |
| 3 | **"No tool that edits, so it cannot do the work of a skill" is false.** `lead` has `Bash`, and Bash can write files (`>`, `sed -i`, `git apply`) and run `task test`. The docs themselves say commands still write outside isolation through `cp` or a shell redirect. ADR 0100 gives the tool list and the trial as proof that the coordinator does not do the work itself, but they prove only that Edit and Write are absent. | important | `.claude/agents/lead.md:7` (`tools: Read, Grep, Glob, Bash, …`); `claude_docs/skills.md:69`; ADR 0100 Risks, "The coordinator does the work itself"; `worktrees.md` "A command can still reach the main checkout… Without git: … `cp` or a shell redirect" | verified | a mechanism that limits lead's Bash to reading | Call it what it is: a rule kept by words, a hope in the ADR's terms. The real check is finding #2's `git status` of the main checkout. Correct `skills.md`, the CLAUDE.md "Skills" section and ADR 0100. |
| 4 | **`claude_docs/checks` misses two ADRs with one number.** ADR 0100 says the register check "fails on two files of one number". I planted a second file `0100-other.md` (title `# 0100. other`) with its own register line, and the checks printed nothing and exited 0. | important | in `crit2/repo/monados`: `sed '0,/^# 0100\..*/s//# 0100. other/' …0100-coordinator-lanes-and-roles.md > …/0100-other.md; echo '\| [0100](0100-other.md) \| 2026-12-16 \| \`claude_docs\` \| other \|' >> claude_docs/decisions/README.md; ./claude_docs/checks` → `rc=0`. ADR 0100:127 claims the check | reproduced | a checks run that prints a fault for that plant | In `check_register`, fail on a number used twice, in the register or among the files. |
| 5 | **The lane rule contradicts a rule that is still in force.** The new rule makes the lane that merges second rename its ADR. README "Order" and ADR 0099, which restates 0086, say an ADR is never renamed (principle 9). | important | `claude_docs/README.md:161` "An ADR never moves and is never renamed" vs `README.md:200` "renames its ADR"; `skills.md:120`; `0099…md:76` | verified | — | Say that a lane's ADR is a draft until it merges, or give the number only when `/consegna` rebases on `main`. Then write one rule, in one place. |
| 6 | **The two superseding ADRs drop parts of what they claim to restate, user choices among them.** `--decisions claude_docs` now lists only 0090, 0099 and 0100, so a dropped rejection is no longer in force, and CLAUDE.md "never propose a rejected alternative again" stops protecting it. Lost from 0086: the whole Rejected table, including "a diary of the work (the user decided)", "the user reviews each change: not wanted by the user", `.claude/rules`, the archive folder, the backlog file, an ADR for every choice; also "the check of the paths leaves out the ADRs". Lost from 0098: its whole Rejected table (the user names every level, `permissionMode` plan or dontAsk, a seventh kind of report, `/consegna` proving the tests again); also "the latest report is the baseline", "an open point the review writes itself does not lift the verdict", and "`/progetta` starts from measurable goals". | important (it drops user choices, which the scale could also read as blocking) | in `0086` and `0099`, `grep -c` for diary, "reviews each change", archive, backlog, `.claude/rules` gives 1 in 0086 and 0 in 0099. In `0098` and `0100`, baseline, "open point the review writes", "measurable goals", "permissionMode: dontAsk", "seventh kind" give ≥1 in 0098 and 0 in 0100. `./claude_docs/checks --decisions claude_docs` lists 0090, 0099, 0100 | verified | — | Carry each Decision line and each Rejected row of 0086 and 0098 into 0099 and 0100, keeping every "(the user decided)" mark. |
| 7 | **The lane started by hand probably fails.** For `claude --agent lane -w NAME` from `monados/`, the docs say `-w` creates the branch `worktree-NAME` from the remote's default branch, not `lane/NAME` from local `main`. The session starts at the worktree root, and agents are found only by walking up from there, so `monados/.claude/agents/lane.md` is never reached. The likely result is "`--agent 'lane' not found`". The skills of `monados/` would not load at start either. | important | `skills.md:121`; `worktrees.md:32` (branch `worktree-<name>`), `:196`/`:205` (base `origin/HEAD`), `:278` ("a session at the worktree's root, which is where `--worktree` starts one"); `sub-agents.md:171` (agents walk up from the working directory); `ccdocs/skills.md:190` | inferred from the docs | a trial in a scratch clone where the `lane` agent loads | Replace it with the same two commands as "Lanes": `git worktree add …`, then `cd …/monados && claude --agent lane`. |
| 8 | **The user's habit breaks.** `claude` now opens `lead`, so a user who types `/progetta` or `/implementa` there, as before, runs that skill inside lead: no Edit or Write, but Bash. The skill either fails to write its report and code, or writes them through Bash. `skills.md` says "The user starts it" without saying where. | important | `skills.md:36`; `lead.md` tools; `sub-agents.md` "Run the whole session as a subagent… takes on that subagent's tool restrictions" | inferred | a trial where a typed skill in lead refuses or hands off | Say where to start a skill by hand (`claude --agent lane`). Have `/lead-coordina` tell the user at the start, and offer a lane when the user types a skill. |
| 9 | **A second coordinator is easy to start.** Agent view, which is the natural place to see the lanes, takes the agent of a dispatched prompt from the `agent` setting. So a prompt typed in `claude agents` opened in `monados/` starts another `lead` with `/lead-coordina`. So do a bare `claude --bg` (the study's own trial shows it) and a second `claude` terminal. Nothing stops two coordinators opening lanes on the same area. | important | `agent-view.md` "Dispatch defaults": "`--agent`… defaults to the `agent` setting"; study §7, `trial-lead` | verified (docs, trial) | — | Write it in "Lanes" and "The coordinator". Have the coordinator check `claude agents --json` for another `@lead` at the start, and tell the user. |
| 10 | **Three options are judged on wrong facts or left out.** (a) ADR 0099 says `.claude/settings.local.json` would be absent from a lane, but Claude Code reads that file at the repository root and, in a worktree, at the main checkout's root. Its real losses are that it is per machine and applies to the whole repo. (b) Projects of claude.ai are rejected because "threads run in the cloud", but a thread can run on your own computer with local tools, and `claude remote-control --spawn worktree` gives each thread its own worktree. (c) The option that wins on the very point the chosen design loses on is missing from the matrix: a `--bg` session that Claude moves into its own worktree, where isolation is enforced. See "Runner-up". | important | `settings.md:93`; `claude-projects.md` "Run a thread on your own computer"; `agent-view.md` "How file edits are isolated"; `worktrees.md` "How Claude Code enforces isolation" | verified (docs) | — | Rewrite the cells and the Rejected rows on their true criteria, and add option (c) to ADR 0100 and the study. |
| 11 | **Point 3 of the request is done in only four skills.** It asks every skill that reads or changes the repo to read `git diff HEAD` and each untracked file. `devops-analizza`, `security-analizza`, `sre-analizza`, `staff-pianifica`, `sre-indaga`, `progetta` and `spiega` have neither. `skills.md` narrows the rule to "a skill that changes the repo" while ADR 0100 says "reads or changes", so the doc and the ADR disagree. `implementa:48` leaves out the untracked files. | important (a doc out of line) | count of `git diff HEAD` and of `untracked` per `SKILL.md`: 0 and 0 for the seven above; `skills.md` "What every skill holds"; ADR 0100 "What changes" | verified | — | Add the line to every skill that reads the tree, or narrow ADR 0100 to match `skills.md`. |
| 12 | **The run marker may be read as a focus.** The marker "(started by /lead-coordina)" lands in `$ARGUMENTS`, and the audits read that as their focus. An audit of everything dispatched by the coordinator could then run at the normal level, with a subject made from the marker. Only `skills.md` "To decide" explains the marker, and the skills read it only when they reply. | minor | `sre-analizza/SKILL.md:21` "Focus, if any: $ARGUMENTS", and its phase 1 "full for an audit of every dimension, normal for one with a focus"; `skills.md` "To decide" | inferred | a dispatched run that writes `all` at the full level | Have each analysis drop the marker before it reads its focus, or pass the marker another way. |
| 13 | **The checks do not see a broken coordinator.** They do not check that `lead.md` and `lane.md` exist, or that `initialPrompt` names a skill that exists. ADR 0099 calls this risk a hope although a three-line check would prove it. A missing settings file prints two lines for one fault. | minor | in `crit2`: `mv .claude/agents/lead.md …; ./claude_docs/checks` printed nothing; `initialPrompt: /lead-coordinaX` printed nothing; `rm .claude/settings.json` printed two lines | reproduced | — | Add the check to `check_settings`. |
| 14 | **CLAUDE.md rules now contradict the coordinator's skill.** CLAUDE.md asks every session to fix the faults of `claude_docs/checks` in the same turn, and to record a decision there in the same turn. The coordinator can do neither and sends them to a lane, and CLAUDE.md has no exception for it (principle 9). | minor | `CLAUDE.md`, "`claude_docs/` is Claude's"; `lead-coordina/SKILL.md:65` | verified | — | Add the exception to CLAUDE.md in one line. |
| 15 | **A change the user did not ask for.** `effort: high` was added to `/implementa` and `/devops-implementa`. The field overrides the session's effort, so it can lower a session set to `xhigh`, and nothing measures it (principle 18). | minor | the diff, the frontmatter of both skills; `ccdocs/skills.md:430` | verified | the user asking for it | Drop it, or write it as asked and measured. |
| 16 | **The same text is written twice (principle 9).** The mutation trial, the docs-fidelity question and the "does it do what was asked" question each appear in full in the skill and in `critique.md`. The lane rule for ADR numbers is in both README "The register" and `skills.md` "Lanes". | minor | `implementa/SKILL.md` (mutation, fidelity) vs `critique.md` (same text); `progetta/SKILL.md` vs `critique.md`; `README.md:198-200` vs `skills.md:118-120` | verified | — | Keep each text in one doc, and point to it from the others. |
| 17 | **`/sre-analizza` names facts of the code,** which the checks cannot catch because they are plain words: the slices "disks, persistence, boot, Nix, memory, users and the home", and the flake input "nix-community/impermanence at the revision flake.lock pins". | minor | `sre-analizza/SKILL.md` phases 1 and 2; ADR 0100 "No fact of the code in a skill" | verified | — | Have the skill read these from `code/modules.md` and `code/flake.md` when it runs. |
| 18 | **`lead.md` and `lane.md` are described in `skills.md`, but their check runs against `critique.md`.** An edit to `lead.md` would flag `critique.md` as behind, not `skills.md`. CLAUDE.md "Where to look" does not map `.claude/settings.json` to a doc. | minor | `claude_docs/checks:762-763`; `CLAUDE.md` "Where to look", item 4 | verified | — | Add `.claude/agents/lead.md` and `lane.md` to the `behind` line of `skills.md`, and add the mapping to CLAUDE.md. |
| 19 | **Two wording slips.** The checklist says "several updates on one day"; `configurationLimit` counts boot entries, not days, and older profile generations remain until garbage collection. `/consegna`'s second block for a lane does not give the order of its steps: git does not delete a branch while a worktree has it checked out, and a squash-merged branch needs `-D`. | minor | `systemd-boot.nix:241` "Maximum number of latest generations in the boot menu"; `consegna/SKILL.md:90-92` | verified / inferred | — | Reword the checklist line. Write the steps in order: `git worktree remove`, then delete the branch. |

**Runner-up: the isolation Claude Code already enforces.** Dispatch each lane's first session with `claude --bg` from the main checkout, and let Claude move it into its own worktree under `.claude/worktrees/`. Claude Code then blocks Edit, Write and NotebookEdit on the main checkout, refuses Bash whose working directory is there, and catches git redirected into it. This holds for the session and for every subagent it starts (`agent-view.md` "How file edits are isolated"; `worktrees.md` "How Claude Code enforces isolation"). That is exactly the driver the chosen design gives up ("the rule holds by words"), and it needs no `git worktree add` from the coordinator. Its costs:
- one worktree per session, not per lane; a later skill can still run inside that worktree, unisolated, like the current design;
- the base is `origin/HEAD`, not local `main`; but the change already requires the work to be on `main` first;
- the session starts at the worktree root unless it moves; the docs leave unclear where the agent and the skills of `monados/` load from.

A trial in a scratch clone would settle it. Compared with the chosen design, which enforces nothing, it should at least be in the matrix.

**Right as it is** (each point I tried to break and could not):
- The facts of the "Switch and update" checklist section hold in the pinned nixpkgs:
  - `nixos-rebuild.8.scd:43/63/68` (`switch`, `boot`, `test`);
  - `systemd-unit-options.nix:548/573`, both defaults `true`;
  - `display-managers/generic.nix:67`, `restartIfChanged = false`;
  - `version.nix:254`, "Most users should **never** change this value";
  - `configurationLimit` in `grub.nix:634` and `systemd-boot.nix:234`.
- The home-manager facts hold at the pinned rev `e07373d…`: "would be clobbered" at `check-link-targets.sh:38`, and `backupFileExtension` at `nixos/common.nix:110`.
- Every nixpkgs path in the phase 2 table of `/sre-analizza` exists at the pin.
- `check_settings` catches each plant: agent `lane`, an extra key, a trailing comma, two objects, a missing file. It works from the repo root and from `tools/`.
- The checks catch a `reliability/` and a `plans/` report dated 2026-12-17 with no critique.
- `mise trust --help` (2026.12.6) confirms that a worktree shares the trust of the main checkout.
- These Claude Code claims hold against the docs:
  - `--agent` overrides the `agent` setting; `-n` is the short form of `--name`;
  - `initialPrompt` is prepended to the user's prompt, and commands and skills in it are processed;
  - an empty prompt leaves the system prompt unchanged;
  - a cross-session message "can't approve anything" and does not run commands;
  - a session started with `--bg` gets the permission mode a new session in that directory gets;
  - agent teams are experimental and off by default.
- The `REUSE.toml` annotation of `settings.json` and its formatting by Biome are fine.
- `/sre-analizza` stays within three subagents at the full level.
- The boundaries between `/devops-analizza`, `/security-analizza` and `/sre-analizza` agree with each other and with `skills.md` "Who owns what".

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | `cross-session-messaging.md`, "Get a notice when another session goes idle": "Idle here means the session finished a turn with nothing queued". `/lead-coordina` now keeps a `Monitor` that polls `claude agents --json --all` and prints a line when a lane changes its `state`, `blocked` included; `skills.md` "The coordinator" and the risk row of ADR 0100 say so |
| 2 | Accepted | `git -C WORKTREE diff HEAD` cannot show a write in the main checkout. `/lead-coordina` notes `git status` of the main checkout at the start and compares it on each line of the monitor, asking the user about a change in the area of a lane, since the user may write there too; it reads each untracked file of a lane |
| 3 | Accepted | Bash writes, and `worktrees.md` names `cp` and a redirect. `skills.md`, `/lead-coordina` and ADR 0100 now say the tools leave out `Edit` and `Write`, Bash could still write, the rest holds by words, and `git status` of the main checkout shows a write |
| 4 | Accepted | the plant passed before the fix. `check_register` now fails on two ADR files of one number: the same plant printed "its number is also the one of 0100-other.md" and exited 1, and the clean copy exited 0 |
| 5 | Accepted | the two rules contradicted. `claude_docs/README.md` now says an ADR on `main` is never renamed, and an ADR of a lane is a draft that takes the next free number before it merges; the rule is written once, in "The register", and `skills.md` and ADR 0099 point to it |
| 6 | Accepted | the counts reran as the critic says. ADR 0099 now carries every Rejected row of 0086, with its marks of the user, and the line on the check of the paths named; ADR 0100 carries every Rejected row of 0098 and the lines on the baseline, the limits of the reports, an open point that does not lift a verdict, `/progetta` and its goals, and `/revisiona` of the code, and the risks of 0098 that still hold |
| 7 | Accepted | reproduced in a scratch clone: `claude -p --agent lane -w lane-x … "/prova uno"` from `monados/` printed "--agent 'lane' not found", and without `--agent` the skill did not exist (section 7). "Lanes" now gives the two commands of a dispatch, without `--bg` for a session in the terminal |
| 8 | Accepted | a skill typed in `lead` runs under its tools (`sub-agents.md`). `skills.md` says a skill is started by hand with `claude --agent lane`, and `/lead-coordina` takes a typed skill as a request for it, never running it |
| 9 | Accepted | `agent-view.md`, "Dispatch defaults", and the trial `trial-lead`. `claude agents --json` has no field of the agent, but every session started in `monados/` of the main checkout without `--agent lane` is a coordinator: `/lead-coordina` tells the user when it sees another session there; "The coordinator" of `skills.md` and a risk row of ADR 0099 say so |
| 10 | Accepted | (a) `settings.md`, "Where Claude Code keeps the local file in a git repository": read at the root of the repo, in a worktree at the root of the main checkout; ADR 0099 now judges it on scope and on a new clone. (b) `claude-projects.md`, "Run a thread on your own computer"; the cells now say a thread on the PC starts at the root of its worktree, as `-w`, and the coordinator would live in claude.ai. (c) the sessions Claude Code isolates are an option of ADR 0100 and of section 3, rejected on the trial of section 7 |
| 11 | Accepted | the fix the critic offered second: ADR 0100 and section 1 now say "every skill that reviews, changes or ships the uncommitted changes", as `skills.md`, since an audit reads the tree as it is on disk; `/implementa` now reads each untracked file |
| 12 | Accepted | `$ARGUMENTS` is the focus of the audits. Each of the seven skills whose reply asks "To decide" now says, under its arguments, that the marker is no part of them |
| 13 | Accepted | both plants passed before the fix. `check_settings` now fails on a missing `lead.md` or `lane.md` and on an `initialPrompt` that names no skill, each proven on its plant. The two lines for a missing settings file stay: two faults, a doc that names a missing path and a coordinator that cannot open |
| 14 | Accepted | `CLAUDE.md` "Skills" now says the coordinator edits nothing, and sends to a lane what the file asks a session to write |
| 15 | To decide | `effort: high` was in the plan the user accepted on 2026-12-16; the field "Overrides the session effort level" (`skills.md` of Claude Code, the field `effort`), and both trial sessions ran at `xhigh`, the default of the user, so it lowers the implementing skills. Recommendation: drop it, so they run at the effort of the session, as the user set it |
| 16 | Accepted | `critique.md` now holds the mutation trial whole, its rules included, the question of fidelity and the question of a design; `/implementa` and `/progetta` point to it. The numbering of an ADR of a lane is in "The register" only |
| 17 | Accepted | the input of the flake is a fact of the code: `/sre-analizza` now reads "the upstream of the persistence, as its doc names it". The list of areas stays: `/security-analizza` names its areas so, in force under ADR 0098 (principle 13), and ADR 0100 now names a fact in plain words as a hope of its check |
| 18 | Accepted | the `behind` line of `skills.md` now covers `.claude/agents/lead.md` and `lane.md`, and `CLAUDE.md` maps `.claude/settings.json` and the agents `lead` and `lane` to `skills.md` |
| 19 | Accepted | `systemd-boot.nix`: "Maximum number of latest generations in the boot menu"; grub's text differs, so the checklist quotes systemd-boot only and speaks of updates since the last good one. `/consegna` removes the worktree before it deletes the branch |
| R | Rejected | the runner-up, the sessions Claude Code isolates. Tried in a scratch clone (section 7): a session started with `-w` from `monados/` found neither the agent `lane` nor the skill `/prova`; `--bg` from the main checkout gives each session a worktree of its own (`agent-view.md`), so the next skill of a lane would not see the last. It is in the options of ADR 0100 and of section 3, with this evidence |

### Rebuttal

None sent: no finding of gravity blocking or important was rejected. The runner-up was
settled by a trial, not by an argument.

## Sources

- `code.claude.com/docs/en/`, read with `curl` on 2026-12-16: `sub-agents.md`,
  `agent-view.md`, `cross-session-messaging.md`, `cli-reference.md`, `settings.md`,
  `agent-teams.md`, `claude-projects.md`, `worktrees.md`, `skills.md`. The permission
  mode of a dispatched session: `agent-view.md`, "Permission mode", and
  `settings.md`: `auto` takes effect only from the settings of the user, managed
  settings or a `--settings` file.
- The pinned nixpkgs, `nixos/modules/misc/version.nix`,
  `nixos/lib/systemd-unit-options.nix`,
  `nixos/modules/services/display-managers/generic.nix`,
  `pkgs/by-name/ni/nixos-rebuild-ng/nixos-rebuild.8.scd`, the bootloaders in
  `nixos/modules/system/boot/loader/`; home-manager at its pinned revision,
  `modules/files/check-link-targets.sh` and `nixos/common.nix`; all read on 2026-12-16.
- Petrović and Ivanković, "State of Mutation Testing at Google", ICSE-SEIP 2018:
  `https://research.google/pubs/state-of-mutation-testing-at-google/`, its abstract,
  read on 2026-12-16.
- `mise trust --help`, mise 2026.12.6.
