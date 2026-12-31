<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The independent critique

How a skill gets its work attacked by a reader that did not write it (ADR 0001). It
starts with an empty context, but shares the blind spots of the model: nothing a
subagent returns is taken on trust.

## The level of a run

| Level | When | Subagents |
| --- | --- | --- |
| light | nothing a deployment or the pipeline runs: docs that change no rule, tests added with no assertion weakened, names; a plan of research; words that change no meaning; a spec clarified with no requirement changed; an incident of SEV 3 whose fix touches no critical part of `.ai-docs/overview.md` | none |
| normal | every other run: a two-way door that reaches a deployment or the pipeline; a skill or the critic, whose failure is silent; an incident of SEV 2 whose fix touches no critical part of `.ai-docs/overview.md`; an audit with a focus; a brief, a route, a research synthesis or evaluation, a component, a screen, words that change a meaning | one critic |
| full | a one-way door; what can stop a deployment, lose its data or open it: the critical parts that `.ai-docs/overview.md` names, users and privileges, what listens, keys and secrets; a job of CI that writes or holds a key; the release; an incident of SEV 1; an audit of every dimension, where the project has a subject for it; the readiness of a first launch to users; a published token or component interface added, renamed or removed, a theme or a pair of colours changed, the route chosen for a product already shipped, the mark or the name the user adopts, an audit of accessibility before a release | up to three, as the skill says |

- The skill sets it at its start, from the doors and the blast radius of the checklist, with
  its rule. In doubt, the higher; it may rise, never fall. A level the user names wins.
- A run that fixes the findings of a review has at least the level of that review: it is
  the same change.

## The brief

- The work, whole: the diff with its docs and ADRs, the design, the report; at a second
  review of the same work, only the findings of the first and the diff that answers them.
  The bar, file by file. For a design, the request as the user gave it.
- Never the verdict of the author, nor what it should find.
- The question: "Find what is wrong. Each finding with evidence anyone can rerun." For a
  diff, the fidelity of its docs too: read the doc of each path first, write what it says
  the change does, then find where the code does otherwise. For a design: does it do what
  was asked, no less and no more?
- By words: no `WebFetch`, no long test, nothing written in the working tree.
- For work that is seen: the renders, each with its size of use, and the rationale of the
  author in a file the critic opens only after its first look (`.ai-docs/crit.md`).

## The verdicts

The skill reruns the evidence of each finding, then writes one verdict with its own:

- Accepted: the evidence holds; the fix, and its proof. Blocking or important and kept as a
  risk or an open point, it names the test or measure that settles it, or goes to To decide.
- Rejected: counter-evidence refutes it, a command and its output or a source and its line,
  never "I think".
- To decide: evidence cannot settle it, as a trade-off, a taste or a one-way door; why, and
  the recommendation, for the user.

- Rejected findings of gravity blocking or important go back to the same critic once, in
  one message (`SendMessage`), with their counter-evidence: it withdraws them, or keeps
  them with new evidence, and what it keeps goes to "To decide". A minor one does not.
- A row takes the number of its finding, `1a` and `1b` when split; a second subagent takes
  a letter in all it writes (`### Reply A`, `A1`, `- Count A:`), a mutation trial M. The
  gravity is the one of the reply, never changed; each blocking or important row of it has
  its verdict.
- An accepted finding blocking or important owes a Lesson: `bar:` a line of a bar with the
  case that proves it, `held:` the file in backticks that already said it, or `work:` a
  fact of this work alone. A `bar:`, and a `held:` that asks the next rung, end in a
  proposal to the user ("The proposal" of `.ai-docs/skills/learning.md`).

## The report

```markdown
## Independent critique

- Level: light, normal or full, because <its rule>.
- Critic: `.claude/agents/critic.md`, or `.claude/agents/critic-visivo.md` for what is seen.
- Count: N findings: A accepted, R rejected, D to decide; W withdrawn after the rebuttal. Cost: T tokens, M minutes.

### Brief

### Reply

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |

### Rebuttal
```

- Brief, reply and rebuttal are word for word, but for the paths of the machine, written
  `<repo>` and `<scratch>`: anyone can rerun them against a verdict.
- With no subagent, the first line alone, then "No subagent ran."
- `Plan` adds the line `- Plan:`, the options it found that the author did not and the
  choices it changed; a trial, `- Trials:`, each hypothesis with its result rerun.

## Subagents

- At most three in a run (ADR 0001), explorers of a route included. A finding sent back
  starts no new one.
- A run that judges what is seen gives that judgment to `.claude/agents/critic-visivo.md`
  (ADR 0003); `.claude/agents/critic.md` keeps the code, the system and the words.
- A critic runs at medium effort (the user decided): `effort: medium` in the frontmatter
  of `.claude/agents/critic.md` sets it. An `effort` given at a launch, or
  `CLAUDE_CODE_EFFORT_LEVEL`, overrides it
  (`https://code.claude.com/docs/en/sub-agents.md`, "Supported frontmatter fields" and
  "Choose an effort level", read on 2026-12-18 with Claude Code 2.1.352).
- Launch them in the background, and wait for them before the verdicts: a verdict needs
  the whole reply.
- The `tools` of the critic are an allowlist, so it gets no tool it was not given; the
  permission mode of the session holds the rest.
- Under Codex the same two critics are `.codex/agents/critic.toml` and
  `.codex/agents/critic-visivo.toml`, each sent to its file of `.claude/agents/`. There a
  critic is read-only by words only, and its context is empty only when it is spawned
  without the conversation of its parent: `.ai-docs/codex.md`.
- Each brief names the files the subagent reads first, `CLAUDE.md` or `AGENTS.md` among
  them, whatever the subagent loads by itself.
- A mutation trial, general-purpose and in its own scratch copy, makes four to six small
  faults (a value changed, a condition inverted, an element left out), runs the unit tests
  of "Commands" of `CLAUDE.md` and `AGENTS.md` on each, and returns the test that failed
  or "survived". Where a script has already changed each value alone, its faults take two
  places together (a rule loosened the same way wherever it is written, two checks made one, a
  condition moved to its neighbour), and a new kind of a record is tried with each rule that
  the old ones keep. A survivor is accepted with the test that kills it, or rejected with the
  job that sees it; one that changes words alone is accepted once the doc of its path names
  those words among what no test holds.
- Never in an isolated worktree of its own: it reads the worktree of the work, with what
  is not committed yet.
- After five runs, a subagent that gave nothing in a skill is proposed for removal, by the
  counts that `/staff-pianifica .ai-docs` reads; it leaves only on the user's yes.
