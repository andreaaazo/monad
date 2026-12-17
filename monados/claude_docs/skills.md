<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The skills

How the skills of `.claude/skills/` work together: the role of each, the flow from one
to the next, the coordinator and its lanes, what each owns, and why they are made so.
What a skill does step by step is in its `SKILL.md`, read as it is. The decision behind
them, and the setting that opens the coordinator, is ADR 0103; how a skill uses its
critic and its subagents, and at which level, is in `claude_docs/critique.md`.

Parts: `claude_docs/skills/coordinator.md`, the coordinator, its hooks and the test of
its routes; `claude_docs/skills/landing.md`, how the work of a lane reaches the user;
`claude_docs/skills/learning.md`, how the skills measure, verify and correct themselves,
and the hook of the lanes.

## The roles

Each skill acts as the role it names in a large engineering company, the best in its
field (the user decided): the bar of that role, not a persona in words.

| Skill | Role | Reads | Leaves |
| --- | --- | --- | --- |
| `/lead-coordina` | tech lead, the main session `claude` opens | the requests of the user, the lanes, the reports and diffs they leave | lanes, the skills dispatched in them, and the decisions brought to the user; no file |
| `/staff-pianifica` | staff engineer | the `README.md` against the code, every ADR in force; for the area `claude_docs`, the measure of the skills | a report of `plans/` |
| `/progetta` | principal NixOS engineer, architect | the request, the pinned sources | a report of `designs/` |
| `/revisiona` | principal reviewer | a path, a slice, a pull request, a branch, a design, or the uncommitted changes | a report of `reviews/` |
| `/implementa` | the engineer who owns the code | an agreed analysis, or the latest report of `designs/`, `reviews/`, `security/`, `reliability/`, `incidents/` | code, tests, docs, ADRs, and its report in `reviews/` |
| `/consegna` | release engineer | the uncommitted changes, the report of the implementing skill, and the latest review of the change | in a lane, its landing on `landed` and the batch in the main checkout; a commit header, a pull request body, the commands, the checks after the update |
| `/spiega` | senior engineer who explains | a file, an option or a concept | an answer in Italian, and the doc completed |
| `/devops-analizza` | principal DevOps and release engineer | the whole CI/CD, its metrics, its threats | a report of `devops/` |
| `/devops-implementa` | release engineer of the pipeline | the approved proposals of `devops/`, or the fix of the CI/CD of an incident | the CI/CD, docs, ADRs, and its report in `reviews/` |
| `/security-analizza` | principal security engineer | the threat model, the surface of each evaluated host | a report of `security/` |
| `/sre-analizza` | principal site reliability engineer, before a failure | the failure model, the evaluated hosts | a report of `reliability/` |
| `/sre-indaga` | principal site reliability engineer, after a failure | one failure: a run, an issue of a red gate, a machine, the run of a skill, or the setup of Claude Code | a postmortem in `incidents/` |

- Every skill has `disable-model-invocation: true`, so Claude never runs one in its own
  conversation. The coordinator dispatches it as the first prompt of a background
  session in a lane, when the user asks for that work (the user decided); or the user
  starts it in a session of `claude --agent lane`, in a lane or in the main checkout.
  Typed in the coordinator, it would run under the tools of `lead`, which cannot write
  its report: the coordinator takes it as a request, and dispatches it. Any other
  session names the next skill.
- The reports follow "Reports" of `claude_docs/README.md`; the implementing skills
  start from the latest one in a new session.

## The flow

- A change: `/progetta`; at the full level, its design review with `/revisiona`; then
  `/implementa`, one increment of the design at a time; at the full level, `/revisiona`
  of the code; then `/consegna`, one landing for each increment and one pull request for
  each batch. At the other levels a review runs when the user asks for one. A design
  whose latest review says "not ready" is not implemented, and a change whose latest
  review says so does not ship: the rule of the verdict is in the "Scale of gravity" of
  the checklist.
- The direction: `/staff-pianifica`, then the skill of its first increment; for the area
  `claude_docs`, named by `claude_docs/checks --due`, each proposal goes to `/progetta`.
- The CI/CD: `/devops-analizza`, then `/devops-implementa`.
- The machines: `/security-analizza` for their security and `/sre-analizza` for their
  reliability, then `/implementa`.
- A failure: `/sre-indaga`, then `/implementa`, or `/devops-implementa` when the fix is
  in the CI/CD.
- One `/implementa` takes every report of monados, so the rules of the repo live in one
  skill. `/devops-implementa` stays apart: the CI/CD has rules of its own, and lives
  outside `monados/` too.

## The coordinator

`claude` opened in `monados/` starts the agent `lead`, which runs `/lead-coordina`, the
one source of its routes, in its table of "A request". How it runs, its hooks, its gate
and the test of its routes: `claude_docs/skills/coordinator.md`.

## Lanes

A lane is one change: one branch, one worktree under the root `.claude/worktrees/`, which
the root `.gitignore` leaves out, and the sessions of its skills.

- Open, from `monados/` of the main checkout, where the coordinator runs:
  `git worktree add ../.claude/worktrees/LANE -b lane/LANE main`. The work in progress
  must be on `main` first: a lane sees only what `main` holds.
- Dispatch a skill, from the same folder:
  `env -C ../.claude/worktrees/LANE/monados claude --agent lane --bg --strict-mcp-config -n LANE-SKILL --effort EFFORT "/SKILL ARGUMENTS (started by /lead-coordina)"`.
  `--agent lane` overrides the setting (`cli-reference.md`, `--agent`), so the lane runs
  with every tool and its `Stop` hook, not as a coordinator. `--strict-mcp-config` loads
  no MCP server of the configuration (`cli-reference.md`): a lane needs none, and each
  adds its tools to every request and a surface (ADR 0118). Started inside a worktree, a
  lane edits that worktree and opens no other (`agent-view.md`, "How file edits are
  isolated"), but nothing stops it writing outside: a session is isolated only when
  started with `--worktree` or moved by `EnterWorktree` (`worktrees.md`, "How Claude
  Code enforces isolation"). So the rule holds by words, and the coordinator reads `git
  status` of the main checkout and the diff of the lane.
- Not `claude -w LANE`, nor `claude --bg` from the main checkout, though Claude Code
  isolates both: the first loads neither the agents nor the skills of `monados/`, the
  second gives each step of a lane a worktree of its own (ADR 0103, with its trial).
- Land, once its work may ship: `/consegna` commits it locally, unsigned, rebases it
  onto the local branch `landed`, checks it there, and applies the batch to the main
  checkout, a lane's one write outside its worktree (`claude_docs/skills/landing.md`).
- Close, once the checks of the pull request are green: the close block of the ship file,
  which merges it, run by the user from the main checkout; then the coordinator removes
  the sessions with `claude rm ID`.
- The tools in a lane: `nix` reads a worktree through `git+file://`, as `flake:check` and
  `test:unit` do (reproduced on 2026-12-16); mise trusts in each worktree the configs
  trusted in the main checkout (`mise trust --help`, mise 2026.12.6).
- At the end of each turn of a lane, its `Stop` hook runs `claude_docs/checks --changed`,
  blocks once on a fault of its changes, then writes the end record of the turn
  (`claude_docs/skills/learning.md`, ADRs 0112, 0113).
- A lane starts in the permission mode a new session of the user gets: auto only when
  the user set it in `~/.claude/settings.json`, never raised by the coordinator.
- One area, one lane: two lanes never touch the same slice, topic or file of
  `claude_docs/`, save the files every lane may touch, which the later landing resolves.
  A generated file is written again by `task docs` after a rebase, never merged by hand
  (principle 9).
- An ADR written in a lane is numbered as "The register" of `claude_docs/README.md`
  says.
- At most three sessions of the coordinator run at once, those it named for the user to
  start counted too, read on the board before each dispatch; a fourth request waits in
  its queue, the root `.claude/queue` (`claude_docs/skills/coordinator.md`, ADR 0114).
- A lane started by hand: the two commands above, with no `--bg` for a session in the
  terminal; or `claude attach ID` on a session the coordinator started.

## To decide

- An analysis ends with its "To decide". Started by the user, it asks each one with
  `AskUserQuestion`, at most four at once, each with its recommendation. Started by the
  coordinator, its arguments end with "(started by /lead-coordina)": it leaves them in
  its report and its reply, and the coordinator asks the user.
- A question that blocks the run before its end is asked in both cases: a lane that
  asks shows `blocked`, and the coordinator sends the user to it.

## Subagents

At most three in a run, each at effort `medium` (the user decided), as many as the level
of the run asks, by "The level of a run" of `claude_docs/critique.md`:

| Skill | Light | Normal | Full | Why |
| --- | --- | --- | --- | --- |
| `/progetta` | none | `critic` on the design | `Plan` designs the same change on its own; then `/revisiona` of the design, its two `critic` (ADR 0120) | the author does not judge its own; two designs made apart show what to argue where an option missed costs most |
| `/revisiona` | none: the reviewer alone | one `critic` with the whole checklist | two `critic`, each with one half of the checklist, as its table "The two halves" says | a reading not anchored on the reviewer's; halves where depth pays |
| `/implementa` | none | `critic` on the whole diff, docs and ADRs included, written before it runs | a general-purpose mutation trial on its tests; then `/revisiona` of the code, its two `critic` (ADR 0120) | the author does not approve its own work; a test that only its revert proved may miss the faults the change is likely to have |
| `/devops-implementa` | none | `critic` on the whole diff | the same: the checklist of `/revisiona` holds no bar of the pipeline | the author does not approve its own work |
| `/devops-analizza`, `/security-analizza`, `/sre-analizza` | never: an audit changes a judgment of the whole | an audit with a focus: `critic` on the proposals | an audit of every dimension: two `critic` as auditors, each with half of the dimensions, then `critic` on the five proposals | the last of many dimensions no longer go shallow in one context |
| `/staff-pianifica` | never: its order decides what is built next | `critic` on the plan | never: each item gets its own design and level | the author does not judge its own order |
| `/sre-indaga` | SEV 3: none | SEV 2: `critic` on the root cause | SEV 1: two general-purpose trials of hypotheses, each in its own scratch copy, then `critic` on the root cause | the cheapest tests at once where a machine waits; "cause or symptom" asked by another |
| `/consegna`, `/spiega` | none: `Agent` stays in their `disallowed-tools` | none | none | nothing to judge apart (principle 10) |
| `/lead-coordina` | no level: it runs no analysis | | | its workers are sessions; a search its sources do not answer goes to a skill |

- A skill waits for its subagents in the turn that started it, with the tool that pauses
  until they report when the session has one, since its `effort` and `disallowed-tools`
  hold only for that turn (`critique.md`, "Subagents").
- `/consegna` reads the report of the implementation, `implementation-<subject>`, which
  holds the proof of each test and the critique of its diff, so it works in a new
  session or a lane too; it stops on a finding left to decide, on a change that an
  implementing skill made with no such report, on a latest review that says "not
  ready", and on a change of monados with no review at the full level, the higher of the
  one of the report and its own; a change of the pipeline is read at its full level by
  the critic of `/devops-implementa`.

## Who owns what

- `/devops-analizza` owns the path of a change to `stable`: the pipeline, its security
  and supply chain, the dependencies, the tools of the repo, and how a release reaches
  the machines.
- `/security-analizza` owns the machines against an attacker: what runs on them, who can
  reach it, what they trust at run time (substituters, keys, what comes through
  `stable`), their secrets, their data at rest, and their rebuild after a compromise.
- `/sre-analizza` owns how a machine survives before it fails: its update from one
  generation to the next, the way back, its data and their backups, its rebuild after a
  failure, its capacity, and what tells the owner.
- `/sre-indaga` owns the response to one failure; `/staff-pianifica` the order of the
  work; `/lead-coordina` the lanes and what reaches the user.
- Each names the other when a finding belongs there, so no finding is weighed twice.

## What every skill holds

- A role and its bar; the sources read as `claude_docs/sources.md` says; and no option
  that an ADR rejected, unless its context changed.
- In each skill that proposes or judges a choice, the precedence (a choice of the user,
  then the principles, then the best practice), word for word the same but for its
  third item. `claude_docs/checks` compares them, and lists the skills that carry out
  or explain a choice made, and hold none.
- The level of its run, set at its start by `claude_docs/critique.md`, and said in its
  report and its reply.
- The line `- Cost:` of its run in its report, and in its reply when over the budget of
  its level (ADRs 0116, 0117, "The cost" of `claude_docs/skills/learning.md`).
- `disallowed-tools: WebFetch`: no summary of a page, because a read through `gh` costs
  a few hundred bytes where a summary of a subagent cost tens of thousands of tokens
  (`claude_docs/sources.md`).
- No fact of the code (the user decided): no path of a folder of the code, no host, no
  workflow file, no line number. A skill reads them from the docs when it runs, so a
  change of the code changes a doc, never a skill; `claude_docs/checks` fails on one.
- An analysis has its phases, a report, and a short reply in Italian that names the
  next skill. It takes the date and the commit of `HEAD` from the shell before it starts
  (the `!` lines), documented on `code.claude.com/docs/en/skills`, read on 2026-12-16.
- A skill sets no `effort`, which "Overrides the session effort level": it runs at the
  `--effort` of its dispatch, by the level read in the request (light `medium`, normal
  `high`, full `xhigh`, `/spiega` `medium`), or of the session the user starts; it writes
  `${CLAUDE_EFFORT}` beside its level. `/consegna` sets `medium` (ADR 0119).
- A skill that reviews, changes or ships the uncommitted changes reads all of them,
  `git diff HEAD` and each untracked file, since `git diff` alone shows neither the
  staged changes nor a new file. A skill that changes the repo verifies before it
  writes, proves each new test or check by seeing it fail without the change, has its
  diff attacked by a critic, checks after, and reports each point: done or not,
  verified or not, and how to undo it.
- A change that reaches a machine names the surface it adds, as `surface.nix` shows it
  before and after, and its rollout: `switch` or `boot`, the checks the owner runs after
  the update, and the signal to go back.
- Each choice of a report is argued as "An argued choice" of `claude_docs/README.md`.
- Each claim says how sure it is: verified, reproduced in a scratch copy, or inferred.

## The files beside the skills

Read only when a skill opens them, so they cost nothing to the others.

| File | Owner | Read by | What it holds |
| --- | --- | --- | --- |
| `.claude/skills/revisiona/checklist.md` | `/revisiona` | the critics, `/progetta`, `/implementa`, `/consegna`, `/security-analizza`, `/sre-analizza`, `/sre-indaga`, `/staff-pianifica` | the bar of a review: the two halves of its critics, doors and blast radius, the scale of gravity and the rule of the verdict, how NixOS fails, at boot and at the switch |
| `.claude/skills/devops-analizza/metrics.md` | `/devops-analizza` | itself | the metrics of the pipeline, each with its command |
| `.claude/skills/security-analizza/surface.nix` | `/security-analizza` | itself, `/revisiona`, `/implementa` | the attack surface of a host, from one `nix eval` |

- The checklist has one owner, the role that judges, and the others read it: a copy in
  each skill would drift (principle 9).
- Each fact of the checklist names its source as a file of the pinned nixpkgs, or of
  home-manager at its pinned revision, and the text to find in it, verified on
  2026-12-16. `surface.nix` runs on each host in about one second, and passes the
  linters of Nix in `task check`. Every command of `metrics.md` was run on 2026-12-16,
  with the names of the workflows read from `claude_docs/topics/release.md`.

## Names

- A skill of before keeps its Italian verb: `/progetta`, `/implementa`, `/revisiona`,
  `/consegna`, `/spiega`, `/devops-analizza`, `/devops-implementa` (the user decided).
- A new skill is `<job>-<verb>`: the English title of its job, then the Italian verb of
  what it does, as `/security-analizza`, `/sre-indaga`, `/sre-analizza`,
  `/staff-pianifica` and `/lead-coordina` (the user decided).

## How a skill changes

- A skill is added, or its structure changed, only when the user asks for it (the user
  decided).
- A skill learns what it missed (the user decided, ADRs 0103 and 0111): a fault that
  passed its gates, found by the user, CI or a machine, is recorded in the same turn,
  without being asked, by a session other than the one that erred: the coordinator
  dispatches it with its source to the lane that owns `.claude/skills/`, which writes the
  bar, the checklist or the phases, and its row of "Escapes"; a fault of CI or of a
  machine reaches `/sre-indaga` first (ADR 0070). When no lane can see the files, the
  coordinator says so, and asks the user to bring them to `main` through `/consegna`. A
  miss of `/revisiona` or of its critics that can be seeded on a fixed commit also becomes
  a case of `claude_docs/evals/`, as its README says, and an escape of the coordinator a
  case of `claude_docs/evals/lead-coordina/`: a line of the bar that nothing proves is a
  test that never failed.
- A fault its critic caught, accepted, of gravity blocking or important in the reply of
  the critic, gets a lesson in its report, applied in a batch by the lane that owns
  `.claude/skills/` (`claude_docs/skills/learning.md`, ADR 0111).
- When the bar of `/revisiona` changes (its skill, the checklist, the critic or
  `claude_docs/critique.md`), Claude names `/revisiona eval` to the user.
- A change that keeps the structure of a skill is written here and in the skill, with
  no ADR.
- A change to the coordinator (`lead.md`, its hooks, `/lead-coordina`, the setting)
  ships through its lane and its review before the user opens `claude` on it: until its
  files reach `main`, its gate routes only to `/consegna` and `/revisiona` (ADR 0103).
  The test of its routes, `claude_docs/evals/lead-coordina/`, is never run whole: the
  user judges the coordinator by using it, and a part runs only when the user asks (the
  user decided, 2026-12-16).
- A skill whose `SKILL.md` passes 500 lines, the length Claude Code advises, moves a part
  into a file beside it; `claude_docs/checks` fails past it.

## Escapes

The faults that passed every gate of a skill, found later by the detector of their
column and written by a session other than the one that erred: the counts of a critique
say how often a reader is right, the evaluation what a reviewer misses, and this what got
past them (principle 18). A row changes when a miss goes into a bar. Beside the row of
`/lead-coordina`, what its prompt hooks sent back: the lines "Stop hook feedback" and the
errors "PreToolUse:AskUserQuestion hook error" of its transcripts.

| Skill | The user | CI | A machine | The last one, with its date and the bar it changed |
| --- | --- | --- | --- | --- |
| `/lead-coordina` | 2 | 0 | 0 | 2026-12-16, about 19:30: it stayed idle while a lane had ended, since its monitor printed only a change of `state`, which still said `working` (reported by `lead`, the lane `ci`, session `0382f7dd`); its bar got the end record of a lane, the queue and the watch (ADRs 0113 to 0115). Before it, the same day: it did the work of its skills (`claude_docs/reports/incidents/2026-12-16-coordinator-did-the-work-of-its-skills.md`), and its bar got the table of routes, the cap, the gate and the two hooks. Its hooks had caught 0 |
| `/consegna` | 1 | 0 | 0 | 2026-12-17: in a lane, its close block began after a squash merge it gave no command for, so the user ran it on #100 still open and it stopped at `git diff --quiet`; its "Report" now opens that block with `gh pr merge --squash` |
| every other skill | 0 | 0 | 0 | none by 2026-12-17 |

## Open points

- For a skill that never ran on a real task, its first run is its test, and what the
  user corrects goes into its bar; `claude_docs/checks --metrics` counts the runs of each.
  `/revisiona eval` and `/revisiona eval normal` had never run by 2026-12-17.
- A trial on 2026-12-16 showed that `claude` opens `lead` with `/lead-coordina` and no
  tool that edits, and that `--agent lane` overrides the setting (section 7 of
  `claude_docs/reports/studies/2026-12-16-coordinator-and-lanes.md`); a whole skill run
  in a lane, and the notice of a lane gone idle, are proven by the first real run.
- The whole structure of the process is finished now (the user decided, 2026-12-17): after
  increment 3 of `designs/2026-12-16-landing-lanes.md`, in the lane `self-improve`, the
  design of the lane `claude-docs` is implemented in its own lane.
- The rules for the CI/CD in `/devops-implementa` (pins of actions and tools, ADRs 0027
  and 0062), facts no check reads in a skill, could move to `claude_docs/topics/ci.md`.
- A performance engineer, `/performance-analizza`, waits for the work on the kernel and
  the compiler flags of "Tailored Build" in `README.md`.
