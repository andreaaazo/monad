<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0089. Every skill acts as a role, holds its bar, stays free of the facts of the code, uses at most three subagents, and has its work attacked by an independent critic (supersedes 0065, 0088)

- Status: Superseded by 0098
- Supersedes: 0065, 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

ADR 0088 gave each skill a role and a bar, and ADR 0065 a method for its sources, with
no subagent. The user then observed that a session tends to approve its own decisions,
asked for subagents to go faster and find more, at most three in a run, and for skills
that do not break when the code moves. The analysis, with the facts of Claude Code it
rests on: `claude_docs/reports/studies/2026-12-16-critic-and-subagents.md`. This ADR
holds every decision in force on the skills; each choice of the user keeps its mark.

## Drivers

1. Independence of the judgment, from "Verifiable" and "Rigorous" of `README.md` and
   principle 11: a fault is found before it reaches a machine, by a reader that did not
   make the work.
2. Evidence, from principle 15: every finding and every verdict can be rerun.
3. Skills that last as the code moves, from principle 9: a fact of the repo lives in
   one place, its doc, kept in line by the checks.
4. Cost in tokens and time, from principles 10 and 18: each subagent is measured, and
   taken out where it does not pay.

Constraints of the user: at most three subagents in a run, each at effort `medium`; no
`WebFetch`; the skills start only when the user starts them.

## Options

| Option | Independence | Evidence | Lasts | Cost |
| --- | --- | --- | --- | --- |
| Status quo: no subagent, each skill reviews its own work | none: the author judges in its own context (observed by the user) | the self-review cites evidence | the skills named paths, hosts, workflows and line numbers (study, part 2) | lowest |
| A critic in `.claude/agents/` with a `tools` allowlist, and up to three subagents by skill | a fresh context, without the conversation (`sub-agents.md`, "What loads at startup", verified) | every finding with evidence, every verdict reruns it | facts read from the docs; a check fails on a fact of the code in a skill | up to three subagents; the first critic cost 230,374 tokens and 13 minutes, at the effort of the session |
| The same critic with `disallowedTools` only | the same | the same | the same | the same; but it keeps every MCP tool, `Skill`, `EnterWorktree` and `SendMessage` (a run of 2026-12-16 listed them) |
| The same critic as a prompt file in a skill, run by a general-purpose subagent | the same fresh context | the same | the same | the same, with every tool of a general-purpose subagent |
| The Workflow tool, which orchestrates subagents by a script | the same fresh context | findings by schema | the same | a script per skill to keep, and it runs only on an explicit opt-in |
| A fork as reviewer | none: a fork inherits the whole conversation (`sub-agents.md`, "Fork the current conversation", verified) | the same | the same | lower: it reuses the cache |

## Decision

- Chosen: the critic in `.claude/agents/critic.md`, which may use only `Read`, `Grep`,
  `Glob`, `Bash` and `WebSearch`, and up to three subagents by skill (the user decided
  the limit), each at effort `medium` to burn fewer tokens (the user decided), as
  `claude_docs/critique.md` says.
- Why it wins: it is independent, and the harness takes from it every tool that edits,
  every MCP tool, `Agent` and `WebFetch`, which a prompt file would ask in words only.
  It keeps Bash to rerun evidence, and what it runs there is read only by its words:
  no option takes Bash away and keeps the evidence. It costs the same as the prompt
  file, and less to keep than a script per skill. It loses on cost to the status quo,
  which is accepted because a fault found before a merge costs less than one found on a
  machine, and the count of each critique measures it.
- The skills, as before: one structure (`disable-model-invocation: true`, a role and its
  bar, the same precedence, no option an ADR rejected); the roles of
  `claude_docs/skills.md`; the bar of a role in a file of its skill; a skill that writes
  proves each new test by seeing it fail; a new skill named `<job>-<verb>`, the skills of
  before keeping their names (the user decided); a skill added or restructured only when
  the user asks, and a miss of a skill written into its bar in the same turn (the user
  decided).
- Sources, as before (the user decided): read at their origin and pinned version, as
  `claude_docs/sources.md` says. No skill has `WebFetch`, nor the critic; `Plan` and a
  general-purpose subagent keep it, and their brief forbids it. `Agent` stays out of
  `/consegna` and `/spiega`, which judge nothing apart.
- A skill holds the method of its role and the knowledge of its domain, never a fact of
  the code: no path of a folder of the code, no option, no host, no workflow, no line
  number (the user decided). It reads them from the docs when it runs. It may name what
  `CLAUDE.md` names, which Claude keeps in line: the tasks, `Taskfile.yml`, `mise.toml`.
- Each critique is kept whole, the brief and the reply of the critic included, in the
  report of the work it attacked (the user decided). An implementation keeps its own as
  a report of `reviews/` with the subject `critique-<subject>`, written by `/implementa`
  or `/devops-implementa`: this widens the table of kinds of ADR 0087, in force for the
  rest.
- Details: `claude_docs/critique.md`; which skill uses which subagent, and why:
  `claude_docs/skills.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | independence | the user observed that a session confirms its own decisions; a self-review reads with the author's reasons | an evaluation showed the self-review finds what a critic finds |
| `disallowedTools` only | read only: it removes five tools and keeps the rest of the pool | `sub-agents.md`, "Restrict which tools a subagent can use": the subagent "keeps Bash, MCP tools, and the rest of its pool"; the run of 2026-12-16 listed every MCP tool of the session | never, while the session has MCP tools that write |
| A prompt file in a skill | read only by words, not by the harness | the tools of a subagent are restricted only by its definition (`sub-agents.md`, "Frontmatter reference") | the agent file could not be loaded at all; today `/add-dir monados` loads it from the root (`sub-agents.md`, "Choose the subagent scope") |
| The Workflow tool | cost to keep, and it starts only on an opt-in | its description in the tools of Claude Code, read on 2026-12-16 | a skill needed more than three subagents, or results by schema |
| A fork as reviewer | independence | a fork inherits the conversation (`sub-agents.md`) | never, for a critique |
| The critic on another model, by its `model` field | cost, for a gain not measured | `sub-agents.md`, "Choose a model": `sonnet`, `opus`, `haiku`, `fable` or a full ID; another model of the same family shares much of the training, and a more capable one costs more, which the user cut by asking for `medium` | the counts of five runs show the critic missing what the user later finds |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The critic is wrong with confidence, and a wrong finding is accepted | each verdict reruns the evidence; a disagreement goes to the user | the verdicts of each report, where `claude_docs/checks` fails on a row with no verdict or no evidence; proven on planted faults on 2026-12-16 |
| The author dismisses a right finding | a rejection needs counter-evidence; the critic answers it once; the brief and its reply are kept whole, so anyone can rerun its evidence | the same table, and the report that keeps the reply |
| The critic writes through Bash | its words, and the rules of `CLAUDE.md` it loads | none by the harness: a hope, since Bash is what reruns the evidence |
| The critic writes through a tool | the `tools` allowlist | the reply of the critic opens with its tools; the allowlist was not yet proven by a run on 2026-12-16, when the harness still ran the earlier definition |
| A subagent reads the web through a summary, or a skill launches more than three | the brief of each subagent and the words of each skill | none by the harness: no documented field blocks one subagent type in a skill (`Agent(name)` is documented for settings and the CLI only, which ADR 0086 keeps out) |
| The rules of a skill end with its turn while a subagent still runs | the skill waits for its subagents in the same turn, with the tool that pauses until they report when the session has one | the skills doc: `effort` and `disallowed-tools` hold for the turn that invoked the skill; the reports say in which turn the verdicts were written |
| The critic is not found | `/add-dir monados` from the root; else the fallback, a general-purpose subagent with the same text, said in the report | the run of 2026-12-16: not found right after the file was written, in a session started in `monados/`; found later in the same session |
| A critic at `medium` misses what matters | the count of each critique, which records what the user settles for the critic later | the count line of each report |
| The cost exceeds the gain | the count, with tokens and minutes; after five runs of a skill, a critic never accepted there, nor settled by the user for it, is removed | the count line of each report |
| A skill names a fact of the code again | a check | `claude_docs/checks` fails on a path of the code, with or without backticks, an option, a host, a workflow file or its name, or a line number in `.claude/`, and on a path of `.claude/` that a doc names and is missing; proven on planted faults on 2026-12-16 |

## Confirmation

- `claude_docs/checks`: the skills and agents free of the facts of the code; the verdict
  and the evidence of each finding; a critique in each report of a skill from
  2026-12-17 on; the Critique of an accepted ADR from 0089 on, which names its report
  or says `PENDING`, listed then by `--open-points`. All proven on planted faults on
  2026-12-16.
- The value of the critic is not confirmed by a check: the counts of the first five runs
  of each skill confirm it, or take it out.

## Critique

- The critic ran on the change that made this ADR: 14 findings, 12 accepted in whole
  or in part, as `claude_docs/reports/studies/2026-12-16-critic-and-subagents.md`
  keeps them. The strongest: nothing checked that a critique happened, and `PENDING`
  passed; now a missing critique fails, and `PENDING` is listed as an open point.
  Second: the critic was not read only, as the run of its own tools showed; now it has
  an allowlist, and what is still held by words is a risk above.

## Consequences

- Seven skills may use `Agent`; each run of an analysis costs more tokens.
- A report of a skill gains its "Independent critique"; `/implementa` and
  `/devops-implementa` write theirs as a report of `reviews/`, after the docs and the
  ADRs, so the critic attacks those too.
- `/consegna` stops on a finding left to decide, and on a change of a skill with no
  critique.

## Revisit when

- The counts of five runs of a skill say its critic does not pay, or misses what the
  user finds.
- Claude Code documents a field that blocks one subagent type in a skill, or that keeps
  the rules of a skill past its turn.
