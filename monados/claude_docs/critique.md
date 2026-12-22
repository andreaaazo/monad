<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The independent critique

How a skill gets its work attacked by a reader that did not write it (ADR 0001). It
shares the blind spots of the model: nothing a subagent returns is taken on trust.

## The level of a run

| Level | When | Subagents |
| --- | --- | --- |
| light | nothing a deployment or the pipeline runs: docs that change no rule, tests added with no assertion weakened, names; a spec clarified with no requirement changed; an incident of SEV 3 whose fix touches no critical part of `claude_docs/overview.md` | none |
| normal | every other run: a two-way door that reaches a deployment or the pipeline; a skill or the critic, whose failure is silent; an incident of SEV 2 whose fix touches no critical part of `claude_docs/overview.md`; an audit with a focus | one critic |
| full | a one-way door; a change in a critical part that `claude_docs/overview.md` names, or of users and privileges, what listens, keys and secrets; a job of CI that writes or holds a key; the release; an incident of SEV 1; an audit of every dimension, where the project has a subject for it; the readiness of a first launch to users | up to three, as the skill says |

- The skill sets it at its start, by the paths and the doors of the change, with its rule:
  full is only what its row lists, never what a change might reach. A door in doubt is
  one-way. The level never falls; one the user names wins.

## The brief

- The work, whole: the diff with its docs and ADRs, the design, the report. The bar, file
  by file. For a design, the request as the user gave it.
- Never the verdict of the author, nor what it should find.
- The question: "Find what is wrong. Each finding with evidence anyone can rerun." For a
  diff, the fidelity of its docs too: read the doc of each path first, write what it says
  the change does, then find where the code does otherwise. For a design: does it do what
  was asked, no less and no more?
- No `WebFetch`, no long test, nothing written in the working tree.

## The verdicts

The skill reruns the evidence of each finding, then writes one verdict with its own:

- Accepted: the evidence holds; the fix, and its proof. Blocking or important and kept as a
  risk or an open point, it names the test or measure that settles it, or goes to To decide.
- Rejected: counter-evidence refutes it, a command and its output or a source and its line,
  never "I think".
- To decide: evidence cannot settle it, as a trade-off, a taste or a one-way door; why, and
  the recommendation, for the user.

A work is read once (ADR 0051), and goes on when no blocking finding stands and each "To
decide" has its answer:

- One message (`SendMessage`) takes back to its critic, once, the diff that fixes each
  blocking finding, and the counter-evidence of each blocking or important one rejected: it
  withdraws it, or keeps it with new evidence, and what it keeps goes to "To decide".
- A row takes the number of its finding, `1a` and `1b` when split; a second subagent takes
  a letter in all it writes (`### Reply A`, `A1`, `- Count A:`), a mutation trial M. The
  gravity is the one of the reply, never changed; each blocking or important row of it has
  its verdict.
- An accepted finding blocking or important owes a Lesson: `bar:` a line of a bar with the
  case that proves it, `held:` the file in backticks that already said it, or `work:` a
  fact of this work alone. A `bar:`, and a `held:` that asks the next rung, end in a
  proposal to the user ("The proposal" of `claude_docs/skills/learning.md`).

## The report

```markdown
## Independent critique

- Level: light, normal or full, because <its rule>.
- Critic: `.claude/agents/critic.md`.
- Count: N findings: A accepted, R rejected, D to decide; W withdrawn after the rebuttal. Cost: T tokens, M minutes.

### Brief

### Reply

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |

### Rebuttal
```

- Brief, reply and rebuttal are word for word. A design and a handover ("The handover" of
  `claude_docs/README.md`) hold only the level, the count and one line for each blocking or
  important finding: its verdict, its fix, its `bar:` when it has one.
- With no subagent, the first line alone.
- `Plan` adds the line `- Plan:`, the options it found that the author did not and the
  choices it changed; a trial, `- Trials:`, each hypothesis with its result rerun.

## Subagents

- At most three in a run (ADR 0001). A finding sent back starts no new one.
- A critic runs at medium effort (the user decided), set in the frontmatter of
  `.claude/agents/critic.md`; an `effort` at launch, or `CLAUDE_CODE_EFFORT_LEVEL`,
  overrides it
  (`https://code.claude.com/docs/en/sub-agents.md`, read on 2026-12-18).
- The reply of a critic holds 400 words (the user decided, 2026-12-19), dropping the minor
  findings first, never a blocking or important one.
- Launch them in the background; wait for the whole reply.
- The `tools` of the critic are an allowlist; the permission mode of the session holds
  the rest.
- Each brief names the files the subagent reads first, `CLAUDE.md` among them.
- A mutation trial, general-purpose, in its own scratch copy, makes four to six small
  faults (a value changed, a condition inverted, an element left out), runs the unit tests
  of `CLAUDE.md` on each, and returns the test that failed or "survived". A survivor is
  accepted with the test that kills it, which tries the fact it read in every branch of the
  condition, not only in the one it changed, or rejected with the check that sees it before
  the merge; one that only the long tests see is accepted, unless no lower level can run it.
- Never in an isolated worktree: it reads that of the work, with what is not committed.
- `/staff-pianifica claude_docs` proposes to remove one that gave nothing in five runs.
