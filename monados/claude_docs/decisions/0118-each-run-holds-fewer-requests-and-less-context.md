<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0118. Each run holds fewer requests and less context: one session per increment, only the lines needed, no MCP server in a lane, and ceilings on reports and on `claude_docs/checks`

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- ADR 0116 showed where the cost is: each request reads the whole context from the cache,
  so the reads grow with requests times context, 39 % of the baseline, and each file read
  stays in every later request. The design, its options and its critique:
  `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`, choice C2,
  and its "To decide" 2, which the user answered yes on 2026-12-17. Increment 1 took
  `claude_docs/checks` to 2738 lines, past the 2400 of that answer; the user then chose,
  on 2026-12-17, a ceiling of 2800 lines, and a new check only when another leaves or it
  names a regression or a near miss it stops. This ADR comes with increment 2, and
  narrows ADR 0111, under which Claude added any new fault of the checks alone. The
  review of the lane (`claude_docs/reports/reviews/2026-12-17-lane-self-improve.md`,
  finding 11) then found the checks at 2800 lines, with four gates that had no case; of
  its options the user chose, on 2026-12-17, to move the planted cases into a file beside
  the script, over raising its ceiling (more context in each session that reads it) and
  over taking out a check for each one that enters (a weaker gate).

## Drivers

1. Saving, from the user's request and principle 10: the reads are the largest share.
2. Precision, from principle 11: no reader less, nothing read dropped, only read later.
3. Secure by default, from principle 16: a lane holds no surface it does not need.
4. Measured, from principle 18: each lever is read by `- Cost:` (ADR 0116).

## Options

| Option | Saving | Precision | Surface |
| --- | --- | --- | --- |
| Status quo: increments chained in one session, whole files read, the user's MCP servers in each lane | none | kept | each server of the user's configuration |
| One session per increment; only the lines needed of a file; independent calls in one message; `--strict-mcp-config` at dispatch; designs 200 lines, implementation reports 150 outside their critique; `claude_docs/checks` 2800 lines, a new fault only when another leaves or for a failure it stops | both factors of the reads: requests and context (inferred until `- Cost:` measures it) | kept: a new session reads the docs again | none from the MCP servers of the configuration (`cli-reference.md`, `--strict-mcp-config`); nor from the claude.ai connectors, seen in a lane |
| Ceilings only | the files carried | kept | unchanged |

## Decision

- Chosen: the second option. `/lead-coordina` dispatches each increment of a design as a
  session of its own, queued with `lane` on the last, and each dispatch with
  `--strict-mcp-config`, which the allowlist of `lead` requires; `monados/CLAUDE.md` asks
  for only the lines needed and independent calls in one message; `claude_docs/checks`
  holds itself to 2800 lines, its planted cases, in `claude_docs/checks-cases`, to 800,
  and each design and implementation report measured and
  added on a branch to 200 and 150 lines outside its critique, from
  `## Independent critique` to `## Sources`.
- Why it wins: it cuts requests and context together, with no reader less, and takes a
  surface off each lane. It loses on measured, until five runs of each level read it.
- Details: `claude_docs/skills.md` ("Lanes"), `claude_docs/skills/coordinator.md`,
  `claude_docs/README.md` ("Limits"), `claude_docs/skills/learning.md` ("What Claude
  applies alone").

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | saving | 255.3M reads in 13 sessions (the design, "Goals") | never |
| Ceilings only | saving | it cuts the context, not the requests | the requests of a run were few |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A new session per increment costs more, as it reads its docs again | `- Cost:` gives requests, first prefix and peak context of each run | `claude_docs/checks --metrics`; the rule goes back if an increment costs more |
| A lane needs an MCP server | none of the skills names one | none: the report of the first lane that misses one |
| The claude.ai connectors stay in each lane, fetched apart from the configuration | none needed: the lane of increment 3, started with the flag, showed no tool of the user's connectors (Claude Docs, Google Drive in `claude mcp list`); whether their fetch still runs is not known | its report, "Points"; `ENABLE_CLAUDEAI_MCP_SERVERS=false` (`env-vars.md`), or the setting `disableClaudeAiConnectors` (`mcp.md`), if a lane shows one or the user chooses |
| A ceiling cuts what a report must say | the critique, where the findings are, is outside it | the planted report of the count outside the critique |
| A check that the checks need is held back | a regression, an escape or a near miss still adds one | the fault on `claude_docs/checks` past 2800 lines names the rule |
| The cases leave the script and stop running | the checks source them on every run, and fail loud when the file is missing | the planted cases of each gate, red when it is emptied (the report of the implementation, `2026-12-17-implementation-lane-self-improve.md`) |

## Confirmation

- `claude_docs/checks` fails when the allowlist allows a dispatch with no
  `--strict-mcp-config`, denies one with it, or allows one with it of `/lead-coordina` or
  of a skill that does not exist; when it counts other than three lines outside the
  critique of a planted report with a fenced `## Sources`; when it bounds a planted design
  and implementation at other than 200 and 150 lines; and when it passes 2800 lines,
  or its cases 800.

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-cost-and-speed-of-the-skills-2.md`,
  "Independent critique", found the ceilings untested (finding 1), the dispatch's check of
  its skill untested (finding 2) and the connectors unweighed (finding 4), all accepted:
  the planted cases above, and the risk of the connectors.
- The critic of
  `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve.md`
  compared each function before and after the split, and found nothing lost; it found the
  calls of the cases unproven (finding 5), which a case of `planted` now proves.

## Consequences

- Each lane starts with no MCP server and each increment from the docs; the checks grow
  only from a failure, or in place of a check that leaves.

## Revisit when

- Five runs of a level are measured, or a lane needs an MCP server, or shows a tool of a
  claude.ai connector.
