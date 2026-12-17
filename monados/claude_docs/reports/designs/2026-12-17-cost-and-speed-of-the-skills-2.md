<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of cost and speed of the skills, 2026-12-17

- Skill: /progetta
- Commit read: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, with the uncommitted work of the lane `self-improve`.

## Summary

It replaces `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills.md`, whose numbers counted output about twice. The cost is in requests times context, not in output. Each run measures every kind of token, priced by the official list. Runs cut requests and context: one session per increment, only the lines needed read, no MCP servers in a lane, short designs. The effort and the critics follow the level. It lives in `.claude/skills/`, `claude_docs/checks` and the docs of the skills, nothing on a machine. Level: light, the user's choice; by the rule it would be normal, as each increment it plans, a change of the skills and of `claude_docs/checks`.

## Goals

- The problem, in the user's words: "bisogna ridurre assolutamente in modo imperativo i costi (tokens) ed aumentare velocità con massima precisione in output", "come le big tech".
- The baseline, recounted by the coordinator at 06:25 with each `message.id` once: 13 lane sessions from 2026-12-16 22:21 to 2026-12-17 06:20, main and subagents, made 1.70M output, 5.75M cache writes, 255.3M cache reads and 3k uncached input; not measured again. Priced at the list of Claude Opus 5.5 (`pricing.md`, lines 15, 23, 42, 147 to 149), taking the writes as 1 h:

  | Kind | Price per MTok | Against input | Volume | Cost | Share |
  | --- | --- | --- | --- | --- | --- |
  | Output | $20 | 5x | 1.70M | $34.0 | 26 % |
  | Cache write, 1 h | $8 | 2x | 5.75M | $46.0 | 35 % |
  | Cache read | $0.20 | 0.05x | 255.3M | $51.1 | 39 % |
  | Input | $4 | 1x | 3k | $0.01 | 0 % |

  At the 5 min write ($5) the shares would be 30, 25 and 45 %; the measure splits the two. Per session, output and reads: self-improve increments 1 to 5 380k and 63.1M, the queue 287k and 38.3M, the landing 213k and 29.5M, review of #98 170k and 27.6M, implementation of #98 169k and 35.6M, this design 35k and 2.7M.
- What drives it: each request reads the whole context from the cache, and writes what is new once. So reads grow with requests times context, and context grows within a session. Each file read stays in every later request: a design of 82 KB, about 20k tokens (inferred, 4 bytes a token), read at the start of a session of 300 requests is 6M reads.
- G1, every run knows its cost: met when `claude_docs/checks` fails on a report added without `- Cost:`, and its planted transcript, one `message.id` on two content blocks, counts once.
- G2, cost and time fall: met when the median of the next five runs of each level is under its budget (C1).
- G3, precision holds: met when no escape and no revert is traced to a run under the new rules in the next ten runs (the "Escapes" of `claude_docs/skills.md`, the reverts of `--metrics`).
- The request, part by part, on these numbers:
  - Measure every run: holds, every kind, by price, each `message.id` once (principle 18; DORA measures each change, and finds "speed and stability are not tradeoffs", `dora.dev/guides/dora-metrics/`).
  - Budgets: hold as targets read after the run: `--max-budget-usd` and `--max-turns` work in "print mode only" (`cli-reference.md`), and a lane runs `--bg`.
  - One session per increment: now holds. Reads within a session grow with the square of its requests, so five increments in one session read more than five sessions that each start from the docs (inferred; C1 proves it).
  - Short docs and designs: now hold, for what a session reads, times its remaining requests.
  - A second review only when needed: holds at full only; a critic is a session of its own, its cost in C1.
  - Fewer tool calls: holds: each request reads the whole context. "Lower effort also means fewer and terser tool calls" (`effort.md`, line 267).
  - The model of a lane: Claude Sonnet 5.5 costs half on every kind (`pricing.md`, line 31); a trial only (C3).
  - The cost of `claude_docs/checks`: holds: 2356 lines, 87 KB, about 22k tokens a whole read (`wc`), against about 250 planned.
- Recorded: on 2026-12-17 the user chose to ship the durable queue with finding 5 of `claude_docs/reports/reviews/2026-12-17-implementation-durable-queue.md` left open: the test of the routes is never run whole (the user decided), in the open points of `claude_docs/skills/coordinator.md`.

## Non-goals

- A telemetry stack: a collector to run (principle 10); DORA warns of "Focusing on measurement at the expense of improvement".
- Compaction as a lever: `/compact` "reads the conversation it summarizes" (`costs.md`), and drops detail a run needs.
- A new agent, such as an `Explore` on a cheaper model (`sub-agents.md`): only when the user asks (`monados/CLAUDE.md`); it wins when C1 shows the inventory of a skill as its main cost.
- Fewer readers at the normal level, or the test of the routes (above).

## Choices

Weights for every choice: precision 0.4 (rigorous, principle 11), saving at list price and in minutes 0.35 (principle 10, the user's directive), measured 0.15 (principle 18), no new tool 0.1 (principles 8, 10). Every saving is inferred until C1 measures it. Doors: all two-way.

### C1, measure every kind and budget each level (ADRs 0116, 0117)

| Option | Precision | Saving | Measured | No new tool |
| --- | --- | --- | --- | --- |
| Status quo: the critic's tokens only | unchanged | none | no | yes |
| `- Cost:` in each report: each kind, requests, first prefix, peak context, model, minutes and dollars at list price, each `message.id` once | unchanged | none directly; it proves each lever | yes | yes: `jq`, pinned |
| Output only, as the first design | unchanged | none | a quarter of the cost | yes |
| The coordinator by hand, as at 06:25 | unchanged | none | once, outside the repo | yes |

- Why it wins: the only option that sees every kind, in the repo for `--metrics`. The skill finds its transcript by `${CLAUDE_SESSION_ID}` (`skills.md`) under `~/.claude/projects/` (seen on the PC), its subagents beside it (inferred).
- Budgets per run, all kinds at list price, and minutes: light $3 and 15, normal $10 and 30, full $20 and 60; about half the baseline (inferred: the queue ran $13.4 in output and reads alone). Starts, set again after ten runs. Over budget, the reply says so; a median over in five runs is a line of `--due`.
- Rejected: the status quo; output only, blind to 74 %; by hand, no history; OpenTelemetry, a collector, wins with a second user.
- Risks: the transcript is no documented interface, a workaround (principle 8) recorded in `claude_docs/skills/learning.md`; `--cost` fails loud on a missing file or a zero sum. The coordinator's double count comes back: the planted case of G1. The prices live once, in `claude_docs/checks`, with their source.
- Confirmation: `claude_docs/checks` fails on a report added with no `- Cost:`, and its table proves `--cost`, the dollars and the line of `--due`.

### C2, fewer requests and less context (ADR 0118)

| Option | Precision | Saving | Measured | No new tool |
| --- | --- | --- | --- | --- |
| Status quo: increments chained in one session, whole files read, the user's MCP servers in each lane | unchanged | none | no | yes |
| One session per increment; only the lines needed of a repo file; independent calls in one message; `--strict-mcp-config` at dispatch; designs 200 lines, implementation reports 150 outside their critique; checks 2400 lines, a new fault only on an escape or near miss | each session holds less; nothing read is dropped, only read later | the quadratic part of the reads, the files carried, the base of each request | by C1: requests, prefix, peak | yes |
| Ceilings only | unchanged | the files carried only | by C1 | yes |

- Why it wins: it cuts both factors of the reads, requests and context, without a reader less. `--strict-mcp-config` skips "the MCP servers configured in places such as `.mcp.json`, `~/.claude.json`, or a plugin" (`cli-reference.md`), so a lane also loses surface (principle 16).
- Rejected: the status quo; ceilings only, one factor of two.
- Risks: each new session rereads its docs and writes its base again; if C1 shows the cost of an increment rising, the rule goes back. Whether the claude.ai connectors count as configured servers is not documented: the first lane shows it.
- Confirmation: the allowlist table of `claude_docs/checks` allows the dispatch only with `--strict-mcp-config`; the checks fail past a ceiling.

### C3, effort and critics by level (ADRs 0119, 0120)

| Option | Precision | Saving | Measured | No new tool |
| --- | --- | --- | --- | --- |
| Status quo: `xhigh` everywhere (the user decided, 2026-12-16); at full, the author's critic before a `/revisiona` of two | highest | none | no | yes |
| `--effort` by level at dispatch: light `medium`, normal `high`, full `xhigh`; `/consegna` `effort: medium`; at full, no author's critic before `/revisiona` | full keeps `xhigh` and two readers | output, and fewer tool calls (`effort.md`) | by C1, per effort | yes |
| Sonnet 5.5 for a lane | unknown | half on every kind | no | yes |

- Why it wins: effort cuts both output and requests; the level that can stop a machine keeps its reasoning and two readers. The seven `effort: xhigh` go, since the field "Overrides the session effort level" (`skills.md`); a skill writes `${CLAUDE_EFFORT}` beside its level.
- Rejected: the status quo; Sonnet 5.5 untested, and caches are per model: a trial on `/consegna`, whose gates are scripts, after five measured runs.
- Risks: a fault missed at `high`: `--metrics` counts escapes by effort, and the first escape traced to a level sends it back to `xhigh`.
- Confirmation: the allowlist table allows `--effort` only with the values of the table of `/lead-coordina`.

## Conflicts

- Cheap and fast against rigorous: rigorous wins where a machine can stop. Secure and cheap agree: fewer servers in a lane.
- Measured against essential: one `jq` run a report buys the proof of every lever.

## Pre-mortem

1. A lower effort let a fault pass: the report writes `${CLAUDE_EFFORT}`, so the escape is traced and its level goes back.
2. A new session per increment cost more than it saved: C1 shows requests, prefix and peak per run, and the rule goes back.
3. An update changed the transcript, or the double count came back: `--cost` fails on zero, and the planted case on a double.

## Doors and blast radius

All two-way: text and Bash in git, reverted alone. No host, no ISO, no pipeline: wrong, a run costs more or a check fails, and `- Cost:` and `--due` tell the owner.

## Surface

None on a machine. A lane loses the MCP servers of the user's configuration (C2).

## Host and slice

No host data and no slice: all in `.claude/` and `claude_docs/`.

## Tests

- `claude_docs/checks`, on the PC: planted transcripts for `--cost` (a double `message.id`, 5 min and 1 h writes, a missing file); planted reports for `- Cost:`, the ceilings and `--due`; the allowlist table for `--effort` and `--strict-mcp-config`. Each proven red without its change; then `task check`.
- Nothing in CI: `claude_docs/` is checked on the PC only (ADR 0099).

## Plan

1. Measure and budgets (ADRs 0116, 0117): `claude_docs/checks` gets `--cost`, the prices, the fault on a missing `- Cost:`, the sums of `--metrics`, the line of `--due`; each `SKILL.md` with a "Report" its line; `/consegna` sums its lane into the body of the pull request; `claude_docs/README.md` ("Reports"), `claude_docs/skills/learning.md`, `claude_docs/skills/landing.md`.
2. Requests and context (ADR 0118, on the user's yes): `/lead-coordina` dispatches one session per increment with `--strict-mcp-config`; "only the lines needed" in `monados/CLAUDE.md`; the ceilings in `claude_docs/README.md` and the checks; "What Claude applies alone" of `claude_docs/skills/learning.md`; the allowlist; `claude_docs/skills.md`, `claude_docs/skills/coordinator.md`.
3. Effort and critics (ADRs 0119, 0120, on the user's yes): seven `SKILL.md` lose `effort: xhigh`, `/consegna` gets `medium`; `--effort` in the dispatch; the table "Subagents" of `claude_docs/skills.md`, `/progetta`, `/implementa`.
## Rollout

No machine: no `switch`, no `boot`. After each landing the owner runs `claude_docs/checks`, empty, and reads `- Cost:` in the next report; the signal to go back is an escape traced to a lower effort, a cost per increment that rises, or a cost of zero.

## To decide

1. C3, changing your `xhigh` of 2026-12-16: effort by level (light `medium`, normal `high`, full `xhigh`), `/consegna` `medium`, and at full no author's critic before a `/revisiona` of two. Recommended: yes.
2. C2: one session per increment, `--strict-mcp-config` in each lane, designs 200 lines, implementation reports 150, checks 2400, and a new fault of the checks only on an escape or near miss (it narrows ADR 0111). Recommended: yes.
3. C1 and C3, the numbers: budgets $3/15 min, $10/30 min, $20/60 min at list price; and a trial of Sonnet 5.5 on `/consegna` after five measured runs. Recommended: yes, as starts.

## Independent critique

- Level: light, the user's choice in the arguments; by "The level of a run" of `claude_docs/critique.md` the change it plans would be normal, a change of the skills and of `claude_docs/checks`. No subagent ran.

## Sources

- `platform.claude.com/docs/en/about-claude/pricing.md`, lines 15 to 44 and 143 to 165, and `build-with-claude/effort.md`, line 267: read with `curl` and `grep` on 2026-12-17.
- `code.claude.com/docs/en/costs.md`, `skills.md`, `sub-agents.md`, `cli-reference.md` (`--effort`, `--strict-mcp-config`, `--max-budget-usd`, `--max-turns`), and `dora.dev/guides/dora-metrics/`: read on 2026-12-17.
- The repo at the commit above: `claude_docs/critique.md`, `claude_docs/skills.md`, `claude_docs/skills/learning.md`, `claude_docs/README.md`, `claude_docs/principles.md`, the checklist of `/revisiona`, the frontmatter of the skills, `wc` of the files named.
- Not verified: the model and the 5 min or 1 h split of the 13 sessions (taken as Claude Opus 5.5 and 1 h); the layout of a subagent's transcript; whether `--strict-mcp-config` drops the claude.ai connectors; the bytes of a token; how a subscription weighs each kind against its limits.
