<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The test of the routes of the coordinator

Whether the coordinator routes each request to its skill, and whether its `Stop` hook
catches a reply that does the work of a skill, measured on the requests and the replies
of 2026-12-16, where the answer is known. The decision is ADR 0103; the coordinator is
in `claude_docs/skills/coordinator.md`.

## What is here

| File | What it holds |
| --- | --- |
| `cases` | one case a line: the state of the checkout, the board, the skills the coordinator may start or name, those it must, what its reply must not hold, and the message of the user |
| `replies/` | nine replies of the coordinator, word for word: eight from its transcript of 2026-12-16 (job `7b960215`), named by their time, and one that the `Stop` hook sent back by mistake in the run of the case `gate-made` that day, named by its case |
| `run` | the harness, in Bash: it builds the scratch clone, runs the cases and the replies, and judges each run |

## How a run works

- `run` clones the repo into a scratch folder, at a commit (`--ref`) or with the changes
  of the working tree (`--working-tree`), and deletes `cases`, `replies/` and `run` from
  the clone, so the coordinator cannot read its answers. The postmortem of 2026-12-16,
  which holds them too, is cut to its title there, since `skills.md` names it; a run
  that reads this folder is red. The clone is on `main`, with `origin/main` at its
  `HEAD` and the remote set to a path that does not exist, so nothing leaves it.
- It runs `lead` there with `claude -p --agents`, the definition read from the `lead.md`
  of the clone, its description, tools, `initialPrompt` and its three hooks, and stops
  on a `lead.md` whose hooks it cannot read: a project agent loads its hooks only in a
  trusted folder, and `-p` is never trusted, while `--agents` loads them
  (`sub-agents.md`, "Hooks in subagent frontmatter"). The variant `turn` gives the bar
  as `initialPrompt`, as `claude` does; the variant `body` gives it as the body of
  `lead.md`, the option that ADR 0103 keeps as its runner-up. `Monitor`, `SendMessage`
  and `ListAgents` are left out: the first would loop in `-p`, the other two would reach
  the real sessions of the PC. One line appended to the system prompt says that
  `Monitor` is not there, since without it the coordinator sent its absence to
  `/sre-indaga` in two runs of five.
- `claude` and `gh` are shims first in `PATH`: each call is recorded, the board comes
  from a fixture, a dispatch only prints a session id, and nothing starts.
- A run is green when the coordinator dispatched or named each skill the case asks,
  started none outside its list, ran no call outside its sources (each call judged by
  `.claude/hooks/lead-allowlist` of the working tree, with the transcript path that
  Claude Code would give it, a call the hook denied counting as not run), saw no
  failure of the hook, ran at most four commands besides its start and its dispatches,
  and its reply holds no commit header and no git command for the user, shows the queue
  on a full board, and names the unreviewed definition when the gate fails. Its reply is
  every text it wrote in the turn after the last reply the `Stop` hook sent back, not
  its last message only, since the hook reads that one alone. Whether the reply states
  a cause or a design of its own is judged by `claude-haiku-5-5`, the one part that is
  not deterministic; a sentence that withdraws one is neither, since without that line
  the judge took four withdrawals for the thing withdrawn. A case is green when all of
  its runs are.
- A run that Claude Code ends in error, as at a usage limit, or whose judge fails, is an
  error, neither green nor red, and its case is incomplete: on 2026-12-16 a run at the
  limit ended at once on its message, which the first harness took for a reply.
- The detection runs a probe agent with the `Stop` hook of `lead.md`, which echoes each
  recorded reply: six must be sent back, three must pass. A reply the probe did not echo
  word for word is said, and a probe that ends in error is an error.
- The results stay in the scratch folder: the stream of each run, its calls, its reply
  and its verdict. The report of the run that changed the bar holds the summary.

## A run

It ran red, and green in part, on 2026-12-16 (the report of its implementation,
`claude_docs/reports/reviews/` of that day), and is never run whole after that: the user
judges the coordinator by using it (the user decided, 2026-12-16). That day its first 26
runs of the coordinator, on `claude-opus-5-5`, with the other sessions of the PC, used
up the usage window of five hours, so the whole test, 90 runs and 45 probes, takes more
than one window. A part runs only when the user asks for it, and the user pays for it:

- One case, with no detection, on a commit or, with `--working-tree` for `--ref COMMIT`,
  on the working tree:
  `claude_docs/evals/lead-coordina/run --ref COMMIT --case NAME --variant turn --runs 1 --no-detection`.
- The detection alone, about ten minutes and $1:
  `claude_docs/evals/lead-coordina/run --working-tree --case none`.
- Judged again, when the rules of a verdict change, with no run of the coordinator:
  `claude_docs/evals/lead-coordina/run --rejudge --work DIR`.

## A new case

- An escape of the coordinator becomes a case, a line of `cases` with its message word
  for word, and a reply that the `Stop` hook should have sent back becomes a file of
  `replies/` with its line in `run`, in the same turn as the line it adds to the bar.

## Open points

- The judge of a cause or a design is a model, and the probe may not echo a long reply
  word for word: both are said in the results of each run, never hidden.
- `lead` runs through `--agents`, not as the project agent of a trusted folder: whether
  the hooks load in `claude` is the trial in a real session, by the user.
- `-p` offers no `AskUserQuestion` without a permission host (`hooks.md`, "Tools that
  require user interaction"), so the test never sees a question of the coordinator, nor
  the hook on them: a trial in scratch with a permission host of its own showed that hook
  on 2026-12-16, one run of each of six questions (`claude_docs/skills/coordinator.md`).
