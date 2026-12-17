<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of cost and speed of the skills 3, 2026-12-17

- Skill: /implementa
- Cost: $5.13 at list price, 16 min, 106 requests; claude-opus-5-5 requests 106, input 207, cache writes 5 min 102762, cache writes 1 h 155705, cache reads 9045565, output 77973; first prefix 49917, peak context 155707.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, with the uncommitted work of the lane `self-improve`.

## Agreed

- Increment 3, effort and critics (ADRs 0119, 0120), of
  `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md` (C3, "Plan"
  item 3, "To decide" 1, answered yes); increments 1 and 2 are
  `2026-12-17-implementation-cost-and-speed-of-the-skills.md` and `-2.md`. Lean, the
  user's choice of 2026-12-17: text and the checks it needs. Also the user's, on
  2026-12-17: (a) `ENABLE_CLAUDEAI_MCP_SERVERS=false` in the dispatch, once the claude.ai
  connectors are seen there; (b) the process work stops after this lane; (c) the review
  of the whole lane at normal, one critic.
- Level: normal, because it changes skills, the allowlist of `lead` and
  `claude_docs/checks` (`claude_docs/critique.md`, "The level of a run"); this run at
  effort `high`, every point a two-way door, text and Bash in git.

## Points

1. Effort at dispatch by level: done. `.claude/hooks/lead-allowlist` (`EFFORT`, the
   pattern, the skill read from `BASH_REMATCH[2]`), the command and step 5 of
   `/lead-coordina`, the allowlist table of `claude_docs/checks` (each dispatch row with
   `--effort high`, a placeholder `<effort>`, and two deny rows: no `--effort`,
   `--effort max`). Red, in a scratch copy of the tree (`$CLAUDE_JOB_DIR/tmp/copy`,
   every file added to a fresh git), `claude_docs/checks`, four mutants of the hook:
   no `--effort` in the pattern: the allow row "gives deny, not allow" and the command of
   the skill "gives deny ... not allow"; `--effort` optional: the row without it "gives
   allow, not deny"; `EFFORT='([a-z]+)'`: the row with `max` "gives allow, not deny";
   `BASH_REMATCH[1]`: the allow row and the command of the skill denied. Restored: no
   line. Green in the tree. `claude_docs/checks` at 2800 lines, its ceiling, so no row
   for `--effort low`: a gap named in ADR 0119 (finding 8). Two-way.
2. The seven `effort: xhigh` removed, `/consegna` `effort: medium`: done, the frontmatter
   of eight `SKILL.md`. Text; no check reads the field. Two-way.
3. `${CLAUDE_EFFORT}` beside the level: done, in the bullet that sets the level of ten
   skills (`skills.md`, "Available string substitutions"); this session read
   `CLAUDE_EFFORT=high`. Text. Two-way.
4. At full no author's critic before `/revisiona`: done, `/implementa` and `/progetta`
   launch theirs at normal only, `/implementa` stops on a design at full with no design
   review, and a new ADR at full is `PENDING` for `/revisiona`; `/devops-implementa`
   keeps its critic (ADR 0120). Text. Two-way.
5. (a) `ENABLE_CLAUDEAI_MCP_SERVERS=false`: not written, as its condition failed.
   `claude mcp list`, Claude Code 2.1.351, outside strict mode: "claude.ai Claude Docs",
   "claude.ai Google Drive" connected, "plugin:figma:figma" needing auth. This session,
   dispatched with `--agent lane --effort high --strict-mcp-config` (its job state),
   holds no `mcp__claude_ai_*` and no figma tool: only `mcp__easel__chart`, a tool of the
   plugin `cc-plugin-easel` registered in process, absent from `claude mcp list`. So the
   flag already drops the connectors' tools; whether their fetch still runs is not known.
   Recorded in ADR 0118 ("Risks", "Revisit when").
6. (b) and (c): written in "Open points" of `claude_docs/skills.md`.
7. Docs and decisions: `claude_docs/skills.md` ("Lanes", "What every skill holds",
   "Subagents", "Open points", at its 300 lines), `claude_docs/critique.md`
   ("Subagents"), `claude_docs/skills/coordinator.md`, ADRs 0119 and 0120 and their lines
   in the register, ADR 0118 (a draft of this lane, rewritten in place).

## Surface

None on a machine. A lane runs at a lower effort at light and normal; no tool, server or
permission added.

## Rollout

No machine: no `switch`, no `boot`. After the landing the owner runs `claude_docs/checks`,
empty, and reads the effort beside the level of the next reports; an escape traced to a
run below `xhigh`, or a denied dispatch, is the signal to go back.

## Tasks

- `task check`: green (go, docs, flake checks). `task test:unit`: 95/95 green. Both
  before the fixes of the critique, which touched only text of `claude_docs/` and the
  skills; `claude_docs/checks` after them: empty.
- Nothing in CI: `claude_docs/` and the skills are checked on the PC only (ADR 0099).

## Verified

- Verified: the four mutants above; `effort` "Overrides the session effort level" and
  `${CLAUDE_EFFORT}` (`skills.md`); `ENABLE_CLAUDEAI_MCP_SERVERS` (`env-vars.md`, line
  523); the connectors and the tools of this session, as point 5 says; the gate of
  `/consegna` on a full change with no review (its `SKILL.md`).
- Not verified: the saving of a lower effort, until `- Cost:` of five runs; whether a
  connector's fetch runs under `--strict-mcp-config`.

## To decide

- (a), finding 5: your yes was "after checking that the connectors are there". They are
  on the account, and absent from a lane under `--strict-mcp-config`. Add
  `ENABLE_CLAUDEAI_MCP_SERVERS=false` anyway, one token, to skip a fetch the docs do not
  rule out and to guard against an update of the flag? Recommended: no until a lane
  shows a connector (principle 10); the critic recommends yes.

## Way back

Revert the hunks of this change: the pattern of the hook, the command of `/lead-coordina`
and the rows of `claude_docs/checks` together, else the checks fail on the command of the
skill; the frontmatter and the text of the skills alone.

## Independent critique

- Level: normal, at effort `high`, because it changes skills, the allowlist of `lead` and
  `claude_docs/checks` ("The level of a run").
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 8 accepted, 0 rejected, 1 to decide. Cost: 108469 tokens, 6
  minutes, as the completion of the subagent reports them.

### Brief

Abridged, not word for word, to keep the lane lean (the user's choice); the whole text is
in the transcript of this session.

The hunks of this change by file (hook, checks rows and placeholder, the frontmatter and
the text of eleven skills, `skills.md`, `critique.md`, `skills/coordinator.md`, ADRs
0118, 0119, 0120 and the register), what was agreed (increment 3, C3, "To decide" 1,
lean; (a) with the author's finding on the connectors and its choice not to add the
variable; (b); (c)), the bar (`principles.md`, the checklist, `claude_docs/README.md`,
`critique.md`, ADRs 0103, 0111, 0116, 0117, 0118, the pinned docs of `--effort`,
`effort`, `${CLAUDE_EFFORT}`, `ENABLE_CLAUDEAI_MCP_SERVERS`), and four questions: scope
and what is missing, the evals shim included; the hook and the rows, each denying for its
own reason, the index of `BASH_REMATCH`; the decision on (a) and the faithfulness of its
evidence; the claims of ADRs 0119 and 0120 and the fidelity of the docs.

### Reply

Abridged, as the brief.

Nine findings (four important, five minor), none blocking; the hook, the rows and the
evals shim right: `${6:-}` is still the name, groups 1 effort, 2 skill, 3 text, each deny
row denying for its own reason, `claude_docs/checks` at 2800 lines with only the two
expected faults. 1: at full a design reaches `/implementa` with no critic, which stops
only on "not ready". 2: the "Critique" of an ADR at full has no owner. 3: a skill the
user starts runs at that session's effort, not its level. 4: no report bound to write its
effort. 5: on (a), "there" read as "in a lane"; the docs do not say the flag drops the
connectors; `disableClaudeAiConnectors` unnamed. 6: ADR 0103, Q9, changed unnamed. 7:
"`medium` in `/consegna`" empty, as it launches no subagent; `/spiega` missing in
`skills.md`. 8: `--effort low` survives every row. 9: `effort.md` cited on the wrong
host. Runner-up: keep the author's critic at full for `/progetta`; add the variable, one
token. Right: the order of the effort (`--effort` over settings), `${CLAUDE_EFFORT}`
documented, the ten skills, `/devops-implementa`, the options and risks of both ADRs.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `/implementa` stops on a design at full with no `design-<subject>` review; ADR 0120 row rewritten | `bar:` a reader dropped names the gate that replaces it |
| 2 | Accepted | `/implementa`, `/progetta`: a new ADR at full `PENDING`; who clears it, an open point of `critique.md` | |
| 3 | Accepted | `skills.md`, step 5 of `/lead-coordina` (`--effort` with a skill named for the user), a risk of ADR 0119 | |
| 4 | Accepted | the effort in the line `- Level:` of `critique.md`, "The report" | |
| 5 | To decide | the evidence holds; the reading of "there" is the user's: "To decide"; `disableClaudeAiConnectors` named in ADR 0118 | |
| 6 | Accepted | ADR 0120, Context names 0103, Q9 | |
| 7 | Accepted | `critique.md` and `skills.md` fixed | |
| 8 | Accepted | no line left under the ceiling: the gap named in ADR 0119, "Risks" | |
| 9 | Accepted | ADR 0119 cites `platform.claude.com/docs/en/build-with-claude/effort.md` | |

## Sources

- `code.claude.com/docs/en/skills.md` (the field `effort`, line 431; `${CLAUDE_EFFORT}`,
  line 512) and `env-vars.md` (line 523), read with `curl` on 2026-12-17.
- `claude mcp list` and `claude --version`, Claude Code 2.1.351, on 2026-12-17; the job
  state of this session; the deferred tools it was given.
- The repo at the commit above, with the lane's work: the design and the reports named in
  "Agreed", `claude_docs/critique.md`, `claude_docs/skills.md`,
  `claude_docs/skills/coordinator.md`, `claude_docs/README.md`, ADRs 0103 and 0118, the
  `SKILL.md` of the skills changed, read on 2026-12-17.
