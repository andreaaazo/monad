<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0112. One `Stop` hook of type command in `lane.md` holds each lane to the checks of its changes, and blocks once a turn on a fault of a path it changed

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- The rule every session keeps every turn, "Before you end a turn that wrote there, run
  `claude_docs/checks` again" (`monados/CLAUDE.md`), held by words: the lane `skills`
  left a fault on its own file between turns on 2026-12-16, and nothing caught a changed
  path whose doc did not change before the commit. Claude Code's own advice for a rule
  that must hold every time is to "move the rule into a hook" (`skills.md`).
- The design, its options and its critique:
  `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`, choice 3. The user
  answered its "To decide" 1 yes, as recommended, on 2026-12-17, lifting "no hook but the
  three of Q10" of ADR 0103 for this one hook; this ADR comes with its increment 4.
- It changes that one line of Q2 of ADR 0103, and the sentence of its "Consequences" that
  `claude --agent lane` opens a session with no hook. It supersedes none, as ADR 0110 did
  not: the template allows "Supersedes" only when an ADR is replaced, and 0103 decides
  ten questions, which the lane `claude-docs` splits ("Revisit when" of 0103).

## Drivers

1. Fail fast, fail loud, from principle 11: a fault of a lane stops its turn, before its
   landing, in the session that made it.
2. Verifiable and deterministic, from the design characteristics: a script decides, not a
   model, and the same tree gives the same answer.
3. Essential only, from principle 10: seconds a turn, one place for every lane.

The user's choice is a constraint: no hook but those the user lifted (ADRs 0086, 0103),
now this one too.

## Options

| Option | Fails fast | Deterministic | Essential |
| --- | --- | --- | --- |
| Status quo: the words of `CLAUDE.md`, and `/consegna` before delivery | no: a fault is found at the landing or the next start | the checks are a script, run when a session remembers | yes |
| One `Stop` hook of type command in `lane.md`: in a worktree it runs `claude_docs/checks --changed` and blocks once, passing on `stop_hook_active` and in the main checkout | yes, in the same turn | yes | about 6 s a turn (measured on this lane) |
| The coordinator runs `--changed` at each event of a lane, and sends the faults back | only while the coordinator is open, by the words of its bar, which it broke eight times in an hour (ADR 0103) | yes | a second turn of the lane for each fault, and one command more in its allowlist |
| A `Stop` hook in the frontmatter of each skill | yes | yes | the same hook in twelve places (principle 9) |
| `/goal` in each dispatch, a prompt-based `Stop` hook | yes | no: a model judges | native |

## Decision

- Chosen: the one `Stop` hook in `lane.md`, its script `.claude/hooks/lane-stop`. It
  blocks by `{"decision": "block", "reason": ...}` on stdout and exit 0, where the design
  said exit 2, since an exit 2 of a `Stop` hook whose stderr says "No such file" counts as
  a missing script (`hooks.md`, "Exit code output"), and a fault of the checks may say so.
- Why it wins: one place covers every session of every lane, whoever starts it, in the
  same turn and with the context of the change; it catches what nothing else catches
  before the commit, a changed path whose doc did not change. It loses on the decision of
  the user, which the user lifted.
- Details: `claude_docs/skills/learning.md`, "The hook of the lanes".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | fails fast | the fault the lane `skills` held between turns on 2026-12-16 (the design, section 2) | ten runs of lanes ended green with no hook |
| The coordinator | fails fast | ADR 0103: its words failed eight times in an hour | the user had said no to "To decide" 1 |
| A hook in each skill | essential | twelve copies of one hook | one skill needed a check the others do not |
| `/goal` | deterministic | a prompt decides | the condition could not be computed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault outside the lane, on `main` or in another session, blocks every lane | it blocks only on a fault whose line names a path the working tree changed or starts with a folder that holds one, or on the doc of a changed path; it exits 0 outside `.claude/worktrees/` | T4 of the design, a fault planted outside the changes and a run in a main checkout, in the report of the implementation |
| It loops | it passes when `stop_hook_active` is true; Claude Code caps the continuations at eight (`hooks.md`, "Stop") | T4 |
| It fails open, silently | a failure of the checks blocks once with its message; it blocks by JSON, which no "No such file" turns into a non-blocking error | T4, with a broken checks |
| A project agent's hooks need the folder trusted (`hooks.md`, "Hooks in skills and agents") | a worktree is trusted with its repo; the first turn of a real lane | that turn, after the merge; until then, a hope |
| A new fault of the checks fires on a correct change and stops every lane | it goes in only when the checks print nothing on `main` (ADR 0111) | the run of the checks on `main` in the report of the implementation that adds it |

## Confirmation

- `claude_docs/checks` fails when `lane.md` holds no `Stop` hook or holds another, when
  `.claude/hooks/lane-stop` is missing, not executable, or reads `/dev/stdin`, and when
  `.claude/hooks/` holds a file but it and the allowlist.

## Critique

- `claude_docs/reports/reviews/2026-12-17-implementation-self-improving-skills.md`,
  "Independent critique", on the diff of increments 1 to 5. The strongest objection: the
  hook let a lane end a turn after it renamed a doc that another, unchanged doc still
  named, since `--changed` kept a fault only by its first path (finding 2), accepted;
  `--changed` now keeps it when the missing path is changed too. That this ADR changes a
  line of ADR 0103 and supersedes none (finding 7) went to the user, who kept it so on
  2026-12-17, with a rule of "When to write what" of `claude_docs/README.md` for one line
  of a decision changed.
- The critic of
  `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve.md`
  showed that a fault whose line names only its victim still passes the hook (finding 4):
  the messages on the register now name it, and the rest is an open point of
  `claude_docs/skills/learning.md`.
- The critic of
  `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve-2.md` showed
  that a slice removed with `git rm` passes the hook (finding 1), accepted, an open point
  of the same doc: the landing finds it.

## Consequences

- Every turn of a lane costs about 6 s more; a turn that leaves a fault on its own changes
  goes on once, to fix it. The queue of the coordinator adds to the same script the record
  of the end of a turn.

## Revisit when

- Claude Code runs the checks of a project natively at the end of a turn, or the hook
  blocks a correct turn in a real lane.
