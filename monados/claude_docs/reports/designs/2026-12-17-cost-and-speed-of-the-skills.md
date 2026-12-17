<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of cost and speed of the skills, 2026-12-17

- Skill: /progetta
- Commit read: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, with the uncommitted work of the lane `self-improve`.

## Summary

Each run writes its own output tokens and minutes, each level gets a budget that `--due` watches, the effort follows the level, and no critic reads what a two-critic `/revisiona` reads next; designs, reports and `claude_docs/checks` get a ceiling. It lives in `.claude/skills/`, `claude_docs/checks` and the docs of the skills: nothing on a machine. Level: light, the user's choice; by the rule it would be normal, below.

## Goals

- The problem, in the user's words: "bisogna ridurre assolutamente in modo imperativo i costi (tokens) ed aumentare velocità con massima precisione in output", "come le big tech".
- The baseline, measured by the coordinator on the transcripts of 2026-12-16/17 and not measured again: output tokens of the main session and its subagents, #98 1.1M in 2h40m (4 sessions), #99 240k in 26 min (2), #100 840k in 1h25m (4), this lane 766k+128k in 79 min and 568k+99k in 56 min; 3.7M for 3 pull requests, none on monadOS.
- G1, every run knows its cost: met when `claude_docs/checks` fails on a report added without its line `- Cost:`, and `--metrics` sums it by skill, level and lane.
- G2, cost and time fall: met when the median of the next five runs of each level is under its budget (C1), so `--due` names none.
- G3, precision holds: met when no escape and no revert is traced to a run under the new rules in the next ten runs (the "Escapes" of `claude_docs/skills.md`, the reverts of `--metrics`).
- The request as a hypothesis, part by part:
  - Measure every run: holds (principle 18). DORA measures each change by lead time, change fail rate and rework rate, and finds that "speed and stability are not tradeoffs" (`dora.dev/guides/dora-metrics/`).
  - Budgets per run and level: hold as targets read after the run, never as gates: `--max-budget-usd` and `--max-turns` work in "print mode only" (`cli-reference.md`), and a lane runs `--bg`.
  - A second review only when needed: holds at the full level alone, the one where an author's critic precedes a `/revisiona` of two. Its ceiling is low: subagents made 14 and 15 % of the output of this lane (128k of 894k, 99k of 667k), so the main session is the cost. The 230k of one critic in `claude_docs/critique.md` count tokens held, not output: two units, never added.
  - One increment per session: does not hold as a saving. A new session rereads the docs as input, mostly from the cache (`costs.md`, "Reduce token usage"); the measure counts output. No change.
  - Short reports and designs: hold for the minutes of whoever reads them, little for tokens: 900 lines are about 12k tokens of text (inferred, 13 a line), 2 % of a run of 568k.
  - The model of a lane: holds as a measured trial only (C2).
  - The cost of `claude_docs/checks`: holds: 1186 lines on `main`, 2356 in this lane (`wc -l`, 2026-12-17), against about 250 planned; each gate added is written, tested and reread by every later edit.
- No question asked: the user set the level and the length; the open choices are in "To decide".
- Recorded: on 2026-12-17 the user chose to ship the durable queue with finding 5 of `claude_docs/reports/reviews/2026-12-17-implementation-durable-queue.md` left open: the test of the routes is never run whole (the user decided). Its open point in `claude_docs/skills/coordinator.md` now says so.

## Non-goals

- A telemetry stack, such as OpenTelemetry and a collector: a service to run for one user (principle 10); DORA lists "Focusing on measurement at the expense of improvement" among its pitfalls.
- Fewer readers at the normal level, or a new level: there the one critic is the only reader.
- How the test of the routes treats the watch: left open by the user, above.

## Choices

Weights for every choice: precision 0.4 (rigorous, principle 11), saving of output tokens and minutes 0.35 (principle 10 and the user's directive), measured 0.15 (principle 18), no new tool 0.1 (principles 8, 10). Each saving is inferred until C1 measures it.

### C1, measure each run and budget each level (ADRs 0116, 0117)

| Option | Precision | Saving | Measured | No new tool |
| --- | --- | --- | --- | --- |
| Status quo: the critic's tokens only | unchanged | none | 85 % of the output unseen | yes |
| A line `- Cost:` in each report, from the session's own transcript, and a budget per level that `--due` reads | unchanged | none directly; it proves every other lever | yes, per run, summed per lane | yes: `jq`, pinned |
| OpenTelemetry export of Claude Code | unchanged | none | yes | no: a collector (not read in this run) |
| The coordinator measures by hand, as on 2026-12-17 | unchanged | none | once, outside the repo | yes |

- Why it wins: the one option measured, kept in the repo for `--metrics`, with no tool. The skill finds its transcript by `${CLAUDE_SESSION_ID}` (`skills.md`, verified) under `~/.claude/projects/` (seen on the PC), and its subagents' beside it (inferred).
- Budgets, output tokens of main and subagents and minutes of one run: light 100k and 15 min, normal 300k and 30 min, full 600k and 60 min, about half the baseline (#99 ran 120k and 13 min a session; the queue 667k and 56 min); starts, set again after ten runs (principle 18). Over budget, the run says so in its reply; a median over budget in five runs is a line of `--due`, for `/staff-pianifica claude_docs`.
- Rejected: the status quo, unmeasured; OpenTelemetry, a new tool, wins with a second user or fleet of sessions; by hand, no history, wins never; budgets as gates, not native for `--bg`, win if lanes move to print mode.
- Risks: the transcript is no documented interface, so this is a workaround (principle 8), recorded in `claude_docs/skills/learning.md`; `claude_docs/checks --cost` fails loud on a missing file or a zero sum, proven by a planted transcript. The turns after the report are not counted; the line says "until the report".
- Confirmation: `claude_docs/checks` fails on a report added against `main` with no `- Cost:`, and its table proves `--cost`, `--metrics` and the budget line of `--due`.

### C2, effort by the level of the run (ADR 0118)

| Option | Precision | Saving | Measured | No new tool |
| --- | --- | --- | --- | --- |
| Status quo: `effort: xhigh` in seven analyses, `xhigh` for the session (the user decided, 2026-12-16) | highest | none | no | yes |
| The coordinator dispatches with `--effort`: light `medium`, normal `high`, full `xhigh`; `/consegna` `effort: medium` | full keeps `xhigh`; normal one step lower | thinking is billed as output, "tens of thousands of tokens per request" (`costs.md`); ratio not documented | by C1, per effort | yes: `--effort` (`cli-reference.md`) |
| Sonnet for the lane, by `--model` | unknown | lower price, same tokens (`costs.md`: Sonnet "costs less than Opus, for lighter, well-scoped tasks") | no | yes |

- Why it wins: the main session is 85 % of the output, and thinking is its largest part that a setting can cut (inferred); the level that can stop a machine keeps `xhigh`. The seven `effort: xhigh` go, since the field "Overrides the session effort level" (`skills.md`); a skill writes `${CLAUDE_EFFORT}` beside its level, and a level raised above its effort is said in the reply.
- Rejected: the status quo, no saving; Sonnet, unmeasured precision, and the user counts tokens: wins as a trial on `/consegna` after C1 shows its cost.
- Risks: a fault missed at `high`; `--metrics` counts escapes by effort, and the first escape traced to a level sends it back to `xhigh`.
- Confirmation: the allowlist table of `claude_docs/checks` allows the dispatch with `--effort` only from the values of the table of `/lead-coordina`.

### C3, no duplicate work (ADRs 0119, 0120)

| Option | Precision | Saving | Measured | No new tool |
| --- | --- | --- | --- | --- |
| Status quo: at full, seven subagents a change; designs 764 to 907 lines; checks without ceiling | highest | none | no | yes |
| At full, no author's critic where `/revisiona` with two follows (`/progetta`, `/implementa`); designs 200 lines, implementation reports 150 outside their critique; `claude_docs/checks` within 2400 lines, a new fault naming the escape or near miss it stops | two independent readers stay on design and code; `Plan` and the mutation trial stay | two critics a full change; the gates added only on evidence | by C1 | yes |
| Only the ceilings | as status quo | small (Goals) | by C1 | yes |

- Why it wins: it removes duplicates, never the last reader; a gate added on evidence follows the ladder of `claude_docs/skills/learning.md`.
- Rejected: the status quo, duplicate readers; only the ceilings, small; dropping a reader at normal, a non-goal.
- Risks: a fault only the author's critic would see; `/revisiona eval` measures what the two critics find; the critic count of `--metrics` shows it.
- Confirmation: `claude_docs/checks` fails on a design or report added past its ceiling, and on checks past 2400 lines.

## Conflicts

- Fast and cheap against rigorous: rigorous wins where a machine can stop, so full keeps `xhigh` and two readers.
- Measured against essential: a `jq` run per report buys the proof of every lever (principle 18 wins).

## Pre-mortem

1. A lower effort let a fault pass: the report writes `${CLAUDE_EFFORT}`, so the escape is traced and its level goes back to `xhigh` (C2).
2. An update of Claude Code changed the transcript: `--cost` fails loud on zero; the line is fixed in one place, `claude_docs/checks`.
3. Short reports dropped what `/consegna` needs, and the rework cost more: the ceiling excludes the critique, and the rework (a fix after a landing) shows in the cost of the lane.

## Doors and blast radius

All two-way: text and Bash in git, reverted alone. No host, no ISO, no pipeline: if wrong, a run costs more or a check fails; the cost line and `--due` tell the owner.

## Surface

None: nothing reaches a machine.

## Host and slice

No host data and no slice: all in `.claude/` and `claude_docs/`.

## Tests

- `claude_docs/checks`, on the PC: planted transcripts for `--cost`; planted reports for `- Cost:`, the ceilings and the budget line of `--due`; the allowlist table for `--effort`. Each proven red without its change. Then `task check`.
- Nothing in CI: `claude_docs/` is checked on the PC only (ADR 0099).

## Plan

1. Measure and budgets (ADRs 0116, 0117): `claude_docs/checks` gets `--cost`, the fault on a missing `- Cost:`, the sums of `--metrics`, the line of `--due`; each `SKILL.md` with a "Report" its line; `/consegna` sums its lane into the body of the pull request; `claude_docs/README.md` ("Reports"), `claude_docs/skills/learning.md`, `claude_docs/skills/landing.md`.
2. Effort by level (ADR 0118, on the user's yes): seven `SKILL.md` lose `effort: xhigh`; `/consegna` gets `effort: medium`; `/lead-coordina` gets the table of levels and `--effort` in its dispatch; the allowlist; `claude_docs/skills.md`, `claude_docs/skills/coordinator.md`.
3. No duplicate work (ADRs 0119, 0120, on the user's yes): the table "Subagents" of `claude_docs/skills.md`, `/progetta` and `/implementa`; the ceilings in `claude_docs/README.md` and `claude_docs/checks`; "What Claude applies alone" of `claude_docs/skills/learning.md`.

Each increment at the normal level by the rule, a change of the skills and of `claude_docs/checks`.

## Rollout

No machine: no `switch`, no `boot`. After each landing the owner runs `claude_docs/checks`, empty, and reads `- Cost:` in the next report; the signal to go back is an escape traced to a lower effort, or a cost line of zero.

## To decide

1. C2, effort by level, changing your `xhigh` of 2026-12-16: light `medium`, normal `high`, full `xhigh`, `/consegna` `medium`. Recommended: yes.
2. C3, at full, no author's critic before a `/revisiona` of two, and a new fault of the checks only on an escape or near miss (it narrows ADR 0111). Recommended: yes.
3. C1 and C3, the numbers: budgets 100k/15 min, 300k/30 min, 600k/60 min; designs 200 lines, implementation reports 150, checks 2400. Recommended: yes, as starts.

## Independent critique

- Level: light, the user's choice in the arguments; by "The level of a run" of `claude_docs/critique.md` the change it plans would be normal, a change of the skills and of `claude_docs/checks`. No subagent ran.

## Sources

- `code.claude.com/docs/en/costs.md` ("Choose the right model", "Adjust extended thinking", "Write specific prompts"), `skills.md` (the fields `model`, `effort`, `${CLAUDE_SESSION_ID}`, `${CLAUDE_EFFORT}`), `sub-agents.md` (`model`, `effort`, `maxTurns`), `cli-reference.md` (`--effort`, `--model`, `--max-budget-usd`, `--max-turns`): read with `curl` and `grep` on 2026-12-17.
- `dora.dev/guides/dora-metrics/`, the five metrics, "speed and stability are not tradeoffs", the pitfalls: read on 2026-12-17. Sadowski et al., "Modern Code Review: A Case Study at Google", ICSE-SEIP 2018: only its abstract, "lightweight, tool-based code review" over 9 million changes, on `research.google`, 2026-12-17.
- The repo at the commit above: `claude_docs/critique.md`, `claude_docs/skills.md`, `claude_docs/skills/learning.md`, `claude_docs/README.md`, `claude_docs/principles.md`, the checklist of `/revisiona`, the frontmatter of the skills (`grep`), the line counts (`wc -l`).
- Not verified: the layout of a subagent's transcript, the ratio of thinking tokens between efforts, the numbers of the body of the Google paper, OpenTelemetry of Claude Code.
