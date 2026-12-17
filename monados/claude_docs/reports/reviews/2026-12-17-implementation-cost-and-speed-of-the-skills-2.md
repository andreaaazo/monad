<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of cost and speed of the skills 2, 2026-12-17

- Skill: /implementa
- Cost: $5.33 at list price, 23 min, 122 requests; claude-opus-5-5 requests 122, input 236, cache writes 5 min 91742, cache writes 1 h 140542, cache reads 10863527, output 78909; first prefix 46750, peak context 161288.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, with the uncommitted work of the lane `self-improve`.

## Agreed

- Increment 2, requests and context (ADR 0118), of
  `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md` (C2, "Plan"
  item 2, "Tests"); increment 1 is
  `claude_docs/reports/reviews/2026-12-17-implementation-cost-and-speed-of-the-skills.md`.
  The user answered "To decide" 2 yes, and on 2026-12-17 set the ceiling of
  `claude_docs/checks` to 2800 lines, a new check entering only when another leaves or it
  names a regression or a near miss it stops (the arguments of this run). Increment 3 is
  a later session.
- Level: normal, because it changes a skill, the allowlist of `lead` and
  `claude_docs/checks`, "whose failure is silent" (`claude_docs/critique.md`, "The level
  of a run"); every point is a two-way door, text and Bash in git.
- Reading: "designs 200 lines, implementation reports 150 outside their critique" is read
  as both outside the critique, from `## Independent critique` to `## Sources`, the last
  section of both kinds: a design at normal or full holds its findings there too.

## Points

1. One session per increment: done. `.claude/skills/lead-coordina/SKILL.md`, step 5 of
   "A request": the next increment queued with `lane` on the last. No check can see a
   chained session; the critic reads it (ADR 0118, "Risks"). Two-way.
2. `--strict-mcp-config` at dispatch: done. The dispatch command of the skill,
   `LANE_DISPATCH_PATTERN` of `.claude/hooks/lead-allowlist`, and two rows of the
   allowlist table of `claude_docs/checks`: the old dispatch denied, the new one allowed,
   and the denied dispatches of `/lead-coordina`, of a skill that does not exist, of
   `$(...)` and outside a lane now carry the flag, so each is denied for its own reason.
   The fake `claude` of `claude_docs/evals/lead-coordina/run` reads the name from `$6`.
   Red, in a scratch copy: with the old pattern, "gives allow, not deny" and "gives deny,
   not allow", and the command of the skill denied; with the check of the skill removed
   from the dispatch branch of the hook, the dispatches of `/lead-coordina` and
   `/made-up` "give allow, not deny". Green in the tree. Two-way.
3. Only the lines needed, independent calls in one message: done, `monados/CLAUDE.md`,
   "Where to look", rewrapped to stay at 200 lines. Text, no test. Two-way.
4. Ceilings of reports: done. `outside_critique` and `check_bound` of `claude_docs/checks`,
   on each design and each `*-implementation-*` report measured (from 2026-12-18) and
   added against `main`, as the line `- Cost:` of increment 1; the critique ends at
   `## Sources` out of a fence, as `parse_report` reads it. Planted in `check_cost`: a
   report with a fenced `## Sources` (3 lines outside), a design at 200 then 201 lines, an
   implementation at 150 then 151. Red, in a scratch copy, each mutant printing a fault:
   no end at `## Sources` (1 line, not 3), no fences (5), `DESIGN_LIMIT` 20000,
   `IMPLEMENTATION_LIMIT` 15000, `check_bound` returning at once, `<= limit + 1`. A planted
   design of 212 lines in the tree of the copy printed "212 lines outside its critique,
   over 200", and nothing with the call of `check_bound` removed. Green in the tree.
   Two-way.
5. Ceiling of `claude_docs/checks`: done, 2800 lines, now 2797, in `check_limits`. Red:
   with the limit at 2700, "2777 lines, over 2700: a new fault enters only when another
   leaves, or for a regression or a near miss it stops"; the fixes of the critique took it
   to 2805 once, and the check showed it. A higher constant no planted case can see: it is
   the user's number. Two-way.
6. The rule of a new fault: done, `claude_docs/skills/learning.md`, "What Claude applies
   alone"; ADR 0118 narrows ADR 0111. Text, read by the critic. Two-way.
7. Docs: `claude_docs/skills.md` ("Lanes", "Open points"),
   `claude_docs/skills/coordinator.md` (the allowlist), `claude_docs/README.md` ("Limits",
   "Checks"), the `--help` of `claude_docs/checks`, ADR 0118 and its line in the register.

## Surface

None on a machine. A lane loses the MCP servers of the user's configuration
(`claude --help` of Claude Code 2.1.351: "Only use MCP servers from --mcp-config, ignoring
all other MCP configurations"); its need: none of the skills names one.

## Rollout

No machine: no `switch`, no `boot`. After the landing the owner runs `claude_docs/checks`,
empty, and reads on the board that the next lane starts; a lane that fails to start, or a
denied dispatch, is the signal to go back.

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0.
- Nothing for CI: `claude_docs/` and `.claude/` are checked on the PC only (ADR 0099).

## Verified

- Verified: each new check red without its change and green with it, in a scratch copy
  under the job folder; `claude_docs/checks` empty in the tree; the root Bash checks,
  `tools/checks/scripts/bash/check .`, exit 0 (the lesson of finding 1 of increment 1);
  `--strict-mcp-config` on the help of the pinned Claude Code.
- Not verified: whether `--strict-mcp-config` drops the claude.ai connectors, which are
  fetched apart (`env-vars.md`, `ENABLE_CLAUDEAI_MCP_SERVERS`): a "To decide" below and an
  open point of `claude_docs/skills.md`; the saving, until `- Cost:` measures five runs.

## To decide

- Add `ENABLE_CLAUDEAI_MCP_SERVERS=false` to the dispatch, beside `--strict-mcp-config`,
  so a lane fetches no claude.ai connector; it acts on the one session (`env-vars.md`,
  line 523). Not agreed, so not written. Recommended: yes, after `/mcp` of the first lane
  shows the connectors there.

## Way back

Revert the hunks of this change: the flag in the pattern, the skill and the two rows
together, else `claude_docs/checks` fails on the command of the skill.

## Independent critique

- Level: normal, because the change is a change of a skill, of the allowlist of `lead`
  and of `claude_docs/checks`, whose failure is silent (`claude_docs/critique.md`, "The
  level of a run").
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 6 accepted, 1 rejected, 0 to decide. Cost: 96114 tokens, 7 minutes,
  as the completion of the subagent reports them.

### Brief

The hunks of this change by file, what was agreed (C2, "Plan" item 2, "Tests", "To
decide" 2, the user's 2800 lines and its rule), the bar (`principles.md`, the checklist,
`claude_docs/README.md`, ADRs 0099, 0103, 0111, 0112, 0115, 0116, 0117), and four
questions: scope; the new checks, their boundaries, false alarms and reds; the flag on
the pinned Claude Code and what builds the dispatch; the fidelity of the docs and of ADR
0118.

### Findings

1. No test covered the ceilings: five mutants lived (important).
2. The old deny cases of the dispatch lost the flag, so the check of the skill on the
   dispatch branch went untested (important).
3. The fake `claude` of the eval of `/lead-coordina` named each session `-n` (important).
4. The claude.ai connectors are fetched apart, with a documented switch, and the docs
   claimed "no MCP server" (important).
5. `outside_critique` ignored fences and hard-coded `## Sources` (minor).
6. ADR 0118 narrows ADR 0111, a draft of this lane, which could be rewritten in place
   (minor).
7. A risk of ADR 0118 whose mitigation did not fit, the risk of the connectors left out,
   and a line of `--help` of 95 columns (minor).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | Rerun: the mutants lived on the first version. Fix: the planted design and implementation in `check_cost`; each mutant now prints a fault (point 4) | `bar:` `/implementa` proves each constant and comparison of a new check by a mutant, not only its function: the ceilings here |
| 2 | Accepted | Rerun: with the old rows, removing the check of the skill on the dispatch branch printed nothing. Fix: the rows carry the flag; the mutant now prints two faults (point 2) | `work:` a flag added to a pattern is added to its deny cases too |
| 3 | Accepted | `set -- --agent lane --bg --strict-mcp-config -n NAME "/p"` gives `-n` as `$5`. Fix: `$6` | `work:` an argument added to the dispatch moves the positions the eval reads |
| 4 | Accepted | `env-vars.md`, line 523, read with `curl` on 2026-12-17. Fix: `skills.md` and ADR 0118 say "of the configuration", the risk of the connectors added, the switch a "To decide" | |
| 5 | Accepted | Fix: fences skipped and `SOURCES_HEADING`; the planted report holds a fenced `## Sources` | |
| 6 | Rejected | `claude_docs/README.md` says a draft "may be rewritten in place", a choice; the narrowing is written in ADR 0118 and in `skills/learning.md`, and both ADRs land together | |
| 7 | Accepted | Fix: the risk rewritten, the connectors' risk added, the `--help` at 88 columns at most | |

## Sources

- `claude --help`, Claude Code 2.1.351, read on 2026-12-17.
- The repo at the commit above, with the lane's work: the design and the report named in
  "Agreed", `claude_docs/critique.md`, `claude_docs/README.md`,
  `claude_docs/skills/learning.md`, `claude_docs/skills.md`,
  `claude_docs/skills/coordinator.md`, ADRs 0111, 0116, 0117, read on 2026-12-17.
