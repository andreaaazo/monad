<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the skills learn

A part of `claude_docs/skills.md`: how the skills measure their work, what holds each
lane to the checks of its changes, and how a fault caught or missed corrects them. The
decisions are ADR 0111, how the system corrects itself and what Claude changes alone, and
ADR 0112, what holds the verification of a lane, and ADRs 0116 and 0117, the cost of each
run and the budgets (all decided by the user); the designs, their options and their
critiques are in `claude_docs/reports/designs/2026-12-16-self-improving-skills.md` and
`claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`. Each fact of
Claude Code here was read in `code.claude.com/docs/en/` on 2026-12-17, for 2.1.351.

## The terms

- A *near miss*: a fault a critic caught, accepted, of gravity blocking or important in
  the reply of the critic, which no user saw.
- An *escape*: a fault that passed every gate of the skills and was found later, by the
  user, by CI, or on a machine.
- A *lesson*: what a near miss changes beyond its work, in the column Lesson of the
  verdicts of its report, by the kinds of `claude_docs/critique.md`.
- The *ladder* of controls, after the hierarchy of controls of safety engineering
  (NIOSH, not read): a line of a bar, words; a case of an evaluation, the fault seen when
  it comes back; a fault of `claude_docs/checks` or a test, which fails on its class; a
  hook, which refuses the act; the tool taken away. Each rung costs more and holds more.

## The measure

- Each report of a skill from 2026-12-18 on names its skill, `- Skill: /<name>`, and
  follows the numbered items of the "Report" of that skill (`claude_docs/README.md`,
  "Reports"), so a script can read it. The checks hold a report to it only while the
  tree adds it against `main`: once there, it is a photo no fix may rewrite, and a fault
  on it would stand for good, so a report a lane wrote before this rule reached it
  counts under `unknown` and fails nothing.
- `claude_docs/checks --metrics` derives from the repo alone, each time, what each skill
  did: its runs and levels, the verdicts of its critiques, the gravity of what it
  accepted, read from the reply of the critic and never from a cell of the author, its
  tokens, its lessons by kind, its escapes, the lines of its `SKILL.md`; then the commits
  on `main` whose header starts `revert(<scope>): ` or `Revert "`, and how many of them a
  postmortem names by their short hash. Nothing is stored, so nothing drifts (principle
  9).
- Counts, not rates: a system that writes its own grade learns to grade well (Goodhart's
  law), and the runs are few. So it reads only what the measured run cannot bend after the
  fact: the reply of the critic kept whole, git, and the escapes written by a session
  other than the one that erred. The verdicts are still the author's; a rejection needs
  counter-evidence and a round with the critic (`claude_docs/critique.md`).
- A report before 2026-12-18 has no line `- Skill:`: it counts for the one skill the
  table of "Reports" lets write its kind, or for `unknown`, as `reviews/` and `plans/`
  of before do.

## The cost

The cost of a run is in its requests times its context, not in its output: each request
reads the whole context from the cache, and writes what is new once (the baseline of
`claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`). So each run
measures every kind of token (ADR 0116), and each level has a budget (ADR 0117).

- Each report of a skill carries `- Cost:` below `- Skill:`, the line that
  `claude_docs/checks --cost ${CLAUDE_SESSION_ID}` prints, run last, once the critique is
  written: dollars at the list price, minutes from the start of the run to its last
  record (a wait for the user included), requests, then for each model its requests,
  input, cache writes of 5 min and of 1 h, cache reads and output, the first prefix and
  the peak context of the session itself. The checks fail on a report they hold that has
  none. Web searches, $10 for 1,000 on top of the tokens (`pricing.md`), are not counted:
  no transcript records them in its usage.
- A run starts at the last user record of the session that invokes a skill,
  `<command-name>/<skill>` with the name of a folder of `.claude/skills/`, since a
  built-in command such as `/model` or `/resume` leaves the same record and starts no
  run; or at its first record when none does: a session that ran a skill before, or
  `/consegna` after `/implementa`, measures each run alone, and what a subagent did
  before that start is not counted.
- `--cost` reads `<id>.jsonl` under `projects/` of `CLAUDE_CONFIG_DIR`, or else
  `~/.claude`, and beside it `subagents/agent-*.jsonl` and the compactions of
  `subagents/model-calls/*.jsonl.record`, each request once: a `message.id` a transcript
  writes once for each content block, a `requestId` for a compaction, which the session
  itself does not record. The transcripts are no documented interface: a workaround
  (principle 8), read on the PC for Claude Code 2.1.351 on 2026-12-17; the documented
  `cost.total_cost_usd` of the status line reaches no lane run `--bg` (ADR 0116). It fails
  loud on a transcript missing or found twice, a model with no price, cache writes not
  split into 5 min and 1 h, a request in fast mode or inferred in the US only, and a cost
  of zero, each a case of its table on planted transcripts.
- The prices, in thousandths of a dollar per million tokens, live once, in `PRICES` of
  the checks: input, writes of 5 min, writes of 1 h, reads, output. Claude Opus 5.5 4000,
  5000, 8000, 200, 20000; Claude Sonnet 5.5 half of each; Claude Haiku 5.5, which the
  built-in agents of Claude Code run, 100, 125, 200, 10, 500 for a prompt up to 100,000
  tokens and 500, 625, 1000, 50, 2500 over it, the prompt being input, writes and reads
  (`platform.claude.com/docs/en/about-claude/pricing.md`, "Model pricing" and "Long
  context pricing", read on 2026-12-17). A new model gets its row there first; fast mode
  and US-only inference change the program of `--cost` too, which refuses them.
- The budgets, all kinds at the list price and minutes: light $3 and 15 min, normal $10
  and 30 min, full $20 and 60 min (the user decided, ADR 0117). They are read after the
  run, never enforced: `--max-budget-usd` and `--max-turns` work in print mode only, and a
  lane runs `--bg`. Over budget, the reply of the run says so; a level whose last five
  costed runs have a median over its budget, in dollars or minutes, is a signal.
- `/consegna` writes no report: it sums the `- Cost:` of the reports a batch adds, and
  the line of each of its own runs, into the body of the pull request
  (`claude_docs/skills/landing.md`). A trial of Claude Sonnet 5.5 on `/consegna`, whose
  gates are scripts, comes once five of its runs are measured (the user decided, ADR
  0117): `/staff-pianifica claude_docs` counts them in the bodies of the merged pull
  requests, read with `gh`, and proposes the trial; no signal of `--due` counts them.

## The signals

`claude_docs/checks --due` prints one line for each rule that asks for an act, with the
skill it asks for, and nothing when none does. The coordinator runs it at its start,
shows each line to the user, and dispatches only on a yes
(`claude_docs/skills/coordinator.md`).

| Signal | The rule | For |
| --- | --- | --- |
| a subagent gave nothing in the last five measured runs of a skill in which it ran | "Subagents" of `claude_docs/critique.md` | `/implementa`, in the lane that owns `.claude/skills/` |
| a lesson `bar:`, `case:`, `check:` or `hook:` no later report of an implementation names, as `<report path>#<row>` | "The lessons" below | the same lane, in one batch |
| a revert on `main` that no postmortem names | escapes of CI and of the machines | `/sre-indaga` |
| `/revisiona` never evaluated, or its bar changed after its last evaluation | `claude_docs/evals/README.md` | `/revisiona eval` |
| the plan of the area `claude_docs` due | "The retrospective" below | `/staff-pianifica claude_docs` |
| the median of the last five costed runs of a level over its budget, in dollars or minutes | "The cost" above | `/staff-pianifica claude_docs` |

The evaluation of `/lead-coordina` gives no signal: it runs in part only when the user
asks (the user decided, `claude_docs/skills/coordinator.md`).

## The lessons

- An accepted finding of gravity blocking or important owes a lesson; `claude_docs/checks`
  fails on a report without it, from 2026-12-18 on, at the normal and full levels.
- `bar:` only when no line of the bar covers the class, and with the case that proves it,
  or why none can be seeded: a line that nothing proves is a test that never failed
  (`claude_docs/skills.md`, "How a skill changes"). When a line covers it, the lesson is
  `held:` with that file in backticks: the skill did not follow its bar.
- A `held:` on the same file in two runs since the last plan of `claude_docs`, each an
  accepted finding and counted once a report, raises the class one rung of the ladder,
  through the plan, since words already failed there.
- `work:` is a fact of this work alone, of no class. `--metrics` prints the share of
  each kind, so a skill that writes `work:` to owe nothing shows in its counts.
- A lesson to apply stays open in its report, which never changes, until a later report
  of an implementation names it as `<report path>#<row>`; `--due` lists it until then.
- The open lessons are applied in one batch by the lane that owns `.claude/skills/`, when
  the user says yes to the coordinator, one batch at a time, at the normal level at
  least; its cost stands in its report, summed by `--metrics`. So no session edits the bar
  of a skill from the lane of another change ("One area, one lane").

## The escapes

- An escape is recorded in the turn it is found, and written by a session other than the
  one that erred: the user tells the coordinator, which dispatches in that turn the lane
  that owns `.claude/skills/`, to add the bar and its row of "Escapes" of
  `claude_docs/skills.md`, with the date, in the column of its detector; a fault of CI or
  of a machine reaches `/sre-indaga` (ADR 0070), whose postmortem names the skill that let
  it pass.
- `--metrics` reads the three numbers of each row, `--due` the latest date of its last
  cell.

## What Claude applies alone

A rule, not a judgment: every text change is reversible in git, so reversibility
separates nothing, and an author cannot judge its own change safe. What separates changes
is whether their failure is silent and how far it reaches.

| Alone, in a lane | Only on the user's yes |
| --- | --- |
| an addition to a gate inside what Claude owns: a fact of `claude_docs/`; a line of a bar from a lesson, with its source; a case of an evaluation; a new fault of `claude_docs/checks` that names the regression, escape or near miss it stops, or takes the place of one that leaves, with which the checks still print nothing on `main` and its planted case fails | removing or weakening any gate; a new skill; a structure; a hook; a setting; the levels; anything that raises the cost of each run; a choice of the user |

No check holds it: the critic of each diff reads it, by "the fidelity of its docs"
(`claude_docs/critique.md`, "The brief"), and a removed line of a bar shows in the diff.
A new fault of the checks goes in only when it prints nothing on `main`, since through the
hook of the lanes it would stop every lane; a false alarm found later is an escape of the
lane that owns `.claude/skills/`. The checks hold 2800 lines at most, and each line is
read again by each session that reads them: so a fault with no failure behind it waits
(the user decided, 2026-12-17; ADR 0118, which narrows ADR 0111). Their planted cases
are in `claude_docs/checks-cases`, which the checks source, 800 lines at most: who reads
how a check works does not need them (the user decided, 2026-12-17), and a fault one
prints ends in "a case of claude_docs/checks-cases", so `--changed` keeps it when that
file changed.

## The hook of the lanes

- `.claude/agents/lane.md` holds one `Stop` hook of type command, which runs
  `.claude/hooks/lane-stop` at the end of each turn of a lane. In a worktree under the
  root `.claude/worktrees/` it runs `claude_docs/checks --changed`: the faults whose
  line names a path the working tree changed, which need not be the file they are
  printed under, or starts with a folder that holds one, as `modules/<slice>: no doc`
  does, and each changed path whose doc, by the map of the docs behind their code, did
  not change. On one it blocks the end of the turn once, with the faults as its reason,
  and the session fixes them.
- It blocks by the JSON `{"decision": "block", "reason": ...}` on stdout and exit 0, not
  by exit 2: on a `Stop` hook, an exit 2 with blank stdout and "No such file" or "can't
  open" in stderr counts as a missing script, a non-blocking error (`hooks.md`, "Exit
  code output"), and a fault of the checks may say so.
- It passes when `stop_hook_active` is true, so it blocks once a turn; Claude Code caps
  the continuations at eight (`hooks.md`, "Stop"). It passes in the main checkout, so
  `/consegna` and `/revisiona` there are never pushed to an edit their bar forbids; in a
  lane, its reason tells a session that ships to report the fault and not fix it, since
  its critic already read the work.
- A failure of the checks blocks once too, with its message; an error of the hook itself,
  before it can read `stop_hook_active`, lets the turn end with a notice. Not
  `onFailure: block`, as on the allowlist of `lead.md`: a hook that fails before it
  reads the guard would block every stop, and the cap of eight continuations resets at
  each tool call (`hooks.md`, "Stop"), so a lane could loop; a failure of the hook shows
  only in the transcript of a lane in the background, a risk ADR 0112 accepts.
- It reads its input with `cat`, as the allowlist of the coordinator does, since the
  input comes on a socket `/dev/stdin` cannot open (`claude_docs/skills/coordinator.md`).
- A project agent's hooks run only in a folder whose trust was accepted, and a `-p`
  session does not count (`hooks.md`, "Hooks in skills and agents"); a worktree is trusted
  with its repo. About 6 s a turn, measured on this lane on 2026-12-17.
- When the checks let the turn end, the same script writes the end record of the turn
  that the coordinator reads, and none while work is in flight (ADR 0113,
  `claude_docs/skills/coordinator.md`): one script, since the hooks of one event "run in
  parallel" (`hooks.md`), and a second hook would mark as ended a turn the checks send
  back. On `stop_hook_active` the checks are skipped and the record is written, since
  that turn ends.
- `claude_docs/checks` fails when `lane.md` holds no hook or any other, when the script
  is missing, not executable, or reads `/dev/stdin`, and when it gives a wrong record,
  or none, on a table of planted inputs and a stub of the checks.

## The retrospective

- `/staff-pianifica` plans the area `claude_docs` from the measure: `--metrics`, `--due`,
  the escapes, the evaluations, the checks of the pull requests and the issues `red` read
  with `gh`, the lines "Stop hook feedback" of the transcripts, which it counts into its
  report before Claude Code deletes them after 30 days, and `/insights` or `/doctor
  prompt-audit` when the user ran them. Each of its proposals is a hypothesis for
  `/progetta`, then the user (ADR 0103).
- `--due` names it on an escape dated after the last plan, a `held:` twice on one file,
  ten measured runs since the last plan, or 25 days since it with a run after it. Before
  the first plan, "the last plan" is 2026-12-18, the first day of the measure.

## Open points

- `--changed` reuses the map of the docs behind their code, not the map of `--read` of
  the lane `claude-docs`, which does not exist yet; that lane moves both to its map.
- A topic covers each path it names, so `--changed` lists `claude_docs/README.md` for
  `claude_docs/topics/ci.md`, which says nothing of what changed: the lane answers by the
  line `In line with:` alone ("When to write what" of `claude_docs/README.md`), in
  `ci.md` and then, since each topic names another, in all six, the cycle the "Open
  points" of `claude_docs/skills/landing.md` name.
- The hook is proven on planted inputs and worktrees; that Claude Code loads it in a real
  lane, and feeds back its reason, is proven by the first turn of a lane after the merge.
- The thresholds, five runs, ten runs, 25 days, are starts, set again from the first
  data (principle 18); ten runs and five runs are not proven at their boundary. The
  budgets are starts too, set again after ten runs of each level.
- That the checks call each of their gates on the repo, and their two ceilings of lines,
  is proven by trials in a copy (`claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve.md`),
  not by a case: the planted cases run a gate, never the list that calls it.
- `--changed` drops a fault whose line names only its victim: one on `lane.md` after its
  shape changed in `claude_docs/checks`, say. The landing runs the checks whole and finds it.
- `--changed` is silent on a slice removed with `git rm`: the faults start with its docs,
  not with its folder, and the map of the docs reads `git ls-files`, which a staged
  deletion leaves. A plain `rm` is caught. Not fixed: the agreed rule keeps only the path
  a line starts with, since any folder it names would match each change of the docs.
- The N of `- Count M:` is held to no row, since it counts survivors only: a grave
  survivor numbered `**M1**`, or in a table with no Gravity beside one that has it,
  passes with no word. N plus the killed mutants would be the rows, by the template;
  no trial has followed it yet.
- A second critic with a line Critic and no line Count has no N to hold its reply to: what
  its reply holds that the checks cannot read passes with no word, unless a verdict names
  it. A lone critic with no Count fails, on its missing verdicts or on their sums.
- The pattern of the line Plan refuses the words "did not run", as agreed, not every way to
  say it: "not run, so the 3 options are of its author" still excuses a full design, and a
  true line whose first call did not run fails. No report holds either; the count in the
  form of the template, after what `Plan` gave, would close both.
- A missing `lead.md`, or a missing `/lead-coordina`, stops the checks with status 70, and
  hides every other fault, as a missing `lane.md` did: seen, not agreed, not fixed.
- `--cost` is proven on planted transcripts and on sessions of the PC; that a lane run
  `--bg` writes its transcripts where it reads is shown by the first lane under ADR 0116.
  The fault on a report with no `- Cost:` and the sums of `--metrics` are proven by a
  trial on planted reports in a copy of the repo, not by a case of the checks, which
  read the reports of the repo itself; `--due` has a case on planted runs.
