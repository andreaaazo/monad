<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of self-improving-skills, 2026-12-16

- Commit of `HEAD`: `e81ae006236b85866d7be0521a4bfe57c9af0b15`, with no uncommitted change
  in this lane. Read too, as they stood on 2026-12-16: the uncommitted work of the lane
  `skills` (`git -C .claude/worktrees/skills diff HEAD` and its untracked files) and the
  design of the lane `claude-docs`.
- Skill: `/progetta`, started by `/lead-coordina`.
- Asked: a system of skills, docs and agents that grows, corrects, heals and above all
  improves itself; that measures itself and corrects itself automatically; that adds
  skills when needed and changes the structure of the docs, the subagents and the
  workflows. Six requirements, each a hypothesis to validate (section 2).
- Constraints: ADR 0100, decided by the user: a skill is added, or its structure
  changed, only when the user asks. The lane `skills` holds, uncommitted, the fix of the
  postmortem `claude_docs/reports/incidents/2026-12-16-coordinator-did-the-work-of-its-skills.md`:
  two hooks in `.claude/agents/lead.md`, a test of the routes in
  `claude_docs/evals/lead-coordina/`, and the draft ADR 0103, by which the user lifted
  "no hooks" for those two hooks alone. The lane `claude-docs` holds an approved design of
  `claude_docs/`: one question per ADR, under 120 lines, and `claude_docs/checks --read`.
  A background session cannot write outside its worktree. Cloud sessions have no nix
  or mise. This lane writes only this design; its implementation waits for the merge of
  the lanes `skills` and `claude-docs`.

## 1. Summary

- Close the loop that is open today: every run already gets verified (tests, checks, a
  critic by level), but the verification stops at the work, and only the user's finds
  teach a skill. Make the system (1) measure itself from records it cannot bend, with
  one deterministic command, `claude_docs/checks --metrics`; (2) verify the shape of
  every report and the docs of every changed path against their source, held at the end
  of every turn of a lane by one `Stop` hook; (3) learn from what its critics catch, not
  only from what the user catches, each lesson put into the bar by the weakest control
  the evidence shows to work and raised on recurrence; (4) propose changes of structure
  through `/staff-pianifica` when the measure says one is due, each proposal a hypothesis
  for `/progetta` and the user's yes.
- It lives in `claude_docs/checks`, `claude_docs/README.md`, `claude_docs/critique.md`,
  `claude_docs/skills.md` and a new `claude_docs/skills/learning.md`,
  `.claude/agents/lane.md`, `/lead-coordina`, `/staff-pianifica`, `/progetta`,
  `/implementa` and `/devops-implementa`. Nothing reaches a machine, the ISO or the
  pipeline. Five increments, the last three after the user's answers.
- Where the idea does not hold: a system cannot add skills or change its structure by
  itself (ADR 0100, the user's, and requirement 5 itself); it cannot be the only judge of
  its own errors (a model shares the blind spots of the model it checks, and does not
  correct itself without an outside signal); it cannot "auto-improve" by optimizing its
  prompts against evaluations of 7 and 9 cases; and "safe and reversible" separates
  nothing in a repo where every change is a revert.
- Level: full, set in Phase 1 from the request and kept (section 2).

## 2. Goals

### The problem, measured

Read on `HEAD` and in the two lanes on 2026-12-16.

| Fact | Evidence | How sure |
| --- | --- | --- |
| For a fault that passed a skill, the only detector counted is the user | "Today the only detector is the user: 'Escapes' counts what the user found, and nothing counts what the system caught" (the postmortem, section 6, in the lane `skills`); the user found 7 failures of the coordinator in one hour (its section 5). CI detects faults of the code and opens an issue `red` (ADR 0070), but nothing ties that issue to the run of the skill that let the fault pass | verified |
| A skill learns only from what the user found | `claude_docs/skills.md`, "How a skill changes": "a fault it should have found, and the user found instead, goes into its bar"; no rule routes a fault the critic found | verified |
| What the critics catch is large, and goes nowhere but the work | the five critiques of 2026-12-16 hold 84 rows of verdicts, 76 accepted (a prototype parser in scratch over the claude-docs design, the postmortem and the three studies; its sums agree with each report's "Count" line); about 41 of their findings are of gravity blocking or important (4, 9, 9, 11 and 8, by `grep` of the gravity cells of each critic's reply) | reproduced |
| A measure is defined and never computed | `claude_docs/critique.md`, "The report": a subagent leaves a skill after five runs that gave nothing; `grep -n -i 'five\|metric' claude_docs/checks` finds no code that counts it, and no other script does | verified |
| The verification at the end of a turn holds by words | `monados/CLAUDE.md`: "Before you end a turn that wrote there, run `claude_docs/checks` again"; `/consegna` reports "What `task verify` and `claude_docs/checks` said" before delivery, by the words of its bar; Claude Code's own advice for a rule that must hold every time: "move the rule into a hook" (`skills.md`, "Claude stops following a skill") | verified |
| A lane ends a turn with a fault on its own change | on 2026-12-16 `claude_docs/checks` in the lane `skills` printed `claude_docs/decisions/0103-claude-docs-coordinator-held-by-routes-and-hooks.md: its critique names no report that holds one, and is not marked PENDING`, a file that lane created | reproduced |
| The shape of a report holds by words but for its critique | `claude_docs/checks` reads the "Independent critique" of a report from 2026-12-17 on (`check_critiques`); the sections of a design, a review or a postmortem, listed in the "Report" of each skill, are checked by nothing | verified |
| A doc behind its code is seen only after a commit | `check_docs_behind_code` reads `git log <base>..HEAD` (`claude_docs/checks`, `since_doc`); a lane does not commit, so a change of code without its doc shows only once the user commits it (reproduced by the critic in a scratch clone, finding 3) | reproduced |
| No proposal of structure comes from the system | `/staff-pianifica` plans the `README.md` against the code (`claude_docs/skills.md`, "The roles"); no skill reads the record of the skills | verified |
| Volume is small | 27 transcripts of the project folders of monados on the PC, 106 MB; five critiques; one escape; no lane merged yet | measured |

### The requirements, validated

| # | The user's hypothesis | Holds? | Why, with the evidence | What the design does |
| --- | --- | --- | --- | --- |
| R1 | it measures its own work | yes, with two limits | Goodhart's law (Strathern, 1997: "when a measure becomes a target, it ceases to be a good measure"): a system that writes its own grade learns to grade well. And n is small (one escape, five critiques), so a rate means little | counts, not rates; computed by a script from records the measured cannot bend: the critic's reply kept whole (its gravity), git (the reverts), the escapes recorded by a session other than the one that erred (choice 1) |
| R2 | it notices its own errors, before the user | in part | where there is an oracle (a check, a test, a seeded case, CI, a revert), yes; where only judgment can tell (did it do what was meant), a critic of the same model in a fresh context removes the anchoring, not the blind spots (`claude_docs/critique.md`, "Why"). Models "struggle to self-correct their responses without external feedback, and at times, their performance even degrades after self-correction" (Huang et al., arXiv 2310.01798, its abstract). The user stays the last detector of judgment | every oracle that exists runs, held by a mechanism; every correction cites its signal; the share caught before the user is counted, not promised (choices 1, 3, 4) |
| R3 | it verifies each output, and corrects from it | yes: the core | most of it exists: tests seen to fail, `task check`, a critic by level, `/consegna` before delivery, CI on the pull request for the long tests. What is missing: the deterministic part of a run holds by words; a doc behind its code is seen only after the commit; and the correction stops at the work, 41 findings of gravity blocking or important in one day, none routed to a bar | the shape of each report and the docs of each changed path checked; the check held by a `Stop` hook; each accepted finding of gravity blocking or important gets a lesson; the outcome after the work (CI on the pull request, the reverts, the escapes) counted (choices 1 to 4) |
| R4 | it proposes changes, a new skill included | yes, as proposals with their evidence | a proposal with no measure behind it is churn: each change to a skill costs a review and, for `/revisiona` and `/lead-coordina`, a run of their evaluation (`claude_docs/skills.md`, "How a skill changes") | `/staff-pianifica` of `claude_docs`, when `--due` says it is due (choice 6) |
| R5 | it applies alone only what is safe and reversible | the criterion does not hold as worded | in git every text change is reversible, so reversibility separates nothing; an author cannot judge its own change safe (`claude_docs/critique.md`, "Why"); and nothing is applied without the user, who commits (`monados/CLAUDE.md`). What separates changes is whether their failure is silent and how far it reaches (`claude_docs/critique.md`, the normal level for "a change of a skill … whose failure is silent") | a class set by rule, not by judgment: an addition to a gate inside what Claude owns, proven by the check or case it adds; every removal or weakening of a gate, a skill, a structure, a hook, a setting, a raise of the cost of each run waits (choice 5) |
| R6 | every idea is validated with options, evidence and a critic | yes, in proportion to risk | a full `/progetta` costs a `Plan` and a critic, 230,374 tokens for one critic alone (`claude_docs/critique.md`); "every idea" at that depth spends it on a typo. The levels already scale it, and the coordinator routes an idea to `/progetta` (ADR 0103, draft) | every proposal of the system goes the same way as an idea of the user: `/progetta` at its level, then the user; `/progetta` validates the request itself (choice 6, increment 2) |
| R0 | it grows, adds skills and changes its structure by itself | no | ADR 0100 (the user's), and ADR 0084 rejected "Skills that Claude adds, or whose structure it changes, on its own"; requirement 5 says the same. A system that rewrites its own gates with no outside anchor drifts toward what it can pass | the system proposes; the user decides; a gate never weakens without the user |

### Goals, and how to tell each one is met

| Goal | Met when |
| --- | --- |
| G1. Measured | `claude_docs/checks --metrics` prints, for each skill, its runs, levels, findings by verdict and by the critic's gravity, cost, lessons by kind, escapes by detector, and the reverts on `main`; `--due` prints the signals of the rules (a subagent at five empty runs, an open lesson, a revert with no postmortem, a plan due, an evaluation due); a fixed set of planted reports and a planted history give the expected output (T1) |
| G2. Noticed by the system | the faults caught before the user (accepted findings, catches of the hooks) and those found after (escapes, by the user, by CI, on a machine) are both counted by G1; a baseline after ten runs of skills, no target before it (principle 18) |
| G3. Every output verified | a report of a skill that lacks a section of its skill, or holds them out of order, fails `claude_docs/checks` (T2); a lane session cannot end a turn with a fault of the checks on a path it changed, or a changed path whose doc it did not change, but once (T4) |
| G4. Corrected from the evidence | each accepted finding of gravity blocking or important, by the critic's reply, has a lesson in its report (T3); a lesson to apply is open until a later report of an implementation names it, and `--due` lists it (T1) |
| G5. Proposed, never imposed | a proposal of structure exists only in a report of `plans/`, and reaches `/implementa` only through `/progetta` and the user's yes (the routes of `/lead-coordina`, ADR 0103) |

### Level

Full, by "The level of a run" of `claude_docs/critique.md`, set in Phase 1: the request
asks for a system that applies changes by itself, measures by itself and changes "the
workflows", which reads as an unattended job that writes the repo and may hold a key ("a
job of CI that writes or holds a key"); and it changes the gates that judge every later
change to the machines (the bars, the critic, the levels), whose failure is silent.
Between two levels the higher one wins. The design rejects the unattended job (choice 6)
and has no one-way door (section 7); the level is never lowered.

### Questions asked

None during the run. Started by the coordinator, the run leaves its choices in "To
decide"; none blocks the design.

## 3. Non-goals

- No skill added, and no structure changed, by the system (ADR 0100, the user decided);
  a new skill stays a proposal for the user.
- No unattended run: no cloud scheduled task, no Desktop scheduled task, no timer on the
  PC (choice 6).
- No automatic rewriting of a prompt against an evaluation (choice 4).
- Nothing of the lane `skills` redone: the hooks of `lead.md`, their rules, the allowlist
  and the test of the routes stay as they are; this design adds to `/lead-coordina` one
  command and one step (increment 3), after that lane merges.
- Nothing of the lane `claude-docs` redone: the ADRs this design asks for are of one
  question each, under 120 lines, and `--changed` reuses its map from a path to its doc.
- No check of `claude_docs/` in `task check` or CI (ADR 0099, the user decided).
- No metric of the machines: their measures are the benchmarks (ADR 0045).
- No measure of the rework of merged lanes, or of the days from an escape to its fix:
  with no lane merged and one escape they measure nothing (section 14).
- The cost of a whole session is not measured: the transcripts hold it, but they live
  only on the PC, in a format Claude Code does not document, deleted after 30 days
  (`settings-reference.md`, `cleanupPeriodDays`); the critique already records the cost
  of each subagent.

## 4. Choices

### The drivers and their weights, for every choice

| Driver | Weight | From |
| --- | --- | --- |
| D1. An oracle the measured cannot bend | 3 | requirement 2; `claude_docs/critique.md`, "Why"; Goodhart's law |
| D2. Held by a mechanism, not by words | 3 | principle 11; the postmortem ("Nothing but its words held it"); `skills.md` of Claude Code, "Claude stops following a skill" |
| D3. Measured, derived, one source | 3 | principles 18 and 9 |
| D4. Essential and cheap: lines, tokens, the user's time | 2 | principles 10 and 14 |
| D5. Consistent with the repo and the decisions of the user | 2 | principles 13 and 14; a choice of the user is a constraint |
| D6. Reversible, a small blast radius | 1 | principle 17; weighed in section 7: every choice is a two-way door, so it separates no option, and the matrices leave it out |

Each cell marks the effect against the status quo: `+` better, `0` the same, `-` worse,
with its evidence and how sure it is. For D5, `0` follows the patterns and decisions as
they are, `-` makes a new pattern or changes a decision. The score is the signed sum of
the weights; a tie is broken by the cell text, said below the matrix.

### Choice 1. What measures, and from what

| Option | D1 | D2 | D3 | D4 | D5 | Score |
| --- | --- | --- | --- | --- | --- | --- |
| Status quo: the counts sit in each report, summed by no one | `0` | `0`: the five-run rule cannot fire (verified, section 2) | `0` | `0` | `0` | 0 |
| `claude_docs/checks --metrics`: a listing mode that derives, from the repo alone, the critique of each run (its level, counts, cost, verdicts joined by number to the gravity of the critic's reply), the lessons, the rows of "Escapes", the reports of the evaluations, and from `git log` the commits on `main` of type `revert` with the postmortem that names each; `--due` prints the signals of the rules | `+`: the gravity and the findings come from the critic's reply kept whole, the escapes from the coordinator, the reverts from git; the verdicts are still the author's, but a rejection needs counter-evidence and a round with the critic (`claude_docs/critique.md`, "The verdicts"), so they bend toward admitting more (inferred) | `+`: the five-run rule and the open lessons are computed | `+`: derived, never written; the counts parse (reproduced on the five critiques of 2026-12-16) | `-`: about 150 lines of Bash in a script already linted (inferred from the parsers it reuses: `section_of`, `cells_of`, `data_rows`) | `0`: a listing mode beside `--decisions` and `--open-points` | 7 |
| A ledger file each run appends to | `-`: written by the run it grades | `+` | `-`: a second copy of the reports (principle 9) | `-` | `-`: a generated file with no check in CI (ADR 0099) | -7 |
| OpenTelemetry of Claude Code (`CLAUDE_CODE_ENABLE_TELEMETRY`, an OTLP or Prometheus exporter, `monitoring-usage.md`) | `+`: written by the harness | `+` | `+`: tokens, cost, tool decisions | `-`: a collector to run on the PC, set in the user's environment, outside the repo | `-`: depends on the machine | 5, and no measure of quality |
| A script over the transcripts in `~/.claude/projects/` | `+`: written by the harness | `+` | `+`: tokens, durations, the replies the `Stop` hooks sent back | `-`: 106 MB on 2026-12-16 (measured), deleted after `cleanupPeriodDays`, 30 days by default (`settings-reference.md`), in a format Claude Code does not document | `-`: depends on the machine | 5 |
| `/insights` (`commands.md`; `costs.md`, "Analyze your usage patterns") | `+`: an analysis by the harness of up to 200 sessions, "friction points such as misunderstood requests" | `0`: the user types it | `0`: a model's summary, not counts; every project on the PC, not per skill | `+`: native | `0`: written to `~/.claude/usage-data/`, kept 30 days | 5 |
| The CI of each pull request of a lane and the issues `red` of ADR 0070, read by `gh` in `--metrics` | `+`: written by GitHub | `+` | `+`: the outcome of the work after the PC | `-`: the network and the user's `gh` login in every run of the checks | `-`: the checks read the repo only, and run in every session | 5 |

- Why it wins: the only option that computes the rules already decided and reads only
  what the measured run cannot rewrite after the fact, at no model cost, the same on
  every machine. It loses on D4, accepted because each part replaces a sum nobody makes.
- Rejected:
  - Status quo, on D2 and D3: it would win if no rule depended on a count.
  - A ledger, on D1 and D3: it would win if the reports stopped holding their critique.
  - OpenTelemetry, on D4 and D5: it would win if the cost of a whole session became the
    question, and the user ran a collector already.
  - The transcripts, on D4 and D5: they would win if Claude Code documented their format
    and kept them. One count lives only there: the replies the `Stop` hooks sent back,
    which "Escapes" counts for `/lead-coordina` (the lane `skills`). The retrospective of
    choice 6 harvests it into its report, a photo that stays; raising
    `cleanupPeriodDays` in the user's own settings would keep more of it, a choice of the
    user's machine that the design does not depend on.
  - `/insights`, on D3: kept as an input the user may run before a retrospective,
    since it sees friction no session recorded; it would win if it reported per skill
    and in counts.
  - The CI and the issues by `gh`, on D4 and D5, for the checks: kept as an input of the
    retrospective, which runs in a lane and may read `gh` (choice 6); it would win in
    the checks if they ran only in a session that had the network.
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A report names no skill, and `--metrics` counts it under the wrong one: `reviews/` holds the reports of `/revisiona`, `/implementa` and `/devops-implementa` | each report of a skill names it in its header, `- Skill: /<name>`, from the first day of the increment; the check fails without it | T1, on a planted report with no such line |
| A report changes its count lines by hand, and the table lies | the counts are read from the verdicts row by row, and compared with the "Count" line; a mismatch is a fault | T1, on a planted report whose rows disagree with its count |
| An escape is not recorded because the session that erred does not record it | the coordinator records it, a session other than the one that erred (choice 4); a fault of CI or of a machine reaches `/sre-indaga` (ADR 0070), whose postmortem names the skill and the detector; a commit of type `revert` on `main` that no postmortem names is listed by `--due` | T1, with a planted history; the case of increment 3 in the test of the routes |
| A revert arrives under another header, so `--due` misses it | the type `revert` is in `@commitlint/config-conventional`, which `tools/commits/config/commitlint.config.mjs` extends, and a title of a pull request needs a scope there, so a revert merges as `revert(<scope>): …`; a revert written as `fix` is an escape only through the user or `/sre-indaga`: a hope | T1, on a planted `revert(audio): …` and a planted `Revert "…"` |

- Confirmation: T1.

### Choice 2. What verifies the shape of the output of a run

| Option | D1 | D2 | D3 | D4 | D5 | Score |
| --- | --- | --- | --- | --- | --- | --- |
| Status quo: the critique checked from 2026-12-17; the rest by words | `0` | `0` | `0` | `0` | `0` | 0 |
| The shape derived from the skill: each report of a skill whose "Report" names a path under `claude_docs/reports/`, from the first day of the increment, holds as `##` headings the numbered sections of that "Report", in order; an item worded "only for" or "at the … level" may be absent; the headings inside the critique, which quotes a brief, are skipped; `/implementa` and `/devops-implementa` get that numbered list too | `+`: a script, not the author | `+` | `+`: one source, the skill; seven skills number their sections today (`grep -c '^[0-9]*\. \*\*'`: 16, 12, 11, 10, 9, 8 and 8) | `-`: about 50 lines | `0`: extends `check_critiques` | 7 |
| The list of sections copied into the check | `+` | `+` | `-`: the list in two places (principle 9) | `-` | `0` | 1 |
| A prompt hook that judges each reply of a lane against its skill | `0`: a model judges a model | `+` | `-`: not deterministic | `-`: a call each turn | `-`: a hook the user did not lift | -4 |
| An agent hook that reads the report | `0` | `+` | `-` | `-`: "experimental" (`hooks.md`, "Agent-based hooks") | `-` | -4 |

- Why it wins: it verifies what a script can verify, from the skill itself, so a new
  section of a skill is checked the day it is written. What only judgment can tell stays
  with the critic of the level; the outcome after the PC is counted by choice 1.
- Rejected: the copy, on D3, would win if the skills could not be parsed; the prompt and
  agent hooks, on D1 and D3, would win if a breach of a report could be seen only by a
  model, which the critic already is.
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A report of before the rule fails | only from the first day of the increment, as `FIRST_CRITIQUED_REPORT` does today | T2, a planted report dated before |
| A correct report fails: a conditional section absent, a brief with `##` headings | the optional wording and the skipped critique, above | T2, on a planted copy of the claude-docs design dated after the rule, and a planted review that is not an `eval` |
| A skill words its sections so that the parse misses one | the check fails when a skill whose "Report" names a path under `claude_docs/reports/` yields no numbered item; `/consegna`, `/spiega` and `/lead-coordina` name none, and are out of it | T2 |

- Confirmation: T2.

### Choice 3. What holds the verification at the end of a turn

| Option | D1 | D2 | D3 | D4 | D5 | Score |
| --- | --- | --- | --- | --- | --- | --- |
| Status quo: "Before you end a turn that wrote there, run `claude_docs/checks` again" (`monados/CLAUDE.md`), and `/consegna` before delivery | `0` | `0`: words | `0` | `0` | `0` | 0 |
| One `Stop` hook of type command in `.claude/agents/lane.md`: in a worktree under `.claude/worktrees/` it runs `claude_docs/checks --changed`, the faults on the paths the working tree changed and each changed path whose doc it did not change; it blocks once, by exit 2; it passes on `stop_hook_active`, and exits 0 in the main checkout | `+`: a script | `+`: "move the rule into a hook" (`skills.md` of Claude Code); exit 2 gives the reason to Claude, which continues (`hooks.md`, "Stop decision control") | `+`: deterministic; the map from a path to its doc is the `--read` of the lane `claude-docs`, one source | `-`: a hook, a mode `--changed`, about 3.9 s a turn (measured on the checks of the lane `skills`) | `-`: the user lifted "no hooks" for the two of `lead.md` only (ADR 0103, draft) | 5 |
| The coordinator runs `claude_docs/checks --changed` in a lane's worktree at each event of that lane on its board, and sends the faults back to the lane | `+` | `0`: the words of the coordinator's bar, which it broke 8 times in an hour (the postmortem); and only while the coordinator is open | `+` | `-`: a second turn of the lane for each fault, and a command more in its allowlist | `0`: a change of the bar of `/lead-coordina`, no hook lifted | 4 |
| A `Stop` hook in the frontmatter of each skill (`hooks.md`, "Hooks in skills and agents") | `+` | `+` | `-`: the same hook in twelve places (principle 9) | `-` | `-` | -1 |
| `/goal` in each dispatch (`hooks.md`, "Stop": "a built-in shortcut for a session-scoped prompt-based Stop hook") | `0`: a prompt | `+` | `-`: a model judges | `+`: native | `0` | 2 |

- Why it wins: one place covers every session of every lane, whoever starts it, in the
  same turn and with the context of the change, for the rule that must hold every time;
  it costs seconds. It catches what nothing else catches before the commit: a changed
  path whose doc was not changed. It loses on D5, which is the user's to settle ("To
  decide" 1).
- Rejected:
  - The coordinator, on D2, is the runner-up, by one point. Its strongest case: no
    decision of the user lifted, and the check still runs by a script after each turn.
    It wins if the user says no to "To decide" 1: increment 4 then ships it instead.
  - A hook per skill, on D3, would win if one skill needed a check the others do not.
  - `/goal`, on D1 and D3, would win if the condition could not be computed.
  - The status quo, the critic's runner-up: the start of each session and `/consegna`
    catch the easy faults later and by words; the lane `skills` held a fault on its own
    file between turns on 2026-12-16 (section 2). It would win if ten runs of lanes ended
    green with no hook, which `--metrics` cannot see: so the hook, or its runner-up.
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault outside the lane, on `main` or in another session's changes, blocks every lane | it blocks only on a fault whose path the working tree changed, or the doc of a changed path; it exits 0 outside `.claude/worktrees/`, so `/consegna` and `/revisiona` in the main checkout are never pushed to an edit their bar forbids | T4, with a fault planted outside the changes, and a run in a main checkout |
| The rest of the faults reach no one: a `systemMessage` of a background lane is seen only when the user attaches to it | the faults outside a lane's changes are on `main` or in another lane, and the coordinator prints them at its start (`/lead-coordina`, "At the start", the lane `skills`) | that step, already tested by the lane `skills` |
| It loops | it blocks only when `stop_hook_active` is false; Claude Code caps the continuations at eight (`hooks.md`, "Stop") | T4 |
| It fails open, silently | an error of its own blocks once with its message | T4, with a broken checks |
| A project agent's hooks need the folder trusted; a `-p` session is never trusted (`hooks.md`, "Hooks in skills and agents") | a worktree is trusted with the root of its main checkout (`permissions.md`); the trial in a real lane, by the user, as for `lead.md` | the trial of increment 4 |
| It runs a script of the repo in every lane, so a change to the script runs everywhere | the script reads only; it is the repo's own, as every task the user runs; a new fault of the checks is added only with the proof of choice 5 | the critic of its diff |

- Confirmation: T4, and the trial.

### Choice 4. How a caught fault corrects the system

- Terms: a **near miss** is a fault the critic caught, accepted, of gravity blocking or
  important in the critic's reply, which no user saw; an **escape** is a fault that
  passed every gate of the skills and was found later, by the user, by CI, or on a
  machine. Safety reporting reads the near misses, many more than the accidents, for
  their class (inferred from about 41 near misses and one escape on 2026-12-16).
- The **ladder** of controls, after the hierarchy of controls of safety engineering
  (NIOSH, "Hierarchy of Controls", not read in this run): a line of a bar (words); a case
  of an evaluation (the fault seen when it comes back); a fault of the checks or a test
  that fails on its class; a hook that refuses the act; the tool taken away. Each rung
  costs more and holds more.

| Option | D1 | D2 | D3 | D4 | D5 | Score |
| --- | --- | --- | --- | --- | --- | --- |
| Status quo: an escape goes into the bar, in the same turn, by the session that erred | `0` | `0` | `0` | `0` | `0` | 0 |
| A lesson for each near miss and escape: the verdicts of a critique get one column, Lesson, its gravity read from the critic's reply; a lesson is `bar:`, `case:`, `check:`, `hook:`, `held:` (the bar already said it: an adherence miss) or `work:` (a fact of this work, of no class); a `held:` on the same file in two runs raises it one rung; a lesson to apply is closed when a later report of an implementation names its report and row; the open lessons are applied in one batch by the lane that owns `.claude/skills/`, when the user says yes to the coordinator | `0`: the gravity is the critic's, the kind of lesson the author's | `+`: a check fails on a near miss with no lesson; the open ones listed until closed | `+`: counted by `--metrics` | `-`: a cell a row, about 40 lines of checks, and a run of the owner lane per batch, at the normal level, 230,374 tokens for its critic alone (`claude_docs/critique.md`) | `0`: the rule of ADR 0084 widened, "one area, one lane" kept | 4 |
| Every accepted finding written into the bar of its skill | `0` | `0` | `0` | `-`: 76 lines in one day; past the 500 lines Claude Code advises for a `SKILL.md` within a week (inferred), and "longer files ... reduce adherence" (`memory.md`) | `-` | -4 |
| The retrospective classifies the near misses later, from the reports | `+`: a session other than the author writes the class | `0`: no check | `0` | `-`: a model reads every report, at 50 to 100 kB each (measured on the four of 2026-12-16) | `0` | 1 |
| Automatic rewriting of a bar against its evaluation (`/claude-api hillclimb`, `skills.md`, "Work on Claude API projects") | `-`: optimizes for the cases, 7 for `/revisiona`, 9 for the coordinator | `+` | `+` | `-`: runs on every change | `-`: a change of structure with no yes | -1 |

- Why it wins: it learns from the evidence that exists in volume, the near misses, with
  the context of the run that made them; a lesson `bar:` names the case that proves it
  or says why none can be seeded, since "a line of the bar that nothing proves is a test
  that never failed" (`claude_docs/skills.md`, "How a skill changes"); it climbs the
  ladder where words already failed, which is what the postmortem did by hand (words,
  then two hooks). It keeps "one area, one lane": no session edits the bar of a skill
  from the lane of another change, and one batch holds the area once.
- Rejected:
  - Everything into the bar, on D4, would win if a bar had no cost in adherence.
  - The retrospective alone, on D2, is the runner-up: its strongest case is D1, a
    session other than the author writes the class. It would win if the lessons of the
    authors proved wrong more often than right, which the critic of the retrospective
    samples.
  - Automatic rewriting, on D1, would win when an evaluation holds twenty or more cases
    per skill with a stable baseline (inferred; principle 18).
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The author writes `work:` to avoid a lesson | `--metrics` prints the share of each kind per skill; the critic of the retrospective samples them | T1; the counts of the first retrospective |
| The author lowers the gravity to owe no lesson | the gravity is read from the critic's reply, kept whole, never from a cell of the author | T3, a planted critique whose reply says important |
| The bars grow past their limits | a lesson `bar:` only when no line covers the class, `held:` otherwise; the checks get the limit of 500 lines of a `SKILL.md` (increment 3) | `claude_docs/checks`, limits, on a planted long `SKILL.md` |
| A lesson is lost between the lanes | it lives in its report, in git, open until named by an implementation; `--due` lists it at every start of the coordinator | T1, T3 |
| The batches compete with the user's own lanes for the cap of three sessions | one batch at a time, only when the user says yes to the coordinator; its cost recorded in its report and summed by `--metrics` | the counts of the first batch |

- Confirmation: T1, T3, and the case of increment 3 in the test of the routes.

### Choice 5. What Claude applies alone

| Option | D1 | D2 | D3 | D4 | D5 | Score |
| --- | --- | --- | --- | --- | --- | --- |
| Status quo: `claude_docs/` is Claude's; a miss goes into the bar; the rest only when the user asks (ADRs 0099, 0100) | `0` | `0` | `0` | `0` | `0` | 0 |
| "Safe and reversible", judged by the session | `-`: the author judges its own change | `0` | `0` | `+` | `-`: against ADR 0100 | -3 |
| A class by rule: Claude applies alone, in a lane, an addition to a gate inside what it owns (a fact of `claude_docs/`, a line of a bar from a lesson with its source, a case of an evaluation, a new fault of the checks with which `claude_docs/checks` still prints nothing on `main` and its planted case fails); everything else waits for the user's yes: removing or weakening any gate, a new skill, a structure, a hook, a setting, the levels, anything that raises the cost of each run, a choice of the user | `+`: a rule, not a judgment | `0`: a table of `claude_docs/skills/learning.md`, read by the critic of each diff | `0` | `0` | `0`: keeps 0099 and 0100; the five-run rule of ADR 0100 stays the user's own exception | 3 |
| Everything waits for the user | `+`: the user judges | `0` | `0` | `-`: the user approves each line of a doc, which ADR 0099 rejected | `-` | -1 |

- Why it wins: it gives requirement 5 a line a check and a reader can hold: a gate only
  grows alone, and a new fault of the checks only with the proof that it does not fire
  on `main`, since through choice 3 it would stop every lane. Weakening a gate is
  reversible in git, but silent: a fault passes later and nothing says the gate was
  loosened.
- Rejected: the session's judgment, on D1; everything to the user, on D4 and D5, would
  win if the user wanted to review `claude_docs/`, which ADR 0099 rejected.
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A change presented as an addition weakens a gate | the critic of the diff, by "the fidelity of its docs" (`claude_docs/critique.md`, "The brief"); a removed line of a bar shows in the diff | the critic; none by a check: a hope |
| A new fault of the checks fires on a correct change later | it goes in only when the checks print nothing on `main` with it; a false positive found later is an escape of the owner lane | the run of the checks on `main`, in the report of its implementation |

- Confirmation: none by a check: a rule of `claude_docs/skills/learning.md`, read by the
  critic of each diff.

### Choice 6. Who proposes a change of structure, and when

| Option | D1 | D2 | D3 | D4 | D5 | Score |
| --- | --- | --- | --- | --- | --- | --- |
| Status quo: the user notices, and asks | `0` | `0` | `0` | `0` | `0` | 0 |
| `/staff-pianifica` of the area `claude_docs`: its inputs `--metrics`, the open lessons, the escapes, the latest evaluations, the CI and the issues `red` by `gh`, the replies the `Stop` hooks sent back in the transcripts, and `/insights` or `/doctor prompt-audit` when the user ran them; its report of `plans/` ranks the proposals, each a hypothesis for `/progetta`; `--due` says when it is due | `+`: reads the counts, not a session's opinion | `+`: the signals are computed | `+` | `0`: a run when due, against the user's time today | `-`: a new area for `/staff-pianifica` | 7 |
| `/sre-analizza` with the skills as a focus | `+` | `+` | `+` | `0` | `-`: a new focus for a bar of the failure of the machines | 7 |
| A new skill, an engineer of developer productivity | `+` | `+` | `+` | `-`: a skill to keep, a kind of report, a row in each table | `-`: ADR 0100 | 5 |
| None until a baseline: ship the measure, read it, and decide then | `0` | `0` | `0` | `+`: nothing built now | `0` | 2 |
| A scheduled run: a cloud task (`routines.md`), a Desktop task, a timer on the PC, or `/loop` in the coordinator (`scheduled-tasks.md`: "session-scoped") | `0` | `+` | `0` | `-`: a cloud task has no nix, no mise and no transcript; a timer depends on the machine; a run each week reads little at a few runs a day | `-`: a skill starts when the user asks (ADR 0100) | -1 |
| The coordinator proposes changes itself | `-` | `0` | `0` | `+` | `-`: it does no work of a skill (ADR 0103) | -3 |

- Why it wins: tied with `/sre-analizza`, and the cell text breaks the tie: a staff
  engineer owns the direction of the engineering, and `/staff-pianifica` already writes
  ranked proposals of an area in `plans/` (`claude_docs/skills.md`, "The roles"), while
  `/sre-analizza` judges the failure of evaluated hosts in `reliability/`. Its trigger is
  the evidence, not the calendar. The due signals, all read from the repo: an escape
  since the last plan of `claude_docs`; a subagent at five empty runs; a lesson `held:`
  twice on one file; ten runs of skills since the last plan of `claude_docs` (a start,
  set again from the first data); 25 days since the last plan of `claude_docs` with a
  run of a skill after it, so the transcripts are read before their 30 days end; a bar
  of `/revisiona` or `/lead-coordina` changed since its last evaluation.
- The baseline, the critic's runner-up, is kept as an order: increment 5 ships after
  ten runs of skills recorded by increment 1, unless a due signal comes first.
- Rejected: `/sre-analizza`, on the tie above, would win if the skills ran on a machine;
  a new skill, on D4 and D5, would win if the plans of `claude_docs` crowded out the
  plans of the code; a schedule, on D4 and D5, would win at more than about twenty runs a
  week (inferred), the volume at which a weekly review, as the weekly operations review
  of a large company, has something to read; the coordinator, on D1 and D5.
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The system churns its own structure | each proposal is a hypothesis for `/progetta`, at its level, then the user (ADR 0103) | the routes of `/lead-coordina` |
| `--due` adds noise to every start of the coordinator | it prints only the signals that ask for an act, one line each naming the skill it asks for, nothing when none | T1 |
| `/doctor prompt-audit` cannot run in a lane | a trial in the first retrospective; if it cannot, the user types it there (`claude attach`) | that trial, written in its report |

- Confirmation: T1 for the signals; the routes of `/lead-coordina` for the path of a
  proposal.

### Choice 7. Evaluations

| Option | D1 | D2 | D3 | D4 | D5 | Score |
| --- | --- | --- | --- | --- | --- | --- |
| Status quo: `evals/revisiona/` (seven seeded faults, never run) and, in the lane `skills`, `evals/lead-coordina/` | `0` | `0` | `0` | `0` | `0` | 0 |
| Every lesson that can be seeded becomes a case of the evaluation of its skill (the rung `case:`), as `claude_docs/evals/README.md` already does for `/revisiona` | `+`: known answers | `+`: the fault seen when it comes back | `+` | `-`: a run of the evaluation when its bar changes, about an hour for `/lead-coordina`, paid by the user | `0`: the rule of ADR 0100 widened | 7 |
| An evaluation of every skill now | `+` | `+` | `+` | `-`: a run per case for skills that never ran | `0` | 7 |
| `claude plugin eval` (`plugin-evals.md`) | `+` | `+` | `+`: graders, a baseline, a cost ceiling | `-`: the skills packed as a plugin | `-`: "Personal and project Claude Code configuration files don't load", so a skill would run without `monados/CLAUDE.md`, and a granted Bash runs in a sandbox ("How runs are isolated") | 5 |
| The skill-creator plugin (`skills.md`, "Run evals with skill-creator") | `+` | `+` | `+` | `-`: a plugin from a marketplace, not pinned by a lock | `-` | 5 |

- Why it wins: tied with an evaluation of every skill, and the cell text breaks it: a
  case only where a fault came, so the corpus grows with the evidence, while cases for
  skills that never ran are speculative (principle 10) and each costs a run.
- Rejected: an evaluation of every skill would win once each skill has run five times;
  `claude plugin eval`, on D5, would win if it loaded the project's `CLAUDE.md`;
  skill-creator, on D4 and D5, would win if it could be pinned.
- Risks: a case that leaks its answer to the reviewer; mitigated as today
  (`claude_docs/evals/README.md`, "Open points"): a hope.
- Confirmation: the run of the evaluation, paid by the user, when its bar changes.

## 5. Conflicts

- Essential against Verifiable: about 250 lines of Bash in `claude_docs/checks` over the
  five increments (inferred). Verifiable wins: each part replaces a rule held by words.
- Autonomous against controlled by the user: the user wins for every change of a gate
  that weakens it, for every structure, and for every raise of the cost of a run
  (choice 5).
- Fast against strict: the `Stop` hook adds about 3.9 s to the end of each turn of a lane
  (measured on the checks of the lane `skills`). Strict wins.
- Learning against focus: each lesson can grow a bar; focus wins through the ladder, which
  climbs to a check before it adds words, and through the limit of a `SKILL.md`.

## 6. Pre-mortem

It is June 2027, and this design was undone. The three likeliest reasons:

1. The bars bloated: lessons piled up lines, adherence fell. Changed: a lesson `bar:`
   only where no line covers the class; `held:` climbs the ladder instead of adding
   words; the checks get the limit of 500 lines of a `SKILL.md`, which no check holds
   today (`grep -n 500 claude_docs/checks` finds nothing); `--metrics` prints the lines
   of each bar beside its escapes, so a bar that grows while its escapes do not fall is
   seen.
2. The `Stop` hook blocked the work: a fault on `main` held every lane, it looped, it
   pushed `/consegna` to an edit, or it missed the doc behind the code. Changed: it
   blocks only on the paths its working tree changed and their docs, once, and passes on
   `stop_hook_active`; it exits 0 in the main checkout; an error of its own is shown, not
   hidden; the trial in a real lane comes before the user relies on it.
3. Goodhart: the authors wrote `work:` for everything and lowered the gravity, the counts
   looked good, the escapes rose. Changed: the gravity is the critic's; the escapes are
   recorded by the coordinator and by `/sre-indaga`, never by the session that erred; the
   share of each kind of lesson is printed; the critic of the retrospective samples the
   lessons.

## 7. Doors and blast radius

| Choice | Door | Way back |
| --- | --- | --- |
| 1, 2, 4, 5, 6, 7 | two-way | revert the pull request; a report written in the new shape stays a photo of its date, and `--metrics` reads both shapes by date |
| 3 | two-way | revert the pull request; the hook leaves `lane.md` |

- No one-way door: no data, disk, key, `stateVersion` or `stable` is touched.
- Blast radius: every session of Claude in monados, every lane for choice 3; no host, no
  ISO, no pipeline. When it is wrong, a lane loops or stops on a fault, a lesson is lost,
  or a count lies; what tells the owner: the "Stop hook feedback" in the lane's
  transcript, `claude_docs/checks` at the start of the coordinator, and `--metrics`.

## 8. Surface

- On every host and the ISO: none.
- On the PC: one hook of Claude Code, which runs `claude_docs/checks --changed`, a script
  of the repo that reads only, at the end of each turn of a lane in a worktree; no
  network, no key, no privilege. Need: the verification of each run held by the harness
  (choice 3). Threat: a change to the script runs in every lane; held by the critic of
  its diff, by the proof of choice 5 for a new fault, and by the user's commit, as every
  task of the repo.

## 9. Host and slice

None: no host data, no slice, no role.

## 10. Tests

Nothing runs in CI (ADR 0099). The root `task check` lints the Bash of
`claude_docs/checks`. T1 to T4 run on the PC in seconds, in the scratch copy of
`/implementa`, seen red before their change and green after. T5 is a run of the
evaluation of `/lead-coordina`: about an hour, three runs at once, paid by the user
(`claude_docs/evals/lead-coordina/README.md`, the lane `skills`).

| Test | Level | What it proves | Choice |
| --- | --- | --- | --- |
| T1 | the script, on planted reports and a planted history | `--metrics` prints the expected table, the gravity from the critic's reply; `--due` the expected signals: five runs of a critic with nothing; a lesson open and one closed by a report of an implementation; counts that disagree with the rows; a report with no `- Skill:` line; a commit `revert(audio): …` with no postmortem; a plan of `claude_docs` 25 days old with a run after it | 1, 4, 6 |
| T2 | the script, on planted reports | a report missing a section of its skill, or out of order, fails; a report missing a conditional section passes; a brief with `##` headings inside the critique passes; a report dated before the rule passes; a skill whose "Report" names a path under `claude_docs/reports/` and yields no item fails | 2 |
| T3 | the script, on a planted critique | an accepted row whose finding is of gravity blocking or important in the critic's reply, with no lesson or a lesson of no known kind, fails; a long `SKILL.md` fails | 4 |
| T4 | the hook's command on planted worktrees, then a trial with `claude -p --agents` in scratch, as the lane `skills` tried its hooks | exit 2 on a fault on a changed path, and on a changed path of code whose doc did not change; exit 0 on a fault elsewhere, on `stop_hook_active`, and in a main checkout; an error of its own blocks once; in the trial the session fixes the fault and ends | 3 |
| T5 | the test of the routes of the lane `skills`, on one more case | at its start the coordinator shows the lines of `--due` and asks the user, and on a yes dispatches the batch of lessons to the lane that owns `.claude/skills/`, doing none of it | 4, 6 |
| The trial | a real lane, by the user | the hook of `lane.md` runs in a background lane of the trusted repo | 3 |

## 11. Plan

Every increment waits for the merge of the lanes `skills` and `claude-docs`, starts from
`main`, runs `claude_docs/checks` and the root `task check`, and is a pull request green
and reverted alone. Its implementation is at the normal level (a change of
`claude_docs/checks` or of a skill), the fourth at full for its hook. Increments 1 and 2
start on the user's yes to this design, which the coordinator asks for: they change the
format of the reports of seven skills and give two skills a numbered "Report", which the
user asked for in this request (requirement 3); no answer of "To decide" is needed.

1. **The measure.**
   - `claude_docs/checks`: `--metrics` and `--due` from the critiques (the gravity joined
     from the critic's reply), the rows of "Escapes", the reports of `evals`, and the
     commits of type `revert` on `main`; the line `- Skill: /<name>` in the header of a
     report of a skill, from `FIRST_SKILL_LINE`; the counts compared with the verdict
     rows; `--help`.
   - `claude_docs/README.md`: "Reports" (the line `- Skill:`), "Checks".
   - `claude_docs/critique.md`: the counts are summed by `--metrics`, which computes the
     five-run rule.
   - `claude_docs/skills.md`: "Escapes" names its detector (the user, CI, a machine).
   - Each skill that writes a report: the line `- Skill:` in its header.
   - Tests: T1. ADR: none, a two-way change of Claude's area that changes no decision.
2. **The shape of a report.**
   - `claude_docs/checks`: the sections of a report of a skill against the numbered
     items of its "Report", from `FIRST_SHAPED_REPORT`, by the rules of choice 2.
   - `/implementa`, `/devops-implementa`: the sections of their report numbered, as
     "Reports" of `claude_docs/README.md` lists them for an implementation.
   - `/progetta`, Phase 1: validate the request itself, and say which part of it does not
     hold, with its evidence (requirement 6).
   - `claude_docs/README.md`, "Checks"; `claude_docs/skills.md`.
   - Tests: T2. ADR: none.
3. **The lessons.** After "To decide" 2.
   - `claude_docs/critique.md`: the column Lesson of the verdicts, from `FIRST_LESSON`;
     the kinds of lesson; the gravity read from the reply.
   - `claude_docs/checks`: T3; the limit of 500 lines of a `SKILL.md`; `--due` lists the
     open lessons and the `held:` twice, each line naming the skill it asks for.
   - `claude_docs/skills/learning.md`, new, beside the `coordinator.md` of the lane
     `skills`: the near misses, the ladder, the closure of a lesson, the batches, the
     class of choice 5; `claude_docs/skills.md`, at 283 of 300 lines after the lane
     `skills`, points to it from "How a skill changes".
   - `claude_docs/README.md`, "When to write what": a row for a lesson.
   - `/lead-coordina`: `claude_docs/checks --due` at its start, in its `bash` fence so its
     allowlist allows it; each line shown to the user, and the skill it names
     dispatched only on a yes; its case in `claude_docs/evals/lead-coordina/` (T5), one
     run of that evaluation, paid by the user. The `Stop` hook of `lead.md` is not
     changed.
   - `monados/CLAUDE.md`, "A skill learns too": near misses too, applied by the lane that
     owns `.claude/skills/`, in the same number of lines (it is at 200 of 200 after the
     lane `skills`).
   - ADR: one, of one question: how the system corrects itself and what it changes alone
     (choices 4 and 5), "Decided by: user".
4. **The hook of the lanes.** After "To decide" 1.
   - `.claude/agents/lane.md`: the `Stop` hook of choice 3, or, on a no, its runner-up in
     `/lead-coordina`.
   - `claude_docs/checks`: `--changed`, from the working tree and the map of `--read`; the
     check of the hooks accepts this one in `lane.md`.
   - `claude_docs/skills.md` and `claude_docs/skills/coordinator.md`; `monados/CLAUDE.md`,
     the line on hooks rewritten in place.
   - Tests: T4, the trial. ADR: one, of one question: what holds the verification of a
     lane; it supersedes the rule "no hook but the two of the coordinator".
5. **The retrospective.** After "To decide" 3, and after ten runs of skills recorded by
   increment 1 or the first due signal.
   - `/staff-pianifica`: the area `claude_docs`, with the inputs of choice 6; its
     proposals each a hypothesis for `/progetta`.
   - `claude_docs/checks`: the signals of a plan due in `--due`, which the coordinator
     already shows; no change to `/lead-coordina`, so no run of its evaluation.
   - `claude_docs/skills.md`, "The roles" and "The flow".
   - Tests: T1 for the signals. ADR: none if the user takes the new area as a change
     that keeps the structure of `/staff-pianifica`; otherwise one.

## 12. Rollout

No machine is updated: no `switch`, no `boot`, nothing restarts. Each increment takes
effect for the next session that opens on `main` after its merge.

- After increments 1 to 3: `claude_docs/checks` from `monados/` prints nothing;
  `claude_docs/checks --metrics` prints a row for each skill that ran; the coordinator's
  start shows the lines of `--due`, or none.
- After increment 4: in a lane, change a file of code and not its doc, and end a turn:
  the transcript shows "Stop hook feedback" once, and the session fixes the doc.
- After increment 5: `--due` names `/staff-pianifica` when a plan is due.
- The signal to go back: a lane that loops on the hook, a fault the checks did not print
  before, or a count that disagrees with a report. Then revert that pull request alone.

## 13. To decide

1. **The hook of the lanes.** Lift "no hooks" (ADR 0099, after 0086; lifted in ADR 0103 for
   the two of `lead.md`) for one `Stop` hook of type command in `.claude/agents/lane.md`,
   which in a worktree runs `claude_docs/checks --changed` at the end of each turn and
   blocks once on a fault of a path the lane changed, or a changed path whose doc it did
   not change? Recommendation: yes. It is the one rule every session must keep every
   turn, Claude Code's own advice moves such a rule into a hook, it catches the doc behind
   its code before the commit, and it costs about 4 s a turn. On a no, increment 4 ships
   the runner-up: the coordinator runs the same check after each turn of a lane, by the
   words of its bar.
2. **How the system corrects itself, and what it changes alone.** May each near miss of
   gravity blocking or important get a lesson in its report, by the ladder; may the open
   lessons and the escapes be applied in batches by the lane that owns `.claude/skills/`,
   which the coordinator proposes from `--due` at its start and dispatches on your yes
   (one command and one step more in its bar, and a run of its evaluation); and may Claude
   apply alone only an addition to a gate inside what it owns, every removal or
   weakening, skill, structure, hook, setting or raise of cost waiting for your yes? It
   widens the rule of ADR 0100 that a miss goes into the bar "in the same turn": recorded
   in that turn, applied by the owner lane. Recommendation: yes. A no drops increment 3.
3. **The retrospective.** May `/staff-pianifica` take the area `claude_docs`, its inputs
   `--metrics` and the rest of choice 6, named by `--due` when the signals say it is due,
   after a baseline of ten runs? The alternatives: a new skill of developer productivity,
   or none until you ask. Recommendation: `/staff-pianifica`, since it adds no skill. A
   no drops increment 5, and you start a plan of `claude_docs` when you choose.

## 14. Independent design

A `Plan` subagent designed the same change on its own, at effort `medium`, in the
background, from a brief that held the request, the files to read first and the rules it
kept by words, and none of the options or choices of this report: 161,263 tokens, 46
tool calls, 6 minutes, as its completion reported them.

- Where it agreed: no new engine and no new skill; the measure derived on demand by
  `claude_docs/checks --metrics` from records in git, never stored; one `Stop` hook of type
  command in `lane.md`, waiting for the user's yes; `/staff-pianifica` of `claude_docs` as
  the retrospective; the line of requirement 5 drawn by silence and blast radius, not by
  reversibility; `claude plugin eval` rejected because the project's `CLAUDE.md` does not
  load, a cloud task because it has no nix or mise, auto memory because the user decided
  against it, an agent hook because it is experimental.
- The options it found that this report had not, each now weighed:
  - a revert on `main` with no postmortem that names it: joined to choice 1, as a signal
    of `--due`;
  - the transcripts deleted after 30 days, the only place of the count of the replies a
    `Stop` hook sent back: joined to choices 1 and 6, with the 25-day signal;
  - a line in `/progetta` to validate the request itself: joined to increment 2;
  - anything that raises the cost of each run waits for the user: joined to choice 5;
  - every line added to a bar names its case, or says why none: joined to choice 4;
  - the evidence that a model does not correct itself without an outside signal (Huang et
    al., arXiv 2310.01798), verified through the arXiv API: joined to requirement 2;
  - the rework rate of merged lanes over 14 days, after the DORA "deployment rework
    rate", and the days from an escape to its fix: not joined. With one escape and no lane
    merged by 2026-12-16 they measure nothing, and the attribution of a fix to a lane is a
    guess; they would win at about twenty merges a month (inferred);
  - raising `cleanupPeriodDays` in the user's settings, and a `SubagentStop` hook in
    `critic.md`: not joined. The first is the user's machine, which the design does not
    depend on; the second checks the critic's table, which the checks already read in the
    report, and would be one more hook.
- Where it chose otherwise, and why this report keeps its choice:

| Point | `Plan` | This report | Why |
| --- | --- | --- | --- |
| A fault caught by the system | each catch and escape a row; `/sre-indaga` writes a Correction of Error, in the manner of Amazon, with actions of class A or B; a catch of SEV 3 a row only | a near miss gets its lesson in the report of the run that made it; `/sre-indaga` for a failure | about 41 near misses in one day: a postmortem, or a row written by hand, for each costs a run or a copy (principle 9); the lesson is written where the context of the fault is, and the counts are derived |
| A revert, or an issue of a red gate, with no postmortem | a fault of `claude_docs/checks`, which the coordinator dispatches at its start | a signal of `--due`; the issues read by `gh` only in the retrospective | a revert is a fact of the history, not a fault of the docs: as a fault it would print in every session and every lane, none of which can fix it; the issues need `gh` and the network, while the checks read the repo only |
| When the `Stop` hook of the lanes runs | only when the worktree changed `claude_docs/` or `.claude/` | in every turn of a worktree, on the faults of its changed paths and the docs of its changed code | a change of code alone leaves its doc behind, which the narrower trigger skips; the cost is about 4 s a turn |
| What waits for the user | five questions, "grows" replaced by "improves at bounded size" among them | three questions; requirement R0 marked as not holding, by ADR 0100 | the limit of "To decide" is three, and R0 is already settled by a decision of the user |

## 15. Independent critique

- Level: full, because the request implies an unattended job that writes the repo, "a job
  of CI that writes or holds a key", and changes the gates of every later change, whose
  failure is silent; the higher level wins.
- Critic: `.claude/agents/critic.md`.
- Count: 17 findings: 17 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal; 0 settled later by the user for the critic. Cost: 157,851 tokens, 7 minutes,
  as the completion of the subagent reports them.
- Plan, when it ran: 9 options it found that the author did not, 0 choices it changed.

### Brief

## The work

A design report of monados, still a draft: `/home/andreaaazo/.claude/jobs/503e8022/tmp/draft.md`. It designs a system of skills, docs and agents that measures, verifies, corrects and proposes changes to itself. The repo is the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados` (commit `e81ae006236b85866d7be0521a4bfe57c9af0b15`, clean). The design builds on the uncommitted work of two other lanes, which you may read, never write: `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados` (read `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/skills diff HEAD` and its untracked files: the postmortem in `monados/claude_docs/reports/incidents/`, the draft ADR `monados/claude_docs/decisions/0103-*.md`, `monados/.claude/agents/lead.md`, `monados/.claude/hooks/`, `monados/claude_docs/evals/lead-coordina/`, `monados/claude_docs/skills/coordinator.md`) and `/home/andreaaazo/Dev/monad/.claude/worktrees/claude-docs/monados/claude_docs/reports/designs/2026-12-16-claude-docs-structure.md`. Section 15 of the draft is a placeholder for your critique, and section 14 for the comparison with an independent design: ignore both.

## The request, as the user gave it (2026-12-16)

A system of skills, docs and agents for monados that improves itself, in the user's words: it grows by itself, corrects itself, heals itself, and above all improves itself; it measures things by itself and corrects itself automatically; it adds skills when needed, changes the structure of the docs, the subagents, the workflows. The user's requirements, each a hypothesis to validate, not a decision: (1) it measures its own work; (2) it notices its own errors, without waiting for the user to find them; (3) it verifies the output of each piece of work and corrects itself from it, which the user thinks the most important part; (4) it proposes changes to skills, docs, structure, subagents and workflows, a new skill included; (5) it applies by itself only what is safe and reversible, and every change of structure waits for the user's yes; (6) every idea, the user's too, is validated meticulously, with options weighed, evidence and a critic, before it is built. The user proposes without knowing the best options: the design must validate the idea itself, and say where it does not hold. Constraints given: ADR 0100, decided by the user, adds a skill or changes its structure only when the user asks; build on the lane `skills` (a Stop hook that checks each reply of the coordinator, and a behavioral test of it) and do not duplicate it; the lane `claude-docs` holds an approved design of the structure of `claude_docs/`; a background session cannot write outside its worktree; cloud sessions lack nix and mise. This lane writes only its design now; its implementation waits for the lanes `skills` and `claude-docs`.

## The bar

Read each whole before you judge, from the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados`:
- `claude_docs/principles.md`;
- `.claude/skills/revisiona/checklist.md`;
- the ADRs in force of its area: `claude_docs/decisions/0090-argued-decisions-and-gates.md`, `0099-claude-docs-and-one-setting.md`, `0100-coordinator-lanes-and-roles.md`, and the draft 0103 of the lane `skills`;
- `claude_docs/README.md` ("Reports", "An argued choice", "When to write what"), `claude_docs/critique.md`, `claude_docs/skills.md`, `claude_docs/evals/README.md`;
- `.claude/skills/progetta/SKILL.md`, which sets what a design report must hold.
Claude Code's documentation is read at its origin: `curl -fsSL https://code.claude.com/docs/en/<page>.md | grep -n -i -C 3 'TERM'` (index: `https://code.claude.com/docs/llms.txt`), into a scratch directory of your own.

## Rules you keep by words

No `WebFetch`. No long test: no `task test:slice`, `test:host`, `test:iso`, `iso:build`, benchmark, VM or image build. Nothing written in the working tree, in any worktree, or in the repo; a trial runs in your own scratch copy made with `mktemp -d`, a couple of minutes at most.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Attack its claims, its sources, the options it missed, the rejected options dismissed without the driver they lose on, the risks without a proof, its fit with the decisions of the user and with the two lanes it builds on, its increments, and the strongest case for each runner-up.

### Reply

- What I was given: the draft design `/home/andreaaazo/.claude/jobs/503e8022/tmp/draft.md` (sections 14 and 15 ignored, as asked), the worktree at `e81ae00`, read access to the lanes `skills` and `claude-docs`, and the bar the brief names. What I was not given: the author's verdict or confidence. The brief contained neither, so I had nothing to ignore. I read the bar whole: `principles.md`, the checklist of `/revisiona`, ADRs 0099 and 0100, the draft 0103, `critique.md`, and `progetta/SKILL.md`. I read `claude_docs/README.md`, `skills.md` and `evals/README.md` only in the parts I cite. I did not read ADR 0090 in this run.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. Scratch only: `/tmp/tmp.wXx3yIdzUY` (a clone at `e81ae00` with the lane `skills` applied and committed) and `/tmp/tmp.yiABckX15J` (Claude Code docs fetched with curl). I wrote nothing in any worktree.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Choice 4 copies the critic's gravity into a column the author writes, and T3 reads that copy.** The verdict row gets a Gravity column, and T3 fails only on "an accepted row of gravity blocking or important with no lesson". The author can write `minor` and owe no lesson. Nothing compares that cell with the gravity in the critic's reply, which is kept whole. This breaks principle 9 (one fact in two places), opens the Goodhart hole the design claims to close (D1), and makes the column unnecessary: increment 1 must already read gravity from the reply to compute the five-run rule. | blocking (breaks principle 9) | draft:248, 419; `critique.md:158` (verdicts are `# \| Verdict \| Evidence`, no gravity); `critique.md:182-186` (the five-run rule depends on gravity, which today is only in the critic's reply) | verified | A check in the design that fails when the Gravity cell differs from the critic's reply |
| 2 | **A `--due` signal depends on the transcripts on the PC, a source the design itself rejected.** Choice 1 rejects the transcripts on D5 ("depends on the machine"). Choice 6 then makes "25 days … while a transcript of the coordinator holds a reply its hook sent back" a due signal, and `--due` runs in `claude_docs/checks`. The same commit would print different signals on another machine or a fresh clone. This breaks principle 6 ("Nothing depends on the environment of the machine") and the rule of `CLAUDE.md`. | blocking (for that signal) | draft:147, 159-166, 316-317 | verified | A `--due` that reads only the repo, with the harvest left to the retrospective's report |
| 3 | **The lane `Stop` hook cannot see the main class of fault it exists for.** `check_docs_behind_code` runs `git log base..HEAD`, so it sees commits only, and lanes do not commit. Its fault line names the doc, which the lane did not change, so the `git status --porcelain` filter would drop it even after a commit. Reproduced: an uncommitted change to `modules/audio/default.nix` gives no fault; after a commit it prints `claude_docs/code/modules/audio.md: 67a9e7b feat(audio): change`, while `git status --porcelain` is empty. So G3 ("every output verified") holds only for limits, SPDX, register and paths. Also, the fault `X: named by a doc, and missing` names the missing path, not the doc that names it. | important | `claude_docs/checks:976-1048, 959` (lane `skills`); scratch `/tmp/tmp.wXx3yIdzUY/repo/monados`, commands above | reproduced | A `--changed` design that maps changed code paths to their docs (the `doc_of` of the lane `claude-docs`) and diffs against the working tree |
| 4 | **The proof of the bloat mitigation does not exist.** The risk table cites "the 500 lines of a `SKILL.md` … `claude_docs/checks`, limits". `check_limits` covers only `CLAUDE.md` (200) and `claude_docs/**/*.md` (300). Nothing bounds a `SKILL.md`. Pre-mortem 1 (the likeliest failure) rests on this. | important | draft:271, 370-373; `claude_docs/checks:291-305`; `grep -n 500 claude_docs/checks` finds nothing | verified | A line of `checks` that limits `.claude/skills/*/SKILL.md` |
| 5 | **A lesson closes only "when a file of `.claude/` cites its report", which most rungs of the ladder cannot do.** A `check:` lesson lands in `claude_docs/checks`, which is Bash where principle 7 forbids comments. A `hook:` lesson lands in YAML frontmatter, also without comments. A `case:` lesson lands in `claude_docs/evals/`, which is outside `.claude/`. So the rungs the design values most either stay open forever in `--due` or force a comment that breaks principle 7. | important | draft:86, 248, 272; `principles.md:120-135` | verified | A closure rule per kind of lesson, for example a test case or ADR that names the report |
| 6 | **The shape check (choice 2) would fail correct reports.** `/revisiona` item 6 is "Eval, only for `eval`", and `/progetta` item 14 is "at the full level": both are conditional. The critique keeps the brief whole, and briefs carry `##` headings: the claude-docs report has `## The work` to `## What to return` between 15 and 16. `/consegna` has a `## Report` with no numbered item, so the design's own mitigation ("fails when a skill with a Report section yields no numbered item") fails `/consegna` on the first day. Also, "six skills" lists seven counts, and T2's "the reports of 2026-12-16 pass" proves nothing, since those reports are exempt by date. | important | `revisiona/SKILL.md` Report item 6; `progetta/SKILL.md:42`; `consegna/SKILL.md:85-101`; claude-docs design:593-724 (headings); per-skill `grep -c '^[0-9]*\. \*\*'` gives 0, 12, 0, 0, 0, 16, 8, 10, 0, 9, 11, 8 | verified | A parse rule for conditional items and embedded briefs, and `/consegna` exempted, in the design |
| 7 | **T5 is neither a test in seconds nor free.** Section 10 says each test "runs on the PC in seconds". The routes test "lasts about an hour, with three runs at once", is paid by the user, and runs red and green each time the coordinator's bar changes. Increments 3 and 5 both change it, and D4 counts none of this. Its case "the reply of 06:52:13" is not among the eight recorded replies: they come from job `7b960215`, recreated at 06:52:14. That reply lives in a transcript that is deleted after `cleanupPeriodDays`. | important | `evals/lead-coordina/README.md` "A run" and "What is here"; `ls replies/` gives 063724 to 073322, no 065213; postmortem:152-153 | verified | The 06:52:13 reply recorded in `replies/`, and the cost of T5 in the plan |
| 8 | **To decide 2 does not ask for the seventh rule, and the rule may block a reply that is now correct.** The `Stop` prompt of `lead.md` is a user decision with six rules (ADR 0103 Q10). Increment 3 adds a seventh, but To decide 2 does not name a change to that hook. The postmortem's own fix says: "when no lane can see the files, the coordinator says so … and asks the user to bring them to `main` first". The 06:52:13 reply (an escape queued for a lane after the merge) is close to that allowed behaviour. | important | draft:273, 421, 459, 505-512; 0103:189-191; postmortem action 5 | inferred | A To decide that names the hook change, and a case that tells the allowed reply from the breach |
| 9 | **The cost and the conflicts of lesson lanes are not measured.** By the design's own definition (blocking or important), 2026-12-16 had about 41 near misses, not 76: the 76 includes minor findings. Each one becomes a session in the lane that owns `.claude/skills/`, at a normal level with a critic (230,374 tokens for one critic), inside the cap of three sessions and under "one area, one lane". It competes with the user's own lanes, and with this lane, which edits `/lead-coordina`, `/staff-pianifica` and `/implementa`. D4 says only "two cells a row, and about 40 lines". This breaks principle 18. | important | draft:60, 236-238, 248; gravity counts with `grep -E '^\| [0-9]+[a-z]? \|' … \| grep -o -E '\| (blocking\|important\|minor) \|'`: 4+9+9+11+8 blocking or important; `critique.md:29`; `skills.md` "Lanes" (one area, one lane) | reproduced (counts), inferred (cost) | A batching rule and a token estimate per lesson, and how the cap is shared |
| 10 | **The hook also runs in `--agent lane` sessions of the main checkout.** `/consegna` and `/revisiona` run there and must change no tracked file. Every uncommitted path there, other sessions' included, counts as "changed". Exit 2 tells Claude to fix the fault, which pushes the session toward an edit its skill forbids, or costs one wasted continuation per turn while the fault stands. The lane `skills` today holds such a fault on a path it changed (`0103…: its critique names no report that holds one`). | important | `skills.md` "Lanes" and lines 36-38 (main-checkout route); `consegna/SKILL.md` (changes no tracked file); `claude_docs/checks` output in scratch | inferred | The hook scoped to worktrees under `.claude/worktrees/`, or exiting 0 in the main checkout |
| 11 | **Escapes found by CI or on a machine have no defined signal.** "A revert on `main`" is undefined. Commits are one header line with no body, merged by squash, so no "This reverts commit" text exists. A PR titled `Revert "…"` fails the commitlint of PR titles (no scope), so reverts arrive under arbitrary `revert(scope):` headers. Most CI escapes are forward `fix:` commits anyway. The design misses an oracle that already exists and that the measured cannot bend: the `red` issues of ADR 0070. The fact "the only detector … is the user" is false for CI for the same reason. | important | `tools/commits/config/commitlint.config.mjs:12, 52-55` (`defaultIgnores` off for PR titles, scope required); `CLAUDE.md` (single header line); ADR 0070:7, 27 | inferred | A defined revert pattern proven on a planted history, and a weighed option "red issues via `gh`" |
| 12 | **R3 (the user's most important requirement) is met by shape, not by outcome, and an option is missing.** The output of `/implementa` is a diff; its outcome oracle is CI on the lane's pull request, and later `/revisiona` and `/consegna`. No option reads them (for example `gh pr checks` on a lane event). The status quo also already runs `claude_docs/checks` at delivery (`/consegna` reports "What `task verify` and `claude_docs/checks` said"), so the fact "the verification at the end of a turn holds by words" leaves out an existing mechanism. | important | draft:62, 73, 180-203; `consegna/SKILL.md` Report, third bullet | verified (consegna), inferred (missing option) | An option weighed in choice 2 or 3 that uses the PR's CI result |
| 13 | **Choice 5 lets Claude add bar lines and checks alone, but an addition is not always safe.** Pre-mortem 1 says the likeliest failure is bars that bloat, and choice 5 lets the system grow them alone. Whether "no line covers the class" is judged by the author. A false-positive check added alone becomes a block at the end of every lane's turn through choice 3. "A gate only grows alone" does not hold for gates that block work. | important | draft:283, 286-288, 370-373 | inferred | A rule that a new check or bar line also waits for the user, or a planted false positive showing the hook passes it |
| 14 | **Increments 1 and 2 claim "No answer needed", yet they change the report format of every reporting skill, give `/implementa` and `/devops-implementa` a numbered Report section (they have no `## Report` today), and add a duty to `/progetta` Phase 1.** ADR 0100 and requirement 5 keep structure for the user's yes, and choice 5 is applied here before To decide 2 approves it. | important | draft:431-451; ADR 0100:78-80; the report-heading grep shows none in `implementa` or `devops-implementa` | inferred | The user's yes to this design counted as "asked" for these increments, said explicitly |
| 15 | **The hook's `systemMessage` in a background lane reaches no one.** The user does not watch lanes, and the coordinator reads the board's state, not hook messages. So faults outside the lane's changes are effectively dropped. | minor | draft:210, 223; `skills.md` (coordinator reads `claude agents --json --all`) | inferred | A doc line that agent view or the board shows hook `systemMessage`s |
| 16 | **2.35 s was measured on `HEAD`, but the hook ships after the lane `skills`, whose checks run the allowlist table.** Reproduced: 3.78 s wall. | minor | `time claude_docs/checks` in `/tmp/tmp.wXx3yIdzUY/repo/monados`: `3.775 total` | reproduced | — |
| 17 | **The docs it grows are at their limits.** `CLAUDE.md` is at exactly 200/200 after the lane `skills`, and increment 4 adds "the line on hooks" with no line budget. `skills.md` is at 283/300 and gets the class table, the ladder, roles and flow; no split is planned. | minor | `wc -l` in scratch: `CLAUDE.md` 200, `skills.md` 283; `CLAUDE_MD_LIMIT=200` | reproduced | — |

- Runner-up:
  - **Choice 3, no lane hook (keep the user's "no hooks").** This is the strongest of the three. The faults the hook can actually see (finding 3) are cheap and rare. They are already caught by the mandatory run of the checks at the start of every session, and by `/consegna` before anything is delivered. So the hook adds a third gate for the easy class, and still misses doc-behind-code. A coordinator that runs the lane's checks on each lane event needs no new hook and no lifted decision of the user. The design never weighs that option.
  - **Choice 4, the retrospective classifies.** A different session writes the lesson, which is stronger on D1 than the author grading its own work (findings 1 and 9). It puts no per-row burden on every run and creates no Gravity copy. The design scores both options `+` on D1, which hides this difference.
  - **Choice 6, "none until the first five runs of each skill".** With n of one escape and five critiques, the honest step under principles 18 and 10 is to ship increment 1, read a baseline, and only then decide whether a retrospective owner is needed.
- Right as it is:
  - The quote from Huang et al. matches the abstract (arXiv API, 2310.01798).
  - The 8-continuation cap is verified (`hooks.md`:2989). It resets on each tool call, which "blocks once" handles.
  - A worktree's trust uses the main checkout's root (`permissions.md`:845), so the trust mitigation holds. `--agents` hooks run untrusted (`sub-agents.md`:805), so T4's trial design is sound for the hook logic.
  - `cleanupPeriodDays`, `/insights` (not in cloud), `/doctor prompt-audit`, `claude plugin eval` not loading project config, and session-scoped `/loop` are all verified at origin.
  - The sums 84 and 76 are correct as rows (12+20+19+19+14, 12+17+18+15+14).
  - "No code computes the five-run rule" is verified: `grep -n -i 'five\|metric' claude_docs/checks` finds nothing.
  - R0 (no structure changed by the system alone) fits ADRs 0084 and 0100.
  - Rejecting prompt hill-climbing on evals of 7 and 9 cases is sound.
  - The level is full, there is no one-way door, and the design writes nothing that reaches a machine.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | rerun: `claude_docs/critique.md`, "The report", holds `\| # \| Verdict \| Evidence \|` and the five-run rule reads the gravity; `.claude/agents/critic.md:54` gives the reply its Gravity column. Fix: no Gravity column; the gravity is joined by number from the reply (choices 1, 4; T3 on a planted reply that says important) |
| 2 | Accepted | rerun: the draft's 25-day signal read the transcripts. Fix: every signal of `--due` reads the repo only; the 25-day signal counts from the last plan with a run of a skill after it, and the harvest stays in the retrospective's report (choice 6; T1) |
| 3 | Accepted | rerun: `since_doc` in `claude_docs/checks` reads `git log <base>..HEAD`, so an uncommitted change is invisible. Fix: `--changed` reads the working tree and maps each changed path to its doc with the `--read` of the lane `claude-docs`; the hook blocks on a changed path whose doc did not change (choice 3; T4) |
| 4 | Accepted | rerun: `grep -c 500 claude_docs/checks` gives 0; `check_limits` reads `CLAUDE.md` and `claude_docs/` only. Fix: increment 3 adds the limit of 500 lines of a `SKILL.md`, Claude Code's advice ("Keep `SKILL.md` under 500 lines", `skills.md`); T3 plants a long one |
| 5 | Accepted | rerun: principle 7 forbids comments in code; `claude_docs/evals/` is outside `.claude/`. Fix: a lesson to apply is closed when a later report of an implementation names its report and row, one rule for every kind (choice 4; T1) |
| 6 | Accepted | rerun: `/revisiona` item 6 "only for `eval`", `/progetta` item 14 "at the full level", `/consegna` has a "Report" with no numbered item; the seven counts 16, 12, 11, 10, 9, 8, 8. Fix: conditional items optional, the critique's headings skipped, only skills whose "Report" names a path under `claude_docs/reports/`, "seven", and T2 on planted reports dated after the rule |
| 7 | Accepted | rerun: `claude_docs/evals/lead-coordina/README.md:56` says "lasts about an hour, with three runs at once"; `ls replies/` has no 065213. Fix: T5 stated as an hour and paid; its case no longer the 06:52:13 reply; the coordinator changes once, in increment 3, so its evaluation runs once |
| 8 | Accepted | rerun: the postmortem, 06:52:13, "queues the escape for the lane `skills`, to open 'after the merge'", near the behaviour its action 5 allows. Fix: no seventh rule; the `Stop` hook of `lead.md` stays as the user decided; open lessons reach the coordinator through `--due` at its start, and "To decide" 2 names the command and step added to its bar |
| 9 | Accepted | rerun: the gravity cells of the five replies give 4, 9, 9, 11 and 8 of gravity blocking or important, 41. Fix: "about 41 near misses"; the lessons applied in one batch at a time, on the user's yes, its cost in its report and summed by `--metrics`, the critic's 230,374 tokens as the first estimate (choice 4) |
| 10 | Accepted | rerun: `claude_docs/skills.md:36-38` gives a route in the main checkout; `/consegna` changes no tracked file. Fix: the hook exits 0 outside `.claude/worktrees/` (choice 3; T4 in a main checkout) |
| 11 | Accepted | rerun: `commitlint.config.mjs` extends `@commitlint/config-conventional` and requires a scope for a title of a pull request; `git log --oneline main` holds no revert in 77 commits. Fix: a revert is a commit of type `revert`, proven on a planted history; a fault of CI reaches `/sre-indaga` by ADR 0070 and its postmortem names the detector; the issues `red` by `gh` weighed in choice 1 and read by the retrospective |
| 12 | Accepted | rerun: `/consegna`, "Report", third item. Fix: the fact names `/consegna`; R3 names CI on the pull request as the outcome oracle; the CI by `gh` weighed in choice 1, rejected for the checks on D4 and D5 and read by the retrospective (choice 6) |
| 13 | Accepted | rerun: through choice 3 a new fault of the checks would stop every lane. Fix: a new fault is added alone only when `claude_docs/checks` still prints nothing on `main` with it and its planted case fails; a bar line is bounded by the new limit (choice 5) |
| 14 | Accepted | rerun: ADR 0100, lines 74 to 80. Fix: section 11 says that increments 1 and 2 start on the user's yes to this design, which the coordinator asks for, and what they change in the skills |
| 15 | Accepted | rerun: a background session is seen when the user attaches (`claude attach`). Fix: the risk names it, and the faults outside a lane reach the coordinator's start through its run of the checks (choice 3) |
| 16 | Accepted | rerun: `claude_docs/checks` in the lane `skills` took 3.91 s. Fix: about 3.9 s, measured on the checks of the lane `skills` (choice 3, section 5) |
| 17 | Accepted | rerun: `wc -l` in the lane `skills`: `CLAUDE.md` 200, `skills.md` 283. Fix: the text of the lessons goes to a new `claude_docs/skills/learning.md`; the lines of `CLAUDE.md` are rewritten in place, none added (section 11) |

Also fixed after the critique, by the author: the scores of the matrices, which did not
equal the signed sums of their weights (choice 1 gave +14 for a sum of 7); the cells of
D5 now mark `0` for an option that follows the patterns as they are.

### Rebuttal

None: no finding was rejected.

## 16. Sources

- `code.claude.com/docs/en/`, read with `curl` on 2026-12-16, for Claude Code 2.1.348 on the
  PC: `hooks.md` ("Stop", "Hooks in skills and agents", "JSON output", "Prompt-based
  hooks", "Agent-based hooks", "SessionEnd", "Workspace trust"), `skills.md` ("Bundled
  skills", "Check your setup with `/doctor`", "Work on Claude API projects", "Find unused
  skills", "Evaluate and iterate on a skill", "Run evals with skill-creator", "Claude stops
  following a skill", "Control who invokes a skill", "Keep `SKILL.md` under 500 lines"),
  `plugin-evals.md` ("How an eval run works", "Grant tools", "How runs are isolated"),
  `commands.md` (`/insights`, `/doctor`, `/skill-doctor`), `costs.md` ("Analyze your usage
  patterns"), `memory.md` ("Audit your instruction files"), `monitoring-usage.md`,
  `claude-directory.md` ("Application data"), `settings-reference.md`
  (`cleanupPeriodDays`), `scheduled-tasks.md`, `routines.md`, the index `llms.txt`; the
  critic read `permissions.md` and `sub-agents.md` too.
- Huang et al., "Large Language Models Cannot Self-Correct Reasoning Yet", arXiv
  2310.01798, its abstract, read through the arXiv API on 2026-12-16.
- The repo at `e81ae00`: `monados/CLAUDE.md`, `claude_docs/README.md`, `overview.md`,
  `principles.md`, `sources.md`, `skills.md`, `critique.md`, `evals/README.md`,
  `claude_docs/checks`, `.claude/agents/`, `.claude/skills/`, the checklist of
  `/revisiona`, ADRs 0061, 0070, 0084, 0089, 0090, 0099 and 0100, the four studies,
  `tools/commits/config/commitlint.config.mjs`.
- The lane `skills`, uncommitted on 2026-12-16: the postmortem, the draft ADR 0103,
  `.claude/agents/lead.md`, `.claude/hooks/lead-allowlist`, `/lead-coordina`,
  `claude_docs/skills/coordinator.md`, `claude_docs/evals/lead-coordina/` (its `README.md`,
  `cases` and `replies/`), and its diff of `CLAUDE.md`, `skills.md`, `critique.md` and
  `README.md`; its `claude_docs/checks`, run there.
- The lane `claude-docs`: `claude_docs/reports/designs/2026-12-16-claude-docs-structure.md`.
- Measured on the PC on 2026-12-16: `claude_docs/checks` in 2.35 s on `HEAD` and 3.91 s in
  the lane `skills`; the transcripts of monados in `~/.claude/projects/`; the prototype
  parser of the counts and the `grep` of the gravities, in scratch.
- Not read in this run: the hierarchy of controls of NIOSH, and Strathern's wording of
  Goodhart's law; both are named as ideas, and no choice rests on their text. The
  sources of the `Plan` subagent on DORA, the Google SRE book and the AWS Correction of
  Error back only options this report did not join.
- Not verified: whether a background session can invoke `/doctor prompt-audit`; that the
  hook of a project agent runs in a background lane of a trusted repo (the lane `skills`
  leaves the same trial to the user); that `--changed` can reuse the `--read` of the lane
  `claude-docs` as it ships.
