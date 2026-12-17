<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0116. Each report of a skill carries the cost of its run, every kind of token once at the list price, which `claude_docs/checks --cost` reads from the transcripts

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- The user asked to cut the cost in tokens and raise the speed, "con massima precisione
  in output". The 13 lane sessions of 2026-12-16 and 2026-12-17 spent about $131 at the
  list price, 39 % in cache reads, 35 % in cache writes and 26 % in output: the cost is
  in requests times context, and the critic's tokens, the one measure until now, saw
  none of it.
- The design, its options and its critique:
  `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`, choice C1,
  which replaces the first version, whose numbers counted output about twice. The user
  answered its "To decide" yes, as recommended, on 2026-12-17. This ADR comes with its
  increment 1.

## Drivers

1. Measured, not assumed, from principle 18: each lever of the design is proven or sent
   back by the measure.
2. Rigorous and verifiable, from the design characteristics: each request counted once,
   priced by the official list, by a script anyone can rerun.
3. Essential only, from principle 10: no collector, no service, one `jq` run a report.

## Options

| Option | Measured | Verifiable | Essential |
| --- | --- | --- | --- |
| Status quo: the critic's tokens only | no: a part of the output, a few % of the cost | yes | yes |
| `- Cost:` in each report, printed by `claude_docs/checks --cost` from the transcripts: every kind, requests, first prefix, peak context, model, minutes and dollars at the list price, each `message.id` once | yes: every kind, read with the report by `--metrics` | yes: planted transcripts in the checks | yes: `jq`, pinned in the root `mise.toml` |
| Output only, as the first design | a quarter of the cost (the table of the design) | yes | yes |
| The coordinator by hand, as at 06:25 of 2026-12-17 | once, outside the repo, no history | no: by hand | yes |
| OpenTelemetry of Claude Code to a collector | yes | yes | no: a collector to run |
| `cost.total_cost_usd` of the status line, documented "at list price" (`statusline.md`) | yes, for the session that shows it | yes | no: a setting `statusLine`, against the one setting of ADR 0099, and no status line in a lane run `--bg` |

## Decision

- Chosen: the line `- Cost:` in the header of each report of a skill, which
  `claude_docs/checks --cost ${CLAUDE_SESSION_ID}` prints, run last; the checks fail on a
  report they hold that has none; `--metrics` sums the dollars and minutes of each skill;
  `/consegna` sums each lane of a batch, and its own run, into the body of the pull
  request.
- Why it wins: the only option that sees every kind and keeps it in the repo, for
  `--metrics`; it costs one `jq` run. It loses on a workaround: the transcripts are no
  documented interface (principle 8).
- Details: `claude_docs/skills/learning.md`, "The cost".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | measured | output, writes and reads are 26, 35 and 39 % of the baseline | the cost were in the critic |
| Output only | measured | blind to 74 % of the baseline | output were most of the cost |
| By hand | verifiable | no history, the double count of 06:25 | never |
| OpenTelemetry | essential | a collector to run and keep | a second user, or a team |
| The status line | essential | a second setting; a `--bg` lane shows none | Claude Code wrote it where a skill can read it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A request counted twice, as the first design did | each `message.id` once, each compaction by its `requestId` | the planted session of the table of `--cost`, one `message.id` on two lines |
| An update of Claude Code moves or changes the transcripts | `--cost` fails loud on a transcript missing or found twice, and on a cost of zero | the cases "a missing transcript" and "a cost of zero" |
| A request priced wrong | a model with no price, writes not split into 5 min and 1 h, fast mode or US-only inference fail loud; Claude Haiku 5.5, which the built-in agents run, priced by its two tiers; the prices live once, with their source in the doc | the cases of the table, one each, and the two tiers of Haiku in the planted session |
| A session that runs two skills counts the first in the second | a run starts at the last record that invokes a skill of `.claude/skills/`, never a built-in command | the planted session, a skill and a request before its start, and a `/model` after it |
| A subagent of another kind, or a lane run `--bg`, writes elsewhere | none yet | the first lane under this ADR; a hope until then |

## Confirmation

- `claude_docs/checks` fails on a report it holds with no line `- Cost:`, and when
  `--cost` gives another line, or another status, on nine planted sessions: the planted
  session, with a run of an earlier skill, a double `message.id`, writes of 5 min and 1 h,
  subagents of Sonnet and of Haiku on both tiers, and a compaction; a transcript missing,
  and found twice; a model with no price; a write not split; fast mode; US-only
  inference; a cost of zero; requests in subagents alone.

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-cost-and-speed-of-the-skills.md`,
  "Independent critique", found the built-in agents on Claude Haiku 5.5 with no price, a
  session of two skills counted twice, ten mutants alive and the status line left out
  (findings 3, 4, 5, 9), all accepted: Haiku priced by its tiers, a run measured from
  its skill, the table made to kill them, and the status line rejected above. Web
  searches stay uncounted, said in the doc (finding 7).

## Consequences

- Each run ends with one `jq` run over its transcripts, a fraction of a second; each
  report carries one line more. Web searches, $10 for 1,000, are not in the line.

## Revisit when

- Claude Code documents a measure of a session that a skill can read, or a team shares
  the work and OpenTelemetry pays for its collector.
